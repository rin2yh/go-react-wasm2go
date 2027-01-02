package p91

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p90"
	"unsafe"
)

func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cR, b, cS, cT, e, c, d, cU, cV, cW, I, cX, J, h, cY, K int32
	var L, cZ, c0, c1, c2, N, O, c3, P, i, c4, Q, R, c5, c6, c7 int32
	var c8, S, T, c9, da, U, V, db, W, j, dc, X, Y, dd, de, df int32
	var dg, Z, dh, aa, k, di, ab, ac, dj, dk, dl, dm, ad, ae, dn, af int32
	var l, do, ag, ah, dp, dq, dr, ds, ai, dt, aj, n, du, ak, al, dv int32
	var dw, dx, dy, am, dz, dA, an, dB, ao, o, dC, ap, aq, dD, dE, dF int32
	var dG, ar, as, dH, at, p, dI, au, av, dJ, dK, dL, dM, aw, ax, dN int32
	var ay, q, dO, az, aA, dP, dQ, dR, dS, aB, dT, aC, r, dU, aD, aE int32
	var dV, dW, dX, dY, aF, dZ, aG, s, d0, aH, aI, d1, d2, d3, d4, aJ int32
	var d5, aK, t, d6, aL, aM, d7, d8, d9, ea, aN, eb, aO, u, ec, aP int32
	var aQ, ed, ee, ef, eg, aR, eh, aS, v, ei, aT, aU, ej, ek, el, aV int32
	var w, em, aW, aX, en, eo, ep, aY, x, eq, aZ, a0, er, es, et, a1 int32
	var y, eu, a2, a3, ev, ew, ex, a4, z, ey, a5, a6, ez, eA, eB, a7 int32
	var A, eC, a8, a9, eD, eE, eF, ba, B, eG, bb, bc, eH, eI, eJ, bd int32
	var C, eK, be, bf, eL, eM, eN, bg, D, eO, bh, bi, eP, eQ, eR, bj int32
	var E, eS, bk, bl, eT, eU, eV, bm, F, eW, bn, bo, eX, eY, eZ, bp int32
	var G, e0, bq, br, e1, e2, e3, e4, e5, e6, bs, H, e7, bt, bu, e8 int32
	var e9 int32
	var g, bv, bw, fa, fb, fc, fd, fe, bx, ff, fg, fh, by, bz, fi, fj int64
	var fk, fl, fm, bA, fn, fo, fp, bB, bC, fq, fr, fs, ft, fu, bD, fv int64
	var fw, fx, bE, bF, fy, fz, fA, fB, fC, bG, fD, fE, fF, bH, bI, fG int64
	var fH, fI, fJ, fK, bJ, fL, fM, fN, bK, bL, fO, fP, fQ, fR, fS, bM int64
	var fT, fU, fV, bN, bO, fW, fX, fY, fZ, f0, bP, f1, f2, f3, bQ, bR int64
	var f4, f5, f6, f7, f8, bS, f9, ga, gb, bT, bU, gc, gd, ge, gf, gg int64
	var bV, gh, gi, gj, bW, bX, gk, gl, gm, gn, gp, bY, gq, gr, gs, bZ int64
	var b0, gt, gu, gv, gw, gx, b1, gy, gz, gA, b2, b3, gB, gC, gD, gE int64
	var gF, b4, gG, gH, gI, b5, b6, gJ, gK, gL, gM, gN, b7, gO, gP, gQ int64
	var b8, b9, gR, gS, gT, gU, gV, ca, gW, gX, gY, cb, cc, gZ, g0, g1 int64
	var g2, g3, cd, g4, g5, g6, ce, cf, g7, g8, g9, ha, hb, cg, hc, hd int64
	var he, ch, ci, hf, hg, hh, hi, hj, cj, hk, hl, hm, ck, cl, hn, ho int64
	var hp, hq, hr, cm, hs, ht, hu, cn, co, hv, hw, hx, hy, hz, cp, hA int64
	var hB, hC, cq, cr, hD, hE, hF, hG, hH, cs, hI, hJ, hK, ct, cu, hL int64
	var hM, hN, hO, hP, cv, hQ, hR, hS, cw, cx, hT, hU, hV, hW, hX, cy int64
	var hY, hZ, h0, cz, cA, h1, h2, h3, h4, h5, cB, h6, h7, h8, cC, cD int64
	var h9, ia, ib, ic, id, cE, ie, ig, ih, cF, cG, ii, ij, ik, il, im int64
	var cH, in, io, ip, cI, cJ, iq, ir, is, it, iu, iv, iw, cK, cL, cM int64
	var f, cN, cO, cP, ix, iy, iz, iA, iB, iC, iD, cQ, iE, iF, iG, iH int64
	var iI int64
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY float64
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je float64
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju float64
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK float64
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0 float64
	var j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg float64
	var kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw float64
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM float64
	var kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 float64
	var k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li float64
	var lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly float64
	var lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO float64
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4, l5, l6, l7 float64
	var l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn float64
	var mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD float64
	var mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT float64
	var mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9 float64
	var na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np float64
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF float64
	var nG, nH, nI, nJ, nK, nL, nM, nN, nO float64
	cR = m.G0
	b = cR - 4784
	m.G0 = b
	if 33030144 <= uint32(b+2672) {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(cS-(b+2672)) < 131073 {
		goto d
	}
	Fn8678(m, b+2672)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto c
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e|128 != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	iJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = c + base.I32_trunc_sat_f64_u(iJ)
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	switch cU + -3 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	default:
	case 6:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 11:
		goto m
	case 12:
		goto n
	case 13:
		goto o
	case 14:
		goto p
	case 15:
		goto q
	case 16:
		goto r
	case 21:
		goto s
	case 24:
		goto t
	}
b:
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if is&4294967167 != 67 {
		goto u
	}
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = iu
v:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cL
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = 4694435263533809664
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cM
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f
	Fn10143(m, b+2640, 3, b+1760)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	cN = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	cO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cP
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	Fn9118(m, b+4768, b+64, b+48, b+32, b+16)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto c
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b))) = iA
	Fn10015(m, b)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
a:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iI
	m.G0 = b + 4784
	return
w:
	iB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nD = *(*float64)(unsafe.Add(a, uint32(l2)))
	bs = 5
	Fn9120(m, b+4768, bs)
	a = m.M
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = iD
	nE = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nE))+24)) = nD
	nF = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nF))+16)) = uint8(iB)
	nG = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nG))+32)) = 4676852973094043648
	nH = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	H = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nH))+17)) = uint8(H)
	nI = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nI))+40)) = 4694425505368113152
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nJ))+18)) = uint8(H)
	nK = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nK))+48)) = 4694425711526543360
	nL = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nL))+19)) = uint8(H)
	nM = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nM))+56)) = 4607182418800017408
	nN = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	e7 = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nN))+20)) = uint8(e7)
	nO = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bt = c + base.I32_trunc_sat_f64_u(nO)
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(bs)
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if bu != 0 {
		goto x
	}
	e8 = Fn10115(m, 719440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(e8)
	cQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cQ
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iG
	Fn9394(m, b+4768, b+240, 2474448, b+224)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto c
	}
	goto a
y:
	*(*uint16)(unsafe.Add(a, uint32(K)+6)) = uint16(L)
	goto a
z:
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cI
	cJ = 4694031536607985664
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cJ
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cI
	e3 = Fn10130(m, b+272, b+256)
	a = m.M
	if e3 != 0 {
		goto w
	}
	goto b
A:
	*(*uint16)(unsafe.Add(a, uint32(aT)+6)) = uint16(aU)
	goto a
B:
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cF
	cG = 4693662787895820288
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cG
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cF
	eZ = Fn10130(m, b+1424, b+1408)
	a = m.M
	if eZ == 0 {
		goto b
	}
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nr = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = 5
	Fn9120(m, b+4768, bp)
	a = m.M
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = im
	ns = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ns))+24)) = nr
	nt = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nt))+16)) = uint8(ik)
	nu = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nu))+32)) = 4676852973094043648
	nv = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	G = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nv))+17)) = uint8(G)
	nw = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nw))+40)) = 4694431690121019392
	nx = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nx))+18)) = uint8(G)
	ny = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ny))+48)) = 4694431827559972864
	nz = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nz))+19)) = uint8(G)
	nA = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nA))+56)) = 4607182418800017408
	nB = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	e0 = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nB))+20)) = uint8(e0)
	nC = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bq = c + base.I32_trunc_sat_f64_u(nC)
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(bp)
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if br != 0 {
		goto C
	}
	e1 = Fn10115(m, 720144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(e1)
	cH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cH
	in = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ip
	Fn9394(m, b+4768, b+1392, 2474808, b+1376)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto c
	}
	goto a
D:
	*(*uint16)(unsafe.Add(a, uint32(aP)+6)) = uint16(aQ)
	goto a
E:
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cC
	cD = 4693368118779576320
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cD
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cC
	eV = Fn10130(m, b+1296, b+1280)
	a = m.M
	if eV == 0 {
		goto b
	}
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nf = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = 5
	Fn9120(m, b+4768, bm)
	a = m.M
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = id
	ng = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ng))+24)) = nf
	nh = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nh))+16)) = uint8(ib)
	ni = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ni))+32)) = 4694393963128291328
	nj = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nj))+17)) = uint8(F)
	nk = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nk))+40)) = 4691662982403325952
	nl = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nl))+18)) = uint8(F)
	nm = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nm))+48)) = 4694429559817240576
	nn = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nn))+19)) = uint8(F)
	no = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(no))+56)) = 0
	np = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	eW = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(np))+20)) = uint8(eW)
	nq = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bn = c + base.I32_trunc_sat_f64_u(nq)
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(bm)
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if bo != 0 {
		goto F
	}
	eX = Fn10115(m, 719752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(eX)
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cE
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ih
	Fn9394(m, b+4768, b+1264, 2474664, b+1248)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto c
	}
	goto a
G:
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cz
	cA = 4693351213788299264
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cA
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cz
	eR = Fn10130(m, b+528, b+512)
	a = m.M
	if eR == 0 {
		goto b
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	m3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = 5
	Fn9120(m, b+4768, bj)
	a = m.M
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = h5
	m4 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m4))+24)) = m3
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m5))+16)) = uint8(h3)
	m6 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m6))+32)) = 4676852973094043648
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m7))+17)) = uint8(E)
	m8 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m8))+40)) = 4692730333315989504
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m9))+18)) = uint8(E)
	na = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(na))+48)) = 4694428735183519744
	nb = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nb))+19)) = uint8(E)
	nc = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nc))+56)) = 0
	nd = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	eS = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nd))+20)) = uint8(eS)
	ne = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bk = c + base.I32_trunc_sat_f64_u(ne)
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(bj)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if bl != 0 {
		goto H
	}
	eT = Fn10115(m, 719664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(eT)
	cB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cB
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h8
	Fn9394(m, b+4768, b+496, 2474592, b+480)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto c
	}
	goto a
I:
	*(*uint16)(unsafe.Add(a, uint32(aL)+6)) = uint16(aM)
	goto a
J:
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cw
	cx = 4693997383028047872
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cx
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cw
	eN = Fn10130(m, b+848, b+832)
	a = m.M
	if eN == 0 {
		goto b
	}
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mR = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = 5
	Fn9120(m, b+4768, bg)
	a = m.M
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hX
	mS = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mS))+24)) = mR
	mT = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mT))+16)) = uint8(hV)
	mU = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mU))+32)) = 4676852973094043648
	mV = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mV))+17)) = uint8(D)
	mW = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mW))+40)) = 4694423718661718016
	mX = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mX))+18)) = uint8(D)
	mY = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mY))+48)) = 4694423924820148224
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mZ))+19)) = uint8(D)
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m0))+56)) = 4607182418800017408
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	eO = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(m1))+20)) = uint8(eO)
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bh = c + base.I32_trunc_sat_f64_u(m2)
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(bg)
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if bi != 0 {
		goto K
	}
	eP = Fn10115(m, 719192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(eP)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cy
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h0
	Fn9394(m, b+4768, b+816, 2474376, b+800)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto c
	}
	goto a
L:
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ct
	cu = 4693980203158863872
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cu
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ct
	eJ = Fn10130(m, b+1232, b+1216)
	a = m.M
	if eJ == 0 {
		goto b
	}
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mF = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = 5
	Fn9120(m, b+4768, bd)
	a = m.M
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hP
	mG = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mG))+24)) = mF
	mH = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mH))+16)) = uint8(hN)
	mI = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mI))+32)) = 4676852973094043648
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mJ))+17)) = uint8(C)
	mK = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mK))+40)) = 4694421725796892672
	mL = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mL))+18)) = uint8(C)
	mM = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mM))+48)) = 4694421794516369408
	mN = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mN))+19)) = uint8(C)
	mO = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mO))+56)) = 4607182418800017408
	mP = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	eK = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mP))+20)) = uint8(eK)
	mQ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	be = c + base.I32_trunc_sat_f64_u(mQ)
	*(*uint16)(unsafe.Add(a, uint32(be))) = uint16(bd)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if bf != 0 {
		goto M
	}
	eL = Fn10115(m, 718984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(eL)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cv
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hS
	Fn9394(m, b+4768, b+1200, 2474304, b+1184)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto c
	}
	goto a
N:
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cq
	cr = 4693886950828933120
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cr
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	eF = Fn10130(m, b+464, b+448)
	a = m.M
	if eF == 0 {
		goto b
	}
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mt = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = 5
	Fn9120(m, b+4768, ba)
	a = m.M
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hH
	mu = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mu))+24)) = mt
	mv = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mv))+16)) = uint8(hF)
	mw = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mw))+32)) = 4676852973094043648
	mx = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	B = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mx))+17)) = uint8(B)
	my = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(my))+40)) = 4694419595493113856
	mz = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mz))+18)) = uint8(B)
	mA = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mA))+48)) = 4694419732932067328
	mB = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mB))+19)) = uint8(B)
	mC = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mC))+56)) = 4607182418800017408
	mD = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	eG = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mD))+20)) = uint8(eG)
	mE = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bb = c + base.I32_trunc_sat_f64_u(mE)
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(ba)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if bc != 0 {
		goto O
	}
	eH = Fn10115(m, 718752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(eH)
	cs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cs
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hK
	Fn9394(m, b+4768, b+432, 2474232, b+416)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto c
	}
	goto a
P:
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cn
	co = 4694395200078872576
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = co
	hv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cn
	eB = Fn10130(m, b+656, b+640)
	a = m.M
	if eB == 0 {
		goto b
	}
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mh = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = 5
	Fn9120(m, b+4768, a7)
	a = m.M
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hz
	mi = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mi))+24)) = mh
	mj = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mj))+16)) = uint8(hx)
	mk = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mk))+32)) = 4676852973094043648
	ml = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ml))+17)) = uint8(A)
	mm = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mm))+40)) = 4694416159519277056
	mn = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mn))+18)) = uint8(A)
	mo = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mo))+48)) = 4694416434397184000
	mp = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mp))+19)) = uint8(A)
	mq = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mq))+56)) = 4607182418800017408
	mr = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	eC = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mr))+20)) = uint8(eC)
	ms = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	a8 = c + base.I32_trunc_sat_f64_u(ms)
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(a7)
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if a9 != 0 {
		goto Q
	}
	eD = Fn10115(m, 718504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(eD)
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cp
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hC
	Fn9394(m, b+4768, b+624, 2474160, b+608)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto c
	}
	goto a
R:
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ck
	cl = 4693343929523765248
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cl
	hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ck
	ex = Fn10130(m, b+1040, b+1024)
	a = m.M
	if ex == 0 {
		goto b
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = 5
	Fn9120(m, b+4768, a4)
	a = m.M
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hr
	l6 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(l6))+24)) = l5
	l7 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(l7))+16)) = uint8(hp)
	l8 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(l8))+32)) = 4676852973094043648
	l9 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(l9))+17)) = uint8(z)
	ma = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ma))+40)) = 4692118180217225216
	mb = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mb))+18)) = uint8(z)
	mc = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mc))+48)) = 4694415472324509696
	md = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(md))+19)) = uint8(z)
	me = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(me))+56)) = 0
	mf = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ey = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mf))+20)) = uint8(ey)
	mg = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	a5 = c + base.I32_trunc_sat_f64_u(mg)
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(a4)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if a6 != 0 {
		goto S
	}
	ez = Fn10115(m, 718104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(ez)
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cm
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hu
	Fn9394(m, b+4768, b+1008, 2474088, b+992)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto c
	}
	goto a
T:
	*(*uint16)(unsafe.Add(a, uint32(aH)+6)) = uint16(aI)
	goto a
U:
	*(*uint16)(unsafe.Add(a, uint32(aD)+6)) = uint16(aE)
	goto a
V:
	*(*uint16)(unsafe.Add(a, uint32(az)+6)) = uint16(aA)
	goto a
W:
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ch
	ci = 4694303528296906752
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ci
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ch
	et = Fn10130(m, b+400, b+384)
	a = m.M
	if et == 0 {
		goto b
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = 5
	Fn9120(m, b+4768, a1)
	a = m.M
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hj
	lR = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lR))+24)) = lQ
	lS = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lS))+16)) = uint8(hh)
	lT = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lT))+32)) = 4676852973094043648
	lU = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lU))+17)) = uint8(y)
	lV = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lV))+40)) = 4694285936110862336
	lW = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lW))+18)) = uint8(y)
	lX = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lX))+48)) = 4694408600376836096
	lY = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lY))+19)) = uint8(y)
	lZ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lZ))+56)) = 4607182418800017408
	l3 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	eu = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(l3))+20)) = uint8(eu)
	l4 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	a2 = c + base.I32_trunc_sat_f64_u(l4)
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(a1)
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if a3 != 0 {
		goto X
	}
	ev = Fn10115(m, 717376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(ev)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hm
	Fn9394(m, b+4768, b+368, 2473800, b+352)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto c
	}
	goto a
Y:
	*(*uint16)(unsafe.Add(a, uint32(au)+6)) = uint16(av)
	goto a
Z:
	*(*uint16)(unsafe.Add(a, uint32(ap)+6)) = uint16(aq)
	goto a
aa:
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ce
	cf = 4694309300732952576
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cf
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ce
	ep = Fn10130(m, b+976, b+960)
	a = m.M
	if ep == 0 {
		goto b
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lE = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = 5
	Fn9120(m, b+4768, aY)
	a = m.M
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hb
	lF = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lF))+24)) = lE
	lG = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lG))+16)) = uint8(g9)
	lH = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lH))+32)) = 4676852973094043648
	lI = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lI))+17)) = uint8(x)
	lJ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lJ))+40)) = 4694405095683522560
	lK = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lK))+18)) = uint8(x)
	lL = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lL))+48)) = 4694405370561429504
	lM = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lM))+19)) = uint8(x)
	lN = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lN))+56)) = 4607182418800017408
	lO = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	eq = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lO))+20)) = uint8(eq)
	lP = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aZ = c + base.I32_trunc_sat_f64_u(lP)
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(aY)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if a0 != 0 {
		goto ab
	}
	er = Fn10115(m, 717048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(er)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cg
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = he
	Fn9394(m, b+4768, b+944, 2473584, b+928)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto c
	}
	goto a
ac:
	*(*uint16)(unsafe.Add(a, uint32(ak)+6)) = uint16(al)
	goto a
ad:
	*(*uint16)(unsafe.Add(a, uint32(ag)+6)) = uint16(ah)
	goto a
ae:
	*(*uint16)(unsafe.Add(a, uint32(ab)+6)) = uint16(ac)
	goto a
af:
	*(*uint16)(unsafe.Add(a, uint32(X)+6)) = uint16(Y)
	goto a
ag:
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cb
	cc = 4692559359257870336
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cc
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	el = Fn10130(m, b+336, b+320)
	a = m.M
	if el == 0 {
		goto b
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ls = *(*float64)(unsafe.Add(a, uint32(l2)))
	aV = 5
	Fn9120(m, b+4768, aV)
	a = m.M
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = g3
	lt = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lt))+24)) = ls
	lu = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lu))+16)) = uint8(g1)
	lv = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lv))+32)) = 4676852973094043648
	lw = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	w = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lw))+17)) = uint8(w)
	lx = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lx))+40)) = 4692029806970142720
	ly = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ly))+18)) = uint8(w)
	lz = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lz))+48)) = 4694398429894279168
	lA = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lA))+19)) = uint8(w)
	lB = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lB))+56)) = 4607182418800017408
	lC = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	em = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lC))+20)) = uint8(em)
	lD = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aW = c + base.I32_trunc_sat_f64_u(lD)
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(aV)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if aX != 0 {
		goto ah
	}
	en = Fn10115(m, 716144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(en)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g6
	Fn9394(m, b+4768, b+304, 2473224, b+288)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto c
	}
	goto a
ai:
	*(*uint16)(unsafe.Add(a, uint32(Q)+6)) = uint16(R)
	goto a
r:
	if e != 195 {
		goto aj
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aR = ef
ak:
	if aR != 73 {
		goto b
	}
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = b8
	b9 = 4693892585826025472
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = b9
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b8
	eh = Fn10130(m, b+1744, b+1728)
	a = m.M
	if eh == 0 {
		goto b
	}
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = 5
	Fn9120(m, b+4768, aS)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gV
	lh = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lh))+24)) = lg
	li = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(li))+16)) = uint8(gT)
	lj = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lj))+32)) = 4694393825689337856
	lk = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	v = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lk))+17)) = uint8(v)
	ll = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ll))+40)) = 4694433682985844736
	lm = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lm))+18)) = uint8(v)
	ln = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ln))+48)) = 4694433889144274944
	lo = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lo))+19)) = uint8(v)
	lp = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lp))+56)) = 4607182418800017408
	lq = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ei = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lq))+20)) = uint8(ei)
	lr = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aT = c + base.I32_trunc_sat_f64_u(lr)
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(aS)
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if aU != 0 {
		goto A
	}
	ej = Fn10115(m, 720328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(ej)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ca
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gY
	Fn9394(m, b+4768, b+1712, 2474880, b+1696)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto c
	}
	goto a
p:
	if e != 195 {
		goto al
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aN = d9
am:
	if aN != 85 {
		goto b
	}
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b5
	b6 = 4693364545366786048
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = b6
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b5
	eb = Fn10130(m, b+1680, b+1664)
	a = m.M
	if eb == 0 {
		goto b
	}
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = 5
	Fn9120(m, b+4768, aO)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gN
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k5))+24)) = k4
	k6 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k6))+16)) = uint8(gL)
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k7))+32)) = 4694393825689337856
	k8 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k8))+17)) = uint8(u)
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k9))+40)) = 4694430315731484672
	la = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(la))+18)) = uint8(u)
	lb = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lb))+48)) = 4694430521889914880
	lc = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lc))+19)) = uint8(u)
	ld = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ld))+56)) = 4607182418800017408
	le = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ec = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(le))+20)) = uint8(ec)
	lf = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aP = c + base.I32_trunc_sat_f64_u(lf)
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(aO)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if aQ != 0 {
		goto D
	}
	ed = Fn10115(m, 719912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(ed)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b7
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gQ
	Fn9394(m, b+4768, b+1648, 2474736, b+1632)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto c
	}
	goto a
k:
	if e != 195 {
		goto an
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aJ = d3
ao:
	if aJ != 83 {
		goto b
	}
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = b2
	b3 = 4694321807677718528
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = b3
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = b2
	d5 = Fn10130(m, b+1616, b+1600)
	a = m.M
	if d5 == 0 {
		goto b
	}
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kS = *(*float64)(unsafe.Add(a, uint32(l2)))
	aK = 5
	Fn9120(m, b+4768, aK)
	a = m.M
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gF
	kT = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kT))+24)) = kS
	kU = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kU))+16)) = uint8(gD)
	kV = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kV))+32)) = 4676852973094043648
	kW = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kW))+17)) = uint8(t)
	kX = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kX))+40)) = 4694427635671891968
	kY = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kY))+18)) = uint8(t)
	kZ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kZ))+48)) = 4694427841830322176
	k0 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k0))+19)) = uint8(t)
	k1 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k1))+56)) = 0
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	d6 = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k2))+20)) = uint8(d6)
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aL = c + base.I32_trunc_sat_f64_u(k3)
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(aK)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if aM != 0 {
		goto I
	}
	d7 = Fn10115(m, 719568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(d7)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b4
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gI
	Fn9394(m, b+4768, b+1584, 2474520, b+1568)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto c
	}
	goto a
l:
	if e != 195 {
		goto ap
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aF = dX
aq:
	if aF != 73 {
		goto b
	}
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bZ
	b0 = 4693859600477192192
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = b0
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bZ
	dZ = Fn10130(m, b+1552, b+1536)
	a = m.M
	if dZ == 0 {
		goto b
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kG = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = 5
	Fn9120(m, b+4768, aG)
	a = m.M
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gx
	kH = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kH))+24)) = kG
	kI = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kI))+16)) = uint8(gv)
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kJ))+32)) = 4676852973094043648
	kK = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	s = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kK))+17)) = uint8(s)
	kL = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kL))+40)) = 4694413273301254144
	kM = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kM))+18)) = uint8(s)
	kN = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kN))+48)) = 4694413410740207616
	kO = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kO))+19)) = uint8(s)
	kP = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kP))+56)) = 4607182418800017408
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	d0 = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kQ))+20)) = uint8(d0)
	kR = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aH = c + base.I32_trunc_sat_f64_u(kR)
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(aG)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if aI != 0 {
		goto T
	}
	d1 = Fn10115(m, 718024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(d1)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b1
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gA
	Fn9394(m, b+4768, b+1520, 2474016, b+1504)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto c
	}
	goto a
g:
	if e != 195 {
		goto ar
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aB = dR
as:
	if aB != 72 {
		goto b
	}
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bW
	bX = 4693741402977206272
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bX
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bW
	dT = Fn10130(m, b+1488, b+1472)
	a = m.M
	if dT == 0 {
		goto b
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ku = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = 5
	Fn9120(m, b+4768, aC)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gp
	kv = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kv))+24)) = ku
	kw = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kw))+16)) = uint8(gm)
	kx = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kx))+32)) = 4676852973094043648
	ky = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ky))+17)) = uint8(r)
	kz = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kz))+40)) = 4691553443557408768
	kA = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kA))+18)) = uint8(r)
	kB = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kB))+48)) = 4694412517387010048
	kC = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kC))+19)) = uint8(r)
	kD = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kD))+56)) = 0
	kE = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	dU = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kE))+20)) = uint8(dU)
	kF = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aD = c + base.I32_trunc_sat_f64_u(kF)
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(aC)
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	if aE != 0 {
		goto U
	}
	dV = Fn10115(m, 717768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(dV)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bY
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gs
	Fn9394(m, b+4768, b+1456, 2473944, b+1440)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto c
	}
	goto a
i:
	if e != 195 {
		goto at
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aw = dL
au:
	ax = aw & 65535
	if ax == 85 {
		goto B
	}
	if ax != 71 {
		goto b
	}
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bT
	bU = 4693836029696671744
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bU
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bT
	dN = Fn10130(m, b+1360, b+1344)
	a = m.M
	if dN == 0 {
		goto b
	}
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ki = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = 5
	Fn9120(m, b+4768, ay)
	a = m.M
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gg
	kj = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kj))+24)) = ki
	kk = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kk))+16)) = uint8(ge)
	kl = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kl))+32)) = 4676852973094043648
	km = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(km))+17)) = uint8(q)
	kn = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kn))+40)) = 4689223440979197952
	ko = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ko))+18)) = uint8(q)
	kp = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kp))+48)) = 4694409906046894080
	kq = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kq))+19)) = uint8(q)
	kr = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kr))+56)) = 4607182418800017408
	ks = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	dO = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ks))+20)) = uint8(dO)
	kt = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	az = c + base.I32_trunc_sat_f64_u(kt)
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(ay)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if aA != 0 {
		goto V
	}
	dP = Fn10115(m, 717680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(dP)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bV
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gj
	Fn9394(m, b+4768, b+1328, 2473872, b+1312)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto c
	}
	goto a
f:
	if e != 195 {
		goto av
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ar = dF
aw:
	as = ar & 65535
	switch as + -82 {
	case 0:
		goto L
	case 1:
		goto b
	case 2:
		goto E
	default:
	}
	if as != 70 {
		goto b
	}
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bQ
	bR = 4693767447658889216
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bR
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bQ
	dH = Fn10130(m, b+1168, b+1152)
	a = m.M
	if dH == 0 {
		goto b
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = 5
	Fn9120(m, b+4768, at)
	a = m.M
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = f8
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j7))+24)) = j6
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j8))+16)) = uint8(f6)
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j9))+32)) = 4676852973094043648
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	p = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ka))+17)) = uint8(p)
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kb))+40)) = 4693776175032434688
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kc))+18)) = uint8(p)
	kd = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kd))+48)) = 4694407844462592000
	ke = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ke))+19)) = uint8(p)
	kf = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kf))+56)) = 0
	kg = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	dI = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kg))+20)) = uint8(dI)
	kh = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	au = c + base.I32_trunc_sat_f64_u(kh)
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(at)
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if av != 0 {
		goto Y
	}
	dJ = Fn10115(m, 717224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(dJ)
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bS
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gb
	Fn9394(m, b+4768, b+1136, 2473728, b+1120)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto c
	}
	goto a
e:
	if e != 195 {
		goto ax
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	an = dz
ay:
	if an != 70 {
		goto b
	}
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bN
	bO = 4694395406237302784
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bO
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bN
	dB = Fn10130(m, b+1104, b+1088)
	a = m.M
	if dB == 0 {
		goto b
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jU = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = 5
	Fn9120(m, b+4768, ao)
	a = m.M
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = f0
	jV = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jV))+24)) = jU
	jW = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jW))+16)) = uint8(fY)
	jX = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jX))+32)) = 4676852973094043648
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jY))+17)) = uint8(o)
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jZ))+40)) = 4693445840507764736
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j0))+18)) = uint8(o)
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j1))+48)) = 4694407088548347904
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j2))+19)) = uint8(o)
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j3))+56)) = 0
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	dC = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j4))+20)) = uint8(dC)
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ap = c + base.I32_trunc_sat_f64_u(j5)
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(ao)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if aq != 0 {
		goto Z
	}
	dD = Fn10115(m, 717136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(dD)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bP
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f3
	Fn9394(m, b+4768, b+1072, 2473656, b+1056)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto c
	}
	goto a
j:
	if e != 195 {
		goto az
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	am = dx
aA:
	switch am&65535 + -70 {
	case 0:
		goto aa
	default:
		goto b
	case 3:
		goto R
	}
n:
	if e != 195 {
		goto aB
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ai = dr
aC:
	if ai != 69 {
		goto b
	}
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bK
	bL = 4694018479907405824
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bL
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bK
	dt = Fn10130(m, b+912, b+896)
	a = m.M
	if dt == 0 {
		goto b
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = 5
	Fn9120(m, b+4768, aj)
	a = m.M
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fS
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jJ))+24)) = jI
	jK = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jK))+16)) = uint8(fQ)
	jL = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jL))+32)) = 4676852973094043648
	jM = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jM))+17)) = uint8(n)
	jN = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jN))+40)) = 4694403583855034368
	jO = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jO))+18)) = uint8(n)
	jP = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jP))+48)) = 4694403790013464576
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jQ))+19)) = uint8(n)
	jR = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jR))+56)) = 4607182418800017408
	jS = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	du = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jS))+20)) = uint8(du)
	jT = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ak = c + base.I32_trunc_sat_f64_u(jT)
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(aj)
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if al != 0 {
		goto ac
	}
	dv = Fn10115(m, 716816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(dv)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bM
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fV
	Fn9394(m, b+4768, b+880, 2473512, b+864)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto c
	}
	goto a
m:
	if e != 195 {
		goto aD
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ad = dl
aE:
	ae = ad & 65535
	if ae == 82 {
		goto J
	}
	if ae != 69 {
		goto b
	}
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bH
	bI = 4694010783326011392
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bI
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bH
	dn = Fn10130(m, b+784, b+768)
	a = m.M
	if dn == 0 {
		goto b
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jw = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = 5
	Fn9120(m, b+4768, af)
	a = m.M
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fK
	jx = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jx))+24)) = jw
	jy = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jy))+16)) = uint8(fI)
	jz = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jz))+32)) = 4676852973094043648
	jA = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	l = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jA))+17)) = uint8(l)
	jB = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jB))+40)) = 4694401865868115968
	jC = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jC))+18)) = uint8(l)
	jD = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jD))+48)) = 4694402072026546176
	jE = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jE))+19)) = uint8(l)
	jF = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jF))+56)) = 4607182418800017408
	jG = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	do = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jG))+20)) = uint8(do)
	jH = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ag = c + base.I32_trunc_sat_f64_u(jH)
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(af)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if ah != 0 {
		goto ad
	}
	dp = Fn10115(m, 716640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(dp)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bJ
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fN
	Fn9394(m, b+4768, b+752, 2473440, b+736)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto c
	}
	goto a
s:
	if e != 195 {
		goto aF
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	Z = df
aG:
	if Z != 69 {
		goto b
	}
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bE
	bF = 4694006522718453760
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bF
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bE
	dh = Fn10130(m, b+720, b+704)
	a = m.M
	if dh == 0 {
		goto b
	}
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jk = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = 5
	Fn9120(m, b+4768, aa)
	a = m.M
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fC
	jl = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jl))+24)) = jk
	jm = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jm))+16)) = uint8(fA)
	jn = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jn))+32)) = 4676852973094043648
	jo = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jo))+17)) = uint8(k)
	jp = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jp))+40)) = 4694400560198057984
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jq))+18)) = uint8(k)
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jr))+48)) = 4694400835075964928
	js = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(js))+19)) = uint8(k)
	jt = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jt))+56)) = 0
	ju = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	di = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ju))+20)) = uint8(di)
	jv = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ab = c + base.I32_trunc_sat_f64_u(jv)
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(aa)
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if ac != 0 {
		goto ae
	}
	dj = Fn10115(m, 716440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(dj)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bG
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fF
	Fn9394(m, b+4768, b+688, 2473368, b+672)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	goto a
q:
	if e != 195 {
		goto aH
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	U = c9
aI:
	V = U & 65535
	if V == 80 {
		goto P
	}
	if V != 69 {
		goto b
	}
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bB
	bC = 4694394993920442368
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bC
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	db = Fn10130(m, b+592, b+576)
	a = m.M
	if db == 0 {
		goto b
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = 5
	Fn9120(m, b+4768, W)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fu
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(i9))+24)) = i8
	ja = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ja))+16)) = uint8(fs)
	jb = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jb))+32)) = 4676852973094043648
	jc = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jc))+17)) = uint8(j)
	jd = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jd))+40)) = 4694399323247476736
	je = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(je))+18)) = uint8(j)
	jf = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jf))+48)) = 4694399598125383680
	jg = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jg))+19)) = uint8(j)
	jh = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jh))+56)) = 0
	ji = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	dc = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ji))+20)) = uint8(dc)
	jj = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	X = c + base.I32_trunc_sat_f64_u(jj)
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(W)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if Y != 0 {
		goto af
	}
	dd = Fn10115(m, 716288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(dd)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bD
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fx
	Fn9394(m, b+4768, b+560, 2473296, b+544)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto c
	}
	goto a
h:
	if e != 195 {
		goto aJ
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	S = c7
aK:
	T = S & 65535
	switch T + -67 {
	case 0:
		goto ag
	case 1, 2, 3:
		goto b
	case 4:
		goto W
	default:
	}
	switch T + -80 {
	case 0:
		goto N
	default:
		goto b
	case 3:
		goto G
	}
o:
	if e != 195 {
		goto aL
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	N = c1
aM:
	O = N & 65535
	if O == 83 {
		goto z
	}
	if O != 67 {
		goto b
	}
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = by
	bz = 4693754803275169792
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bz
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	c3 = Fn10130(m, b+208, b+192)
	a = m.M
	if c3 == 0 {
		goto b
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iW = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = 5
	Fn9120(m, b+4768, P)
	a = m.M
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fm
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iX))+24)) = iW
	iY = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iY))+16)) = uint8(fk)
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iZ))+32)) = 4676852973094043648
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	i = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(i0))+17)) = uint8(i)
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(i1))+40)) = 4694397055504744448
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(i2))+18)) = uint8(i)
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(i3))+48)) = 4694397261663174656
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(i4))+19)) = uint8(i)
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(i5))+56)) = 0
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	c4 = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(i6))+20)) = uint8(c4)
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	Q = c + base.I32_trunc_sat_f64_u(i7)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(P)
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if R != 0 {
		goto ai
	}
	c5 = Fn10115(m, 716040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(c5)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fp
	Fn9394(m, b+4768, b+176, 2473152, b+160)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto c
	}
	goto a
t:
	if e != 195 {
		goto aN
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = cV
aO:
	if I != 65 {
		goto b
	}
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bv
	bw = 4694371904176259072
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bw
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bv
	cX = Fn10130(m, b+144, b+128)
	a = m.M
	if cX == 0 {
		goto b
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iK = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = 5
	Fn9120(m, b+4768, J)
	a = m.M
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fe
	iL = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iL))+24)) = iK
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iM))+16)) = uint8(fc)
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iN))+32)) = 4676852973094043648
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	h = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iO))+17)) = uint8(h)
	iP = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iP))+40)) = 4694395474956779520
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iQ))+18)) = uint8(h)
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iR))+48)) = 4694395818554163200
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iS))+19)) = uint8(h)
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iT))+56)) = 0
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	cY = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iU))+20)) = uint8(cY)
	iV = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	K = c + base.I32_trunc_sat_f64_u(iV)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(J)
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if L != 0 {
		goto y
	}
	cZ = Fn10115(m, 715880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(cZ)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fh
	Fn9394(m, b+4768, b+112, 2473080, b+96)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto c
	}
	goto a
aN:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = cW
	goto aO
aL:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	N = c2
	goto aM
aJ:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	S = c8
	goto aK
aH:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	U = da
	goto aI
aF:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	Z = dg
	goto aG
aD:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ad = dm
	goto aE
aB:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ai = ds
	goto aC
az:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	am = dy
	goto aA
ax:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	an = dA
	goto ay
av:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ar = dG
	goto aw
at:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aw = dM
	goto au
ar:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aB = dS
	goto as
ap:
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aF = dY
	goto aq
an:
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aJ = d4
	goto ao
al:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aN = ea
	goto am
aj:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aR = eg
	goto ak
ah:
	*(*uint16)(unsafe.Add(a, uint32(aW)+6)) = uint16(aX)
	goto a
ab:
	*(*uint16)(unsafe.Add(a, uint32(aZ)+6)) = uint16(a0)
	goto a
X:
	*(*uint16)(unsafe.Add(a, uint32(a2)+6)) = uint16(a3)
	goto a
S:
	*(*uint16)(unsafe.Add(a, uint32(a5)+6)) = uint16(a6)
	goto a
Q:
	*(*uint16)(unsafe.Add(a, uint32(a8)+6)) = uint16(a9)
	goto a
O:
	*(*uint16)(unsafe.Add(a, uint32(bb)+6)) = uint16(bc)
	goto a
M:
	*(*uint16)(unsafe.Add(a, uint32(be)+6)) = uint16(bf)
	goto a
K:
	*(*uint16)(unsafe.Add(a, uint32(bh)+6)) = uint16(bi)
	goto a
H:
	*(*uint16)(unsafe.Add(a, uint32(bk)+6)) = uint16(bl)
	goto a
F:
	*(*uint16)(unsafe.Add(a, uint32(bn)+6)) = uint16(bo)
	goto a
C:
	*(*uint16)(unsafe.Add(a, uint32(bq)+6)) = uint16(br)
	goto a
u:
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iw
	Fn9072(m, b+4768, b+80)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto c
	}
	goto v
x:
	*(*uint16)(unsafe.Add(a, uint32(bt)+6)) = uint16(bu)
	goto a
}
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bh, a, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, D, p int32
	var bK, bL, bM, bN, E, bO, bP, bQ, bR, bS, bT, bU, bV, bW, f, bX int32
	var bY, bZ, b0, q, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var g, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, d, co, cp, cq int32
	var F, G, r, h, cr, cs, ct, cu, e, H, cv, i, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS int32
	var c, I, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, J, K, dh, di, L, dj int64
	var dk, dl, dm, N, O, dn, do, P, Q, dp, dq, dr, ds, R, S, dt int64
	var du, T, dv, dw, dx, dy, U, V, dz, dA, W, X, dB, dC, Y, dD int64
	var dE, dF, dG, Z, aa, ab, ac, ad, ae, s, t, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, u, v, af, ag, dP, dQ, dR, dS, ah, ai, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, w, aj, d9 int64
	var ea, eb, ec, ed, ee, ak, ef, eg, eh, ei, ej, al, ek, el, am, em int64
	var en, eo, ep, eq, er, an, ao, ap, es, x, y, et, eu, ev, ew, aq int64
	var ar, ex, ey, as, ez, eA, at, eB, eC, au, eD, eE, av, eF, eG, eH int64
	var eI, eJ, eK, j, eL, eM, eN, eO, eP, eQ, aw, k, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, z, fc, fd, fe, ff, fg, fh, fi, ax, ay, fj, fk, fl, fm, fn int64
	var fo, fp, az, fq, aA, aB, aC, aD, fr, fs, ft, fu, fv, fw, l, fx int64
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, aE int64
	var aF, A, B, fN, fO, fP, fQ, fR, fS, fT, fU, aG, aH, aI, fV, aJ int64
	var aK, fW, fX, aL, fY, aM, aN, fZ, f0, aO, f1, aP, aQ, f2, f3, f4 int64
	var f5, f6, f7, aR, f8, f9, ga, gb, gc, gd, ge, gf, gg, aS, aT, gh int64
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, aU, gv, gw, gx int64
	var gy, gz, gA, gB, gC, gD, gE, gF, n, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, gQ, gR, aV, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, aW, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, aX, aY, o int64
	var he, hf, hg, hh, aZ, a0, hi, hj, a1 int64
	var hk, a2, a3, a4, a5, a6, a7, a8, a9, hl, hm, ba, bb, bc, bd, be float64
	var hn, ho, hp, bf, bg, hq, hr, hs, C, ht, hu, hv, hw, hx, hy float64
	bh = m.G0
	a = bh - 5552
	m.G0 = a
	if 33030144 <= uint32(a+3488) {
		goto j
	}
	bi = *(*int32)(unsafe.Add(b, _consts[8]))
	if uint32(bi-(a+3488)) < 131073 {
		goto j
	}
	Fn8678(m, a+3488)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if I == c {
		goto k
	}
	if I != 7 {
		goto r
	}
	hk = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(hk) == 0 {
		goto k
	}
r:
	cT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = cU
	Fn10157(m, a+3456, a+2384, 268120, 4274376)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cY
	Fn10157(m, a+3440, a+2368, 457640, 4274448)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = c0
	Fn10157(m, a+3408, a+2352, 136616, 4274520)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = c4
	Fn10157(m, a+3376, a+2336, 136600, 4274592)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = c8
	Fn10157(m, a+3344, a+2320, 471752, 4274664)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = da
	db = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = dc
	Fn10157(m, a+3312, a+2304, 471880, 4274736)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = de
	df = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = dg
	Fn10157(m, a+5536, a+2288, 214592, 4274808)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = K
	dh = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = J
	Fn9886(m, a+2656, a+2272, a+2256)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	if 1 < uint64(L+-1) {
		goto s
	}
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) != 1 {
		goto e
	}
b:
	a1 = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a1
	*(*int64)(unsafe.Add(b, uint32(l0))) = a1
	m.G0 = a + 5552
	return
a:
	return
c:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = aY
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	he = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hf
	Fn9870(m, a+5536, a+80, a+64, a+48)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hh
	Fn10157(m, a+5536, a+32, 211104, 4277472)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aZ
	hi = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hj
	Fn9881(m, a+5536, a+16, a)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
f:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fb
	Fn10157(m, a+5536, a+1200, 142880, 4275888)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = z
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = fc
	if 1 < uint64(z+-1) {
		goto t
	}
	bf = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto l
	}
m:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aE
	Fn10157(m, a+5536, a+896, 433696, 4276320)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = A
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fQ
	Fn9870(m, a+2944, a+880, a+864, a+848)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fU
	Fn10157(m, a+5536, a+832, 435256, 4276392)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = aG
	cn = *(*int32)(unsafe.Add(b, _consts[9]))
	d = cn + l1
	aI = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	hs = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = hs
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = 37
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aI
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fV
	Fn10157(m, a+3216, a+816, 128816, 4276464)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aJ
	Fn10157(m, a+3152, a+800, 188448, 4276536)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = fX
	cq = 3
	F = int32(*(*uint8)(unsafe.Add(b, _consts[38])))
	G = int32(*(*uint16)(unsafe.Add(b, uint32(F<<1)+uint32(_consts[39]))))
	r = F * 12
	h = *(*int32)(unsafe.Add(b, uint32(r)+uint32(_consts[40])))
	cr = *(*int32)(unsafe.Add(b, uint32(r)+uint32(_consts[41])))
	if uint32(cr) <= uint32(h) {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(r)+uint32(_consts[40]))) = h + G
	cs = *(*int32)(unsafe.Add(b, _consts[42]))
	ct = 72
	*(*uint8)(unsafe.Add(b, uint32(cs+int32(uint32(h)>>4)))) = uint8(ct)
	e = h
v:
	H = 0
	cv = *(*int32)(unsafe.Add(b, _consts[9]))
	i = cv + e
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = cq
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = e + 16
	*(*int32)(unsafe.Add(b, uint32(i))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = C
	aL = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	ht = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = ht
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aL
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fY
	Fn10157(m, a+3088, a+784, 128816, 4276608)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aM
	Fn10157(m, a+3056, a+768, 178848, 4276680)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = C
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = f0
	aO = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	hu = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = hu
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aO
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = f1
	Fn10157(m, a+2992, a+752, 128816, 4276752)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aP
	Fn10157(m, a+2960, a+736, 216848, 4276824)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f7
	Fn9870(m, a+2928, a+720, a+704, a+688)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	hv = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2912)) = hv
	aR = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aR
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = f8
	Fn10157(m, a+2896, a+672, 128816, 4276896)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ga
	Fn10157(m, a+2880, a+656, 216848, 4276968)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gg
	Fn9870(m, a+2864, a+640, a+624, a+608)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aS
	aT = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aS
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gp
	Fn9933(m, a+2480, a+592, a+576, a+560, a+544, a+528)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gr
	Fn10112(m, e, 0, a+512)
	b = m.M
	gs = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = gs
	hw = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = hw
	gt = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gu
	Fn10155(m, a+2832, a+496, 318152, 4277040, 1)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	hx = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = hx
	aU = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aU
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gv
	Fn10157(m, a+2800, a+480, 128816, 4277112)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gx
	Fn10157(m, a+2784, a+464, 183536, 4277184)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gD
	Fn9870(m, a+2768, a+448, a+432, a+416)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gF
	Fn10157(m, a+2752, a+400, 268120, 4277256)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = n
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gP
	Fn9924(m, a+2448, a+384, a+368, a+352, a+336, a+320, a+304)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gR
	Fn10112(m, e, 1, a+288)
	b = m.M
	hy = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = hy
	aV = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aV
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gS
	Fn10157(m, a+2720, a+272, 128816, 4277328)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gU
	Fn10157(m, a+2704, a+256, 216848, 4277400)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g0
	Fn9870(m, a+2416, a+240, a+224, a+208)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g2
	Fn10112(m, e, 2, a+192)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = base.F64_convert_i32_u(e)
	aW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aW
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = g7
	Fn9870(m, a+2672, a+176, a+160, a+144)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = hd
	Fn9870(m, a+5536, a+128, a+112, a+96)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto c
k:
	Fn10017(m, 42, 96968)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = dm
	Fn10157(m, a+5536, a+2224, 214592, 4274880)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = O
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = N
	Fn9887(m, a+5536, a+2208, a+2192)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = P
	Q = 4684092157651320832
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = Q
	dp = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	dq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = Q
	Fn9900(m, a+3296, a+2176, a+2160)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ds
	Fn10157(m, a+5536, a+2144, 105616, 4274952)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = R
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = du
	Fn9881(m, a+2624, a+2128, a+2112)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	if 1 < uint64(T+-1) {
		goto w
	}
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) != 1 {
		goto g
	}
	goto b
s:
	if L == 0 {
		goto e
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = dk
	bs = Fn10003(m, a+2240)
	b = m.M
	if bs != 0 {
		goto b
	}
	goto e
g:
	dx = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dy
	Fn10157(m, a+5536, a+2080, 214592, 4275024)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = U
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = dA
	Fn10157(m, a+5536, a+2064, 104176, 4275096)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = W
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dC
	Fn9881(m, a+2608, a+2048, a+2032)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if 1 < uint64(Y+-1) {
		goto x
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto n
	}
	goto c
w:
	if T == 0 {
		goto g
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dw
	by = Fn10003(m, a+2096)
	b = m.M
	if by != 0 {
		goto b
	}
	goto g
n:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dG
	Fn10157(m, a+5536, a+2000, 214592, 4275168)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = Z
	Fn10157(m, a+5536, a+1984, 368, 4275240)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ab
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ae
	Fn10157(m, a+5536, a+1968, 433120, 4275312)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = s
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dK
	Fn9870(m, a+5536, a+1952, a+1936, a+1920)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = dO
	Fn10157(m, a+5536, a+1904, 268120, 4275384)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = u
	Fn10157(m, a+3232, a+1888, 433120, 4275456)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = af
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dS
	Fn9870(m, a+2592, a+1872, a+1856, a+1840)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	ai = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	if ai != 1 {
		goto y
	}
	if ah != 1 {
		goto b
	}
	if base.F64_eq(a8, a9) != 0 {
		goto d
	}
	goto b
x:
	if Y == 0 {
		goto c
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dE
	bC = Fn10003(m, a+2016)
	b = m.M
	if bC == 0 {
		goto c
	}
	goto n
d:
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = d4
	Fn9900(m, a+3200, a+1760, a+1744)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = d8
	Fn9900(m, a+3184, a+1728, a+1712)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	if w == 0 {
		goto z
	}
	hl = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	E = base.I32_trunc_sat_f64_u(hl)
	if w != 7 {
		goto o
	}
	if E != 0 {
		goto o
	}
z:
	aj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = aj
A:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 0
	ak = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ak
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	if ef != ak {
		goto B
	}
	hm = *(*float64)(unsafe.Add(b, uint32(a)+3440))
	if base.F64_gt(hm, float64(0)) == 0 {
		goto p
	}
h:
	am = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if 1 < uint64(am+-1) {
		goto C
	}
	bc = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto q
	}
	goto f
y:
	D = base.I32_wrap_i64(ah)
	p = base.I32_wrap_i64(ai)
	if p&-129 != 67 {
		goto D
	}
	if D&-129 == 67 {
		goto E
	}
D:
	if p != D {
		goto b
	}
	if p != 4 {
		goto F
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dW
	bK = Fn10146(m, a+1824, a+1808)
	b = m.M
	if bK == 0 {
		goto d
	}
	goto b
E:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = d0
	bL = Fn10130(m, a+1792, a+1776)
	b = m.M
	if bL == 0 {
		goto b
	}
	goto d
F:
	if base.I32_trunc_sat_f64_u(a8) == base.I32_trunc_sat_f64_u(a9) {
		goto d
	}
	goto b
o:
	if base.I32_wrap_i64(w) != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = 1
	bO = *(*int32)(unsafe.Add(b, _consts[9]))
	bP = *(*int32)(unsafe.Add(b, uint32(bO+E)))
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = base.F64_convert_i32_u(bP)
H:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ee
	goto A
G:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ea
	Fn9872(m, a+5536, a+1696)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ec
	goto H
p:
	al = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if 1 < uint64(al+-1) {
		goto I
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto h
	}
	goto c
B:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ej
	bR = Fn10149(m, a+1680, a+1664)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 1 {
		goto h
	}
	goto p
I:
	if al == 0 {
		goto c
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = el
	bT = Fn10003(m, a+1648)
	b = m.M
	if bT == 0 {
		goto c
	}
	goto h
q:
	eo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = er
	Fn10157(m, a+5536, a+1616, 435256, 4275528)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = ao
	be = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+3312)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = 37
	bW = *(*int32)(unsafe.Add(b, _consts[9]))
	f = bW + l1
	hn = *(*float64)(unsafe.Add(b, uint32(f)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = hn
	ap = int64(*(*uint8)(unsafe.Add(b, uint32(f)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ap
	es = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = es
	Fn10157(m, a+5536, a+1600, 128816, 4275600)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = x
	Fn10157(m, a+3168, a+1584, 178848, 4275672)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ew
	Fn10157(m, a+3136, a+1568, 131160, 4275744)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aq
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aq
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ey
	Fn9878(m, a+3120, a+1552, a+1536)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+3128))
	if q < 6 {
		goto i
	}
	ho = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ho) == 0) != 0 {
		goto i
	}
	if q|128 == 195 {
		goto i
	}
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = as
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = eA
	at = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = as
	Fn9293(m, a+3104, a+1520, a+1504)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
J:
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = au
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = eE
	av = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = au
	Fn9233(m, a+3088, a+1488, a+1472)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = eK
	Fn10157(m, a+3040, a+1456, 214592, 4275816)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = j
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = eQ
	Fn9876(m, a+3024, a+1440, a+1424, a+1408, a+1392)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = be
	aw = int64(*(*uint8)(unsafe.Add(b, uint32(f)+80)))
	hp = *(*float64)(unsafe.Add(b, uint32(f)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = hp
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = k
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = eT
	Fn9870(m, a+2976, a+1376, a+1360, a+1344)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = e3
	Fn9933(m, a+2960, a+1328, a+1312, a+1296, a+1280, a+1264)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	e7 = *(*int64)(unsafe.Add(b, uint32(l3)))
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = e6
	Fn9870(m, a+5536, a+1248, a+1232, a+1216)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
C:
	if am == 0 {
		goto f
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = en
	bU = Fn10003(m, a+1632)
	b = m.M
	if bU == 0 {
		goto f
	}
	goto q
i:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = eC
	goto J
l:
	ff = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = fi
	Fn10157(m, a+5536, a+1168, 435256, 4275960)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ax
	cc = *(*int32)(unsafe.Add(b, _consts[9]))
	g = cc + l1
	fj = int64(*(*uint8)(unsafe.Add(b, uint32(g)+64)))
	hq = *(*float64)(unsafe.Add(b, uint32(g)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = hq
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fl
	Fn10155(m, a+3216, a+1152, 318152, 4276032, 1)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_u(l1)
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = fp
	az = int64(*(*uint8)(unsafe.Add(b, uint32(g)+32)))
	hr = *(*float64)(unsafe.Add(b, uint32(g)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = hr
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = az
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fq
	Fn10157(m, a+3104, a+1136, 128816, 4276104)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aA
	Fn10157(m, a+3072, a+1120, 216848, 4276176)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aC
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fu
	Fn9870(m, a+3040, a+1104, a+1088, a+1072)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = fw
	Fn10157(m, a+3024, a+1056, 268120, 4276248)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = l
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = fG
	Fn9924(m, a+3008, a+1040, a+1024, a+1008, a+992, a+976, a+960)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	fK = *(*int64)(unsafe.Add(b, uint32(l3)))
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fK
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fJ
	Fn9870(m, a+5536, a+944, a+928, a+912)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto c
t:
	if z == 0 {
		goto m
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fe
	ca = Fn10003(m, a+1184)
	b = m.M
	if ca == 0 {
		goto m
	}
	goto l
u:
	cu = Fn10019(m, G, 72)
	b = m.M
	e = cu
	goto v
}
func Fn2228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, dp, b, aE, aa, i, H, aF, aG, f, c, q, aH, aI, dq, ab int32
	var dr, aJ, ds, k, dt, Q, du, dv, aK, dw, dx, dy, dz, dA, dB, dC int32
	var aL, aM, B, R, aN, aO, dD, dE, aP, aQ, dF, dG, I, S, aR, dH int32
	var dI, aS, aT, dJ, dK, aU, ac, ad, J, aV, dL, dM, aW, dN, aX, dO int32
	var aY, aZ, j, l, a0, dP, dQ, dR, dS, a1, a2, dT, a3, a4, a5, dU int32
	var ae, af, dV, dW, dX, dY, dZ, d0, d1, d2, d3, ag, d4, d5, d6, d7 int32
	var d8, d9, ah, K, ea, ai, aj, eb, ec, ed, a6, ee, ef, eg, eh, ei int32
	var g, h, e, u, ej, a7, a8, ek, el, a9, ba, bb, em, en, eo, bc int32
	var bd, ep, eq, L, ak, al, am, be, bf, er, bg, bh, bi, es, an, ao int32
	var et, ap, o, r, s, p, eu, bj, aq, ev, ew, ex, bk, ey, ez, eA int32
	var eB, eC, ar, eD, eE, eF, eG, eH, eI, eJ, t, bl, bm, as, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, bn, bo, eT, eU, bp, n, bq, eV, eW int32
	var eX, eY, eZ, e0, T, e1, br, e2, e3, e4, e5, at, e6, bs, e7, e8 int32
	var e9, fa, fb, fc, bt, bu, au, bv, bw, fd, av, fe, ff, fg, fh, fi int32
	var aw, N, fj, bx, fk, by, bz, fl, fm int32
	var d, O, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA int64
	var fB, fC, fD, fE, fF, bA, bB, bC, C, bD, bE, fG, fH, fI, fJ, bF int64
	var fK, fL, fM, fN, fO, fP, bG, bH, bI, bJ, fQ, ax, ay, bK, U, bL int64
	var bM, fR, bN, bO, az, fS, bP, V, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, bQ, f2, f3, f4, bR, bS, W, f5, f6, f7, f8, f9, ga, gb, gc int64
	var bT, gd, ge, gf, gg, gh, gi, gj, gk, bU, gl, gm, bV, gn, bW, bX int64
	var gp, gq, v, gr, gs, gt, gu, gv, gw, gx, bY, bZ, b0, gy, gz, b1 int64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, b2, b3, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, y, b4, b5 int64
	var g1, g2, g3, g4, g5, g6, b6, g7, g8, b7, b8, b9, D, ca, cb, g9 int64
	var ha, cc, cd, hb, ce, cf, X, hc, hd, cg, he, hf, ch, hg, ci, hh int64
	var hi, hj, hk, hl, hm, hn, z, cj, ck, ho, hp, hq, hr, w, hs, ht int64
	var cl, hu, hv, hw, hx, hy, cm, cn, co, cp, cq, cr, cs, ct, E, hz int64
	var hA, hB, hC, hD, hE, hF, hG, hH, hI, cu, hJ, hK, hL, hM, cv, cw int64
	var hN, hO, hP, hQ, cx, A, cy, cz, hR, cA, hS, hT, hU, cB, hV, hW int64
	var hX, hY, hZ, cC, cD, cE, h0, h1, cF, cG, h2, h3, cH, h4, h5, h6 int64
	var cI, cJ, h7, h8, h9, ia, cK, cL, ib, ic, id, ie, ig, ih, ii, ij int64
	var ik, il, im, in, cM, cN, io, cO, cP, Y, ip, iq, ir, is, it, iu int64
	var iv, cQ, iw, ix, iy, iz, iA, iB, cR, cS, iC, iD, iE, iF, cT, cU int64
	var iG, iH, iI, iJ, iK, iL, x, iM, iN, cV, iO, iP, iQ, iR, iS, cW int64
	var cX, cY, aA, iT, cZ, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int64
	var i5, i6, Z, c0, c1, c2, F, i7, i8, i9, ja, jb, aB, jc, jd, P int64
	var aC, je, jf, c3, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr int64
	var js, jt, c4, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG int64
	var jH, jI, jJ, jK, jL, jM, jN, jO, c5 int64
	var jP, jQ, c6, c7, jR, c8, aD, jS, jT, jU, jV, jW, jX, c9, da, jY float64
	var jZ, j0, db, dc, dd, de, df, j1, dg, dh, j2, j3, di, dj, j4, dk float64
	var dl, dm, dn, j5, j6, j7, j8, j9, ka, kb, kc, kd, do, ke, kf, kg float64
	_, _, _, _, _, _, _, _ = dv, dI, dK, dL, dW, ef, eh, e4
	G = 0
	dp = m.G0
	b = dp - 3664
	m.G0 = b
	aE = l1 + 48
	aa = l1 + 64
	i = l1 + 140
	H = l1 + 200
	aF = -1
	aG = G
	f = G
	c = G
	q = G
	aH = G
T:
	if aF == 1 {
		j = aG
		l = q
		a0 = aH
		goto t
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = d
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aI != 0 {
		goto U
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= ab {
		goto V
	}
	aB = -2251799813685248
W:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = int64(uint64(aB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(base.I32_wrap_i64(aB))
	at = ab
u:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jd
	if at < 2 {
		aC = -2251799813685248
		goto v
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	P = *(*int64)(unsafe.Add(a, uint32(l1+e6)+176))
	if 18444492273895866367 < uint64(P) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = P
w:
	je = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jf
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if c3 == 0 {
		goto Y
	}
	if c3 != 7 {
		goto x
	}
	ke = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.I32_trunc_sat_f64_u(ke) != 0 {
		goto x
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	Fn10017(m, 42, 96968)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 3664
	return
e:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = jx
	kg = *(*float64)(unsafe.Add(a, uint32(b)+3608))
	*(*float64)(unsafe.Add(a, uint32(l1)+184)) = kg
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = jE
	*(*int32)(unsafe.Add(a, uint32(l1)+312)) = aw
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(l1)+264)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(l1)+280)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(l1)+288)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(l1)+296)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(l1)+304)) = jM
	N = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if N == 0 {
		goto f
	}
	fj = 0
	bx = *(*int32)(unsafe.Add(a, _consts[43]))
	if bx == fj {
		goto f
	}
	if uint32(N) < uint32(bx) {
		goto Z
	}
	fk = *(*int32)(unsafe.Add(a, _consts[44]))
	by = int32(uint32(N) >> 5)
	bz = fk + by&134217472 + by&224
	jN = *(*int64)(unsafe.Add(a, uint32(bz)))
	jO = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	if jN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(N)>>4)))%64))&(jO^-1) == 0 {
		goto f
	}
Z:
	fl = *(*int32)(unsafe.Add(a, _consts[45]))
	fm = 1
	*(*uint8)(unsafe.Add(a, uint32(fl+int32(uint32(N)>>9)))) = uint8(fm)
f:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	goto c
aa:
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c4
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = c4
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = jv
	aw = dq
	goto e
a:
	fc = int32(m.ExcTag)
	jt = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fc == 0 {
		goto ab
	}
	m.ExcPending = 1
ac:
	return
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jh
	Fn10157(m, b+3184, b+1528, 3152, 4434576)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	kf = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	*(*float64)(unsafe.Add(a, uint32(b)+3608)) = kf
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ji
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jk
	Fn10157(m, b+3568, b+1512, 149184, 4434648)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = jm
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jo
	Fn10157(m, b+3536, b+1496, 504008, 4434720)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = js
	Fn10157(m, b+3504, b+1480, 503584, 4434792)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto aa
g:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = jb
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = e5 + -1
	aw = l
	goto e
h:
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	ar = base.I32_trunc_sat_f64_u(j4)
	eD = *(*int32)(unsafe.Add(a, uint32(u+ar)))
	if eD == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hE
	Fn10157(m, b+3488, b+728, 486000, 4435152)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hI
	Fn9881(m, b+2448, b+712, b+696)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(cu+-1) {
		goto ad
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto z
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	t = b + 2400
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[9]))
	as = bm + ar
	eK = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(eK) <= uint32(bl) {
		goto ae
	}
	eL = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(bl) < uint32(eL) {
		goto af
	}
ae:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cx
	*(*int64)(unsafe.Add(a, uint32(t))) = cx
d:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cz
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = hR
	if base.I32_wrap_i64(cz) != 0 {
		goto ag
	}
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cA
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hS
	Fn9424(m, b+2384, b+600, 0)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = hU
ag:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cB
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = hV
	if cB&4294967167 != 67 {
		goto ah
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hX
ai:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cD
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4692659277377044480
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4692660376888672256
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	Fn10143(m, b+3264, 3, b+2304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h1
	Fn10157(m, b+2288, b+568, 486000, 4435296)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cG
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h3
	Fn9881(m, b+2272, b+552, b+536)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(cH+-1) {
		goto aj
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) != 1 {
		goto j
	}
ak:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if iB&4294967167 != 67 {
		goto al
	}
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cR
	cS = 4692662301034020864
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cR
	Fn10122(m, b+2192, b+472, b+456)
	a = m.M
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = iF
k:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = iL
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	Fn8818(m, b+2128, b+376, b+360, b+344)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cV
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iO
	if cV&4294967167 != 67 {
		goto am
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iQ
an:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cX
	cY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4692663263106695168
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4662254757212061696
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	Fn10143(m, b+2064, 3, b+2016)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aA
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = iT
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if cZ&4294967167 != 67 {
		goto ao
	}
	if aA&4294967167 != 67 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iX
	Fn10122(m, b+2000, b+280, b+264)
	a = m.M
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = iZ
A:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = i6
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = Z
	do = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	if Z&-129 != 67 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	T = -32
aq:
	e1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[47])))
	if e1 != base.I32_trunc_sat_f64_u(do) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[48]))) = 0
ar:
	br = T + 4
	if br != 0 {
		T = br
		goto aq
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = do
	c0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c0
	c1 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c1
	c2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c2
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c2
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	Fn9118(m, b+1968, b+248, b+232, b+216, b+200)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i9
	Fn10015(m, b+184)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = o
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hn
	Fn9150(m, b+3312, b+920, b+904, ap)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[9]))
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	aq = bj + base.I32_trunc_sat_f64_u(j3)
	ev = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(ev) < 3 {
		goto m
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(ew) <= 2 {
		goto m
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	z = *(*int64)(unsafe.Add(a, uint32(bj+ex)+16))
	if z == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(z) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = z
n:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(ck+-1) {
		goto at
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto C
	}
D:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = hC
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	aw = p
	goto e
E:
	am = l1 + 64
	be = c
au:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	er = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if er == bf {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	hh = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if hh == 38 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 1
ax:
	an = am
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = L
	hi = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = hj
	ao = *(*int32)(unsafe.Add(a, _consts[49]))
	et = *(*int32)(unsafe.Add(a, uint32(L)))
	if et == 3 {
		be = ao
		goto au
	}
	ap = ao
	o = L
	r = ak
	s = ao
	p = al
	goto B
F:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if 1 < uint64(b6+-1) {
		goto az
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) == 1 {
		goto G
	}
o:
	b7 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = b7
	b8 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = b8
	b9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = b9
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = D
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ca
	cb = 4692653779818905600
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn9118(m, b+2784, b+72, b+56, b+40, b+24)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ha
	Fn10015(m, b+8)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto b
t:
	if a0 != 0 {
		goto aA
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if dP == 2 {
		goto aB
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bS
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = W
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ga
	Fn9933(m, b+2992, b+1176, b+1160, b+1144, b+1128, b+1112)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gc
	Fn9115(m, b+3408, b+1096)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = bT
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	if dS != 2 {
		ah = 0
		K = f
		goto H
	}
aB:
	a1 = f
aC:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dT == a2 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	gd = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if gd == 38 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 1
aF:
	ae = aa
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	ge = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = gf
	af = *(*int32)(unsafe.Add(a, _consts[49]))
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	if dV != 2 {
		ah = af
		K = af
		goto H
	}
	a1 = af
	goto aC
U:
	fn = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = fo
	jP = *(*float64)(unsafe.Add(a, uint32(l1)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+3608)) = jP
	fp = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l1)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l1)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l1)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l1)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l1)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l1)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = fD
	k = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	switch aI + -1 {
	case 0:
		goto aH
	case 1:
		goto I
	case 2:
		L = i
		ak = f
		al = k
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	dt = m.G0
	Q = dt - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(Q))) = 33554836
	du = *(*int32)(unsafe.Add(a, _consts[50]))
	dv = Fn9991(m, du, 33554854, Q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	O = *(*int64)(unsafe.Add(a, uint32(l1+dr)+168))
	if !(18444492273895866367 < uint64(O)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3216)) = O
		at = ab
		goto u
	}
	if O&4398046511104 == 0 {
		aB = O
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	aJ = b + 3216
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	at = ds
	goto u
I:
	dI = 0
	aS = *(*int32)(unsafe.Add(a, _consts[46]))
	aT = aS + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = aT
	dJ = *(*int32)(unsafe.Add(a, _consts[51]))
	if aS < dJ {
		aX = aT
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	dK = 0
	aU = *(*int32)(unsafe.Add(a, _consts[46]))
	ac = *(*int32)(unsafe.Add(a, _consts[51]))
	if aU <= ac {
		aV = ac
		goto aI
	}
	ad = ac
aJ:
	if ad != 0 {
		goto aK
	}
	J = 8
aL:
	if J < aU {
		ad = J
		goto aJ
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = J
	aV = J
aI:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[52]))
	aW = Fn8674(m, dM, aV*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = aW
	if aW != 0 {
		goto aM
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aK
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dw == aK {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	fE = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fF
	Fn10015(m, b+1848)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
aN:
	dy = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(b)+3592))
	if dz != 2 {
		goto K
	}
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.I32_trunc_sat_f64_u(jQ) != 0 {
		goto K
	}
	bA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bA
	bB = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bB
	bC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bC
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = C
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bD
	bE = 4688828716304826368
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = C
	Fn9118(m, b+3168, b+1608, b+1592, b+1576, b+1560)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fH
	Fn10015(m, b+1544)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto b
K:
	fI = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fJ
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	if 1 < uint64(bF+-1) {
		goto aO
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(H)))
	c7 = float64(0)
	if base.F64_gt(c6, c7)|base.F64_lt(c6, c7) != 1 {
		goto p
	}
L:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	aL = 0
	aM = Fn10106(m, aL, 2)
	a = m.M
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(B+aM))) = aL
	jR = *(*float64)(unsafe.Add(a, uint32(b)+3608))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(aM)
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bG
	bH = bG & 4294967295
	if bH == 6 {
		goto aP
	}
	c8 = float64(0)
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = c8
	if bH == 6 {
		goto aR
	}
	g = i
	h = f
	e = k
	u = B
	goto F
p:
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	Fn9120(m, b+3472, 2)
	a = m.M
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fN
	goto L
aO:
	if bF == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	fK = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fL
	dC = Fn10003(m, b+1832)
	a = m.M
	if dC != 0 {
		goto L
	}
	goto p
aP:
	c8 = float64(1)
	goto aQ
aR:
	bI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	aD = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = aD
	R = B + k
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(aN)
	aO = B + aN
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+160)))
	jS = *(*float64)(unsafe.Add(a, uint32(aO)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bJ
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fQ
	Fn10157(m, b+3088, b+1816, 484256, 4434864)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ax
	jT = *(*float64)(unsafe.Add(a, uint32(b)+3608))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = jT
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bK
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = U
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bL
	bM = 4692652130551463936
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = U
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bL
	Fn9876(m, b+3424, b+1800, b+1784, b+1768, b+1752)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	Fn9120(m, b+3040, 2)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bO
	az = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = az
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(aP)
	aQ = B + aP
	fS = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = fS
	jU = *(*float64)(unsafe.Add(a, uint32(aQ)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = jU
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = az
	jV = *(*float64)(unsafe.Add(a, uint32(R)+8))
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = jV
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bP
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = V
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fX
	Fn9876(m, b+3296, b+1736, b+1720, b+1704, b+1688)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	I = Fn10049(m, dG, 72)
	a = m.M
	S = B + I
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = I + 16
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fZ
	Fn10109(m, I, aR, b+1672)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = f1
	Fn10109(m, I, 1, b+1656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S))) = 2
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(I)
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bQ
	Fn9309(m, b+3328, b+1640, b+1624)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto I
J:
	dO = *(*int32)(unsafe.Add(a, _consts[52]))
	aY = dO + aX*164 + -164
	aZ = b + 1868
	if aZ == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	j = i
	l = k
	a0 = 0
	goto t
aM:
	dN = *(*int32)(unsafe.Add(a, _consts[46]))
	aX = dN
	goto J
aK:
	J = ad << 1
	goto aL
aS:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gY
	Fn9150(m, b+2960, b+1080, b+1064, ah)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = g0
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	aj = ai + base.I32_trunc_sat_f64_u(j0)
	eb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(eb) < 3 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(ec) <= 2 {
		goto q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	y = *(*int64)(unsafe.Add(a, uint32(ai+ed)+16))
	if y == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(y) {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = y
r:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if 1 < uint64(b5+-1) {
		goto aU
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) == 1 {
		goto M
	}
	goto g
aA:
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = dX + -1
	gg = *(*int64)(unsafe.Add(a, _consts[54]))
	if gg != 38 {
		goto N
	}
	jX = *(*float64)(unsafe.Add(a, _consts[55]))
	if base.I32_trunc_sat_f64_u(jX) != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	gh = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gh
	gi = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gi
	Fn10015(m, b+1192)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto b
aD:
	dU = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = dU
	goto aF
aE:
	jW = *(*float64)(unsafe.Add(a, uint32(aa)))
	a3 = base.I32_trunc_sat_f64_u(jW)
	if a3 != 0 {
		goto aV
	}
	a4 = 2
aW:
	*(*int32)(unsafe.Add(a, _consts[49])) = a4
	if a3 != 0 {
		goto aX
	}
	a5 = aE
aY:
	ae = a5
	goto aG
aV:
	a4 = 1
	goto aW
aX:
	a5 = aa
	goto aY
N:
	gj = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = gj
	gk = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = gk
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if 1 < uint64(bU+-1) {
		goto aZ
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) == 1 {
		goto O
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gU
	Fn10015(m, b+1208)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
O:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bV
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = gn
	if base.I32_wrap_i64(bV) != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	Fn10017(m, 42, 96824)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
aZ:
	if bU == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gm
	dZ = Fn10003(m, b+1464)
	a = m.M
	if dZ == 0 {
		goto s
	}
	goto O
a0:
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bW
	bX = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bW
	Fn8916(m, b+3360, b+1448, b+1432, 1841185875, 4434936)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = v
	Fn8818(m, b+3344, b+1416, b+1400, b+1384)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if gt&4294967167 != 67 {
		goto a1
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gv
a2:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 4696022477287981056
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 4662254757212061696
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	Fn10143(m, b+2864, 3, b+2816)
	a = m.M
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gz
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	ag = base.I32_wrap_i64(b1)
	if ag == 58 {
		goto P
	}
	if ag == 195 {
		goto P
	}
	if ag != 67 {
		goto a3
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gD
	Fn9281(m, b+3248, b+1352, b+1336)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
Q:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+3256))
	if d6 != 58 {
		goto a4
	}
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = b2
	b3 = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b2
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gM
	Fn9241(m, b+3232, b+1256, b+1240, 1841185875, b+1224, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
a5:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = gS
	goto s
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gx
	Fn9072(m, b+2880, b+1368)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto a2
a3:
	if b1 != 1 {
		goto a6
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if gE == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
		jY = *(*float64)(unsafe.Add(a, uint32(b)+3360))
		jZ = *(*float64)(unsafe.Add(a, uint32(b)+3296))
		*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_add(jY, jZ)
		goto Q
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gI
	Fn9558(m, b+3248, b+1320, b+1304)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto Q
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gQ
	Fn9166(m, b+3232, b+1288, 392, b+1272, 4435008, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto a5
q:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = b4
	goto r
aT:
	if y&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+3652)) = K
		*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
		a6 = b + 2944
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto r
M:
	if ah != 2 {
		goto a7
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g4
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = eg + -1
	goto c
aU:
	if b5 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = j
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g2
	ee = Fn10003(m, b+1048)
	a = m.M
	if ee == 0 {
		goto g
	}
	goto M
a7:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = ei + -1
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = g6
	g = j
	h = K
	e = l
	u = ai
	goto F
a8:
	cc = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	df = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = df
	a9 = u + e
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	bb = u + ba
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+160)))
	j1 = *(*float64)(unsafe.Add(a, uint32(bb)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cd
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hb
	Fn10157(m, b+3392, b+1016, 484240, 4435080)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = cf
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = X
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hd
	Fn9870(m, b+2704, b+1000, b+984, b+968)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(cg+-1) {
		goto a9
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto R
	}
	goto h
G:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+3448))
	a8 = base.B2i32(uint32(a7&-5) < 3) | base.B2i32(a7&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(a8)
	if a8 == 0 {
		goto a8
	}
	goto o
az:
	if b6 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g8
	ej = Fn10003(m, b+1032)
	a = m.M
	if ej == 0 {
		goto o
	}
	goto G
R:
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	bc = 0
	bd = Fn10106(m, bc, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+bd))) = bc
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(bd)
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ch
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hg
	Fn9115(m, b+3360, b+936)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ci
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	if eq != 3 {
		ap = 0
		o = g
		r = h
		s = c
		p = e
		goto B
	}
	L = g
	ak = h
	al = e
	goto E
a9:
	if cg == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	he = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hf
	eo = Fn10003(m, b+952)
	a = m.M
	if eo == 0 {
		goto h
	}
	goto R
av:
	es = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = es
	goto ax
aw:
	j2 = *(*float64)(unsafe.Add(a, uint32(am)))
	bg = base.I32_trunc_sat_f64_u(j2)
	if bg != 0 {
		goto ba
	}
	bh = 2
bb:
	*(*int32)(unsafe.Add(a, _consts[49])) = bh
	if bg != 0 {
		goto bc
	}
	bi = aE
bd:
	an = bi
	goto ay
ba:
	bh = 1
	goto bb
bc:
	bi = am
	goto bd
m:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cj
	goto n
as:
	if z&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+3652)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+3648)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+3656)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+3660)) = o
		bk = b + 2656
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto n
C:
	if ap != 2 {
		goto be
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hr
	goto c
at:
	if ck == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = o
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hp
	ey = Fn10003(m, b+888)
	a = m.M
	if ey == 0 {
		goto D
	}
	goto C
be:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = o
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = w
	Fn8818(m, b+2640, b+872, b+856, b+840)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cl
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = hu
	if cl&4294967167 != 67 {
		goto bf
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hw
bg:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cn
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4692654604452626432
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4662254757212061696
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = o
	Fn10143(m, b+2576, 3, b+2528)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = cq
	cr = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cr
	cs = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cs
	ct = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ct
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = E
	Fn9118(m, b+2512, b+808, b+792, b+776, b+760)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = o
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hA
	Fn10015(m, b+744)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto b
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = o
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hy
	Fn9072(m, b+2592, b+824)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto bg
y:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = in
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = df
	cM = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cM
	bn = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(bn)
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cM
	bo = u + bn
	j5 = *(*float64)(unsafe.Add(a, uint32(bo)+120))
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(bo)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cN
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = j5
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cN
	io = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = io
	Fn10157(m, b+3312, b+168, 484776, 4435368)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = cP
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iq
	Fn9870(m, b+3248, b+152, b+136, b+120)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	bp = 5
	Fn9120(m, b+3232, bp)
	a = m.M
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	n = u + base.I32_trunc_sat_f64_u(j6)
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = j7
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(ir)
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = j8
	is = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(is)
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = j9
	it = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(it)
	ka = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	*(*float64)(unsafe.Add(a, uint32(n)+48)) = ka
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(iu)
	kb = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(n)+56)) = kb
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(iv)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	if bq != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	eV = Fn10115(m, 519416)
	a = m.M
	cQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cQ
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(eV)
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	Fn9394(m, b+1872, b+104, 2315760, b+88)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
bi:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iA
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hM
	Fn10157(m, b+2432, b+664, 486048, 4435224)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cw
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hO
	Fn9881(m, b+2416, b+648, b+632)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hQ
	eJ = Fn10129(m, b+616, 486016, 7)
	a = m.M
	if eJ == 0 {
		goto y
	}
	goto i
ad:
	if cu == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hK
	eG = Fn10003(m, b+680)
	a = m.M
	if eG == 0 {
		goto i
	}
	goto z
af:
	eM = *(*int32)(unsafe.Add(a, uint32(as)+4))
	A = *(*int64)(unsafe.Add(a, uint32(bm+eM+0)))
	if A == 0 {
		cy = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = cy
		*(*int64)(unsafe.Add(a, uint32(t))) = cy
		goto d
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = A
		goto d
	}
	if A&4398046511104 != 0 {
		Fn9998(m, t, A)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto d
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hZ
	Fn9072(m, b+2352, b+584)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto ai
j:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if h6&4294967167 != 67 {
		goto bj
	}
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cI
	cJ = 4692660789205532672
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cI
	Fn10122(m, b+2256, b+408, b+392)
	a = m.M
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ia
	goto k
aj:
	if cH == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h5
	eR = Fn10003(m, b+520)
	a = m.M
	if eR != 0 {
		goto ak
	}
	goto j
bj:
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cK
	cL = 4692660789205532672
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cK
	Fn9559(m, b+2224, b+440, b+424)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ie
	goto k
bh:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bq)
	goto bi
al:
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cT
	cU = 4692662301034020864
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cT
	Fn9559(m, b+2160, b+504, b+488)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = iJ
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iS
	Fn9072(m, b+2080, b+328)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto an
l:
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = g
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i3
	Fn9559(m, b+1984, b+312, b+296)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = i5
	goto A
ao:
	if cZ != 1 {
		goto l
	}
	if aA != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	kc = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	kd = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_add(kc, kd)
	goto A
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = int64(uint64(aC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(base.I32_wrap_i64(aC))
	goto w
X:
	if P&4398046511104 == 0 {
		aC = P
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = i
	bs = b + 3200
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bs))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
	goto w
ab:
	bt = int32(jt)
	m.G0 = b
	bu = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	au = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = b + 1868
	bw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bw == 0 {
		goto S
	}
	if bv == 0 {
		goto S
	}
	fd = *(*int32)(unsafe.Add(a, uint32(au)))
	if fd == bv {
		goto bk
	}
	av = 0
bl:
	if av != 0 {
		fe = *(*int32)(unsafe.Add(a, uint32(b)+3660))
		ff = *(*int32)(unsafe.Add(a, uint32(b)+3656))
		fg = *(*int32)(unsafe.Add(a, uint32(b)+3652))
		fh = *(*int32)(unsafe.Add(a, uint32(b)+3648))
		aF = av
		aG = fe
		f = fg
		c = fh
		q = ff
		aH = bu
		goto T
	}
	Fn66(m, au, bu)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	av = bw
	goto bl
}
func Fn3422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var cY, a, cZ, c0, f, o, c1, c2, c3, c4, p, F, g, G, q, c5 int32
	var c6, c7, c8, c9, da, db, H, I, r, dc, dd, de, df, dg, dh, s int32
	var J, h, K, t, di, dj, dk, dl, dm, dn, do, L, N, u, dp, dq int32
	var dr, ds, dt, du, d, dv, dw, dx, dy, O, dz, dA, dB, dC, dD, v int32
	var dE, dF, dG, dH, w, dI, dJ, dK, dL, dM, dN, x, dO, dP, dQ, dR int32
	var dS, y, dT, dU, dV, dW, dX, dY, dZ, d0, z, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, P, eb, ec, ed, ee, ef, A, eg, eh, ei, ej int32
	var B, ek, el, em, en, eo, ep, C, eq, er, es, et, eu, D, ev, ew int32
	var ex, ey, ez, eA, eB, eC, E, eD, eE, eF, eG, eH, eI, eJ int32
	var c, Q, eK, eL, R, S, eM, eN, eO, eP, i, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, T, U, e6, V, e7 int64
	var e8, e9, j, W, X, fa, fb, fc, fd, Y, Z, fe, ff, fg, fh, aa int64
	var ab, fi, ac, fj, fk, fl, fm, fn, k, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, ad, ae, fG, af, fH int64
	var fI, fJ, fK, fL, l, ag, ah, fM, fN, fO, fP, ai, aj, fQ, fR, fS int64
	var fT, ak, al, fU, am, fV, fW, fX, fY, fZ, f0, f1, an, f2, f3, ao int64
	var f4, f5, ap, f6, f7, aq, f8, f9, ga, gb, ar, as, gc, gd, at, ge int64
	var gf, au, gg, gh, av, gi, gj, aw, ax, gk, gl, gm, gn, gp, ay, gq int64
	var gr, az, aA, aB, gs, gt, gu, gv, gw, gx, aC, aD, gy, gz, aE, gA int64
	var aF, gB, gC, gD, gE, aG, aH, gF, gG, gH, gI, gJ, gK, aI, gL, gM int64
	var aJ, aK, aL, aM, aN, aO, gN, gO, gP, gQ, gR, gS, aP, aQ, gT, gU int64
	var aR, gV, aS, gW, gX, gY, gZ, aT, g0, aU, aV, g1, g2, g3, g4, aW int64
	var aX, aY, aZ, a0, a1, g5, g6, g7, g8, g9, ha, a2, a3, hb, hc, a4 int64
	var hd, a5, he, hf, hg, hh, a6, hi, a7, hj, hk, a8, hl, hm, a9, hn int64
	var ho, ba, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, bb, bc, hz, hA int64
	var bd, be, hB, hC, hD, hE, hF, hG, bf, bg, hH, hI, hJ, hK, hL, hM int64
	var bh, bi, hN, hO, bj, hP, bk, hQ, hR, hS, hT, bl, hU, bm, bn, hV int64
	var hW, hX, hY, hZ, h0, bo, bp, h1, h2, bq, br, h3, h4, h5, h6, bs int64
	var h7, h8, h9, ia, bt, bu, ib, ic, bv, bw, id, ie, ig, ih, ii, ij int64
	var bx, ik, il, by, im, in, io, ip, iq, ir, is, it, bz, iu, iv, n int64
	var bA, bB, iw, ix, iy, iz, iA, iB, bC, bD, iC, iD, bE, bF, iE, iF int64
	var bG, iG, bH, bI, bJ, bK, bL, bM, iH, iI, iJ, iK, iL, iM, bN, bO int64
	var iN, iO, bP, iP, iQ, iR, iS, iT, bQ, iU, bR, iV, iW, bS, bT, bU int64
	var iX, iY, iZ, i0, i1, i2, bV, bW, i3, i4, bX, i5, i6, i7, i8, i9 int64
	var bY, ja, bZ, b0, jb, jc, jd, je, jf, jg, b1, jh, ji, b2, b3, b4 int64
	var b5, b6, b7, jj, jk, jl, jm, jn, jo, b8, b9, jp, jq, ca, jr, js int64
	var jt, ju, jv, cb, jw, cc, cd, jx, jy, jz, jA, ce, cf, cg, ch, ci int64
	var cj, jB, jC, jD, jE, jF, jG, ck, cl, jH, jI, cm, jJ, jK, jL, jM int64
	var jN, cn, jO, co, jP, jQ, cp, jR, jS, cq, jT, jU, cr, jV, jW, jX int64
	var jY, jZ, j0, j1, j2, j3, j4, cs, ct, j5, j6, cu, cv, j7, j8, j9 int64
	var ka, kb, kc, cw, cx, kd, ke, kf, kg, kh, ki, cy, cz, kj, kk, cA int64
	var kl, km, kn, ko, kp, cB, kq, cC, cD, kr, ks, kt, ku, kv, kw, cE int64
	var cF, kx, ky, cG, cH, kz, kA, kB, kC, kD, kE, kF, kG, cI, cJ, kH int64
	var kI, cK, cL, kJ, kK, kL, kM, kN, kO, cM, kP, kQ, cN, kR, kS, kT int64
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4 int64
	var cO, e, cP, cQ, cR, cS, k5, cT, k6, k7, k8, k9, la, lb, lc, ld float64
	var le, lf, lg, cU, cV, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr float64
	var ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, cW, cX, lD, lE, lF float64
	var lG, lH, lI, lJ, lK, lL, lM, lN, lO float64
	_ = dv
	cY = m.G0
	a = cY - 6096
	m.G0 = a
	if 33030144 <= uint32(a+4016) {
		goto J
	}
	cZ = *(*int32)(unsafe.Add(b, _consts[8]))
	if uint32(cZ-(a+4016)) < 131073 {
		goto J
	}
	Fn8678(m, a+4016)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
J:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = c
	f = *(*int32)(unsafe.Add(b, _consts[9]))
	o = f + l1
	cO = base.F64_convert_i32_u(l1)
	e = float64(0)
al:
	Q = int64(*(*uint8)(unsafe.Add(b, uint32(o)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = Q
	cP = *(*float64)(unsafe.Add(b, uint32(o)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = cP
	if Q != 72 {
		goto am
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(cP))))
	cR = base.F64_convert_i32_u(c1)
an:
	if base.F64_lt(e, cR) != 0 {
		goto K
	}
ao:
	k3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = k4
	m.G0 = a + 6096
	return
a:
	return
K:
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3968)) = cO
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o)+48)))
	cS = *(*float64)(unsafe.Add(b, uint32(o)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = base.I64_extend_i32_u(p)
	if p != 72 {
		goto ap
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto L
	}
	g = base.I32_trunc_sat_f64_u(e)
aq:
	if 2147483646 < uint32(g) {
		goto M
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto M
	}
	G = base.I32_trunc_sat_f64_u(cS)
	q = f + G
	c5 = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(c5) <= uint32(g) {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(c6) <= uint32(g) {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(q)+4))
	i = *(*int64)(unsafe.Add(b, uint32(f+c7+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = i
g:
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = U
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = e6
	if base.I32_wrap_i64(U) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(G)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = V
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = e7
	Fn9424(m, a+3904, a+2640, g)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
as:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = e9
h:
	H = *(*int32)(unsafe.Add(b, uint32(a)+3928))
	if H != 72 {
		goto at
	}
	k5 = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	I = base.I32_trunc_sat_f64_u(k5)
	r = f + I
	dc = *(*int32)(unsafe.Add(b, uint32(r)))
	if dc == 0 {
		goto i
	}
	dd = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if dd == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(b, uint32(r)+4))
	j = *(*int64)(unsafe.Add(b, uint32(f+de)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto au
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = j
j:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = ab
	fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = fi
	if base.I32_wrap_i64(ab) != 0 {
		goto av
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = base.F64_convert_i32_u(I)
	ac = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ac
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = fj
	Fn9424(m, a+3888, a+2560, 0)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
av:
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = fl
N:
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3968)) = cO
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = fn
	s = int32(*(*uint8)(unsafe.Add(b, uint32(o)+48)))
	cT = *(*float64)(unsafe.Add(b, uint32(o)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = cT
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = base.I64_extend_i32_u(s)
	if s != 72 {
		goto aw
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto O
	}
	h = base.I32_trunc_sat_f64_u(e)
ax:
	if 2147483646 < uint32(h) {
		goto P
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto P
	}
	K = base.I32_trunc_sat_f64_u(cT)
	t = f + K
	di = *(*int32)(unsafe.Add(b, uint32(t)))
	if uint32(di) <= uint32(h) {
		goto k
	}
	dj = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if uint32(dj) <= uint32(h) {
		goto k
	}
	dk = *(*int32)(unsafe.Add(b, uint32(t)+4))
	k = *(*int64)(unsafe.Add(b, uint32(f+dk+h<<3)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto ay
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = k
l:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = ae
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = fG
	if base.I32_wrap_i64(ae) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(K)
	af = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = af
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = fH
	Fn9424(m, a+6080, a+2448, h)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = fJ
az:
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = fL
m:
	L = *(*int32)(unsafe.Add(b, uint32(a)+3928))
	if L != 72 {
		goto aA
	}
	k6 = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	N = base.I32_trunc_sat_f64_u(k6)
	u = f + N
	dp = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(dp) < 2 {
		goto n
	}
	dq = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(dq) <= 1 {
		goto n
	}
	dr = *(*int32)(unsafe.Add(b, uint32(u)+4))
	l = *(*int64)(unsafe.Add(b, uint32(f+dr)+8))
	if l == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(l) {
		goto aB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = l
o:
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = al
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = fU
	if base.I32_wrap_i64(al) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(N)
	am = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = am
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fV
	Fn9424(m, a+6080, a+2368, 1)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = fX
aC:
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = fZ
Q:
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = f1
	d = *(*int32)(unsafe.Add(b, uint32(a)+3992))
	dv = base.B2i32(d < 6)
	if d < 6 {
		goto p
	}
	k7 = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(k7) == 0) != 0 {
		goto p
	}
	if d|128 == 195 {
		goto p
	}
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = an
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = f3
	ao = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = an
	Fn9293(m, a+3968, a+2352, a+2336)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
aD:
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = ap
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = f7
	aq = 4683505568197902336
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ap
	Fn9233(m, a+3952, a+2320, a+2304)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = gb
	Fn9888(m, a+3936, a+2288, a+2272)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(a)+3944))
	if O == 81 {
		goto aE
	}
	if O != 72 {
		goto aF
	}
	k8 = *(*float64)(unsafe.Add(b, uint32(a)+3936))
	dz = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(k8))+12))
	if dz == 0 {
		goto aG
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ar
	Fn10157(m, a+3856, a+1808, 97264, 4206120)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = gd
	if d < 6 {
		goto q
	}
	k9 = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(k9) == 0) != 0 {
		goto q
	}
	if d|128 == 195 {
		goto q
	}
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = at
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = gf
	au = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = at
	Fn9293(m, a+3824, a+1792, a+1776)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
aH:
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = av
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = gj
	aw = 4691776644417847296
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = av
	Fn9233(m, a+3808, a+1760, a+1744)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	if gk != 1 {
		goto R
	}
	if ax != 1 {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = 1
	la = *(*float64)(unsafe.Add(b, uint32(a)+3808))
	lb = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_add(la, lb)
r:
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = ij
aI:
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bx
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = il
	by = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bx
	Fn9233(m, a+3760, a+1664, a+1648)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ir
	Fn9870(m, a+6080, a+1632, a+1616, a+1600)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = it
	bz = ax
aJ:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = iv
	n = bz
S:
	if d < 6 {
		goto s
	}
	lt = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lt) == 0) != 0 {
		goto s
	}
	if d|128 == 195 {
		goto s
	}
	bA = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bA
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bB
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ix
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bB
	Fn9293(m, a+6080, a+1168, a+1152)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = iz
aK:
	bC = 4663706112560726016
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bC
	bD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bD
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = iD
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bD
	Fn9233(m, a+6080, a+1136, a+1120)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = bF
	iE = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = iF
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bE
	Fn9888(m, a+6080, a+1104, a+1088)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = bG
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = iG
	P = base.I32_wrap_i64(bG)
	if P == 81 {
		goto aL
	}
	if P != 72 {
		goto aM
	}
	lu = *(*float64)(unsafe.Add(b, uint32(a)+3856))
	eb = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(lu))+12))
	if eb == 0 {
		goto aN
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bH
	Fn10157(m, a+6080, a+624, 97264, 4206264)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = bJ
	if d < 6 {
		goto t
	}
	lv = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lv) == 0) != 0 {
		goto t
	}
	if d|128 == 195 {
		goto t
	}
	bL = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bL
	bM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bM
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = iI
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bM
	Fn9293(m, a+6080, a+608, a+592)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = iK
aO:
	bN = 4691776781856800768
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bN
	bO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bO
	iN = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = iO
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bO
	Fn9233(m, a+6080, a+576, a+560)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = bP
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = iP
	if bP != 1 {
		goto T
	}
	if n != 1 {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = 1
	lw = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	lx = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = base.F64_add(lw, lx)
u:
	kN = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = kO
aP:
	cM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cM
	kP = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = kQ
	cN = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cM
	Fn9233(m, a+3696, a+480, a+464)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = kV
	kW = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = kW
	Fn9870(m, a+6080, a+448, a+432, a+416)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = kY
aQ:
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = k0
U:
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(l2)+8)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(l2))) = k2
	e = base.F64_add(e, float64(1))
	goto al
aR:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = eP
	c3 = Fn10149(m, a+2768, a+2752)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 != -1 {
		goto ao
	}
	goto K
am:
	eK = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = eL
	Fn9872(m, a+6080, a+2784)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = R
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = cQ
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = S
	if R != S {
		goto aR
	}
	cR = cQ
	goto an
f:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = T
	goto g
ap:
	if p&127 != 67 {
		goto aS
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = eX
	Fn9060(m, a+6080, a+2704, a+2688)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = eZ
	goto h
L:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aT
	}
	F = 0
aU:
	g = F
	goto aq
aT:
	F = -1
	goto aU
M:
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = eT
	Fn9878(m, a+3920, a+2672, a+2656)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto h
ar:
	if i&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
aS:
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = e3
	Fn9878(m, a+6080, a+2736, a+2720)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = e5
	goto h
i:
	aa = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = aa
	goto j
at:
	if H&-129 != 67 {
		goto aV
	}
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = W
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = X
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = fb
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = X
	Fn9060(m, a+6080, a+2592, a+2576)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = fd
	goto N
au:
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
aV:
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = Z
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = Z
	Fn9878(m, a+6080, a+2624, a+2608)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = fh
	goto N
k:
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = ad
	goto l
aw:
	if s&127 != 67 {
		goto aW
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = fx
	Fn9060(m, a+6080, a+2512, a+2496)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = fz
	goto m
O:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aX
	}
	J = 0
aY:
	h = J
	goto ax
aX:
	J = -1
	goto aY
P:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = fr
	Fn9878(m, a+6080, a+2480, a+2464)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = ft
	goto m
ay:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
aW:
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = fD
	Fn9878(m, a+6080, a+2544, a+2528)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = fF
	goto m
n:
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = ak
	goto o
aA:
	if L&-129 != 67 {
		goto aZ
	}
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = ag
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ah
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ah
	Fn9060(m, a+6080, a+2400, a+2384)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = fP
	goto Q
aB:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto o
aZ:
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = ai
	aj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = aj
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aj
	Fn9878(m, a+6080, a+2432, a+2416)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = fT
	goto Q
p:
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = f5
	goto aD
V:
	bt = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = bt
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = bu
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ic
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bu
	Fn9233(m, a+6080, a+1456, a+1440)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = bw
	id = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = bv
	Fn9192(m, a+6080, a+1424, a+1408)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = ih
	bz = aF
	goto aJ
b:
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ia
	goto V
W:
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = h8
	n = bs
	goto S
v:
	if d < 6 {
		goto w
	}
	lp = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lp) == 0) != 0 {
		goto w
	}
	if d|128 == 195 {
		goto w
	}
	bf = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = bf
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = bg
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = hI
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bg
	Fn9293(m, a+6080, a+2000, a+1984)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = hK
a0:
	bh = 4691776644417847296
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = bi
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = hO
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bi
	Fn9233(m, a+6080, a+1968, a+1952)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = bj
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = hP
	bk = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	if bj != 1 {
		goto X
	}
	if bk != 1 {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = 1
	lq = *(*float64)(unsafe.Add(b, uint32(a)+3856))
	lr = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = base.F64_add(lq, lr)
x:
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = h0
a1:
	bo = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bo
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bp
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = h2
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bp
	Fn9233(m, a+6080, a+1872, a+1856)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = br
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = h4
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bq
	Fn9179(m, a+6080, a+1840, a+1824)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = h6
	bs = bk
	goto W
Y:
	bb = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = bb
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = bc
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = hA
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bc
	Fn9233(m, a+6080, a+2080, a+2064)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = be
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = hE
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bd
	Fn9870(m, a+6080, a+2048, a+2032, a+2016)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = hG
	bs = aS
	goto W
c:
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = hy
	goto Y
aF:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aW
	Fn10157(m, a+6080, a+1392, 97264, 6237960)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = aY
	if d < 6 {
		goto y
	}
	ll = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ll) == 0) != 0 {
		goto y
	}
	if d|128 == 195 {
		goto y
	}
	a0 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = a1
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = g6
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a1
	Fn9293(m, a+6080, a+1376, a+1360)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = g8
a2:
	a2 = 4691776644417847296
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = a3
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = hc
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = a3
	Fn9233(m, a+6080, a+1344, a+1328)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = a4
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = hd
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	if a4 != 1 {
		goto Z
	}
	if a5 != 1 {
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = 1
	lm = *(*float64)(unsafe.Add(b, uint32(a)+3776))
	ln = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	*(*float64)(unsafe.Add(b, uint32(a)+3760)) = base.F64_add(lm, ln)
z:
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = hm
a3:
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = a9
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ho
	ba = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = a9
	Fn9233(m, a+3728, a+1248, a+1232)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = hu
	Fn9870(m, a+6080, a+1216, a+1200, a+1184)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = hw
	n = a5
	goto S
aE:
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = gK
	Fn8778(m, a+3360, a+2256)
	b = m.M
	aI = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	if 1 < uint64(aI+-1) {
		goto a4
	}
	cU = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto aa
	}
	goto v
aG:
	if d < 6 {
		goto A
	}
	ld = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ld) == 0) != 0 {
		goto A
	}
	if d|128 == 195 {
		goto A
	}
	aA = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = aB
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = gt
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aB
	Fn9293(m, a+6080, a+1584, a+1568)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = gv
a5:
	aC = 4691776644417847296
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = aD
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = gz
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aD
	Fn9233(m, a+6080, a+1552, a+1536)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = aE
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = gA
	aF = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	if aE != 1 {
		goto ab
	}
	if aF != 1 {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = 1
	le = *(*float64)(unsafe.Add(b, uint32(a)+3856))
	lf = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = base.F64_add(le, lf)
	goto b
q:
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = gh
	goto aH
R:
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = gp
	Fn9558(m, a+3792, a+1728, a+1712)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+3800))
	if v < 6 {
		goto r
	}
	lc = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lc) == 0) != 0 {
		goto r
	}
	if v|128 == 195 {
		goto r
	}
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ay
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = gr
	az = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ay
	Fn9293(m, a+3776, a+1696, a+1680)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto aI
A:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = gx
	goto a5
ab:
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = gE
	Fn9558(m, a+3840, a+1520, a+1504)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+3848))
	if w < 6 {
		goto b
	}
	lg = *(*float64)(unsafe.Add(b, uint32(a)+3840))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lg) == 0) != 0 {
		goto b
	}
	if w|128 == 195 {
		goto b
	}
	aG = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = aG
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = aH
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aH
	Fn9293(m, a+6080, a+1488, a+1472)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = gI
	goto V
aa:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aJ
	Fn10157(m, a+6080, a+2224, 97264, 4206192)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = aL
	if d < 6 {
		goto B
	}
	lh = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lh) == 0) != 0 {
		goto B
	}
	if d|128 == 195 {
		goto B
	}
	aN = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = aN
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = aO
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = gO
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aO
	Fn9293(m, a+6080, a+2208, a+2192)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = gQ
a6:
	aP = 4691776644417847296
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = aQ
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aQ
	Fn9233(m, a+6080, a+2176, a+2160)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = aR
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = gV
	aS = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	if aR != 1 {
		goto ac
	}
	if aS != 1 {
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = 1
	li = *(*float64)(unsafe.Add(b, uint32(a)+3808))
	lj = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_add(li, lj)
	goto c
a4:
	if aI == 0 {
		goto v
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = gM
	dJ = Fn10003(m, a+2240)
	b = m.M
	if dJ == 0 {
		goto v
	}
	goto aa
B:
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = gS
	goto a6
ac:
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = gZ
	Fn9558(m, a+6080, a+2144, a+2128)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = aT
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = g0
	x = base.I32_wrap_i64(aT)
	if x < 6 {
		goto c
	}
	lk = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lk) == 0) != 0 {
		goto c
	}
	if x|128 == 195 {
		goto c
	}
	aU = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = aV
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aV
	Fn9293(m, a+6080, a+2112, a+2096)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = g4
	goto Y
y:
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = ha
	goto a2
Z:
	he = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = hh
	Fn9558(m, a+6080, a+1312, a+1296)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = a6
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = hi
	y = base.I32_wrap_i64(a6)
	if y < 6 {
		goto z
	}
	lo = *(*float64)(unsafe.Add(b, uint32(a)+3760))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lo) == 0) != 0 {
		goto z
	}
	if y|128 == 195 {
		goto z
	}
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = a7
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = hk
	a8 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = a7
	Fn9293(m, a+3744, a+1280, a+1264)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto a3
w:
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = hM
	goto a0
X:
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = hT
	Fn9558(m, a+6080, a+1936, a+1920)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = bl
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = hU
	z = base.I32_wrap_i64(bl)
	if z < 6 {
		goto x
	}
	ls = *(*float64)(unsafe.Add(b, uint32(a)+3840))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ls) == 0) != 0 {
		goto x
	}
	if z|128 == 195 {
		goto x
	}
	bm = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = bm
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = bn
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = hW
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bn
	Fn9293(m, a+6080, a+1904, a+1888)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = hY
	goto a1
s:
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = iB
	goto aK
ad:
	cI = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = cJ
	kH = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = kI
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cJ
	Fn9233(m, a+6080, a+272, a+256)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = cL
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = kK
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cK
	Fn9192(m, a+6080, a+240, a+224)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = kM
	goto aQ
d:
	kF = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = kG
	goto ad
ae:
	kD = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = kE
	goto U
C:
	if d < 6 {
		goto D
	}
	lL = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lL) == 0) != 0 {
		goto D
	}
	if d|128 == 195 {
		goto D
	}
	cw = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = cw
	cx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = cx
	kd = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ke
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cx
	Fn9293(m, a+6080, a+816, a+800)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = kg
a7:
	cy = 4691776781856800768
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = cy
	cz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = cz
	kj = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = kk
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cz
	Fn9233(m, a+6080, a+784, a+768)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cA
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = kl
	if cA != 1 {
		goto af
	}
	if n != 1 {
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = 1
	lM = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	lN = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = base.F64_add(lM, lN)
E:
	kv = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = kw
a8:
	cE = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = cE
	cF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = cF
	kx = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ky
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cF
	Fn9233(m, a+6080, a+688, a+672)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = cH
	kz = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = kA
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cG
	Fn9179(m, a+6080, a+656, a+640)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = kC
	goto ae
ag:
	cs = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = cs
	ct = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = ct
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = j6
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ct
	Fn9233(m, a+6080, a+896, a+880)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = cv
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ka
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cu
	Fn9870(m, a+6080, a+864, a+848, a+832)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = kc
	goto ae
e:
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = j4
	goto ag
aM:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ce
	Fn10157(m, a+6080, a+208, 97264, 6238032)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cg
	if d < 6 {
		goto F
	}
	lH = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lH) == 0) != 0 {
		goto F
	}
	if d|128 == 195 {
		goto F
	}
	ci = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = ci
	cj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = cj
	jB = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = jC
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cj
	Fn9293(m, a+6080, a+192, a+176)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = jE
a9:
	ck = 4691776781856800768
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ck
	cl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cl
	jH = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = jI
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cl
	Fn9233(m, a+6080, a+160, a+144)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = cm
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = jJ
	if cm != 1 {
		goto ah
	}
	if n != 1 {
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = 1
	lI = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	lJ = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = base.F64_add(lI, lJ)
G:
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = jS
ba:
	cq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = cq
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = jU
	cr = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cq
	Fn9233(m, a+3664, a+64, a+48)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a))) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j0
	Fn9870(m, a+6080, a+32, a+16, a)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = j2
	goto U
aL:
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = jg
	Fn8778(m, a+2992, a+1072)
	b = m.M
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	if 1 < uint64(b1+-1) {
		goto bb
	}
	cW = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto ai
	}
	goto C
aN:
	if d < 6 {
		goto H
	}
	lz = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lz) == 0) != 0 {
		goto H
	}
	if d|128 == 195 {
		goto H
	}
	bT = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bT
	bU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bU
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = iY
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bU
	Fn9293(m, a+6080, a+400, a+384)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = i0
bc:
	bV = 4691776781856800768
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bV
	bW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bW
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = i4
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bW
	Fn9233(m, a+6080, a+368, a+352)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = bX
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = i5
	if bX != 1 {
		goto aj
	}
	if n != 1 {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = 1
	lA = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	lB = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = base.F64_add(lA, lB)
	goto d
t:
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = iM
	goto aO
T:
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = iT
	Fn9558(m, a+6080, a+544, a+528)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bQ
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = iU
	A = base.I32_wrap_i64(bQ)
	if A < 6 {
		goto u
	}
	ly = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ly) == 0) != 0 {
		goto u
	}
	if A|128 == 195 {
		goto u
	}
	bR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bR
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = iW
	bS = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bR
	Fn9293(m, a+3712, a+512, a+496)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto aP
H:
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = i2
	goto bc
aj:
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i9
	Fn9558(m, a+6080, a+336, a+320)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = bY
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = ja
	B = base.I32_wrap_i64(bY)
	if B < 6 {
		goto d
	}
	lC = *(*float64)(unsafe.Add(b, uint32(a)+3776))
	if base.B2i32(B == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lC) == 0) != 0 {
		goto d
	}
	if B|128 == 195 {
		goto d
	}
	bZ = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = b0
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = jc
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b0
	Fn9293(m, a+6080, a+304, a+288)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = je
	goto ad
ai:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = b2
	Fn10157(m, a+6080, a+1040, 97264, 4206336)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = b4
	if d < 6 {
		goto I
	}
	lD = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lD) == 0) != 0 {
		goto I
	}
	if d|128 == 195 {
		goto I
	}
	b6 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = b7
	jj = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = b7
	Fn9293(m, a+6080, a+1024, a+1008)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = jm
bd:
	b8 = 4691776781856800768
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = b8
	b9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = b9
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = jq
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = b9
	Fn9233(m, a+6080, a+992, a+976)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = ca
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = jr
	if ca != 1 {
		goto ak
	}
	if n != 1 {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = 1
	lE = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	lF = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = base.F64_add(lE, lF)
	goto e
bb:
	if b1 == 0 {
		goto C
	}
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ji
	el = Fn10003(m, a+1056)
	b = m.M
	if el == 0 {
		goto C
	}
	goto ai
I:
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = jo
	goto bd
ak:
	js = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = jv
	Fn9558(m, a+6080, a+960, a+944)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = cb
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = jw
	C = base.I32_wrap_i64(cb)
	if C < 6 {
		goto e
	}
	lG = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lG) == 0) != 0 {
		goto e
	}
	if C|128 == 195 {
		goto e
	}
	cc = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = cc
	cd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = cd
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = jy
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cd
	Fn9293(m, a+6080, a+928, a+912)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = jA
	goto ag
F:
	jF = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = jG
	goto a9
ah:
	jK = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = jN
	Fn9558(m, a+6080, a+128, a+112)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = cn
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = jO
	D = base.I32_wrap_i64(cn)
	if D < 6 {
		goto G
	}
	lK = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lK) == 0) != 0 {
		goto G
	}
	if D|128 == 195 {
		goto G
	}
	co = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = co
	jP = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = jP
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = jQ
	cp = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = co
	Fn9293(m, a+3680, a+96, a+80)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto ba
D:
	kh = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = ki
	goto a7
af:
	km = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = kp
	Fn9558(m, a+6080, a+752, a+736)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = cB
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = kq
	E = base.I32_wrap_i64(cB)
	if E < 6 {
		goto E
	}
	lO = *(*float64)(unsafe.Add(b, uint32(a)+3776))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lO) == 0) != 0 {
		goto E
	}
	if E|128 == 195 {
		goto E
	}
	cC = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = cC
	cD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = cD
	kr = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ks
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cD
	Fn9293(m, a+6080, a+720, a+704)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = ku
	goto a8
}
func Fn7731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e8, b, e9, fa, bu, c, g, fb, h, av, fc, bv, bw, bx, fd, fe int32
	var by, i, ff, j, aw, fg, bz, bA, bB, fh, fi, bC, k, fj, l, ax int32
	var fk, bD, bE, bF, fl, fm, bG, n, fn, o, ay, fo, bH, bI, bJ, fp int32
	var fq, fr, fs, bK, p, ft, q, az, fu, bL, bM, bN, fv, fw, bO, fx int32
	var bP, r, fy, s, aA, fz, bQ, bR, bS, fA, fB, bT, t, fC, u, aB int32
	var fD, bU, bV, bW, fE, fF, bX, v, fG, w, aC, fH, bY, bZ, b0, fI int32
	var fJ, b1, x, fK, y, aD, fL, b2, b3, b4, fM, fN, b5, z, fO, A int32
	var aE, fP, b6, b7, b8, fQ, fR, b9, B, fS, C, aF, fT, ca, cb, cc int32
	var fU, fV, cd, D, fW, E, aG, fX, ce, cf, cg, fY, ch, F, fZ, G int32
	var aH, f0, ci, cj, ck, f1, f2, f3, cl, H, f4, I, aI, f5, cm, cn int32
	var co, f6, f7, cp, J, f8, K, aJ, f9, cq, cr, cs, ga, gb, ct, L int32
	var gc, N, aK, gd, cu, cv, cw, ge, gf, gg, cx, O, gh, P, aL, gi int32
	var cy, cz, cA, gj, gk, cB, Q, gl, R, aM, gm, cC, cD, cE, gn, gp int32
	var cF, S, gq, T, aN, gr, cG, cH, cI, gs, gt, cJ, U, gu, V, aO int32
	var gv, cK, cL, cM, gw, gx, gy, gz, cN, W, gA, X, aP, gB, cO, cP int32
	var cQ, gC, gD, gE, gF, gG, gH, cR, Y, gI, Z, aQ, gJ, cS, cT, cU int32
	var gK, gL, gM, gN, cV, aa, gO, ab, aR, gP, cW, cX, cY, gQ, cZ, c0 int32
	var gR, c1, ac, gS, ad, aS, gT, c2, c3, c4, gU, gV, gW, gX, c5, ae int32
	var gY, af, aT, gZ, c6, c7, c8, g0, g1, g2, c9, ag, g3, ah, aU, g4 int32
	var da, db, dc, g5, dd, de, g6, g7, g8, df, ai, g9, aj, aV, ha, dg int32
	var dh, di, hb, hc, hd, he, dj, ak, hf, al, aW, hg, dk, dl, dm, hh int32
	var hi, hj, hk, hl, dn, am, hm, an, aX, hn, do, dp, dq, ho, hp, hq int32
	var hr, dr, ao, hs, ap, aY, ht, ds, dt, du, hu, hv, hw, dv, aq, hx int32
	var ar, aZ, hy, dw, dx, dy, hz, hA, hB, hC, dz, as, hD, at, a0, hE int32
	var dA, dB, dC, hF, hG, hH, hI int32
	var d, hJ, hK, hL, hM, dD, dE, hN, hO, hP, hQ, hR, hS, hT, hU, a1 int64
	var a2, dF, dG, hV, hW, hX, hY, hZ, h0, a3, h1, h2, h3, dH, dI, e int64
	var h4, h5, h6, h7, dJ, dK, dL, dM, dN, h8, h9, ia, ib, ic, id, dO int64
	var dP, ie, ig, au, ih, ii, ij, ik, il, im, dQ, dR, dS, dT, in, io int64
	var ip, iq, ir, is, it, iu, a4, a5, dU, dV, iv, iw, ix, iy, iz, iA int64
	var dW, dX, iB, iC, iD, iE, iF, iG, dY, dZ, d0, d1, iH, iI, iJ, iK int64
	var d2, d3, iL, iM, iN, iO, iP, iQ, d4, d5, iR, iS, d6, iT, iU, iV int64
	var iW, iX, iY, d7, d8, iZ, i0, i1, i2, i3, i4, a6, a7, i5, i6, i7 int64
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn int64
	var jo, a8, a9, d9, ea, jp, jq, jr, js, jt, ju, jv, jw, ba, bb, eb int64
	var ec, jx, jy, jz, jA, jB, jC, ed, ee, jD, jE, jF, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, bc, bd, ef, eg, jP, jQ, jR, jS, jT, jU, eh int64
	var ei, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, ej, ek, el, em, j5 int64
	var j6, j7, j8, j9, ka, kb, kc, be, bf, en, eo, kd, ke, bg, kf, kg int64
	var ep, eq, kh, ki, kj, kk, kl, km, kn, ko, bh, bi, kp, kq, kr, ks int64
	var kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI int64
	var kJ, kK, kL, kM, kN, kO, bj, bk, er, es, kP, kQ, et, kR, kS, eu int64
	var kT, kU, ev, kV, kW, kX, kY, kZ, k0, ew, ex, ey, ez, k1, k2, k3 int64
	var k4, k5, eA, eB, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int64
	var li, lj, eC, eD, lk, ll, lm, ln, eE, lo, lp, lq, lr, ls, lt, lu int64
	var lv, lw, lx, ly, eF, eG, eH, eI, lz, lA, lB, lC, lD, lE, lF, lG int64
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, eJ, eK, lS, lT, lU int64
	var lV, lW, lX, lY, lZ, l3, l4, l5, l6, l7, l8, bl, bm, eL, eM, l9 int64
	var ma, mb, mc, md, me, eN, mf, mg, mh, mi, mj, mk, ml, mm, eO, eP int64
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, bn, bo int64
	var eQ, eR, mB, mC, mD, mE, mF, mG, eS, mH, mI, mJ, mK, mL, mM, mN int64
	var mO, bp, bq, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1 int64
	var m2, br, bs, eT, eU, m3, m4, m5, m6, m7, m8 int64
	var m9, na, nb, nc, nd, ne, nf, ng, nh, eV, eW, ni, nj, bt, nk, nl float64
	var nm, nn, no, np, nq, nr, ns, nt, nu, nv, eX, nw, nx, ny, nz, nA float64
	var nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, eY, f, eZ float64
	var e0, e1, nO, nP, nQ, nR, e2, e3, nS, nT, nU, nV, nW, nX, nY, nZ float64
	var n0, n1, n2, n3, n4, n5, e4, e5, n6, n7, n8, n9, e6, e7, oa, ob float64
	var oc, od float64
	_ = fx
	e8 = m.G0
	b = e8 - 4976
	m.G0 = b
	if 33030144 <= uint32(b+2912) {
		goto h
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(e9-(b+2912)) < 131073 {
		goto h
	}
	Fn8678(m, b+2912)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = d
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
	bu = 0
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	m9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hJ == 7 {
		goto ad
	}
	g = bu
ae:
	if g == 0 {
		h = bu
		goto af
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = fb
af:
	if h == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[63])))
	if int32(uint32(av)>>16) != h {
		goto i
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	bv = c + fc
	bw = av & 65535
	bx = bw << 3
	hK = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = hK
	na = *(*float64)(unsafe.Add(a, uint32(bv+bx+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = na
ag:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dD
	Fn10157(m, b+2864, b+2272, 262944, 3510672)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = hQ
	by = 0
	nb = *(*float64)(unsafe.Add(a, uint32(l2)))
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hR == 7 {
		goto ah
	}
	i = by
ai:
	if i == 0 {
		j = by
		goto aj
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ff
aj:
	if j == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[64])))
	if int32(uint32(aw)>>16) != j {
		goto j
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	bz = c + fg
	bA = aw & 65535
	bB = bA << 3
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = hS
	nc = *(*float64)(unsafe.Add(a, uint32(bz+bB+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nc
ak:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = a1
	dF = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dF
	dG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a1
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hV
	Fn9870(m, b+2848, b+2240, b+2224, b+2208)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	bC = 0
	nd = *(*float64)(unsafe.Add(a, uint32(l2)))
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hX == 7 {
		goto al
	}
	k = bC
am:
	if k == 0 {
		l = bC
		goto an
	}
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = fj
an:
	if l == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[65])))
	if int32(uint32(ax)>>16) != l {
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	bD = c + fk
	bE = ax & 65535
	bF = bE << 3
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(bD+bE+bF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = hY
	ne = *(*float64)(unsafe.Add(a, uint32(bD+bF+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ne
ao:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = a3
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h1
	if a3 == 0 {
		goto l
	}
	if a3 != 7 {
		goto ap
	}
	nf = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.I32_trunc_sat_f64_u(nf) == 0 {
		goto l
	}
ap:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h3
	Fn10157(m, b+4960, b+2176, 262944, 3510888)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dI
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dH
	bG = 0
	ng = *(*float64)(unsafe.Add(a, uint32(l2)))
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h4 == 7 {
		goto aq
	}
	n = bG
ar:
	if n == 0 {
		o = bG
		goto as
	}
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = fn
as:
	if o == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[66])))
	if int32(uint32(ay)>>16) != o {
		goto m
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	bH = c + fo
	bI = ay & 65535
	bJ = bI << 3
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(bH+bI+bJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h5
	nh = *(*float64)(unsafe.Add(a, uint32(bH+bJ+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nh
at:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dJ
	Fn10157(m, b+4960, b+2144, 97528, 3511032)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dL
	Fn7715(m, b+2768, b+2128)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if 1 < uint64(dN+-1) {
		goto au
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	eW = float64(0)
	if base.F64_gt(eV, eW)|base.F64_lt(eV, eW) == 1 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 0
d:
	cB = 0
	nI = *(*float64)(unsafe.Add(a, uint32(l2)))
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jR == 7 {
		goto av
	}
	Q = cB
aw:
	if Q == 0 {
		R = cB
		goto ax
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = gl
ax:
	if R == 0 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[67])))
	if int32(uint32(aM)>>16) != R {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	cC = c + gm
	cD = aM & 65535
	cE = cD << 3
	jS = int64(*(*uint8)(unsafe.Add(a, uint32(cC+cD+cE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = jS
	nJ = *(*float64)(unsafe.Add(a, uint32(cC+cE+aM&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nJ
ay:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eh
	jV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jW
	Fn9881(m, b+4960, b+1344, b+1328)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j0
	cF = 0
	nK = *(*float64)(unsafe.Add(a, uint32(l2)))
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j1 == 7 {
		goto az
	}
	S = cF
aA:
	if S == 0 {
		T = cF
		goto aB
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = gq
aB:
	if T == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[68])))
	if int32(uint32(aN)>>16) != T {
		goto q
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	cG = c + gr
	cH = aN & 65535
	cI = cH << 3
	j2 = int64(*(*uint8)(unsafe.Add(a, uint32(cG+cH+cI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = j2
	nL = *(*float64)(unsafe.Add(a, uint32(cG+cI+aN&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nL
aC:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ek
	el = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = el
	em = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ej
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j5
	Fn9870(m, b+2784, b+1296, b+1280, b+1264)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = j8
	cJ = 0
	nM = *(*float64)(unsafe.Add(a, uint32(l2)))
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j9 == 7 {
		goto aD
	}
	U = cJ
aE:
	if U == 0 {
		V = cJ
		goto aF
	}
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = gu
aF:
	if V == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[69])))
	if int32(uint32(aO)>>16) != V {
		goto r
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	cK = c + gv
	cL = aO & 65535
	cM = cL << 3
	ka = int64(*(*uint8)(unsafe.Add(a, uint32(cK+cL+cM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ka
	nN = *(*float64)(unsafe.Add(a, uint32(cK+cM+aO&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nN
aG:
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = be
	en = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = en
	eo = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bf
	kd = *(*int64)(unsafe.Add(a, uint32(l2)))
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kd
	Fn9870(m, b+4960, b+1232, b+1216, b+1200)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = eY
	if 1 < uint64(bg+-1) {
		goto aH
	}
	f = eY
e:
	eZ = float64(0)
	if base.F64_gt(f, eZ)|base.F64_lt(f, eZ) == 1 {
		goto s
	}
t:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(eN+-1) {
		goto aI
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	e5 = float64(0)
	if base.F64_gt(e4, e5)|base.F64_lt(e4, e5) == 1 {
		goto u
	}
b:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if 1 < uint64(eS+-1) {
		goto aJ
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	e7 = float64(0)
	if base.F64_gt(e6, e7)|base.F64_lt(e6, e7) == 1 {
		goto v
	}
f:
	m.G0 = b + 4976
	return
a:
	return
ad:
	g = base.I32_trunc_sat_f64_u(m9)
	goto ae
i:
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hM
	Fn9162(m, b+4960, b+2288, 245536, 3510600)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto ag
ah:
	i = base.I32_trunc_sat_f64_u(nb)
	goto ai
j:
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hU
	Fn9162(m, b+4960, b+2256, 264544, 3510744)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto ak
al:
	k = base.I32_trunc_sat_f64_u(nd)
	goto am
k:
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = h0
	Fn9162(m, b+4960, b+2192, 245536, 3510816)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto ao
aK:
	Fn10017(m, 42, 96824)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn10017(m, 42, 96824)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(eq+-1) {
		goto aM
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) == 1 {
		goto w
	}
x:
	le = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = lf
	c5 = 0
	nX = *(*float64)(unsafe.Add(a, uint32(l2)))
	lg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lg == 7 {
		goto aN
	}
	ae = c5
aO:
	if ae == 0 {
		af = c5
		goto aP
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae)+6)))
	af = gY
aP:
	if af == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+af<<2&28)+uint32(_consts[70])))
	if int32(uint32(aT)>>16) != af {
		goto y
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c+ae)+12))
	c6 = c + gZ
	c7 = aT & 65535
	c8 = c7 << 3
	lh = int64(*(*uint8)(unsafe.Add(a, uint32(c6+c7+c8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = lh
	nY = *(*float64)(unsafe.Add(a, uint32(c6+c8+aT&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nY
aQ:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eC
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ll = *(*int64)(unsafe.Add(a, uint32(l2)))
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lk
	Fn9870(m, b+4960, b+736, b+720, b+704)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eE
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = lo
	if base.I32_wrap_i64(eE) == 0 {
		goto aR
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ls
	Fn9166(m, b+4960, b+688, 128088, b+672, 3513120, 1)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	lt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = lu
	c9 = 0
	nZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	lv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lv == 7 {
		goto aS
	}
	ag = c9
aT:
	if ag == 0 {
		ah = c9
		goto aU
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ag)+6)))
	ah = g3
aU:
	if ah == 0 {
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+ah<<2&28)+uint32(_consts[71])))
	if int32(uint32(aU)>>16) != ah {
		goto z
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c+ag)+12))
	da = c + g4
	db = aU & 65535
	dc = db << 3
	lw = int64(*(*uint8)(unsafe.Add(a, uint32(da+db+dc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = lw
	n0 = *(*float64)(unsafe.Add(a, uint32(da+dc+aU&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = n0
aV:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = eG
	eH = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eH
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = eH
	dd = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(dd)
	de = c + dd
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(de)+1232)))
	n1 = *(*float64)(unsafe.Add(a, uint32(de)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = n1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = eI
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lz
	Fn10157(m, b+2672, b+640, 302368, 3513264)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lD = *(*int64)(unsafe.Add(a, uint32(l2)))
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lC
	lG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lH
	Fn9876(m, b+4960, b+624, b+608, b+592, b+576)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lL
	Fn9166(m, b+4960, b+560, 132312, b+544, 3513336, 1)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = lN
	df = 0
	n2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	lO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lO == 7 {
		goto aW
	}
	ai = df
aX:
	if ai == 0 {
		aj = df
		goto aY
	}
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ai)+6)))
	aj = g9
aY:
	if aj == 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+aj<<2&28)+uint32(_consts[72])))
	if int32(uint32(aV)>>16) != aj {
		goto A
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c+ai)+12))
	dg = c + ha
	dh = aV & 65535
	di = dh << 3
	lP = int64(*(*uint8)(unsafe.Add(a, uint32(dg+dh+di&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = lP
	n3 = *(*float64)(unsafe.Add(a, uint32(dg+di+aV&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = n3
aZ:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eJ
	lS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lT
	Fn9881(m, b+2832, b+512, b+496)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if hd == 0 {
		goto a0
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lX
	Fn9166(m, b+4960, b+480, 156064, b+464, 3513480, 1)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = lZ
c:
	l3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = l4
	dj = 0
	n4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	l5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l5 == 7 {
		goto a1
	}
	ak = dj
a2:
	if ak == 0 {
		al = dj
		goto a3
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(c+ak)+6)))
	al = hf
a3:
	if al == 0 {
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+al<<2&28)+uint32(_consts[73])))
	if int32(uint32(aW)>>16) != al {
		goto B
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c+ak)+12))
	dk = c + hg
	dl = aW & 65535
	dm = dl << 3
	l6 = int64(*(*uint8)(unsafe.Add(a, uint32(dk+dl+dm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = l6
	n5 = *(*float64)(unsafe.Add(a, uint32(dk+dm+aW&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = n5
a4:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bl
	eL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = eL
	eM = 4682255423477121024
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bm
	l9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eL
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mc
	Fn9876(m, b+4960, b+432, b+416, b+400, b+384)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = me
	goto b
aH:
	if bg == 0 {
		goto t
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kg
	gy = Fn10003(m, b+1184)
	a = m.M
	if gy == 0 {
		goto t
	}
	goto s
g:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jK
	cx = 0
	nG = *(*float64)(unsafe.Add(a, uint32(l2)))
	jL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jL == 7 {
		goto a5
	}
	O = cx
a6:
	if O == 0 {
		P = cx
		goto a7
	}
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = gh
a7:
	if P == 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[74])))
	if int32(uint32(aL)>>16) != P {
		goto C
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	cy = c + gi
	cz = aL & 65535
	cA = cz << 3
	jM = int64(*(*uint8)(unsafe.Add(a, uint32(cy+cz+cA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = jM
	nH = *(*float64)(unsafe.Add(a, uint32(cy+cA+aL&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nH
a8:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bc
	ef = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ef
	eg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bd
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ef
	Fn9870(m, b+4960, b+1904, b+1888, b+1872)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	f = float64(0)
	goto e
l:
	Fn10017(m, 42, 96968)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	n = base.I32_trunc_sat_f64_u(ng)
	goto ar
m:
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = h7
	Fn9162(m, b+4960, b+2160, 245536, 3510960)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto at
n:
	bK = 0
	ni = *(*float64)(unsafe.Add(a, uint32(l2)))
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ia == 7 {
		goto a9
	}
	p = bK
ba:
	if p == 0 {
		q = bK
		goto bb
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = ft
bb:
	if q == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[75])))
	if int32(uint32(az)>>16) != q {
		goto D
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bL = c + fu
	bM = az & 65535
	bN = bM << 3
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ib
	nj = *(*float64)(unsafe.Add(a, uint32(bL+bN+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nj
bc:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dO
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ig
	Fn9881(m, b+2880, b+2080, b+2064)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	au = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if au != 1 {
		goto bd
	}
	if base.F64_eq(bt, float64(58)) != 0 {
		goto E
	}
	if base.F64_eq(bt, float64(63)) != 0 {
		goto F
	}
	goto d
au:
	if dN == 0 {
		goto o
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = h9
	fs = Fn10003(m, b+2112)
	a = m.M
	if fs == 0 {
		goto o
	}
	goto n
a9:
	p = base.I32_trunc_sat_f64_u(ni)
	goto ba
D:
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = id
	Fn9162(m, b+4960, b+2096, 264792, 3511104)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto bc
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4607182418800017408
	b1 = 0
	nq = *(*float64)(unsafe.Add(a, uint32(l2)))
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iD == 7 {
		goto be
	}
	x = b1
bf:
	if x == 0 {
		y = b1
		goto bg
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = fK
bg:
	if y == 0 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[76])))
	if int32(uint32(aD)>>16) != y {
		goto G
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	b2 = c + fL
	b3 = aD & 65535
	b4 = b3 << 3
	iE = int64(*(*uint8)(unsafe.Add(a, uint32(b2+b3+b4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = iE
	nr = *(*float64)(unsafe.Add(a, uint32(b2+b4+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nr
bh:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dY
	Fn10157(m, b+4960, b+2032, 3152, 3511464)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d0
	b5 = 0
	ns = *(*float64)(unsafe.Add(a, uint32(l2)))
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iH == 7 {
		goto bi
	}
	z = b5
bj:
	if z == 0 {
		A = b5
		goto bk
	}
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = fO
bk:
	if A == 0 {
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[77])))
	if int32(uint32(aE)>>16) != A {
		goto H
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	b6 = c + fP
	b7 = aE & 65535
	b8 = b7 << 3
	iI = int64(*(*uint8)(unsafe.Add(a, uint32(b6+b7+b8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = iI
	nt = *(*float64)(unsafe.Add(a, uint32(b6+b8+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nt
bl:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d2
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iM
	Fn9881(m, b+2736, b+2000, b+1984)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	b9 = 0
	nu = *(*float64)(unsafe.Add(a, uint32(l2)))
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iN == 7 {
		goto bm
	}
	B = b9
bn:
	if B == 0 {
		C = b9
		goto bo
	}
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = fS
bo:
	if C == 0 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[78])))
	if int32(uint32(aF)>>16) != C {
		goto I
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	ca = c + fT
	cb = aF & 65535
	cc = cb << 3
	iO = int64(*(*uint8)(unsafe.Add(a, uint32(ca+cb+cc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = iO
	nv = *(*float64)(unsafe.Add(a, uint32(ca+cc+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nv
bp:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d4
	iR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = iS
	Fn9881(m, b+2480, b+1952, b+1936)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if d6 != 1 {
		goto bq
	}
	if base.F64_eq(eX, float64(58)) != 0 {
		goto J
	}
	goto g
K:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if bO != 63 {
		goto d
	}
	goto F
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 0
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ii
	bP = 0
	nk = *(*float64)(unsafe.Add(a, uint32(l2)))
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ij == 7 {
		goto br
	}
	r = bP
bs:
	if r == 0 {
		s = bP
		goto bt
	}
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = fy
bt:
	if s == 0 {
		goto L
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[79])))
	if int32(uint32(aA)>>16) != s {
		goto L
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bQ = c + fz
	bR = aA & 65535
	bS = bR << 3
	ik = int64(*(*uint8)(unsafe.Add(a, uint32(bQ+bR+bS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ik
	nl = *(*float64)(unsafe.Add(a, uint32(bQ+bS+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nl
bu:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dR
	dS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dS
	dT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dQ
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = in
	Fn9870(m, b+2800, b+1520, b+1504, b+1488)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iq
	bT = 0
	nm = *(*float64)(unsafe.Add(a, uint32(l2)))
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ir == 7 {
		goto bv
	}
	t = bT
bw:
	if t == 0 {
		u = bT
		goto bx
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = fC
bx:
	if u == 0 {
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[80])))
	if int32(uint32(aB)>>16) != u {
		goto M
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bU = c + fD
	bV = aB & 65535
	bW = bV << 3
	is = int64(*(*uint8)(unsafe.Add(a, uint32(bU+bV+bW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = is
	nn = *(*float64)(unsafe.Add(a, uint32(bU+bW+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nn
by:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = a4
	dU = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dU
	dV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = a5
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dU
	Fn9870(m, b+4960, b+1456, b+1440, b+1424)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	bX = 0
	no = *(*float64)(unsafe.Add(a, uint32(l2)))
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ix == 7 {
		goto bz
	}
	v = bX
bA:
	if v == 0 {
		w = bX
		goto bB
	}
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = fG
bB:
	if w == 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[81])))
	if int32(uint32(aC)>>16) != w {
		goto N
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	bY = c + fH
	bZ = aC & 65535
	b0 = bZ << 3
	iy = int64(*(*uint8)(unsafe.Add(a, uint32(bY+bZ+b0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = iy
	np = *(*float64)(unsafe.Add(a, uint32(bY+b0+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = np
bC:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dW
	iB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iC
	Fn9881(m, l0, b+1392, b+1376)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	f = float64(1)
	goto e
bd:
	bO = base.I32_trunc_sat_f64_u(bt)
	fx = base.B2i32(base.I32_wrap_i64(au) != 1)
	if base.I32_wrap_i64(au) != 1 {
		goto K
	}
	if bO != 58 {
		goto K
	}
	goto E
br:
	r = base.I32_trunc_sat_f64_u(nk)
	goto bs
L:
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = im
	Fn9162(m, b+4960, b+1536, 269720, 3511176)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto bu
bv:
	t = base.I32_trunc_sat_f64_u(nm)
	goto bw
M:
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iu
	Fn9162(m, b+4960, b+1472, 268080, 3511248)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto by
bz:
	v = base.I32_trunc_sat_f64_u(no)
	goto bA
N:
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iA
	Fn9162(m, b+4960, b+1408, 306640, 3511320)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto bC
be:
	x = base.I32_trunc_sat_f64_u(nq)
	goto bf
G:
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iG
	Fn9162(m, b+4960, b+2048, 245536, 3511392)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto bh
bi:
	z = base.I32_trunc_sat_f64_u(ns)
	goto bj
H:
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iK
	Fn9162(m, b+4960, b+2016, 306736, 3511536)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto bl
bm:
	B = base.I32_trunc_sat_f64_u(nu)
	goto bn
I:
	iP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iQ
	Fn9162(m, b+4960, b+1968, 264792, 3511608)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto bp
J:
	iT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iU
	cd = 0
	nw = *(*float64)(unsafe.Add(a, uint32(l2)))
	iV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iV == 7 {
		goto bD
	}
	D = cd
bE:
	if D == 0 {
		E = cd
		goto bF
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = fW
bF:
	if E == 0 {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[82])))
	if int32(uint32(aG)>>16) != E {
		goto O
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	ce = c + fX
	cf = aG & 65535
	cg = cf << 3
	iW = int64(*(*uint8)(unsafe.Add(a, uint32(ce+cf+cg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = iW
	nx = *(*float64)(unsafe.Add(a, uint32(ce+cg+aG&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nx
bG:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d7
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i0
	ch = 0
	ny = *(*float64)(unsafe.Add(a, uint32(l2)))
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i1 == 7 {
		goto bH
	}
	F = ch
bI:
	if F == 0 {
		G = ch
		goto bJ
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = fZ
bJ:
	if G == 0 {
		goto P
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[83])))
	if int32(uint32(aH)>>16) != G {
		goto P
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	ci = c + f0
	cj = aH & 65535
	ck = cj << 3
	i2 = int64(*(*uint8)(unsafe.Add(a, uint32(ci+cj+ck&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i2
	nz = *(*float64)(unsafe.Add(a, uint32(ci+ck+aH&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nz
bK:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a6
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = i8
	Fn9870(m, b+2656, b+1824, b+1808, b+1792)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jc = *(*int64)(unsafe.Add(a, uint32(l2)))
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = jb
	Fn9876(m, b+4960, b+1776, b+1760, b+1744, b+1728)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jk
	cl = 0
	nA = *(*float64)(unsafe.Add(a, uint32(l2)))
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jl == 7 {
		goto bL
	}
	H = cl
bM:
	if H == 0 {
		I = cl
		goto bN
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = f4
bN:
	if I == 0 {
		goto Q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[84])))
	if int32(uint32(aI)>>16) != I {
		goto Q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	cm = c + f5
	cn = aI & 65535
	co = cn << 3
	jm = int64(*(*uint8)(unsafe.Add(a, uint32(cm+cn+co&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = jm
	nB = *(*float64)(unsafe.Add(a, uint32(cm+co+aI&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nB
bO:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a8
	d9 = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d9
	ea = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = a9
	jp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d9
	Fn9870(m, b+4960, b+1696, b+1680, b+1664)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = js
	cp = 0
	nC = *(*float64)(unsafe.Add(a, uint32(l2)))
	jt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jt == 7 {
		goto bP
	}
	J = cp
bQ:
	if J == 0 {
		K = cp
		goto bR
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = f8
bR:
	if K == 0 {
		goto R
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[85])))
	if int32(uint32(aJ)>>16) != K {
		goto R
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	cq = c + f9
	cr = aJ & 65535
	cs = cr << 3
	ju = int64(*(*uint8)(unsafe.Add(a, uint32(cq+cr+cs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ju
	nD = *(*float64)(unsafe.Add(a, uint32(cq+cs+aJ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nD
bS:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ba
	eb = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = eb
	ec = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bb
	jx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eb
	Fn9870(m, b+4960, b+1632, b+1616, b+1600)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	ct = 0
	nE = *(*float64)(unsafe.Add(a, uint32(l2)))
	jz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jz == 7 {
		goto bT
	}
	L = ct
bU:
	if L == 0 {
		N = ct
		goto bV
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = gc
bV:
	if N == 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[86])))
	if int32(uint32(aK)>>16) != N {
		goto S
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	cu = c + gd
	cv = aK & 65535
	cw = cv << 3
	jA = int64(*(*uint8)(unsafe.Add(a, uint32(cu+cv+cw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = jA
	nF = *(*float64)(unsafe.Add(a, uint32(cu+cw+aK&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nF
bW:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ed
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jE
	Fn9881(m, b+4960, b+1568, b+1552)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jG
	f = float64(1)
	goto e
bq:
	if base.I32_wrap_i64(d6) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(eX) != 58 {
		goto g
	}
	goto J
bD:
	D = base.I32_trunc_sat_f64_u(nw)
	goto bE
O:
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = iY
	Fn9162(m, b+4960, b+1856, 278256, 3511680)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto bG
bH:
	F = base.I32_trunc_sat_f64_u(ny)
	goto bI
P:
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = i4
	Fn9162(m, b+4960, b+1840, 269176, 3511752)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto bK
bL:
	H = base.I32_trunc_sat_f64_u(nA)
	goto bM
Q:
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jo
	Fn9162(m, b+4960, b+1712, 268080, 3511824)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto bO
bP:
	J = base.I32_trunc_sat_f64_u(nC)
	goto bQ
R:
	jv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jw
	Fn9162(m, b+4960, b+1648, 268080, 3511896)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto bS
bT:
	L = base.I32_trunc_sat_f64_u(nE)
	goto bU
S:
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jC
	Fn9162(m, b+4960, b+1584, 306640, 3511968)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto bW
a5:
	O = base.I32_trunc_sat_f64_u(nG)
	goto a6
C:
	jN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = jO
	Fn9162(m, b+4960, b+1920, 268080, 3512040)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto a8
av:
	Q = base.I32_trunc_sat_f64_u(nI)
	goto aw
p:
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jU
	Fn9162(m, b+4960, b+1360, 306640, 3512112)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto ay
az:
	S = base.I32_trunc_sat_f64_u(nK)
	goto aA
q:
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j4
	Fn9162(m, b+4960, b+1312, 264544, 3512184)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto aC
aD:
	U = base.I32_trunc_sat_f64_u(nM)
	goto aE
r:
	kb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kc
	Fn9162(m, b+4960, b+1248, 264544, 3512256)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto aG
a0:
	Fn10017(m, 42, 96824)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = kk
	cN = 0
	nO = *(*float64)(unsafe.Add(a, uint32(l2)))
	kl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kl == 7 {
		goto bX
	}
	W = cN
bY:
	if W == 0 {
		X = cN
		goto bZ
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = gA
bZ:
	if X == 0 {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[87])))
	if int32(uint32(aP)>>16) != X {
		goto T
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	cO = c + gB
	cP = aP & 65535
	cQ = cP << 3
	km = int64(*(*uint8)(unsafe.Add(a, uint32(cO+cP+cQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = km
	nP = *(*float64)(unsafe.Add(a, uint32(cO+cQ+aP&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nP
b0:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bh
	kp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ks
	Fn9870(m, b+2640, b+1136, b+1120, b+1104)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if gE == 0 {
		goto b1
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = kw
	Fn9166(m, b+4960, b+1088, 128088, b+1072, 3512400, 1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kC
	Fn9166(m, b+4960, b+1056, 132312, b+1040, 3512472, 1)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kI
	Fn9166(m, b+4960, b+1024, 156064, b+1008, 3512544, 1)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = kK
	cR = 0
	nQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	kL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kL == 7 {
		goto b2
	}
	Y = cR
b3:
	if Y == 0 {
		Z = cR
		goto b4
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = gI
b4:
	if Z == 0 {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[88])))
	if int32(uint32(aQ)>>16) != Z {
		goto U
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	cS = c + gJ
	cT = aQ & 65535
	cU = cT << 3
	kM = int64(*(*uint8)(unsafe.Add(a, uint32(cS+cT+cU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = kM
	nR = *(*float64)(unsafe.Add(a, uint32(cS+cU+aQ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nR
b5:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bj
	er = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = er
	es = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bj
	kP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kP
	Fn9870(m, b+2384, b+976, b+960, b+944)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(et+-1) {
		goto b6
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	e3 = float64(0)
	if base.F64_gt(e2, e3)|base.F64_lt(e2, e3) == 1 {
		goto V
	}
	goto c
aM:
	if eq == 0 {
		goto x
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ki
	gz = Fn10003(m, b+1168)
	a = m.M
	if gz == 0 {
		goto x
	}
	goto w
bX:
	W = base.I32_trunc_sat_f64_u(nO)
	goto bY
T:
	kn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ko
	Fn9162(m, b+4960, b+1152, 269176, 3512328)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto b0
b1:
	Fn10017(m, 42, 96824)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	Y = base.I32_trunc_sat_f64_u(nQ)
	goto b3
U:
	kN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kO
	Fn9162(m, b+4960, b+992, 264544, 3512616)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto b5
V:
	eu = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eu
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kU
	ev = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eu
	Fn9166(m, b+2720, b+912, 128088, b+896, 3512688, 1)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kW
	cV = 0
	nS = *(*float64)(unsafe.Add(a, uint32(l2)))
	kX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kX == 7 {
		goto b7
	}
	aa = cV
b8:
	if aa == 0 {
		ab = cV
		goto b9
	}
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = gO
b9:
	if ab == 0 {
		goto W
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[89])))
	if int32(uint32(aR)>>16) != ab {
		goto W
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	cW = c + gP
	cX = aR & 65535
	cY = cX << 3
	kY = int64(*(*uint8)(unsafe.Add(a, uint32(cW+cX+cY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = kY
	nT = *(*float64)(unsafe.Add(a, uint32(cW+cY+aR&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nT
ca:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ex
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(l1)
	cZ = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(cZ)
	ey = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ew
	c0 = c + cZ
	nU = *(*float64)(unsafe.Add(a, uint32(c0)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = nU
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(c0)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ez
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = k1
	Fn10157(m, b+2608, b+864, 302832, 3512832)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	c1 = 0
	nV = *(*float64)(unsafe.Add(a, uint32(l2)))
	k2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k2 == 7 {
		goto cb
	}
	ac = c1
cc:
	if ac == 0 {
		ad = c1
		goto cd
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = gS
cd:
	if ad == 0 {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+ad<<2&28)+uint32(_consts[90])))
	if int32(uint32(aS)>>16) != ad {
		goto X
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	c2 = c + gT
	c3 = aS & 65535
	c4 = c3 << 3
	k3 = int64(*(*uint8)(unsafe.Add(a, uint32(c2+c3+c4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = k3
	nW = *(*float64)(unsafe.Add(a, uint32(c2+c4+aS&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nW
ce:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eA
	Fn10157(m, b+2576, b+832, 245552, 3512976)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	la = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ld
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k8
	Fn9876(m, b+4960, b+816, b+800, b+784, b+768)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto c
b6:
	if et == 0 {
		goto c
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kS
	gM = Fn10003(m, b+928)
	a = m.M
	if gM == 0 {
		goto c
	}
	goto V
b7:
	aa = base.I32_trunc_sat_f64_u(nS)
	goto b8
W:
	kZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = k0
	Fn9162(m, b+4960, b+880, 245448, 3512760)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto ca
cb:
	ac = base.I32_trunc_sat_f64_u(nV)
	goto cc
X:
	k4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = k5
	Fn9162(m, b+4960, b+848, 245536, 3512904)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto ce
aN:
	ae = base.I32_trunc_sat_f64_u(nX)
	goto aO
y:
	li = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lj
	Fn9162(m, b+4960, b+752, 269176, 3513048)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto aQ
aS:
	ag = base.I32_trunc_sat_f64_u(nZ)
	goto aT
z:
	lx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ly
	Fn9162(m, b+4960, b+656, 245448, 3513192)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto aV
aW:
	ai = base.I32_trunc_sat_f64_u(n2)
	goto aX
A:
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lR
	Fn9162(m, b+4960, b+528, 306640, 3513408)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	goto aZ
a1:
	ak = base.I32_trunc_sat_f64_u(n4)
	goto a2
B:
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l8
	Fn9162(m, b+4960, b+448, 245008, 3513552)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto a4
u:
	mh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = mi
	dn = 0
	n6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	mj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mj == 7 {
		goto cf
	}
	am = dn
cg:
	if am == 0 {
		an = dn
		goto ch
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(c+am)+6)))
	an = hm
ch:
	if an == 0 {
		goto Y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+an<<2&28)+uint32(_consts[91])))
	if int32(uint32(aX)>>16) != an {
		goto Y
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c+am)+12))
	do = c + hn
	dp = aX & 65535
	dq = dp << 3
	mk = int64(*(*uint8)(unsafe.Add(a, uint32(do+dp+dq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = mk
	n7 = *(*float64)(unsafe.Add(a, uint32(do+dq+aX&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = n7
ci:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eO
	mn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mo = *(*int64)(unsafe.Add(a, uint32(l2)))
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mn
	Fn9870(m, b+2560, b+336, b+320, b+304)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if hq == 0 {
		goto aL
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mu
	Fn9166(m, b+4960, b+288, 127912, b+272, 3513696, 1)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = mw
	dr = 0
	n8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	mx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mx == 7 {
		goto cj
	}
	ao = dr
ck:
	if ao == 0 {
		ap = dr
		goto cl
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao)+6)))
	ap = hs
cl:
	if ap == 0 {
		goto Z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+ap<<2&28)+uint32(_consts[92])))
	if int32(uint32(aY)>>16) != ap {
		goto Z
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c+ao)+12))
	ds = c + ht
	dt = aY & 65535
	du = dt << 3
	my = int64(*(*uint8)(unsafe.Add(a, uint32(ds+dt+du&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = my
	n9 = *(*float64)(unsafe.Add(a, uint32(ds+du+aY&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = n9
cm:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bn
	eQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eQ
	eR = 4682270266884096000
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	mB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eQ
	mD = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mE
	Fn9876(m, b+4960, b+240, b+224, b+208, b+192)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mG
	goto b
aI:
	if eN == 0 {
		goto b
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mg
	hl = Fn10003(m, b+368)
	a = m.M
	if hl == 0 {
		goto b
	}
	goto u
cf:
	am = base.I32_trunc_sat_f64_u(n6)
	goto cg
Y:
	ml = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mm
	Fn9162(m, b+4960, b+352, 269176, 3513624)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto ci
cj:
	ao = base.I32_trunc_sat_f64_u(n8)
	goto ck
Z:
	mz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mA
	Fn9162(m, b+4960, b+256, 245008, 3513768)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto cm
v:
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = mK
	dv = 0
	oa = *(*float64)(unsafe.Add(a, uint32(l2)))
	mL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mL == 7 {
		goto cn
	}
	aq = dv
co:
	if aq == 0 {
		ar = dv
		goto cp
	}
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(c+aq)+6)))
	ar = hx
cp:
	if ar == 0 {
		goto aa
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+ar<<2&28)+uint32(_consts[93])))
	if int32(uint32(aZ)>>16) != ar {
		goto aa
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c+aq)+12))
	dw = c + hy
	dx = aZ & 65535
	dy = dx << 3
	mM = int64(*(*uint8)(unsafe.Add(a, uint32(dw+dx+dy&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = mM
	ob = *(*float64)(unsafe.Add(a, uint32(dw+dy+aZ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ob
cq:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	mP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mS
	Fn9870(m, b+2544, b+144, b+128, b+112)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if hB == 0 {
		goto aK
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mW
	Fn9166(m, b+4960, b+96, 127912, b+80, 3513912, 1)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = mY
	dz = 0
	oc = *(*float64)(unsafe.Add(a, uint32(l2)))
	mZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mZ == 7 {
		goto cr
	}
	as = dz
cs:
	if as == 0 {
		at = dz
		goto ct
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(c+as)+6)))
	at = hD
ct:
	if at == 0 {
		goto ab
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+at<<2&28)+uint32(_consts[94])))
	if int32(uint32(a0)>>16) != at {
		goto ab
	}
	hE = *(*int32)(unsafe.Add(a, uint32(c+as)+12))
	dA = c + hE
	dB = a0 & 65535
	dC = dB << 3
	m0 = int64(*(*uint8)(unsafe.Add(a, uint32(dA+dB+dC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = m0
	od = *(*float64)(unsafe.Add(a, uint32(dA+dC+a0&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = od
ac:
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = br
	eT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = eT
	eU = 4682284560535257088
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	m3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m4
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m6
	Fn9876(m, b+4960, b+48, b+32, b+16, b)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = m8
	goto f
aJ:
	if eS == 0 {
		goto f
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mI
	hw = Fn10003(m, b+176)
	a = m.M
	if hw == 0 {
		goto f
	}
	goto v
cn:
	aq = base.I32_trunc_sat_f64_u(oa)
	goto co
aa:
	mN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mO
	Fn9162(m, b+4960, b+160, 269176, 3513840)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	goto cq
cr:
	as = base.I32_trunc_sat_f64_u(oc)
	goto cs
ab:
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = m2
	Fn9162(m, b+4960, b+64, 245008, 3513984)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto ac
	goto ac
}

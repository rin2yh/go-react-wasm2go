package p17

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p16"
	"math"
	"unsafe"
)

func Fn87(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, ff, b, bt, B, Q, al, am, aF, aG, aH, bu, fg, fh, bv, bw int32
	var a5, aI, fi, fj, fk, fl, l, fm, bx, fn, by, fo, o, k, fp, bz int32
	var fq, bA, bB, fr, fs, ft, aJ, p, s, fu, a6, t, bC, fv, u, fw int32
	var fx, fy, fz, R, bD, aK, bE, fA, bF, w, bG, aL, bH, fB, bI, r int32
	var bJ, fC, fD, bK, fE, bL, bM, fF, fG, T, U, fH, fI, fJ, fK, bN int32
	var fL, bO, bP, fM, fN, fO, fP, C, fQ, bQ, fR, bR, fS, bS, bT, fT int32
	var fU, bU, j, e, f, g, c, d, h, a7, bV, fV, bW, bX, fW, fX int32
	var bY, a8, a9, an, bZ, fY, fZ, b0, f0, b1, f1, b2, b3, f2, aM, f3 int32
	var b4, D, b5, ao, V, f4, E, b6, b7, f5, aN, ap, W, f6, F, b8 int32
	var b9, f7, aO, aq, X, f8, G, ca, cb, f9, aP, ar, Y, ga, H, cc int32
	var cd, gb, aQ, as, Z, gc, I, ce, cf, gd, aR, ge, gf, cg, ch, gg int32
	var gh, aa, ci, gi, gj, cj, gk, ck, cl, gl, gm, gn, gp, gq, gr, gs int32
	var cm, gt, ab, cn, gu, gv, co, gw, cp, cq, gx, gy, gz, gA, cr, cs int32
	var gB, gC, gD, gE, ct, gF, at, cu, gG, gH, cv, gI, cw, cx, gJ, gK int32
	var gL, gM, cy, cz, gN, au, ac, gO, J, cA, cB, gP, aS, av, ad, gQ int32
	var K, cC, cD, gR, aT, aw, ae, gS, L, cE, cF, gT, aU, cG, cH, gU int32
	var gV, cI, gW, gX, gY, cJ, gZ, af, cK, g0, g1, cL, g2, cM, cN, g3 int32
	var g4, g5, g6, cO, cP, cQ, ba, aV, g7, g8, g9, ax, aW, cR, ha, cS int32
	var hb, bb, cT, cU, hc, hd, cV, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, cW, hq, ag, cX, hr, hs, cY, ht, cZ, c0, hu, hv, hw int32
	var ay, ah, hx, N, c1, c2, hy, aX, ai, c3, hz, c4, hA, c5, c6, hB int32
	var hC, hD, az, aj, hE, O, c7, c8, hF, aY, x, c9, hG, da, hH, db int32
	var dc, hI, hJ, hK, hL, dd, hM, hN, de, hO, df, dg, hP, hQ, hR, dh int32
	var hS, ak, di, hT, hU, dj, hV, dk, dl, hW, hX, hY, hZ, h0, dm, h1 int32
	var aA, dn, h2, h3, do, h4, dp, dq, h5, h6, h7, h8, h9, ia, ib, ic int32
	var dr, id, ds, ie, ig, ih, ii, ij, y, aZ, ik, dt, il, du, dv, im int32
	var in, io, ip, dw, iq, dx, dy, ir, is, it, dz, iu, iv, iw, dA, ix int32
	var iy, aB, dB, iz, dC, iA, dD, dE, iB, iC, aC, a0, iD, iE, iF, dF int32
	var iG, dG, dH, iH, iI, iJ, dI, iK, iL, iM, iN, dJ, dK, bc, dL, dM int32
	var iO, bd, iP, iQ, iR, iS, iT, iU, iV, iW, iX, dN int32
	var aD, iY, q, iZ, S, dO, be, dP, dQ, bf, dR, bg, dS, i0, i1, i2 float64
	var i3, i, i4, bh, i5, dT, aE, i6, i7, i8, i9, ja, jb, jc, jd, je float64
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, dU, dV, dW, dX, jq float64
	var jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG float64
	var dY, dZ, z, jH, d0, d1, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR float64
	var d2, jS, jT, jU, d3, jV, jW, jX, bi float64
	var n, d4, jY, jZ, j0, j1, d5, j2, j3, j4, j5, d6, j6, j7, j8, j9 int64
	var ka, kb, a1, d7, kc, kd, d8, d9, ke, kf, ea, kg, kh, ki, kj, kk int64
	var kl, km, kn, ko, kp, eb, kq, kr, ks, kt, bj, ec, bk, ed, ku, kv int64
	var ee, kw, kx, ky, kz, kA, bl, ef, kB, kC, eg, kD, kE, kF, kG, kH int64
	var bm, eh, kI, kJ, ei, kK, kL, kM, kN, kO, bn, ej, kP, kQ, ek, kR int64
	var kS, kT, kU, kV, bo, el, kW, kX, em, kY, kZ, k0, k1, k2, en, k3 int64
	var k4, eo, ep, k5, k6, k7, k8, k9, la, lb, lc, eq, ld, le, er, lf int64
	var lg, lh, li, lj, lk, es, ll, lm, et, ln, lo, lp, lq, eu, lr, ev int64
	var bp, ew, ls, ex, lt, lu, lv, lw, lx, bq, ey, ly, lz, ez, lA, lB int64
	var lC, lD, lE, br, eA, lF, lG, eB, lH, lI, lJ, lK, lL, eC, lM, lN int64
	var lO, eD, lP, lQ, lR, lS, eE, lT, lU, eF, eG, lV, lW, lX, lY, lZ int64
	var l4, eH, eI, eJ, eK, eL, eM, eN, a2, eO, eP, eQ, eR, P, l5, v int64
	var l6, l7, l8, l9, ma, mb, mc, md, me, mf, eS, eT, mg, eU, mh, mi int64
	var eV, mj, mk, ml, mm, a3, eW, eX, eY, eZ, mn, mo, mp, mq, mr, ms int64
	var mt, mu, mv, a4, e0, e1, e2, e3, mw, mx, my, mz, mA, mB, mC, mD int64
	var mE, mF, mG, mH, mI, e4, mJ, mK, e5, e6, mL, mM, mN, mO, mP, mQ int64
	var e7, mR, mS, e8, e9, mT, mU, mV, mW, mX, mY, fa, mZ, m0, m1, m2 int64
	var m3, m4, m5, m6, fb, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh int64
	var fc, ni, nj, nk, nl, nm, nn, fd, no, np, nq, nr, ns, nt, nu, nv int64
	var fe, nw, nx, ny, nz, bs int64
	_, _, _, _ = fV, fX, fY, hh
	A = 0
	ff = m.G0
	b = ff - 4528
	m.G0 = b
	bt = -1
	B = A
	Q = A
	al = A
	am = A
	aD = float64(0)
	aF = A
	aG = A
	aH = A
	bu = A
ac:
	if bt == 1 {
		goto ad
	}
	if 33030144 <= uint32(b+2368) {
		goto B
	}
	fg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fg-(b+2368)) < 131073 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aH
	Fn935(m, b+2368)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
B:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aH
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[10]))))
	a5 = bv * 12
	aI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[11])))
	fi = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[12])))
	if uint32(fi) <= uint32(aI) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[11]))) = aI + bw
	fj = *(*int32)(unsafe.Add(a, _consts[13]))
	fk = 37
	*(*uint8)(unsafe.Add(a, uint32(fj+int32(uint32(aI)>>4)))) = uint8(fk)
	l = aI
af:
	fm = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(fm+l))) = l1
	bx = 0
	fn = *(*int32)(unsafe.Add(a, _consts[14]))
	by = fn + l + bx
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(by)+16)) = uint8(bx)
	fo = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(fo+l)+4)) = 1
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	k = o + l
	iY = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = iY
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(d4)
	if uint32(base.I32_wrap_i64(d4)) < 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	fp = 0
	bz = *(*int32)(unsafe.Add(a, _consts[15]))
	if bz == fp {
		goto f
	}
	if uint32(l) < uint32(bz) {
		goto ag
	}
	fq = *(*int32)(unsafe.Add(a, _consts[16]))
	bA = int32(uint32(l) >> 5)
	bB = fq + bA&134217472 + bA&224
	jY = *(*int64)(unsafe.Add(a, uint32(bB)))
	jZ = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	if jY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(jZ^-1) == 0 {
		goto f
	}
ag:
	fr = *(*int32)(unsafe.Add(a, _consts[17]))
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(l)>>9)))) = uint8(fs)
f:
	ft = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = o + ft
	p = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2544)))
	q = *(*float64)(unsafe.Add(a, uint32(aJ)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(p)
	s = b + 2360
	if p == 1 {
		S = q
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = j1
	Fn1032(m, b+2160, b+1416)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	S = iZ
ah:
	if base.F64_lt(base.F64_abs(S), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	t = B
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	dQ = base.F64_convert_i32_s(bC | 2)
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = dQ
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2544)) = uint8(fv)
	*(*float64)(unsafe.Add(a, uint32(aJ)+2536)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	u = b + 2344
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	fw = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn90(m, b+2320, fw)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	fy = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn91(m, b+2304, fy)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = o + R
	bf = *(*float64)(unsafe.Add(a, uint32(bD)+2392))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.I64_extend_i32_u(aK)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bf
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dR = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aK != 1 {
		goto ak
	}
	if d5 != 1 {
		r = R
		goto c
	}
	if base.F64_eq(bf, dR) != 0 {
		w = R
		goto g
	}
	r = R
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	bJ = o + r
	fC = 7
	*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[20]))) = uint8(fC)
	*(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[21]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	fD = 0
	bK = *(*int32)(unsafe.Add(a, _consts[15]))
	if bK == fD {
		goto C
	}
	if uint32(r) < uint32(bK) {
		goto al
	}
	fE = *(*int32)(unsafe.Add(a, _consts[16]))
	bL = int32(uint32(r) >> 5)
	bM = fE + bL&134217472 + bL&224
	ka = *(*int64)(unsafe.Add(a, uint32(bM)))
	kb = *(*int64)(unsafe.Add(a, uint32(bM)+16))
	if ka&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>4)))%64))&(kb^-1) == 0 {
		goto C
	}
al:
	fF = *(*int32)(unsafe.Add(a, _consts[17]))
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(fF+int32(uint32(r)>>9)))) = uint8(fG)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	U = o + T
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(U)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d7
	i0 = *(*float64)(unsafe.Add(a, uint32(U)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d7
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a1
	Fn1724(m, b+2256, b+1304, b+1288)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if kd != 1 {
		goto am
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+3552)) = uint8(fI)
	*(*float64)(unsafe.Add(a, uint32(U)+3544)) = base.F64_add(i1, float64(500))
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	fO = *(*int32)(unsafe.Add(a, uint32(k)))
	ki = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kl
	Fn89(m, b+2352, fO, b+1240, b+1224)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
an:
	bU = 0
	j = t
	e = u
	f = s
	g = p
	i = q
	c = k
	d = o
	h = l
ao:
	a7 = bU
	bV = bu
E:
	switch a7 {
	case 0:
		goto ap
	default:
	}
	if bV != 0 {
		goto aq
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = d + f2
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[22]))))
	if f3 != 1 {
		goto ar
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[23])))
	if base.F64_eq(i4, float64(0)) != 0 {
		goto b
	}
ar:
	bh = *(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[24])))
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[25]))))
	if bj != 7 {
		goto as
	}
	if base.I32_trunc_sat_f64_u(bh) == 0 {
		goto b
	}
as:
	*(*float64)(unsafe.Add(a, uint32(b)+2104)) = bh
	*(*float64)(unsafe.Add(a, uint32(l3))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bj
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bj
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	D = d + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = base.I64_extend_i32_u(b5) & 255
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	i5 = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = i5
	dT = base.F64_convert_i32_u(b4)
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = dT
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[22]))))
	aE = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ec
	if ec != 1 {
		goto at
	}
	if base.F64_eq(aE, float64(1)) != 0 {
		goto au
	}
	if base.F64_eq(aE, float64(2)) != 0 {
		goto F
	}
	if base.F64_eq(aE, float64(9)) != 0 {
		goto F
	}
	if base.F64_eq(aE, float64(3)) != 0 {
		goto av
	}
at:
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bk
	ed = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bk
	ao = b + 1176
	V = b + 1160
	f4 = m.G0
	E = f4 - 32
	m.G0 = E
	ee = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if ee != bk {
		goto aw
	}
	kw = *(*int64)(unsafe.Add(a, uint32(V)+8))
	i6 = *(*float64)(unsafe.Add(a, uint32(ao)))
	i7 = *(*float64)(unsafe.Add(a, uint32(V)))
	aN = base.B2i32(kw == 1) & base.F64_eq(i6, i7)
h:
	m.G0 = E + 32
	if aN != 0 {
		goto ax
	}
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bl
	ef = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bl
	ap = b + 1144
	W = b + 1128
	f6 = m.G0
	F = f6 - 32
	m.G0 = F
	eg = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if eg != bl {
		goto ay
	}
	kD = *(*int64)(unsafe.Add(a, uint32(W)+8))
	ja = *(*float64)(unsafe.Add(a, uint32(ap)))
	jb = *(*float64)(unsafe.Add(a, uint32(W)))
	aO = base.B2i32(kD == 1) & base.F64_eq(ja, jb)
i:
	m.G0 = F + 32
	if aO != 0 {
		goto az
	}
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bm
	eh = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bm
	aq = b + 1000
	X = b + 984
	f8 = m.G0
	G = f8 - 32
	m.G0 = G
	ei = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if ei != bm {
		goto aA
	}
	kK = *(*int64)(unsafe.Add(a, uint32(X)+8))
	je = *(*float64)(unsafe.Add(a, uint32(aq)))
	jf = *(*float64)(unsafe.Add(a, uint32(X)))
	aP = base.B2i32(kK == 1) & base.F64_eq(je, jf)
j:
	m.G0 = G + 32
	if aP != 0 {
		goto aB
	}
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bn
	ej = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bn
	ar = b + 584
	Y = b + 568
	ga = m.G0
	H = ga - 32
	m.G0 = H
	ek = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if ek != bn {
		goto aC
	}
	kR = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	ji = *(*float64)(unsafe.Add(a, uint32(ar)))
	jj = *(*float64)(unsafe.Add(a, uint32(Y)))
	aQ = base.B2i32(kR == 1) & base.F64_eq(ji, jj)
k:
	m.G0 = H + 32
	if aQ != 0 {
		goto aD
	}
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bo
	el = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	as = b + 488
	Z = b + 472
	gc = m.G0
	I = gc - 32
	m.G0 = I
	em = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if em != bo {
		goto aE
	}
	kY = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	jm = *(*float64)(unsafe.Add(a, uint32(as)))
	jn = *(*float64)(unsafe.Add(a, uint32(Z)))
	aR = base.B2i32(kY == 1) & base.F64_eq(jm, jn)
l:
	m.G0 = I + 32
	if aR == 0 {
		goto aF
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	Fn92(m, b+1664, ge)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(cg)
	ch = d + cg
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(ch)+3360)) = uint8(gg)
	*(*int64)(unsafe.Add(a, uint32(ch)+3352)) = 4618441417868443648
d:
	ii = 0
	ij = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = ij + -1
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = d + y
	ik = 7
	*(*uint8)(unsafe.Add(a, uint32(aZ)+2144)) = uint8(ik)
	*(*int64)(unsafe.Add(a, uint32(aZ)+2136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	dt = *(*int32)(unsafe.Add(a, _consts[15]))
	if dt == ii {
		goto G
	}
	if uint32(y) < uint32(dt) {
		goto aG
	}
	il = *(*int32)(unsafe.Add(a, _consts[16]))
	du = int32(uint32(y) >> 5)
	dv = il + du&134217472 + du&224
	ne = *(*int64)(unsafe.Add(a, uint32(dv)))
	nf = *(*int64)(unsafe.Add(a, uint32(dv)+16))
	if ne&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(y)>>4)))%64))&(nf^-1) == 0 {
		goto G
	}
aG:
	im = *(*int32)(unsafe.Add(a, _consts[17]))
	in = 1
	*(*uint8)(unsafe.Add(a, uint32(im+int32(uint32(y)>>9)))) = uint8(in)
G:
	io = 7
	*(*uint8)(unsafe.Add(a, uint32(aZ)+2160)) = uint8(io)
	*(*int64)(unsafe.Add(a, uint32(aZ)+2152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	ip = 0
	dw = *(*int32)(unsafe.Add(a, _consts[15]))
	if dw == ip {
		goto H
	}
	if uint32(y) < uint32(dw) {
		goto aH
	}
	iq = *(*int32)(unsafe.Add(a, _consts[16]))
	dx = int32(uint32(y) >> 5)
	dy = iq + dx&134217472 + dx&224
	ng = *(*int64)(unsafe.Add(a, uint32(dy)))
	nh = *(*int64)(unsafe.Add(a, uint32(dy)+16))
	if ng&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(y)>>4)))%64))&(nh^-1) == 0 {
		goto H
	}
aH:
	ir = *(*int32)(unsafe.Add(a, _consts[17]))
	is = 1
	*(*uint8)(unsafe.Add(a, uint32(ir+int32(uint32(y)>>9)))) = uint8(is)
H:
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = d + it
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(dz)+2752)))
	*(*int64)(unsafe.Add(a, uint32(f))) = fc
	jT = *(*float64)(unsafe.Add(a, uint32(dz)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = jT
	if fc != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	Fn2532(m, 42, 67560)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	*(*float64)(unsafe.Add(a, uint32(l0))) = bi
	m.G0 = b + 4528
	return
aJ:
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	dN = d + iX
	nz = int64(*(*uint8)(unsafe.Add(a, uint32(dN)+3360)))
	jX = *(*float64)(unsafe.Add(a, uint32(dN)+3352))
	bs = nz
	bi = jX
	goto m
a:
	iN = int32(m.ExcTag)
	ny = int64(m.ExcVals[0])
	m.ExcPending = 0
	if iN == 0 {
		goto aK
	}
	m.ExcPending = 1
aL:
	return
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(C)
	km = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = kp
	Fn78(m, b+2288, b+1336, b+1320)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	bQ = o + C
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[29]))) = i3
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[30]))) = uint8(eb)
	if uint32(base.I32_wrap_i64(eb)) < 3 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	fR = 0
	bR = *(*int32)(unsafe.Add(a, _consts[15]))
	if bR == fR {
		goto o
	}
	if uint32(C) < uint32(bR) {
		goto aM
	}
	fS = *(*int32)(unsafe.Add(a, _consts[16]))
	bS = int32(uint32(C) >> 5)
	bT = fS + bS&134217472 + bS&224
	kq = *(*int64)(unsafe.Add(a, uint32(bT)))
	kr = *(*int64)(unsafe.Add(a, uint32(bT)+16))
	if kq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(C)>>4)))%64))&(kr^-1) == 0 {
		goto o
	}
aM:
	fT = *(*int32)(unsafe.Add(a, _consts[17]))
	fU = 1
	*(*uint8)(unsafe.Add(a, uint32(fT+int32(uint32(C)>>9)))) = uint8(fU)
o:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kt
	goto an
ad:
	bU = 1
	j = B
	e = Q
	f = al
	g = am
	i = aD
	c = aF
	d = aG
	h = aH
	goto ao
ae:
	fl = Fn2534(m, bw, 37)
	a = m.M
	l = fl
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	if 9218868437227405311 < base.I64_reinterpret_f64(S)&9223372036854775807 {
		a6 = 0
		goto aN
	}
	dO = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(S, base.F64_mul(base.F64_trunc(base.F64_mul(S, float64(2.3283064365386963e-10))), dO)), S)
	if base.F64_lt(be, float64(0)) != 0 {
		goto aO
	}
	dP = be
aP:
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dP))
aN:
	t = a6
	bC = a6
	goto aj
aO:
	dP = base.F64_add(be, dO)
	goto aP
g:
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	bG = o + w
	bg = *(*float64)(unsafe.Add(a, uint32(bG)+2584))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.I64_extend_i32_u(aL)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bg
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dS = *(*float64)(unsafe.Add(a, uint32(l3)))
	if aL != 1 {
		goto aQ
	}
	if d6 != 1 {
		r = w
		goto c
	}
	if base.F64_eq(bg, dS) != 0 {
		C = w
		goto n
	}
	r = w
	goto c
ak:
	bE = base.I32_wrap_i64(d5)
	if aK&127 != 67 {
		goto aR
	}
	if bE&-129 == 67 {
		goto aS
	}
aR:
	if aK != bE {
		r = R
		goto c
	}
	if base.I32_trunc_sat_f64_u(bf) == base.I32_trunc_sat_f64_u(dR) {
		w = R
		goto g
	}
	r = R
	goto c
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = j5
	fA = Fn2625(m, b+1400, b+1384)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if fA == 0 {
		r = bF
		goto c
	}
	w = bF
	goto g
aQ:
	bH = base.I32_wrap_i64(d6)
	if aL&127 != 67 {
		goto aT
	}
	if bH&-129 == 67 {
		goto aU
	}
aT:
	if aL != bH {
		r = w
		goto c
	}
	if base.I32_trunc_sat_f64_u(bg) != base.I32_trunc_sat_f64_u(dS) {
		r = w
		goto c
	}
	C = w
	goto n
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = j9
	fB = Fn2625(m, b+1368, b+1352)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if fB != 0 {
		C = bI
		goto n
	}
	r = bI
	goto c
am:
	d8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d8
	d9 = 4647503709213818880
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d8
	Fn1532(m, b+2128, b+1272, b+1256)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(U)+3552)) = uint8(ea)
	*(*float64)(unsafe.Add(a, uint32(U)+3544)) = i2
	if uint32(base.I32_wrap_i64(ea)) < 3 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	fK = 0
	bN = *(*int32)(unsafe.Add(a, _consts[15]))
	if bN == fK {
		goto J
	}
	if uint32(T) < uint32(bN) {
		goto aV
	}
	fL = *(*int32)(unsafe.Add(a, _consts[16]))
	bO = int32(uint32(T) >> 5)
	bP = fL + bO&134217472 + bO&224
	kg = *(*int64)(unsafe.Add(a, uint32(bP)))
	kh = *(*int64)(unsafe.Add(a, uint32(bP)+16))
	if kg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(T)>>4)))%64))&(kh^-1) == 0 {
		goto J
	}
aV:
	fM = *(*int32)(unsafe.Add(a, _consts[17]))
	fN = 1
	*(*uint8)(unsafe.Add(a, uint32(fM+int32(uint32(T)>>9)))) = uint8(fN)
J:
	goto D
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	ib = 0
	ic = *(*int32)(unsafe.Add(a, _consts[31]))
	dr = Fn2512(m, ib, 6)
	a = m.M
	id = *(*int32)(unsafe.Add(a, _consts[14]))
	ds = dr + id
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ds))) = ic + 648
	d2 = base.F64_convert_i32_u(dr)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d2
	*(*float64)(unsafe.Add(a, uint32(l3))) = d2
	fa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fa
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fa
	if b5&255 != 32 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m4
	Fn1452(m, b+2336, b+168, b+152, b+136)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto d
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	Fn93(m, b+1504, h9)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto d
q:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)))
	dm = d + h0
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[22]))) = uint8(h1)
	e7 = 0
	*(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[23]))) = e7
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	dn = d + aA
	h2 = 7
	*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[26]))) = uint8(h2)
	*(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[27]))) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	h3 = 0
	do = *(*int32)(unsafe.Add(a, _consts[15]))
	if do == h3 {
		goto K
	}
	if uint32(aA) < uint32(do) {
		goto aX
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[16]))
	dp = int32(uint32(aA) >> 5)
	dq = h4 + dp&134217472 + dp&224
	mR = *(*int64)(unsafe.Add(a, uint32(dq)))
	mS = *(*int64)(unsafe.Add(a, uint32(dq)+16))
	if mR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(aA)>>4)))%64))&(mS^-1) == 0 {
		goto K
	}
aX:
	h5 = *(*int32)(unsafe.Add(a, _consts[17]))
	h6 = 1
	*(*uint8)(unsafe.Add(a, uint32(h5+int32(uint32(aA)>>9)))) = uint8(h6)
K:
	e8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e8
	e9 = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	h7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	mT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	mW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mW
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mV
	mX = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e9
	Fn256(m, b+2336, h7, b+1064, b+1048, b+1032, b+1016)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	goto b
e:
	hR = *(*int32)(unsafe.Add(a, uint32(c)))
	dh = d + hR
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[22]))) = uint8(hS)
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(dh)+uint32(_consts[23]))) = e4
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(ak)
	di = d + ak
	hT = 7
	*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[26]))) = uint8(hT)
	*(*int64)(unsafe.Add(a, uint32(di)+uint32(_consts[27]))) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	hU = 0
	dj = *(*int32)(unsafe.Add(a, _consts[15]))
	if dj == hU {
		goto L
	}
	if uint32(ak) < uint32(dj) {
		goto aY
	}
	hV = *(*int32)(unsafe.Add(a, _consts[16]))
	dk = int32(uint32(ak) >> 5)
	dl = hV + dk&134217472 + dk&224
	mJ = *(*int64)(unsafe.Add(a, uint32(dl)))
	mK = *(*int64)(unsafe.Add(a, uint32(dl)+16))
	if mJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(ak)>>4)))%64))&(mK^-1) == 0 {
		goto L
	}
aY:
	hW = *(*int32)(unsafe.Add(a, _consts[17]))
	hX = 1
	*(*uint8)(unsafe.Add(a, uint32(hW+int32(uint32(ak)>>9)))) = uint8(hX)
L:
	e5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e5
	e6 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e6
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	hY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	mL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	mO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mN
	mP = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e6
	Fn256(m, b+1712, hY, b+648, b+632, b+616, b+600)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	goto b
M:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(eU+-1) {
		goto aZ
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	d1 = float64(0)
	if base.F64_gt(d0, d1)|base.F64_lt(d0, d1) != 1 {
		goto e
	}
a0:
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	cW = d + hp
	hq = 1
	*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[22]))) = uint8(hq)
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[23]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 37
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(ag)
	cX = d + ag
	hr = 7
	*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[26]))) = uint8(hr)
	*(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[27]))) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	hs = 0
	cY = *(*int32)(unsafe.Add(a, _consts[15]))
	if cY == hs {
		goto N
	}
	if uint32(ag) < uint32(cY) {
		goto a1
	}
	ht = *(*int32)(unsafe.Add(a, _consts[16]))
	cZ = int32(uint32(ag) >> 5)
	c0 = ht + cZ&134217472 + cZ&224
	mj = *(*int64)(unsafe.Add(a, uint32(c0)))
	mk = *(*int64)(unsafe.Add(a, uint32(c0)+16))
	if mj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(ag)>>4)))%64))&(mk^-1) == 0 {
		goto N
	}
a1:
	hu = *(*int32)(unsafe.Add(a, _consts[17]))
	hv = 1
	*(*uint8)(unsafe.Add(a, uint32(hu+int32(uint32(ag)>>9)))) = uint8(hv)
N:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mm
	Fn2643(m, b+1808, b+760, 87808, 1463912)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a3
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eW
	eX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eX
	eY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	jI = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a3
	ay = b + 744
	ah = b + 728
	hx = m.G0
	N = hx - 32
	m.G0 = N
	eZ = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if eZ != 1 {
		goto a2
	}
	mn = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	jJ = *(*float64)(unsafe.Add(a, uint32(ay)))
	jK = *(*float64)(unsafe.Add(a, uint32(ah)))
	aX = base.B2i32(mn == 1) & base.F64_eq(jJ, jK)
r:
	m.G0 = N + 32
	if aX != 0 {
		goto a3
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(ai)
	c3 = d + ai
	*(*float64)(unsafe.Add(a, uint32(c3)+uint32(_consts[24]))) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 37
	*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[25]))) = uint8(a3)
	if uint32(base.I32_wrap_i64(a3)) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	hz = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[15]))
	if c4 == hz {
		goto O
	}
	if uint32(ai) < uint32(c4) {
		goto a4
	}
	hA = *(*int32)(unsafe.Add(a, _consts[16]))
	c5 = int32(uint32(ai) >> 5)
	c6 = hA + c5&134217472 + c5&224
	ms = *(*int64)(unsafe.Add(a, uint32(c6)))
	mt = *(*int64)(unsafe.Add(a, uint32(c6)+16))
	if ms&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(ai)>>4)))%64))&(mt^-1) == 0 {
		goto O
	}
a4:
	hB = *(*int32)(unsafe.Add(a, _consts[17]))
	hC = 1
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(ai)>>9)))) = uint8(hC)
O:
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	me = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = mf
	Fn2643(m, b+1840, b+808, 87856, 1463768)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eT
	Fn2643(m, b+1824, b+792, 107224, 1463840)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = mg
	jH = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = jH
	goto M
ap:
	fV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[28]))
	bX = bW + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = bX
	fW = *(*int32)(unsafe.Add(a, _consts[33]))
	if bW < fW {
		b1 = bX
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	fX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[28]))
	a8 = *(*int32)(unsafe.Add(a, _consts[33]))
	if bY <= a8 {
		bZ = a8
		goto a6
	}
	a9 = a8
a7:
	if a9 != 0 {
		goto a8
	}
	an = 8
a9:
	if an < bY {
		a9 = an
		goto a7
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = an
	bZ = an
a6:
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[34]))
	b0 = Fn931(m, fZ, bZ*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = b0
	if b0 != 0 {
		goto ba
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	f1 = *(*int32)(unsafe.Add(a, _consts[34]))
	b2 = f1 + b1*164 + -164
	b3 = b + 1436
	if b3 == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	a7 = 1
	bV = 0
	goto E
ba:
	f0 = *(*int32)(unsafe.Add(a, _consts[28]))
	b1 = f0
	goto P
a8:
	an = a9 << 1
	goto a9
bb:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto a5
bc:
	a7 = 0
	goto E
av:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = dT
	hl = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[22]))) = uint8(hl)
	*(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[23]))) = 4619567317775286272
	goto d
aq:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = hi + -1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	hj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	ma = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mb
	mc = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mc
	md = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = md
	Fn252(m, b+1488, hj, b+1208, b+1192)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto bc
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	cO = 72
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(cP<<1)+uint32(_consts[10]))))
	ba = cP * 12
	aV = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[11])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[12])))
	if uint32(g7) <= uint32(aV) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[11]))) = aV + cQ
	g8 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(g8+int32(uint32(aV)>>4)))) = uint8(cO)
	ax = aV
be:
	aW = d + ax
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ax + 16
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 2
	eH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eH
	eI = 4646835206144131072
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eI
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eI
	cR = b + 456
	z = *(*float64)(unsafe.Add(a, uint32(cR)))
	eJ = *(*int64)(unsafe.Add(a, uint32(cR)+8))
	eK = eJ + -1
	if 3 < uint64(eK) {
		goto t
	}
	switch base.I32_wrap_i64(eK) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto bf
	}
	eL = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(eL) {
		goto bg
	}
	eM = eL
bh:
	a2 = eM
Q:
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[14]))
	cV = hd + ax
	*(*int32)(unsafe.Add(a, uint32(cV))) = 1
	if a2 == 0 {
		goto bi
	}
	eO = a2
bj:
	*(*int64)(unsafe.Add(a, uint32(cV+hc)+16)) = eO
	*(*int32)(unsafe.Add(a, uint32(aW))) = 1
	eP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eP
	eQ = 4646835206144131072
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eQ
	eR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eP
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eR
	Fn798(m, b+2336, b+440, b+424, b+408, b+392)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	Fn1015(m, b+1568, b+376, b+360, b+344, b+328)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l9
	Fn2530(m, b+312)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto I
aD:
	gY = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = d + gY
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[22]))) = uint8(gZ)
	eE = 0
	*(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[23]))) = eE
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(af)
	cK = d + af
	g0 = 7
	*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[26]))) = uint8(g0)
	*(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[27]))) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	g1 = 0
	cL = *(*int32)(unsafe.Add(a, _consts[15]))
	if cL == g1 {
		goto R
	}
	if uint32(af) < uint32(cL) {
		goto bk
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[16]))
	cM = int32(uint32(af) >> 5)
	cN = g2 + cM&134217472 + cM&224
	lT = *(*int64)(unsafe.Add(a, uint32(cN)))
	lU = *(*int64)(unsafe.Add(a, uint32(cN)+16))
	if lT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(af)>>4)))%64))&(lU^-1) == 0 {
		goto R
	}
bk:
	g3 = *(*int32)(unsafe.Add(a, _consts[17]))
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(g3+int32(uint32(af)>>9)))) = uint8(g4)
R:
	eF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eF
	eG = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	g5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	lV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lX
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eG
	Fn256(m, b+1680, g5, b+552, b+536, b+520, b+504)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto b
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 7
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(cy)
	cz = d + cy
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[25]))))
	jq = *(*float64)(unsafe.Add(a, uint32(cz)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eu
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = lr
	Fn2643(m, b+1920, b+968, 87784, 1463624)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ev
	jr = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = jr
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bp
	ew = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ev
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bp
	au = b + 952
	ac = b + 936
	gO = m.G0
	J = gO - 32
	m.G0 = J
	ex = *(*int64)(unsafe.Add(a, uint32(au)+8))
	if ex != bp {
		goto bl
	}
	lt = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	js = *(*float64)(unsafe.Add(a, uint32(au)))
	jt = *(*float64)(unsafe.Add(a, uint32(ac)))
	aS = base.B2i32(lt == 1) & base.F64_eq(js, jt)
u:
	m.G0 = J + 32
	if aS != 0 {
		goto bm
	}
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bq
	ey = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bq
	av = b + 904
	ad = b + 888
	gQ = m.G0
	K = gQ - 32
	m.G0 = K
	ez = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if ez != bq {
		goto bn
	}
	lA = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	jw = *(*float64)(unsafe.Add(a, uint32(av)))
	jx = *(*float64)(unsafe.Add(a, uint32(ad)))
	aT = base.B2i32(lA == 1) & base.F64_eq(jw, jx)
v:
	m.G0 = K + 32
	if aT != 0 {
		goto w
	}
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = br
	eA = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = br
	aw = b + 872
	ae = b + 856
	gS = m.G0
	L = gS - 32
	m.G0 = L
	eB = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if eB != br {
		goto bo
	}
	lH = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	jA = *(*float64)(unsafe.Add(a, uint32(aw)))
	jB = *(*float64)(unsafe.Add(a, uint32(ae)))
	aU = base.B2i32(lH == 1) & base.F64_eq(jA, jB)
x:
	m.G0 = L + 32
	if aU != 0 {
		goto w
	}
	goto e
az:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lk
	Fn80(m, b+4472, b+1112)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if 1 < uint64(es+-1) {
		goto bp
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	dX = float64(0)
	if base.F64_gt(dW, dX)|base.F64_lt(dW, dX) == 1 {
		goto S
	}
	goto q
ax:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(cr)
	cs = d + cr
	gB = 1
	*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[22]))) = uint8(gB)
	*(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[23]))) = 4617315517961601024
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lc
	Fn80(m, b+4456, b+296)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if 1 < uint64(eq+-1) {
		goto bq
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	dV = float64(0)
	if base.F64_gt(dU, dV)|base.F64_lt(dU, dV) == 1 {
		goto T
	}
	goto p
au:
	gh = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[22]))) = uint8(gh)
	en = 0
	*(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[23]))) = en
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(aa)
	ci = d + aa
	gi = 7
	*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[26]))) = uint8(gi)
	*(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[27]))) = en
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	gj = 0
	cj = *(*int32)(unsafe.Add(a, _consts[15]))
	if cj == gj {
		goto U
	}
	if uint32(aa) < uint32(cj) {
		goto br
	}
	gk = *(*int32)(unsafe.Add(a, _consts[16]))
	ck = int32(uint32(aa) >> 5)
	cl = gk + ck&134217472 + ck&224
	k3 = *(*int64)(unsafe.Add(a, uint32(cl)))
	k4 = *(*int64)(unsafe.Add(a, uint32(cl)+16))
	if k3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(aa)>>4)))%64))&(k4^-1) == 0 {
		goto U
	}
br:
	gl = *(*int32)(unsafe.Add(a, _consts[17]))
	gm = 1
	*(*uint8)(unsafe.Add(a, uint32(gl+int32(uint32(aa)>>9)))) = uint8(gm)
U:
	eo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eo
	ep = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ep
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	gn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	k5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k7
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ep
	Fn256(m, b+1984, gn, b+120, b+104, b+88, b+72)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto b
aw:
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b7 = base.I32_wrap_i64(ee)
	if b7&-129 != 67 {
		goto bs
	}
	if b6&-129 == 67 {
		kx = *(*int64)(unsafe.Add(a, uint32(ao)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+24)) = kx
		ky = *(*int64)(unsafe.Add(a, uint32(ao)))
		*(*int64)(unsafe.Add(a, uint32(E)+16)) = ky
		kz = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(E))) = kz
		kA = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = kA
		f5 = Fn2625(m, E+16, E)
		a = m.M
		aN = f5
		goto h
	}
bs:
	if b7 != b6 {
		aN = 0
		goto h
	}
	i8 = *(*float64)(unsafe.Add(a, uint32(ao)))
	i9 = *(*float64)(unsafe.Add(a, uint32(V)))
	aN = base.B2i32(base.I32_trunc_sat_f64_u(i8) == base.I32_trunc_sat_f64_u(i9))
	goto h
ay:
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	b9 = base.I32_wrap_i64(eg)
	if b9&-129 != 67 {
		goto bt
	}
	if b8&-129 == 67 {
		kE = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+24)) = kE
		kF = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(F)+16)) = kF
		kG = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(F))) = kG
		kH = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = kH
		f7 = Fn2625(m, F+16, F)
		a = m.M
		aO = f7
		goto i
	}
bt:
	if b9 != b8 {
		aO = 0
		goto i
	}
	jc = *(*float64)(unsafe.Add(a, uint32(ap)))
	jd = *(*float64)(unsafe.Add(a, uint32(W)))
	aO = base.B2i32(base.I32_trunc_sat_f64_u(jc) == base.I32_trunc_sat_f64_u(jd))
	goto i
aA:
	ca = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cb = base.I32_wrap_i64(ei)
	if cb&-129 != 67 {
		goto bu
	}
	if ca&-129 == 67 {
		kL = *(*int64)(unsafe.Add(a, uint32(aq)+8))
		*(*int64)(unsafe.Add(a, uint32(G)+24)) = kL
		kM = *(*int64)(unsafe.Add(a, uint32(aq)))
		*(*int64)(unsafe.Add(a, uint32(G)+16)) = kM
		kN = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(G))) = kN
		kO = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = kO
		f9 = Fn2625(m, G+16, G)
		a = m.M
		aP = f9
		goto j
	}
bu:
	if cb != ca {
		aP = 0
		goto j
	}
	jg = *(*float64)(unsafe.Add(a, uint32(aq)))
	jh = *(*float64)(unsafe.Add(a, uint32(X)))
	aP = base.B2i32(base.I32_trunc_sat_f64_u(jg) == base.I32_trunc_sat_f64_u(jh))
	goto j
aC:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cd = base.I32_wrap_i64(ek)
	if cd&-129 != 67 {
		goto bv
	}
	if cc&-129 == 67 {
		kS = *(*int64)(unsafe.Add(a, uint32(ar)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+24)) = kS
		kT = *(*int64)(unsafe.Add(a, uint32(ar)))
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = kT
		kU = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(H))) = kU
		kV = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = kV
		gb = Fn2625(m, H+16, H)
		a = m.M
		aQ = gb
		goto k
	}
bv:
	if cd != cc {
		aQ = 0
		goto k
	}
	jk = *(*float64)(unsafe.Add(a, uint32(ar)))
	jl = *(*float64)(unsafe.Add(a, uint32(Y)))
	aQ = base.B2i32(base.I32_trunc_sat_f64_u(jk) == base.I32_trunc_sat_f64_u(jl))
	goto k
aE:
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cf = base.I32_wrap_i64(em)
	if cf&-129 != 67 {
		goto bw
	}
	if ce&-129 == 67 {
		kZ = *(*int64)(unsafe.Add(a, uint32(as)+8))
		*(*int64)(unsafe.Add(a, uint32(I)+24)) = kZ
		k0 = *(*int64)(unsafe.Add(a, uint32(as)))
		*(*int64)(unsafe.Add(a, uint32(I)+16)) = k0
		k1 = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(I))) = k1
		k2 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = k2
		gd = Fn2625(m, I+16, I)
		a = m.M
		aR = gd
		goto l
	}
bw:
	if cf != ce {
		aR = 0
		goto l
	}
	jo = *(*float64)(unsafe.Add(a, uint32(as)))
	jp = *(*float64)(unsafe.Add(a, uint32(Z)))
	aR = base.B2i32(base.I32_trunc_sat_f64_u(jo) == base.I32_trunc_sat_f64_u(jp))
	goto l
T:
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = d + gs
	gt = 1
	*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[22]))) = uint8(gt)
	er = 0
	*(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[23]))) = er
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(ab)
	cn = d + ab
	gu = 7
	*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[26]))) = uint8(gu)
	*(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[27]))) = er
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	gv = 0
	co = *(*int32)(unsafe.Add(a, _consts[15]))
	if co == gv {
		goto V
	}
	if uint32(ab) < uint32(co) {
		goto bx
	}
	gw = *(*int32)(unsafe.Add(a, _consts[16]))
	cp = int32(uint32(ab) >> 5)
	cq = gw + cp&134217472 + cp&224
	lf = *(*int64)(unsafe.Add(a, uint32(cq)))
	lg = *(*int64)(unsafe.Add(a, uint32(cq)+16))
	if lf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(ab)>>4)))%64))&(lg^-1) == 0 {
		goto V
	}
bx:
	gx = *(*int32)(unsafe.Add(a, _consts[17]))
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(gx+int32(uint32(ab)>>9)))) = uint8(gy)
V:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	lh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = li
	Fn253(m, b+1968, gz, b+264)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto b
bq:
	if eq == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = le
	gr = Fn2518(m, b+280)
	a = m.M
	if gr == 0 {
		goto p
	}
	goto T
S:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = d + gE
	gF = 1
	*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[22]))) = uint8(gF)
	et = 0
	*(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[23]))) = et
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = d + at
	gG = 7
	*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[26]))) = uint8(gG)
	*(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[27]))) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	gH = 0
	cv = *(*int32)(unsafe.Add(a, _consts[15]))
	if cv == gH {
		goto W
	}
	if uint32(at) < uint32(cv) {
		goto by
	}
	gI = *(*int32)(unsafe.Add(a, _consts[16]))
	cw = int32(uint32(at) >> 5)
	cx = gI + cw&134217472 + cw&224
	ln = *(*int64)(unsafe.Add(a, uint32(cx)))
	lo = *(*int64)(unsafe.Add(a, uint32(cx)+16))
	if ln&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(at)>>4)))%64))&(lo^-1) == 0 {
		goto W
	}
by:
	gJ = *(*int32)(unsafe.Add(a, _consts[17]))
	gK = 1
	*(*uint8)(unsafe.Add(a, uint32(gJ+int32(uint32(at)>>9)))) = uint8(gK)
W:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	gL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	lp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lq
	Fn253(m, b+2336, gL, b+1080)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto b
bp:
	if es == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lm
	gD = Fn2518(m, b+1096)
	a = m.M
	if gD == 0 {
		goto q
	}
	goto S
bl:
	cA = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cB = base.I32_wrap_i64(ex)
	if cB&-129 != 67 {
		goto bz
	}
	if cA&-129 == 67 {
		lu = *(*int64)(unsafe.Add(a, uint32(au)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+24)) = lu
		lv = *(*int64)(unsafe.Add(a, uint32(au)))
		*(*int64)(unsafe.Add(a, uint32(J)+16)) = lv
		lw = *(*int64)(unsafe.Add(a, uint32(ac)))
		*(*int64)(unsafe.Add(a, uint32(J))) = lw
		lx = *(*int64)(unsafe.Add(a, uint32(ac)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = lx
		gP = Fn2625(m, J+16, J)
		a = m.M
		aS = gP
		goto u
	}
bz:
	if cB != cA {
		aS = 0
		goto u
	}
	ju = *(*float64)(unsafe.Add(a, uint32(au)))
	jv = *(*float64)(unsafe.Add(a, uint32(ac)))
	aS = base.B2i32(base.I32_trunc_sat_f64_u(ju) == base.I32_trunc_sat_f64_u(jv))
	goto u
w:
	gV = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = d + gV
	lO = int64(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = lO
	jG = *(*float64)(unsafe.Add(a, uint32(cI)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = jG
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(eD+-1) {
		goto bA
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	dZ = float64(0)
	if base.F64_gt(dY, dZ)|base.F64_lt(dY, dZ) == 1 {
		goto X
	}
	goto s
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(cG)
	cH = d + cG
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[25]))))
	jE = *(*float64)(unsafe.Add(a, uint32(cH)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eC
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = lM
	Fn2643(m, b+1856, b+920, 87936, 1463696)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = lN
	jF = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = jF
	goto w
bn:
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cD = base.I32_wrap_i64(ez)
	if cD&-129 != 67 {
		goto bB
	}
	if cC&-129 == 67 {
		lB = *(*int64)(unsafe.Add(a, uint32(av)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+24)) = lB
		lC = *(*int64)(unsafe.Add(a, uint32(av)))
		*(*int64)(unsafe.Add(a, uint32(K)+16)) = lC
		lD = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(K))) = lD
		lE = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = lE
		gR = Fn2625(m, K+16, K)
		a = m.M
		aT = gR
		goto v
	}
bB:
	if cD != cC {
		aT = 0
		goto v
	}
	jy = *(*float64)(unsafe.Add(a, uint32(av)))
	jz = *(*float64)(unsafe.Add(a, uint32(ad)))
	aT = base.B2i32(base.I32_trunc_sat_f64_u(jy) == base.I32_trunc_sat_f64_u(jz))
	goto v
bo:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cF = base.I32_wrap_i64(eB)
	if cF&-129 != 67 {
		goto bC
	}
	if cE&-129 == 67 {
		lI = *(*int64)(unsafe.Add(a, uint32(aw)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+24)) = lI
		lJ = *(*int64)(unsafe.Add(a, uint32(aw)))
		*(*int64)(unsafe.Add(a, uint32(L)+16)) = lJ
		lK = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(L))) = lK
		lL = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = lL
		gT = Fn2625(m, L+16, L)
		a = m.M
		aU = gT
		goto x
	}
bC:
	if cF != cE {
		aU = 0
		goto x
	}
	jC = *(*float64)(unsafe.Add(a, uint32(aw)))
	jD = *(*float64)(unsafe.Add(a, uint32(ae)))
	aU = base.B2i32(base.I32_trunc_sat_f64_u(jC) == base.I32_trunc_sat_f64_u(jD))
	goto x
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lS
	Fn85(m, b+2272, b+824)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto M
bA:
	if eD == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = lQ
	gW = Fn2518(m, b+840)
	a = m.M
	if gW == 0 {
		goto s
	}
	goto X
bd:
	g9 = Fn2534(m, cQ, cO)
	a = m.M
	ax = g9
	goto be
t:
	a2 = eJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto Q
bf:
	if base.F64_ge(z, float64(0)) == 0 {
		goto bD
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto t
	}
bD:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	cU = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
bE:
	a2 = base.I64_extend_i32_u(cU) | -2212217395085312
	goto Q
bg:
	eM = 9221120237041090560
	goto bh
Y:
	ha = 0
	cS = Fn2512(m, ha, 4)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, _consts[14]))
	bb = cS + hb
	eN = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(bb))) = base.F64_lt(z, float64(0))
	if uint64(eN) < 4294967296 {
		goto bF
	}
	cT = 2
bG:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = cT
	cU = cS
	goto bE
bF:
	cT = 1
	goto bG
bi:
	eO = -2243003720663040
	goto bj
aZ:
	if eU == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = mi
	ho = Fn2518(m, b+776)
	a = m.M
	if ho == 0 {
		goto e
	}
	goto a0
a2:
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c2 = base.I32_wrap_i64(eZ)
	if c2&-129 != 67 {
		goto bH
	}
	if c1&-129 == 67 {
		mo = *(*int64)(unsafe.Add(a, uint32(ay)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+24)) = mo
		mp = *(*int64)(unsafe.Add(a, uint32(ay)))
		*(*int64)(unsafe.Add(a, uint32(N)+16)) = mp
		mq = *(*int64)(unsafe.Add(a, uint32(ah)))
		*(*int64)(unsafe.Add(a, uint32(N))) = mq
		mr = *(*int64)(unsafe.Add(a, uint32(ah)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = mr
		hy = Fn2625(m, N+16, N)
		a = m.M
		aX = hy
		goto r
	}
bH:
	if c2 != c1 {
		aX = 0
		goto r
	}
	jL = *(*float64)(unsafe.Add(a, uint32(ay)))
	jM = *(*float64)(unsafe.Add(a, uint32(ah)))
	aX = base.B2i32(base.I32_trunc_sat_f64_u(jL) == base.I32_trunc_sat_f64_u(jM))
	goto r
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	mu = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mv
	Fn2643(m, b+1776, b+712, 4488, 1463984)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a4
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = e0
	e1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e1
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	jN = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a4
	az = b + 696
	aj = b + 680
	hE = m.G0
	O = hE - 32
	m.G0 = O
	e3 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if e3 != 1 {
		goto bI
	}
	mw = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	jO = *(*float64)(unsafe.Add(a, uint32(az)))
	jP = *(*float64)(unsafe.Add(a, uint32(aj)))
	aY = base.B2i32(mw == 1) & base.F64_eq(jO, jP)
y:
	m.G0 = O + 32
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY != 0 {
		goto bJ
	}
	c9 = d + x
	*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[25]))) = uint8(a4)
	*(*float64)(unsafe.Add(a, uint32(c9)+uint32(_consts[24]))) = jN
	if uint32(base.I32_wrap_i64(a4)) < 3 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	hG = 0
	da = *(*int32)(unsafe.Add(a, _consts[15]))
	if da == hG {
		goto z
	}
	if uint32(x) < uint32(da) {
		goto bK
	}
	hH = *(*int32)(unsafe.Add(a, _consts[16]))
	db = int32(uint32(x) >> 5)
	dc = hH + db&134217472 + db&224
	mB = *(*int64)(unsafe.Add(a, uint32(dc)))
	mC = *(*int64)(unsafe.Add(a, uint32(dc)+16))
	if mB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(x)>>4)))%64))&(mC^-1) == 0 {
		goto z
	}
bK:
	hI = *(*int32)(unsafe.Add(a, _consts[17]))
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(hI+int32(uint32(x)>>9)))) = uint8(hJ)
z:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	mD = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mE
	Fn254(m, b+1744, hK, b+664)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = mG
	goto b
bI:
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	c8 = base.I32_wrap_i64(e3)
	if c8&-129 != 67 {
		goto bL
	}
	if c7&-129 == 67 {
		mx = *(*int64)(unsafe.Add(a, uint32(az)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+24)) = mx
		my = *(*int64)(unsafe.Add(a, uint32(az)))
		*(*int64)(unsafe.Add(a, uint32(O)+16)) = my
		mz = *(*int64)(unsafe.Add(a, uint32(aj)))
		*(*int64)(unsafe.Add(a, uint32(O))) = mz
		mA = *(*int64)(unsafe.Add(a, uint32(aj)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = mA
		hF = Fn2625(m, O+16, O)
		a = m.M
		aY = hF
		goto y
	}
bL:
	if c8 != c7 {
		aY = 0
		goto y
	}
	jQ = *(*float64)(unsafe.Add(a, uint32(az)))
	jR = *(*float64)(unsafe.Add(a, uint32(aj)))
	aY = base.B2i32(base.I32_trunc_sat_f64_u(jQ) == base.I32_trunc_sat_f64_u(jR))
	goto y
bJ:
	dd = d + x
	hM = 7
	*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[25]))) = uint8(hM)
	*(*int64)(unsafe.Add(a, uint32(dd)+uint32(_consts[24]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	hN = 0
	de = *(*int32)(unsafe.Add(a, _consts[15]))
	if de == hN {
		goto Z
	}
	if uint32(x) < uint32(de) {
		goto bM
	}
	hO = *(*int32)(unsafe.Add(a, _consts[16]))
	df = int32(uint32(x) >> 5)
	dg = hO + df&134217472 + df&224
	mH = *(*int64)(unsafe.Add(a, uint32(dg)))
	mI = *(*int64)(unsafe.Add(a, uint32(dg)+16))
	if mH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(x)>>4)))%64))&(mI^-1) == 0 {
		goto Z
	}
bM:
	hP = *(*int32)(unsafe.Add(a, _consts[17]))
	hQ = 1
	*(*uint8)(unsafe.Add(a, uint32(hP+int32(uint32(x)>>9)))) = uint8(hQ)
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = m6
	Fn2643(m, b+1952, b+248, 31232, 1480976)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fb
	jS = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = jS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fb
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nd
	Fn1720(m, b+2336, b+232, b+216, b+200, b+184)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	ni = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nl
	Fn1562(m, b+1472, b+56, 67832, b+40, 1464488, 1)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = nn
	iw = *(*int32)(unsafe.Add(a, uint32(c)))
	dA = d + iw
	fd = int64(*(*uint8)(unsafe.Add(a, uint32(dA)+2752)))
	*(*int64)(unsafe.Add(a, uint32(f))) = fd
	jU = *(*float64)(unsafe.Add(a, uint32(dA)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = jU
	if fd != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	Fn2532(m, 42, 67560)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	goto I
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	no = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nr
	Fn1562(m, b+1456, b+24, 67840, b+8, 1464560, 1)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = nt
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	dB = d + aB
	*(*uint8)(unsafe.Add(a, uint32(dB)+2544)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(dB)+2536)) = i
	if uint32(g&255) < 3 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	iz = 0
	dC = *(*int32)(unsafe.Add(a, _consts[15]))
	if dC == iz {
		goto A
	}
	if uint32(aB) < uint32(dC) {
		goto bO
	}
	iA = *(*int32)(unsafe.Add(a, _consts[16]))
	dD = int32(uint32(aB) >> 5)
	dE = iA + dD&134217472 + dD&224
	nu = *(*int64)(unsafe.Add(a, uint32(dE)))
	nv = *(*int64)(unsafe.Add(a, uint32(dE)+16))
	if nu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(aB)>>4)))%64))&(nv^-1) == 0 {
		goto A
	}
bO:
	iB = *(*int32)(unsafe.Add(a, _consts[17]))
	iC = 1
	*(*uint8)(unsafe.Add(a, uint32(iB+int32(uint32(aB)>>9)))) = uint8(iC)
A:
	fe = 1
	d3 = float64(0)
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = d + aC
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[25]))))
	if iD != 7 {
		bs = fe
		bi = d3
		goto m
	}
	jV = *(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(jV) != 0 {
		bs = fe
		bi = d3
		goto m
	}
	iE = 7
	*(*uint8)(unsafe.Add(a, uint32(a0)+2400)) = uint8(iE)
	*(*int64)(unsafe.Add(a, uint32(a0)+2392)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	iF = 0
	dF = *(*int32)(unsafe.Add(a, _consts[15]))
	if dF == iF {
		goto aa
	}
	if uint32(aC) < uint32(dF) {
		goto bP
	}
	iG = *(*int32)(unsafe.Add(a, _consts[16]))
	dG = int32(uint32(aC) >> 5)
	dH = iG + dG&134217472 + dG&224
	nw = *(*int64)(unsafe.Add(a, uint32(dH)))
	nx = *(*int64)(unsafe.Add(a, uint32(dH)+16))
	if nw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(aC)>>4)))%64))&(nx^-1) == 0 {
		goto aa
	}
bP:
	iH = *(*int32)(unsafe.Add(a, _consts[17]))
	iI = 1
	*(*uint8)(unsafe.Add(a, uint32(iH+int32(uint32(aC)>>9)))) = uint8(iI)
aa:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)))
	dI = d + iJ
	iK = 1
	*(*uint8)(unsafe.Add(a, uint32(dI)+2592)) = uint8(iK)
	*(*int64)(unsafe.Add(a, uint32(dI)+2584)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uint8(g)
	iL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	Fn431(m, b+1440, iL)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto aJ
aK:
	dJ = int32(ny)
	m.G0 = b
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = b + 1436
	dM = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if dM == 0 {
		goto ab
	}
	if dL == 0 {
		goto ab
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if iO == dL {
		goto bQ
	}
	bd = 0
bR:
	if bd != 0 {
		iP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		iQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		iR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		jW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		iS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))))
		iT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		iU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		iV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		bt = bd
		B = iU
		Q = iV
		al = iT
		am = iS
		aD = jW
		aF = iR
		aG = iQ
		aH = iP
		bu = dK
		goto ac
	}
	Fn21(m, bc, dK)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	bd = dM
	goto bR
}
func Fn100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, dE, b, am, bW, s, t, x, w, B, ae, af, an, ao, aR, aS int32
	var aT, aU, aV, bi, bj, bk, bl, bm, bv, dF, dG, dH, ag, u, ap, aq int32
	var dI, dJ, bw, bx, by, dK, aW, aX, aY, aZ, a0, dL, bn, bo, dM, bz int32
	var bA, dN, dO, bX, bY, dP, dQ, bZ, bB, bC, a1, b0, dR, dS, b1, dT int32
	var b2, dU, b3, b4, k, l, n, o, e, g, h, i, j, p, q, c int32
	var r, f, b5, b6, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, b7, d5 int32
	var b8, b9, d6, d7, d8, d9, ea, ca, eb, cb, cc, ec, ed, ee, ef, cd int32
	var eg, ce, cf, eh, ei, ej, ek, bD, y, cg, ch, ci, cj, bE, bp, el int32
	var em, en, a2, bq, ck, eo, cl, ep, bF, cm, cn, eq, er, co, es, et int32
	var eu, br, ev, bG, cp, C, D, ew, ex, ey, ez, eA, cq, eB, cr, cs int32
	var eC, eD, eE, bH, F, G, eF, eG, ct, ar, eH, eI, z, cu, bI, eJ int32
	var eK, eL, cv, eM, eN, cw, cx, eO, eP, cy, bJ, bK, a3, cz, eQ, eR int32
	var cA, eS, cB, eT, cC, cD, as, at, au, a4, a5, a6, a7, a8, a9, av int32
	var ba, bb, bc, bd, be, bf, ah, bg, bh, cE, eU, eV, eW, eX, eY, eZ int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, e0, e1, Q, R, S, T, U, I, J, K, L, N, V int32
	var W, X, Y, Z, aa, ab, ac, O, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var bL, bM, bN, fa, cF, cG, bO, cH, cI, fb, bP, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var bs, ai, fw, fx, fy, fz, fA, fB, fC, d, fD, fE, fF, cJ, fG, fH float64
	var cK, fI, aj, cL, bQ, cM, P, bR, fJ, ak, cN, bS, cO, cP, bT, cQ float64
	var fK, fL, fM, cR, cS, aP, fN, fO, aQ, fP, H, fQ, fR, fS, fT float64
	var v, cT, cU, fU, fV, fW, fX, fY, fZ, cV, f0, f1, f2, cW, f3, cX int64
	var cY, cZ, f4, c0, c1, c2, f5, f6, f7, f8, f9, c3, c4, ga, gb, gc int64
	var gd, ge, gf, c5, c6, c7, gg, gh, gi, gj, c8, gk, gl, gm, gn, c9 int64
	var gp, gq, gr, gs, da, gt, gu, db, dc, dd, de, df, dg, dh, bt, di int64
	var dj, dk, dl, ad, gv, dm, dn, E, gw, gx, gy, gz, do, gA, gB, gC int64
	var gD, gE, gF, dp, dq, gG, gH, gI, gJ, gK, gL, gM, gN, dr, bu, ds int64
	var gO, gP, dt, gQ, du, gR, gS, gT, dv, al, dw, dx, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, bU, bV, dy, g2, g3, g4, g5, g6, dz, dA, g7, g8 int64
	var g9, ha, hb, hc, dB, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, dC int64
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, dD, hw, hx int64
	_, _, _, _, _, _, _, _, _ = dQ, dR, dX, eN, eP, eQ, eW, eY, e0
	A = 0
	dE = m.G0
	b = dE - 3744
	m.G0 = b
	am = b + 1560
	bW = -1
	s = A
	t = A
	x = A
	w = A
	B = A
	ae = A
	af = A
	an = A
	ao = A
	aR = A
	aS = A
	aT = A
	aU = A
	aV = A
	bi = A
	bj = A
	bk = A
	bl = A
	bm = A
	bs = float64(0)
	bv = A
y:
	switch bW + -1 {
	case 0:
		k = ae
		l = af
		n = an
		o = ao
		e = aR
		g = aS
		h = aT
		i = aU
		j = aV
		p = bi
		q = bj
		c = bk
		r = bl
		f = bm
		d = bs
		b5 = bv
		goto h
	case 1:
		as = s
		at = t
		au = x
		a4 = w
		a5 = B
		a6 = ae
		a7 = af
		a8 = an
		a9 = ao
		av = aR
		ba = aS
		bb = aT
		bc = aU
		bd = aV
		be = bi
		bf = bj
		ah = bk
		bg = bl
		bh = bm
		aP = bs
		cE = bv
		goto i
	default:
	}
	if 33030144 <= uint32(b+1568) {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dF-(b+1568)) < 131073 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = bs
	Fn935(m, b+1568)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
j:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = v
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = v
	ag = *(*int32)(unsafe.Add(a, _consts[14]))
	u = ag + l1
	ap = u + 4704
	aq = u + 4696
	ai = base.F64_convert_i32_u(l1)
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[41]))))
	if dI != 1 {
		goto z
	}
	fw = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
	if base.F64_eq(fw, float64(5)) != 0 {
		goto A
	}
z:
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dJ == 0 {
		goto B
	}
	cT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cT
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fV
	bw = b + 24
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if bx < 6 {
		goto k
	}
	if bx&2147483519 == 67 {
		goto k
	}
	fx = *(*float64)(unsafe.Add(a, uint32(bw)))
	if base.B2i32(bx != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fx) != 0) != 0 {
		by = bw
		goto C
	}
k:
	by = b + 8
C:
	fW = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fX
d:
	m.G0 = b + 3744
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hx
	goto d
E:
	if dC == 0 {
		goto F
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hv
	goto d
a:
	fa = int32(m.ExcTag)
	ht = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fa == 0 {
		goto G
	}
	m.ExcPending = 1
H:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(O))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = H
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*int64)(unsafe.Add(a, uint32(N))) = dA
	fQ = *(*float64)(unsafe.Add(a, uint32(J)))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fQ
	if dA != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = H
	Fn2532(m, 42, 67560)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto b
c:
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = e1 + -1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 4607182418800017408
	dz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dz
	fP = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = 2
	Q = aw
	R = ax
	S = ay
	T = az
	U = aA
	I = aB
	J = aC
	K = aD
	L = aE
	N = aF
	V = aG
	W = aH
	X = aI
	Y = aJ
	Z = aK
	aa = aL
	ab = aM
	ac = aN
	O = aO
	H = aQ
	goto l
i:
	if cE != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(av))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = aP
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*int64)(unsafe.Add(a, uint32(au))) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = as
	fN = *(*float64)(unsafe.Add(a, uint32(as)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = aP
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g1
	Fn2643(m, b+904, b+248, 99856, 1261016)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bU
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dy
	fO = *(*float64)(unsafe.Add(a, uint32(ah)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+1336)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bV
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dy
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g6
	Fn1720(m, b+888, b+232, b+216, b+200, b+184)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = eX + -1
	aw = as
	ax = at
	ay = au
	az = a4
	aA = a5
	aB = a6
	aC = a7
	aD = a8
	aE = a9
	aF = av
	aG = ba
	aH = bb
	aI = bc
	aJ = bd
	aK = be
	aL = bf
	aM = ah
	aN = bg
	aO = bh
	aQ = aP
	goto c
h:
	if b5 != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = d
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(b6) & 255
	fD = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 4629700416936869888
	c2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c2
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if f5 != c2 {
		goto L
	}
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_lt(fE, float64(32)) != 0 {
		goto m
	}
M:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gb
N:
	if b6&255 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	Fn2532(m, 42, 67560)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto b
A:
	fY = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[43]))))
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[43]))) = uint8(dK)
	fy = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[44]))) = 0
	fZ = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1632)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fZ
	fz = *(*float64)(unsafe.Add(a, uint32(u)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fY
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = fy
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cV
	fA = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = ao
	aW = b + 1496
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = aW
	aX = u + 4496
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = aX
	aY = u + 4488
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = aY
	aZ = u + 1632
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = aZ
	a0 = u + 1624
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cV
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f0
	Fn79(m, b+1304, b+792)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = ai
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(u)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cW
	fB = *(*float64)(unsafe.Add(a, uint32(u)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = af
	bn = u + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = bn
	bo = u + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cW
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f3
	Fn2643(m, b+1288, b+776, 67848, 1245752)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cX
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(u)+672)))
	fC = *(*float64)(unsafe.Add(a, uint32(u)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	bz = u + 672
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = bz
	bA = u + 664
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cZ
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f4
	Fn2643(m, b+1272, b+760, 72416, 1245824)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = 0
	bX = *(*int32)(unsafe.Add(a, _consts[28]))
	bY = bX + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = bY
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = dO
	dP = *(*int32)(unsafe.Add(a, _consts[33]))
	if bX < dP {
		b2 = bY
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = ai
	dQ = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[28]))
	bB = *(*int32)(unsafe.Add(a, _consts[33]))
	if bZ <= bB {
		b0 = bB
		goto P
	}
	bC = bB
Q:
	if bC != 0 {
		goto R
	}
	a1 = 8
S:
	if a1 < bZ {
		bC = a1
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = a1
	b0 = a1
P:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[34]))
	b1 = Fn931(m, dS, b0*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = b1
	if b1 != 0 {
		goto T
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
n:
	dU = *(*int32)(unsafe.Add(a, _consts[34]))
	b3 = dU + b2*164 + -164
	b4 = b + 812
	if b4 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	k = bz
	l = bA
	n = bn
	o = bo
	e = aW
	g = aX
	h = aY
	i = aZ
	j = a0
	p = ap
	q = aq
	c = u
	r = ag
	f = am
	d = ai
	b5 = 0
	goto h
T:
	dT = *(*int32)(unsafe.Add(a, _consts[28]))
	b2 = dT
	goto n
R:
	a1 = bC << 1
	goto S
U:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = dY + -1
	c3 = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c3
	c4 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = 1
	Q = s
	R = t
	S = x
	T = w
	U = B
	I = k
	J = l
	K = n
	L = o
	N = e
	V = g
	W = h
	X = i
	Y = j
	Z = p
	aa = q
	ab = c
	ac = r
	O = f
	H = d
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 4629700416936869888
	goto N
L:
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f9
	dV = Fn2637(m, b+744, b+728)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV != 1 {
		goto M
	}
	goto m
O:
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gf
	Fn1562(m, b+1400, b+712, 72416, b+696, 1245896, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int64)(unsafe.Add(a, uint32(e))) = c5
	fF = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fF
	if c5 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	Fn2532(m, 42, 67560)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto b
V:
	c6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c6
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c6
	Fn1562(m, b+1256, b+680, 67848, b+664, 1245968, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gj
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+3624)) = cJ
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c8
	d3 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = uint8(d3)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	d4 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[15]))
	if b7 == d4 {
		goto o
	}
	if uint32(l1) < uint32(b7) {
		goto W
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[16]))
	b8 = int32(uint32(l1) >> 5)
	b9 = d5 + b8&134217472 + b8&224
	gk = *(*int64)(unsafe.Add(a, uint32(b9)))
	gl = *(*int64)(unsafe.Add(a, uint32(b9)+16))
	if gk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gl^-1) == 0 {
		goto o
	}
W:
	d6 = *(*int32)(unsafe.Add(a, _consts[17]))
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(l1)>>9)))) = uint8(d7)
o:
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gm
	fG = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1384)) = fG
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	fH = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+1368)) = fH
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gn
	d8 = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(d8)
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = d
	*(*int64)(unsafe.Add(a, uint32(j))) = c9
	d9 = 7
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	ea = 0
	ca = *(*int32)(unsafe.Add(a, _consts[15]))
	if ca == ea {
		goto p
	}
	if uint32(l1) < uint32(ca) {
		goto X
	}
	eb = *(*int32)(unsafe.Add(a, _consts[16]))
	cb = int32(uint32(l1) >> 5)
	cc = eb + cb&134217472 + cb&224
	gp = *(*int64)(unsafe.Add(a, uint32(cc)))
	gq = *(*int64)(unsafe.Add(a, uint32(cc)+16))
	if gp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gq^-1) == 0 {
		goto p
	}
X:
	ec = *(*int32)(unsafe.Add(a, _consts[17]))
	ed = 1
	*(*uint8)(unsafe.Add(a, uint32(ec+int32(uint32(l1)>>9)))) = uint8(ed)
p:
	ee = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = uint8(ee)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	ef = 0
	cd = *(*int32)(unsafe.Add(a, _consts[15]))
	if cd == ef {
		goto q
	}
	if uint32(l1) < uint32(cd) {
		goto Y
	}
	eg = *(*int32)(unsafe.Add(a, _consts[16]))
	ce = int32(uint32(l1) >> 5)
	cf = eg + ce&134217472 + ce&224
	gr = *(*int64)(unsafe.Add(a, uint32(cf)))
	gs = *(*int64)(unsafe.Add(a, uint32(cf)+16))
	if gr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gs^-1) == 0 {
		goto q
	}
Y:
	eh = *(*int32)(unsafe.Add(a, _consts[17]))
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(l1)>>9)))) = uint8(ei)
q:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	ej = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ej)
	da = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(e))) = da
	cK = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cK
	if da == 1 {
		aj = cK
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gu
	Fn1032(m, b+1224, b+648)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1224))
	aj = fI
Z:
	if base.F64_lt(base.F64_abs(aj), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	y = B
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aj))
ab:
	if cg&6 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	ch = 72
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[10]))))
	bE = ci * 12
	bp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[11])))
	el = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[12])))
	if uint32(el) <= uint32(bp) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[11]))) = bp + cj
	em = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(em+int32(uint32(bp)>>4)))) = uint8(ch)
	a2 = bp
ae:
	bq = r + a2
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = a2 + 16
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 2
	db = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = db
	dc = 4644530629772312576
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dc
	ck = b + 632
	P = *(*float64)(unsafe.Add(a, uint32(ck)))
	dd = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	de = dd + -1
	if 3 < uint64(de) {
		goto f
	}
	switch base.I32_wrap_i64(de) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto af
	}
	df = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(df) {
		goto ag
	}
	dg = df
ah:
	bt = dg
r:
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[14]))
	co = er + a2
	*(*int32)(unsafe.Add(a, uint32(co))) = 1
	if bt == 0 {
		goto ai
	}
	di = bt
aj:
	*(*int64)(unsafe.Add(a, uint32(co+eq)+16)) = di
	*(*int32)(unsafe.Add(a, uint32(bq))) = 1
	dj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dj
	dk = 4644530629772312576
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dk
	dl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dl
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1128)) = base.F64_convert_i32_u(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dj
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dl
	Fn798(m, b+1192, b+616, b+600, b+584, b+568)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dn
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	Fn1015(m, b+1112, b+552, b+536, b+520, b+504)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gx
	Fn2530(m, b+488)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(aj)&9223372036854775807 {
		bD = 0
		goto ak
	}
	cL = float64(4.294967296e+09)
	bQ = base.F64_copysign(base.F64_sub(aj, base.F64_mul(base.F64_trunc(base.F64_mul(aj, float64(2.3283064365386963e-10))), cL)), aj)
	if base.F64_lt(bQ, float64(0)) != 0 {
		goto al
	}
	cM = bQ
am:
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cM))
ak:
	y = bD
	cg = bD
	goto ab
al:
	cM = base.F64_add(bQ, cL)
	goto am
ac:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(br)
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = d
	bR = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = bR
	if br == 1 {
		ak = bR
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gz
	Fn1032(m, b+1048, b+472)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+1048))
	ak = fJ
an:
	if base.F64_lt(base.F64_abs(ak), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	cp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
	C = w
ap:
	do = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = do
	cP = base.F64_convert_i32_s(cp | 4)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = cP
	*(*float64)(unsafe.Add(a, uint32(c)+2536)) = cP
	*(*uint8)(unsafe.Add(a, uint32(c)+2544)) = uint8(do)
	D = b + 1464
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gB
	Fn2643(m, b+1552, b+456, 69792, 1250360)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gD
	Fn529(m, b+1032, l1, b+440)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gF
	Fn2643(m, b+1016, b+424, 69792, 1260872)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dp
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gL
	Fn894(m, b+1000, l1, b+408, b+392, b+376, b+360)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(c)+2536)) = bR
	*(*uint8)(unsafe.Add(a, uint32(c)+2544)) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = d
	if uint32(br) < 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	eA = 0
	cq = *(*int32)(unsafe.Add(a, _consts[15]))
	if cq == eA {
		goto g
	}
	if uint32(l1) < uint32(cq) {
		goto aq
	}
	eB = *(*int32)(unsafe.Add(a, _consts[16]))
	cr = int32(uint32(l1) >> 5)
	cs = eB + cr&134217472 + cr&224
	gM = *(*int64)(unsafe.Add(a, uint32(cs)))
	gN = *(*int64)(unsafe.Add(a, uint32(cs)+16))
	if gM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gN^-1) == 0 {
		goto g
	}
aq:
	eC = *(*int32)(unsafe.Add(a, _consts[17]))
	eD = 1
	*(*uint8)(unsafe.Add(a, uint32(eC+int32(uint32(l1)>>9)))) = uint8(eD)
g:
	dr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dr
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bu
	ds = 2
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ds
	Fn99(m, b+952, l1, b+344, b+328)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = d
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	bT = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+3640)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = base.I64_extend_i32_u(bH) & 255
	F = c + 576
	G = c + 568
	if 1 < uint32((bH+-1)&255) {
		goto ar
	}
	cQ = float64(0)
	if base.F64_gt(bT, cQ)|base.F64_lt(bT, cQ) == 1 {
		goto s
	}
	aw = G
	ax = F
	ay = D
	az = C
	aA = y
	aB = k
	aC = l
	aD = n
	aE = o
	aF = e
	aG = g
	aH = h
	aI = i
	aJ = j
	aK = p
	aL = q
	aM = c
	aN = r
	aO = f
	aQ = d
	goto c
ad:
	en = Fn2534(m, cj, ch)
	a = m.M
	a2 = en
	goto ae
f:
	bt = dd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	goto r
af:
	if base.F64_ge(P, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto f
	}
as:
	if base.F64_ge(P, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(P, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	cn = base.I32_trunc_sat_f64_u(base.F64_add(P, float64(-2.251799813685248e+15)))
at:
	bt = base.I64_extend_i32_u(cn) | -2212217395085312
	goto r
ag:
	dg = 9221120237041090560
	goto ah
t:
	eo = 0
	cl = Fn2512(m, eo, 4)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, _consts[14]))
	bF = cl + ep
	dh = base.I64_trunc_sat_f64_u(base.F64_abs(P))
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(bF))) = base.F64_lt(P, float64(0))
	if uint64(dh) < 4294967296 {
		goto au
	}
	cm = 2
av:
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cm
	cn = cl
	goto at
au:
	cm = 1
	goto av
ai:
	di = -2243003720663040
	goto aj
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(ak)&9223372036854775807 {
		bG = 0
		goto aw
	}
	cN = float64(4.294967296e+09)
	bS = base.F64_copysign(base.F64_sub(ak, base.F64_mul(base.F64_trunc(base.F64_mul(ak, float64(2.3283064365386963e-10))), cN)), ak)
	if base.F64_lt(bS, float64(0)) != 0 {
		goto ax
	}
	cO = bS
ay:
	bG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cO))
aw:
	cp = bG
	C = bG
	goto ap
ax:
	cO = base.F64_add(bS, cN)
	goto ay
s:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = F
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = G
	fK = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gQ
	Fn2643(m, b+936, b+296, 99856, 1260944)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = du
	gR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gR
	ct = base.I32_wrap_i64(du)
	if ct != 33 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gT
	ar = b + 920
	eH = 0
	eI = m.G0
	z = eI - 48
	m.G0 = z
	cu = *(*int32)(unsafe.Add(a, _consts[14]))
	fL = *(*float64)(unsafe.Add(a, uint32(b+280)))
	bI = cu + base.I32_trunc_sat_f64_u(fL)
	eJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if eJ == eH {
		goto aA
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if eK != 0 {
		goto aB
	}
aA:
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = dv
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = dv
e:
	dx = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dx
	gU = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = gU
	cv = base.I32_wrap_i64(dx)
	if cv == 33 {
		goto aC
	}
	if cv != 6 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4665034322607079424
u:
	m.G0 = z + 48
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	gX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gY
	eM = Fn2624(m, b+264, 7560, 8)
	a = m.M
	cS = base.F64_convert_i32_s(eM)
aE:
	if base.F64_eq(cS, float64(0)) != 0 {
		aw = G
		ax = F
		ay = D
		az = C
		aA = y
		aB = k
		aC = l
		aD = n
		aE = o
		aF = e
		aG = g
		aH = h
		aI = i
		aJ = j
		aK = p
		aL = q
		aM = c
		aN = r
		aO = f
		aQ = d
		goto c
	}
	eN = 0
	cw = *(*int32)(unsafe.Add(a, _consts[28]))
	cx = cw + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = cx
	eO = *(*int32)(unsafe.Add(a, _consts[33]))
	if cw < eO {
		cB = cx
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	eP = 0
	cy = *(*int32)(unsafe.Add(a, _consts[28]))
	bJ = *(*int32)(unsafe.Add(a, _consts[33]))
	if cy <= bJ {
		cz = bJ
		goto aF
	}
	bK = bJ
aG:
	if bK != 0 {
		goto aH
	}
	a3 = 8
aI:
	if a3 < cy {
		bK = a3
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = a3
	cz = a3
aF:
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[34]))
	cA = Fn931(m, eR, cz*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = cA
	if cA != 0 {
		goto aJ
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if bH&255 == 0 {
		aw = G
		ax = F
		ay = D
		az = C
		aA = y
		aB = k
		aC = l
		aD = n
		aE = o
		aF = e
		aG = g
		aH = h
		aI = i
		aJ = j
		aK = p
		aL = q
		aM = c
		aN = r
		aO = f
		aQ = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = d
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gP
	eF = Fn2518(m, b+312)
	a = m.M
	if eF == 0 {
		aw = G
		ax = F
		ay = D
		az = C
		aA = y
		aB = k
		aC = l
		aD = n
		aE = o
		aF = e
		aG = g
		aH = h
		aI = i
		aJ = j
		aK = p
		aL = q
		aM = c
		aN = r
		aO = f
		aQ = d
		goto c
	}
	goto s
az:
	if ct == 6 {
		goto aK
	}
	cR = float64(0)
aL:
	cS = cR
	goto aE
aB:
	eL = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	al = *(*int64)(unsafe.Add(a, uint32(cu+eL)))
	if al == 0 {
		dw = 0
		*(*int64)(unsafe.Add(a, uint32(z)+40)) = dw
		*(*int64)(unsafe.Add(a, uint32(z)+32)) = dw
		goto e
	}
	if !(18444492273895866367 < uint64(al)) {
		*(*int64)(unsafe.Add(a, uint32(z)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(z)+32)) = al
		goto e
	}
	if al&4398046511104 != 0 {
		Fn2513(m, z+32, al)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = int64(uint64(al)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(al))
	goto e
aD:
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4665051914793123840
	goto u
aC:
	gV = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = gW
	Fn1314(m, z+32, z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 195
	fM = *(*float64)(unsafe.Add(a, uint32(z)+32))
	*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fM))
	goto u
aK:
	cR = float64(1)
	goto aL
v:
	eT = *(*int32)(unsafe.Add(a, _consts[34]))
	cC = eT + cB*164 + -164
	cD = b + 812
	if cD == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	as = G
	at = F
	au = D
	a4 = C
	a5 = y
	a6 = k
	a7 = l
	a8 = n
	a9 = o
	av = e
	ba = g
	bb = h
	bc = i
	bd = j
	be = p
	bf = q
	ah = c
	bg = r
	bh = f
	aP = d
	cE = 0
	goto i
aJ:
	eS = *(*int32)(unsafe.Add(a, _consts[28]))
	cB = eS
	goto v
aH:
	a3 = bK << 1
	goto aI
aM:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = eZ + -1
	aw = as
	ax = at
	ay = au
	az = a4
	aA = a5
	aB = a6
	aC = a7
	aD = a8
	aE = a9
	aF = av
	aG = ba
	aH = bb
	aI = bc
	aJ = bd
	aK = be
	aL = bf
	aM = ah
	aN = bg
	aO = bh
	aQ = aP
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = O
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ha
	Fn1562(m, b+848, b+168, 72416, b+152, 1261088, 1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = H
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dB
	fR = *(*float64)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+1352)) = fR
	if dB != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = H
	Fn2532(m, 42, 67560)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = O
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hg
	Fn1562(m, b+832, b+136, 67848, b+120, 1261160, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = H
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hk
	Fn98(m, b+816, l1, b+104, b+88)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+1436))
	if e7 != 1 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = H
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hm
	Fn2530(m, b+40)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto b
aO:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+1436))
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if e9 != 2 {
		goto E
	}
	if dC == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3664)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3660)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3696)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3700)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3704)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3708)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3712)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3716)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3720)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3724)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3728)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+3732)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = H
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hq
	bL = b + 72
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if bM < 6 {
		goto w
	}
	if bM&2147483519 == 67 {
		goto w
	}
	fS = *(*float64)(unsafe.Add(a, uint32(bL)))
	if base.B2i32(bM != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fS) != 0) != 0 {
		bN = bL
		goto aP
	}
w:
	bN = b + 56
aP:
	hr = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hs
	goto d
G:
	cF = int32(ht)
	m.G0 = b
	cG = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = b + 812
	cI = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if cI == 0 {
		goto x
	}
	if cH == 0 {
		goto x
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bO)))
	if fb == cH {
		goto aQ
	}
	bP = 0
aR:
	if bP != 0 {
		fT = *(*float64)(unsafe.Add(a, uint32(b)+3736))
		fc = *(*int32)(unsafe.Add(a, uint32(b)+3732))
		fd = *(*int32)(unsafe.Add(a, uint32(b)+3728))
		fe = *(*int32)(unsafe.Add(a, uint32(b)+3724))
		ff = *(*int32)(unsafe.Add(a, uint32(b)+3720))
		fg = *(*int32)(unsafe.Add(a, uint32(b)+3716))
		fh = *(*int32)(unsafe.Add(a, uint32(b)+3712))
		fi = *(*int32)(unsafe.Add(a, uint32(b)+3708))
		fj = *(*int32)(unsafe.Add(a, uint32(b)+3704))
		fk = *(*int32)(unsafe.Add(a, uint32(b)+3700))
		fl = *(*int32)(unsafe.Add(a, uint32(b)+3696))
		fm = *(*int32)(unsafe.Add(a, uint32(b)+3692))
		fn = *(*int32)(unsafe.Add(a, uint32(b)+3688))
		fo = *(*int32)(unsafe.Add(a, uint32(b)+3684))
		fp = *(*int32)(unsafe.Add(a, uint32(b)+3680))
		fq = *(*int32)(unsafe.Add(a, uint32(b)+3676))
		fr = *(*int32)(unsafe.Add(a, uint32(b)+3672))
		fs = *(*int32)(unsafe.Add(a, uint32(b)+3668))
		ft = *(*int32)(unsafe.Add(a, uint32(b)+3664))
		fu = *(*int32)(unsafe.Add(a, uint32(b)+3660))
		bW = bP
		s = ft
		t = fu
		x = fs
		w = fr
		B = fq
		ae = fp
		af = fo
		an = fn
		ao = fm
		aR = fl
		aS = fk
		aT = fj
		aU = fi
		aV = fh
		bi = fg
		bj = ff
		bk = fe
		bl = fd
		bm = fc
		bs = fT
		bv = cG
		goto y
	}
	Fn21(m, bO, cG)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	bP = cI
	goto aR
F:
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	*(*int64)(unsafe.Add(a, uint32(l0))) = dD
	goto d
}
func Fn637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aC, b, aD, aE, aF, x, y, o, l, aG, aH, aI, aJ, c, aK, n int32
	var z, A, aL, B, aM, C, p, aN, aO, D, aP, f, aQ, E, aR, F int32
	var G, aS, aT, aU, H, aV, I, J, aW, aX, aY, K, aZ, L, N, a0 int32
	var a1, a2, a3, q, a4, O, a5, P, Q, a6, a7, j, a8, a9, d, R int32
	var r, ba, bb, bc, S, bd, be, bf, T, bg, U, V, bh, bi, bj, W int32
	var X, bk, Y, bl, bm, bn, Z, bo, aa, bp, bq, br, ab, bs, ac, k int32
	var bt, bu, e, ad, s, bv, bw, bx, ae, by, bz, bA, bB, af, bC, ag int32
	var bD, bE, bF, bG, bH int32
	var g, ah, ai, bI, bJ, aj, bK, bL, ak, bM, bN, bO, bP, bQ, bR, al int64
	var bS, bT, bU, bV, am, h, an, ao, bW, bX, bY, bZ, b0, b1, b2, t int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, u, ap, cm, cn, aq, co, cp, cq, ar, i, as, at, cr int64
	var cs, ct, cu, cv, au, cw, v, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var av int64
	var cG, cH, cI, cJ, cK, cL, aw, w, cM, cN, ax, cO, cP, ay, az, aA float64
	var aB float64
	aC = m.G0
	b = aC - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aD-(b+384)) < 131073 {
		goto j
	}
	Fn935(m, b+384)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
j:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	aF = *(*int32)(unsafe.Add(a, _consts[14]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[10]))))
	o = x * 12
	l = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	if uint32(aG) <= uint32(l) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11]))) = l + y
	aH = *(*int32)(unsafe.Add(a, _consts[13]))
	aI = 37
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(l)>>4)))) = uint8(aI)
	c = l
p:
	aK = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aK+c))) = l1
	n = c + 32
	z = 0
q:
	A = 0
	aL = *(*int32)(unsafe.Add(a, _consts[14]))
	B = aL + n
	*(*uint8)(unsafe.Add(a, uint32(B+-16))) = uint8(A)
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(B+-24))) = ah
	aM = *(*int32)(unsafe.Add(a, _consts[14]))
	C = aM + n
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(C+-8))) = ah
	p = z + 2
	if 4 != p {
		n = n + 32
		z = p
		goto q
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[14]))
	D = aO + c + p<<4
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(aN)
	aP = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aP+c)+4)) = 5
	f = aF + c
	cG = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cG
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < 3 {
		goto d
	}
	aQ = 0
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if E == aQ {
		goto d
	}
	if uint32(c) < uint32(E) {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	F = int32(uint32(c) >> 5)
	G = aR + F&134217472 + F&224
	bI = *(*int64)(unsafe.Add(a, uint32(G)))
	bJ = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if bI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bJ^-1) == 0 {
		goto d
	}
r:
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(c)>>9)))) = uint8(aT)
d:
	cH = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = cH
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto e
	}
	aU = 0
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	if H == aU {
		goto e
	}
	if uint32(c) < uint32(H) {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, _consts[16]))
	I = int32(uint32(c) >> 5)
	J = aV + I&134217472 + I&224
	bK = *(*int64)(unsafe.Add(a, uint32(J)))
	bL = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if bK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bL^-1) == 0 {
		goto e
	}
s:
	aW = *(*int32)(unsafe.Add(a, _consts[17]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(c)>>9)))) = uint8(aX)
e:
	cI = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = cI
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto f
	}
	aY = 0
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	if K == aY {
		goto f
	}
	if uint32(c) < uint32(K) {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[16]))
	L = int32(uint32(c) >> 5)
	N = aZ + L&134217472 + L&224
	bM = *(*int64)(unsafe.Add(a, uint32(N)))
	bN = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if bM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bN^-1) == 0 {
		goto f
	}
t:
	a0 = *(*int32)(unsafe.Add(a, _consts[17]))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(c)>>9)))) = uint8(a1)
f:
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	Fn2643(m, b+368, b+240, 68448, 1149632)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	Fn2643(m, b+352, b+224, 91592, 1149704)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+352))
	al = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = cJ
	q = base.I32_wrap_i64(al)
	if uint32(q) < 3 {
		goto k
	}
	a4 = 0
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	if O == a4 {
		goto l
	}
	if uint32(c) < uint32(O) {
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[16]))
	P = int32(uint32(c) >> 5)
	Q = a5 + P&134217472 + P&224
	bS = *(*int64)(unsafe.Add(a, uint32(Q)))
	bT = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if bS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bT^-1) == 0 {
		goto l
	}
u:
	a6 = *(*int32)(unsafe.Add(a, _consts[17]))
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(c)>>9)))) = uint8(a7)
l:
	if q != 33 {
		goto k
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	j = b + 288
	a8 = 0
	a9 = m.G0
	d = a9 - 48
	m.G0 = d
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	cK = *(*float64)(unsafe.Add(a, uint32(b+208)))
	r = R + base.I32_trunc_sat_f64_u(cK)
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if ba == a8 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bb != 0 {
		goto w
	}
v:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = am
b:
	ao = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ao
	bW = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bW
	S = base.I32_wrap_i64(ao)
	if S == 33 {
		goto x
	}
	if S != 6 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
m:
	m.G0 = d + 48
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b0
	bd = Fn2624(m, b+192, 7560, 8)
	a = m.M
	w = base.F64_convert_i32_s(bd)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = w
	if base.F64_eq(w, float64(0)) != 0 {
		goto A
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	Fn2643(m, b+272, b+176, 4392, 1149776)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	cM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cM
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto g
	}
	bf = 0
	T = *(*int32)(unsafe.Add(a, _consts[15]))
	if T == bf {
		goto g
	}
	if uint32(c) < uint32(T) {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, _consts[16]))
	U = int32(uint32(c) >> 5)
	V = bg + U&134217472 + U&224
	b4 = *(*int64)(unsafe.Add(a, uint32(V)))
	b5 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if b4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(b5^-1) == 0 {
		goto g
	}
B:
	bh = *(*int32)(unsafe.Add(a, _consts[17]))
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(c)>>9)))) = uint8(bi)
g:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b7
	bj = 0
	W = *(*int32)(unsafe.Add(a, _consts[31]))
	X = Fn2512(m, bj, 6)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, _consts[14]))
	Y = X + bk
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Y))) = W + 513
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(X)
	bl = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if bl == 0 {
		goto C
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cb
	Fn1562(m, b+320, b+160, 91392, b+144, 1149848, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
	bn = 0
	Z = Fn2512(m, bn, 6)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[14]))
	aa = Z + bo
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aa))) = W + 514
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(Z)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if bp == 0 {
		goto D
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	Fn1562(m, b+272, b+128, 71024, b+112, 1150352, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cj
A:
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	Fn2643(m, b+272, b+96, 87856, 1150424)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	if base.I32_wrap_i64(u) == 7 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
F:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	Fn2643(m, b+272, b+80, 91624, 1150496)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	co = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	ac = base.I32_wrap_i64(aq)
	if ac != 33 {
		goto G
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	k = b + 256
	bt = 0
	bu = m.G0
	e = bu - 48
	m.G0 = e
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	cO = *(*float64)(unsafe.Add(a, uint32(b+64)))
	s = ad + base.I32_trunc_sat_f64_u(cO)
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if bv == bt {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bw != 0 {
		goto I
	}
H:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ar
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ar
c:
	at = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = at
	cr = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cr
	ae = base.I32_wrap_i64(at)
	if ae == 33 {
		goto J
	}
	if ae != 6 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
n:
	m.G0 = e + 48
	cu = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	by = Fn2624(m, b+48, 7560, 8)
	a = m.M
	az = base.F64_convert_i32_s(by)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = az
	au = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	cw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cw
M:
	v = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	cx = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cx
	if 1 < uint64(v+-1) {
		goto N
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto h
	}
i:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 2432
	return
a:
	return
o:
	aJ = Fn2534(m, y, 37)
	a = m.M
	c = aJ
	goto p
k:
	if q == 6 {
		goto O
	}
	aw = float64(0)
P:
	w = aw
	goto z
w:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(R+bc)))
	if h == 0 {
		an = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = an
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = an
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		Fn2513(m, d+32, h)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto m
x:
	bX = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bY
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	cL = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cL))
	goto m
O:
	aw = float64(1)
	goto P
Q:
	Fn2532(m, 42, 67560)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2532(m, 42, 67560)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2532(m, 42, 67560)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	cN = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ab = base.I32_trunc_sat_f64_u(cN)
	if ab != 0 {
		goto R
	}
	ax = float64(0)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ax
	if ab == 0 {
		goto M
	}
	goto F
R:
	ax = float64(1)
	goto S
G:
	if ac == 6 {
		goto T
	}
	ay = float64(0)
U:
	az = ay
	goto L
I:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = *(*int64)(unsafe.Add(a, uint32(ad+bx)))
	if i == 0 {
		as = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = as
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = as
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn2513(m, e+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto n
J:
	cs = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ct
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	cP = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cP))
	goto n
T:
	ay = float64(1)
	goto U
h:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cB
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[31]))
	af = Fn2512(m, bA, 6)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[14]))
	ag = af + bC
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB + 515
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(af)
	bD = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bD == 0 {
		goto Q
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	Fn1562(m, b+272, b+16, 71024, b, 1150784, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto i
N:
	if v == 0 {
		goto i
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cz
	bz = Fn2518(m, b+32)
	a = m.M
	if bz == 0 {
		goto i
	}
	goto h
	goto h
}
func Fn1152(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, aP, dp, iI, iJ, dq, iK, iL, dr, iM, iN, iO, iP, ds, iQ int64
	var iR, iS, iT, ai, dt, iU, iV, iW, du, dv, iX, iY, iZ, i0, dw, dx int64
	var i1, i2, dy, i3, i4, dz, i5, i6, i7, i8, aj, dA, i9, ja, jb, dB int64
	var dC, dD, jc, jd, ak, je, jf, jg, jh, dE, dF, ji, jj, jk, jl, dG int64
	var dH, jm, jn, jo, jp, jq, jr, js, B, dI, dJ, jt, ju, al, jv, jw int64
	var jx, jy, jz, jA, jB, dK, jC, jD, aQ, jE, jF, jG, dL, C, dM, jH int64
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, dN, jR, jS, jT, dO, D, dP int64
	var jU, jV, dQ, jW, jX, jY, jZ, j0, j1, j2, dR, dS, j3, j4, dT, j5 int64
	var j6, dU, dV, dW, j7, j8, dX, dY, j9, ka, dZ, kb, kc, d0, d1, d2 int64
	var kd, ke, kf, kg, aR, kh, w, d3, ki, kj, kk, kl, d4, d5, km, kn int64
	var d6, ko, kp, d7, kq, kr, ks, kt, ku, d8, kv, kw, bJ, d9, kx, ky int64
	var kz, kA, kB, kC, kD, bK, kE, kF, ea, am, eb, ec, kG, kH, ed, kI int64
	var kJ, bL, kK, kL, kM, ee, E, ef, eg, kN, kO, kP, kQ, kR, kS, kT int64
	var eh, ei, kU, kV, kW, bM, kX, ej, kY, kZ, ek, el, k0, k1, k2, k3 int64
	var k4, k5, k6, k7, bN, k8, bO, x, em, k9, la, lb, lc, en, eo, ld int64
	var le, ep, lf, lg, eq, lh, li, lj, lk, ll, er, lm, ln, bP, lo, lp int64
	var lq, bQ, lr, ls, lt, lu, lv, lw, es, et, lx, ly, eu, lz, lA, lB int64
	var lC, an, ev, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int64
	var lQ, lR, lS, lT int64
	var lU, b, aS, j, e, r, ew, P, c, bR, ex, ey, ez, eA, eB, bS int32
	var bT, ao, eC, eD, eE, eF, bU, aT, ap, eG, eH, eI, bV, bW, eJ, eK int32
	var eL, eM, eN, bX, aU, eO, eP, lV, eQ, aV, bY, lW, eR, F, eS, eT int32
	var k, s, eU, bZ, aq, eV, eW, ar, b0, lX, eX, lY, eY, b1, b2, aW int32
	var eZ, e0, e1, aX, b3, aY, lZ, e2, as, e3, e4, l3, e5, e6, l4, e7 int32
	var b4, l5, l6, e8, b5, e9, fa, at, fb, l7, l8, b6, b7, b8, l9, fc int32
	var ma, au, mb, fd, fe, ff, fg, aZ, mc, b9, ca, md, fh, fi, me, a0 int32
	var fj, mf, fk, fl, mg, fm, fn, cb, cc, G, a1, fo, fp, fq, cd, mh int32
	var mi, mj, mk, ml, mm, fr, fs, ft, mn, mo, fu, fv, fw, mp, ce, mq int32
	var av, fx, a2, fy, mr, fz, aw, cf, ms, fA, mt, fB, fC, mu, fD, a3 int32
	var mv, cg, ch, a4, fE, fF, mw, a5, ci, a6, mx, fG, ax, fH, fI, my int32
	var fJ, fK, mz, fL, cj, mA, mB, fM, ck, fN, fO, ay, fP, mC, mD, cl int32
	var cm, cn, mE, fQ, mF, az, mG, fR, fS, fT, fU, a7, mH, co, cp, mI int32
	var fV, fW, mJ, a8, fX, mK, fY, fZ, mL, f0, f1, cq, cr, H, mM, mN int32
	var a9, f2, cs, ct, mO, mP, mQ, mR, mS, mT, f3, f4, f5, mU, mV, g int32
	var mW, f6, mX, f7, f8, mY, mZ, m0, m1, m2, m3, m4, f9, m5, m6, m7 int32
	var ga, m8, m9, na, nb, nc, nd, gb, ne, nf, ng, nh, gc, ba, ni, bb int32
	var bc, gd, ge, gf, aA, cu, gg, gh, cv, cw, gi, gj, gk, gl, gm, Q int32
	var t, gn, cx, nj, nk, nl, nm, nn, I, no, cy, R, np, nq, nr, gp int32
	var S, ns, nt, nu, gq, nv, nw, T, bd, nx, o, ny, nz, nA, nB, nC int32
	var nD, gr, gs, cz, nE, nF, nG, nH, nI, nJ, gt, cA, gu, U, be, cB int32
	var gv, gw, gx, gy, gz, cC, aB, cD, gA, gB, gC, gD, cE, bf, aC, gE int32
	var gF, gG, cF, cG, gH, gI, gJ, gK, gL, cH, bg, gM, gN, nK, gO, bh int32
	var cI, nL, gP, cJ, gQ, gR, aD, gS, gT, h, cK, gU, l, V, bi, nM int32
	var cL, aE, gV, gW, gX, gY, bj, gZ, nN, nO, g0, g1, aF, cM, nP, g2 int32
	var nQ, g3, g4, nR, g5, bk, nS, cN, cO, bl, g6, g7, nT, bm, cP, bn int32
	var nU, g8, aG, g9, ha, nV, hb, hc, nW, hd, cQ, nX, nY, he, cR, hf int32
	var hg, aH, hh, nZ, n0, cS, cT, cU, n1, hi, n2, W, n3, hj, n4, n5 int32
	var n6, bo, cV, n7, n8, hk, hl, hm, hn, ho, bp, n9, cW, cX, oa, hp int32
	var hq, ob, hr, bq, oc, hs, ht, od, hu, hv, cY, hw, oe, of, og, oh int32
	var hx, oi, oj, ok, ol, hy, om, on, oo, op, hz, oq, or, os, f, br int32
	var J, ot, cZ, c0, ou, ov, ow, hA, X, u, hB, c1, ox, oy, oz, oA int32
	var oB, Y, bs, oC, p, oD, oE, oF, oG, oH, hC, hD, c2, oI, oJ, oK int32
	var c3, oL, oM, oN, c4, Z, bt, oO, c5, aI, hE, hF, hG, hH, bu, hI int32
	var oP, oQ, hJ, hK, aJ, c6, oR, hL, oS, hM, hN, oT, hO, bv, oU, c7 int32
	var c8, bw, hP, hQ, oV, bx, c9, by, oW, hR, aK, hS, hT, oX, hU, hV int32
	var oY, hW, da, oZ, o0, hX, db, hY, hZ, aL, h0, o1, o2, dc, dd, de int32
	var o3, h1, o4, aa, o5, h2, o6, o7, o8, bz, df, o9, pa, h3, h4, h5 int32
	var h6, h7, bA, pb, dg, dh, pc, h8, h9, pd, ia, bB, pe, ib, ic, pf int32
	var id, ie, di, ig, pg, ph, pi, ih, pj, pk, ii, pl, pm, pn, ij, y int32
	var K, ab, bC, ik, dj, dk, po, pp, pq, pr, ps, pt, il, im, in, pu int32
	var pv, i, pw, io, px, ip, iq, py, pz int32
	var bD, L, N, ac, pA, ir, pB, is, pC, aM, ad, it, pD, bE, pE, bF float64
	var pF, iu, bG, pG, bH, v, pH, O, bI, ae, q, dl, pI, iv, pJ, iw float64
	var ix, iy, pK, iz, z, pL, aN, af, pM, pN, pO, pP, iA, iB, ag, dm float64
	var pQ, iC, pR, iD, pS, iE, pT, iF, pU, dn, A, pV, aO, ah, pW, pX float64
	var pY, iG, do, pZ, iH, p0 float64
	n = 0
	lU = m.G0
	b = lU - 1712
	m.G0 = b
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
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aS = base.I32_wrap_i64(d)
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(bD)
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(aP)
	if e != 7 {
		goto i
	}
	if j == 0 {
		goto i
	}
	if aS&-129 != 67 {
		goto i
	}
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.I32_trunc_sat_f64_u(L)
	ew = 2147483647
	if uint32(r) < uint32(ew) {
		goto aJ
	}
	P = ew
aK:
	c = *(*int32)(unsafe.Add(a, _consts[14]))
	bR = *(*int32)(unsafe.Add(a, uint32(c+r)))
	if aS != 67 {
		goto aL
	}
	ex = 1
	ey = bR << (uint(ex) % 32)
	if ex <= ey {
		goto aM
	}
	F = 374761393
k:
	eS = (int32(uint32(F)>>15) ^ F) * -2048144777
	eT = (int32(uint32(eS)>>13) ^ eS) * -1028477379
	k = int32(uint32(eT)>>16) ^ eT
	s = c + j
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	switch eU {
	case 0:
		goto aN
	case 1:
		goto e
	default:
	}
	fd = *(*int32)(unsafe.Add(a, _consts[50]))
	fe = eU * 24
	ff = fd + fe
	fg = c + ff
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(fg)+6)))
	if 11 < uint32(aZ) {
		goto aO
	}
	if aZ == 0 {
		goto e
	}
	mc = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	b9 = 0
	ca = c + mc + 8
aP:
	md = *(*int32)(unsafe.Add(a, uint32(ca)))
	if md == k {
		goto aQ
	}
	fh = b9 + 1
	if aZ == fh {
		goto e
	}
	b9 = fh
	ca = ca + 12
	goto aP
b:
	m.G0 = b + 1712
	return
i:
	if e == 9 {
		goto aR
	}
	if e != 33 {
		goto aS
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aS != 7 {
		ak = d
		bF = bE
		goto G
	}
	if base.I32_trunc_sat_f64_u(bE) == 0 {
		ak = d
		bF = bE
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	dC = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dC
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dD
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jc
	Fn1158(m, b+1664, b+1104, b+1088)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	pE = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	ak = jd
	bF = pE
G:
	f9 = base.I32_wrap_i64(ak)
	if f9 != 5 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bF
H:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dF
	ji = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dE
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jl
	Fn1159(m, l0, b+1056, b+1040, b+1024)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	goto b
aJ:
	P = r
	goto aK
aL:
	bX = P + bR
	if bR < 4 {
		aV = P
		bY = 374761393
		goto aU
	}
	aU = P
	eO = 374761393
aV:
	eP = aU + 4
	lV = *(*int32)(unsafe.Add(a, uint32(c+4+aU)))
	eQ = base.I32_rotl(lV*-1028477379+eO, int32(17)) * 668265263
	if aU+8 <= bX {
		aU = eP
		eO = eQ
		goto aV
	}
	aV = eP
	bY = eQ
aU:
	if bX == aV {
		F = bY
		goto k
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c+aV)+4))
	eR = -1
	F = base.I32_rotl(lW&int32(int64(eR<<(uint((bX-aV)<<3)%32))^int64(eR))*-1028477379+bY, int32(17)) * 668265263
	goto k
aM:
	ez = ey + P
	eA = 0
	eB = eA
	bS = eA
	bT = 374761393
	ao = P + 2
aW:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao+2))))
	eD = int32(int64(eC&255<<(uint(bS)%32)) | int64(eB))
	eE = bS + 8
	if eE != 32 {
		bU = eD
		aT = eE
		ap = bT
		goto aX
	}
	eF = 0
	bU = eF
	aT = eF
	ap = base.I32_rotl(eD*-1028477379+bT, int32(17)) * 668265263
aX:
	eG = int32(uint32(eC) >> 8)
	if eG == 0 {
		bV = bU
		bW = aT
		goto aY
	}
	eH = int32(int64(eG<<(uint(aT)%32)) | int64(bU))
	eI = aT + 8
	if eI == 32 {
		goto aZ
	}
	bV = eH
	bW = eI
aY:
	if ez <= ao {
		goto a0
	}
	eL = bV
	eM = bW
	eN = ap
a1:
	eB = eL
	bS = eM
	bT = eN
	ao = ao + 2
	goto aW
a0:
	if bW == 0 {
		F = ap
		goto k
	}
	F = base.I32_rotl(bV*-1028477379+ap, int32(17)) * 668265263
	goto k
aZ:
	eJ = base.I32_rotl(eH*-1028477379+ap, int32(17)) * 668265263
	eK = 0
	if ao < ez {
		eL = eK
		eM = eK
		eN = eJ
		goto a1
	}
	F = eJ
	goto k
e:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if fw != 7 {
		goto a2
	}
	mp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if mp != 0 {
		goto i
	}
	du = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
	goto b
v:
	iO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iP
	G = cc + -1
	pA = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	a1 = c + base.I32_trunc_sat_f64_u(pA)
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+6)))
	if fo != 0 {
		goto a3
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	fq = G * 20
	cd = c + fp + fq
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(cd+16))))
	if mh&1 == 0 {
		goto a4
	}
	fr = fp
	fs = fq + 8
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 6
	ft = *(*int32)(unsafe.Add(a, uint32(c+fs+fr)))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(ft)
	if ft != 0 {
		goto a6
	}
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto b
I:
	if cb == 0 {
		goto e
	}
	cc = cb
	goto v
J:
	if base.F64_lt(ac, float64(0)) != 0 {
		goto a7
	}
	fm = 2147483647
a8:
	if base.F64_ne(ac, ac) != 0 {
		goto a9
	}
	fn = fm
ba:
	cb = fn
	goto I
aN:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if eV&8 != 0 {
		goto bb
	}
	eW = bZ * 20
	if eW < 1 {
		goto e
	}
	ar = aq
bc:
	b0 = c + ar
	lX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if lX != k {
		goto bd
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	if eX == r {
		au = ar
		goto p
	}
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(b0+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(eX)
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dp
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iJ
	lY = Fn2625(m, b+1392, b+1376)
	a = m.M
	if lY != 0 {
		au = ar
		goto p
	}
bd:
	eY = ar + 20
	if eY < eW+aq {
		ar = eY
		goto bc
	}
	goto e
p:
	if au == 0 {
		goto e
	}
	mb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ac = base.F64_add(base.F64_div(base.F64_convert_i32_s(au-mb), float64(20)), float64(1))
	if base.F64_gt(ac, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(ac, float64(2.147483648e+09)) == 0 {
		goto J
	}
	cb = base.I32_trunc_sat_f64_s(ac)
	goto I
bb:
	if eV&32 == 0 {
		goto be
	}
	b1 = c + aq
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+19)))
	aW = b2 & 31
	eZ = int32(1) << (uint(b2) % 32)
	if eZ < 16 {
		aX = 0
		goto K
	}
	if 15 < uint32(aW) {
		goto bf
	}
	N = base.F64_convert_i32_u(int32(5) << (uint(aW) % 32))
bg:
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aX = base.I32_trunc_sat_f64_s(N)
K:
	b3 = int32(int64(b1) + int64(int32(20)<<(uint(b2)%32)))
	if aX == 0 {
		goto bh
	}
	base.MemoryFill(m, b3, int32(0), aX)
bh:
	if bZ < 1 {
		goto bi
	}
	aY = 0
bj:
	lZ = *(*int32)(unsafe.Add(a, uint32(b1+aY*20)))
	e2 = lZ
bk:
	as = e2 & int32(int64(int32(2)<<(uint(aW)%32))+int64(int32(-1)))
	if eZ < 32769 {
		goto bl
	}
	e3 = 2
	e4 = b3 + int32(uint32(as)>>(uint(e3)%32))*20 + as<<(uint(e3)%32)&12
	l3 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if l3 != 0 {
		goto M
	}
	e5 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	b4 = e5
bm:
	if b4 != bZ {
		aY = b4
		goto bj
	}
bi:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	l6 = l5 & 223
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(l6)
be:
	e8 = c + aq
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+19)))
	e9 = int32(int64(e8) + int64(int32(20)<<(uint(b5)%32)))
	fa = k
bn:
	at = fa & int32(int64(int32(2)<<(uint(b5)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b5)%32) < 32769 {
		goto bo
	}
	fb = 2
	l7 = *(*int32)(unsafe.Add(a, uint32(e9+int32(uint32(at)>>(uint(fb)%32))*20+at<<(uint(fb)%32)&12)))
	b6 = l7
bp:
	if b6 == 0 {
		goto e
	}
	b7 = aq + -20 + b6*20
	b8 = c + b7
	l9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if l9 != k {
		goto bq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if fc == r {
		au = b7
		goto p
	}
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(b8)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fc)
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dq
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iL
	ma = Fn2625(m, b+1424, b+1408)
	a = m.M
	if ma != 0 {
		au = b7
		goto p
	}
bq:
	fa = at + 1
	goto bn
L:
	if base.F64_lt(N, float64(0)) != 0 {
		goto br
	}
	e0 = 2147483647
bs:
	if base.F64_ne(N, N) != 0 {
		goto bt
	}
	e1 = e0
bu:
	aX = e1
	goto K
bf:
	N = base.F64_convert_i32_s(int32(10) << (uint(aW) % 32))
	goto bg
br:
	e0 = -2147483648
	goto bs
bt:
	e1 = 0
	goto bu
bv:
	e7 = aY + 1
	*(*uint16)(unsafe.Add(a, uint32(e6))) = uint16(e7)
	b4 = e7
	goto bm
M:
	e2 = as + 1
	goto bk
bl:
	e6 = b3 + as>>3*20 + as<<1&14
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(e6))))
	if l4 == 0 {
		goto bv
	}
	goto M
bo:
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(e9+at>>3*20+at<<1&14))))
	b6 = l8
	goto bp
N:
	mf = *(*int32)(unsafe.Add(a, uint32(c+fj+fe)+8))
	fk = c + mf + a0*12
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if fl == r {
		cc = a0
		goto v
	}
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(fk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fl)
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dr
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iN
	mg = Fn2625(m, b+1360, b+1344)
	a = m.M
	if mg == 0 {
		goto e
	}
	cc = a0
	goto v
aQ:
	a0 = b9 + 1
	fj = fd
	goto N
aO:
	fi = Fn1616(m, ff, aZ, k)
	a = m.M
	if fi == 0 {
		goto e
	}
	me = *(*int32)(unsafe.Add(a, _consts[50]))
	a0 = fi
	fj = me
	goto N
a7:
	fm = -2147483648
	goto a8
a9:
	fn = 0
	goto ba
bw:
	mo = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	fu = c + mo
	fv = G << 3
	iW = int64(*(*uint8)(unsafe.Add(a, uint32(fu+G+fv&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iW
	pB = *(*float64)(unsafe.Add(a, uint32(fu+fv+G&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = pB
	goto b
a4:
	ir = *(*float64)(unsafe.Add(a, uint32(cd)+8))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(cd)+17)))
	if ai != 58 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ai
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dt
	Fn2622(m, b+1696, b+1296)
	a = m.M
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iV
	goto b
a3:
	mi = 0
	mj = *(*int32)(unsafe.Add(a, _consts[50]))
	mk = *(*int32)(unsafe.Add(a, uint32(c+mj+fo*24)+8))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(c+mk+G*12+16))))
	if ml&1 == mi {
		goto bw
	}
	mm = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	fr = mm
	fs = G<<3 + G&-8 + 8
	goto a5
a6:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iT
	Fn1724(m, l0, b+1328, b+1312)
	a = m.M
	mn = m.ExcPending
	if mn == 0 {
		goto b
	}
a:
	return
bx:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*float64)(unsafe.Add(a, uint32(l0))) = ir
	goto b
a2:
	if k == 212292208 {
		goto i
	}
	if fw != 0 {
		goto i
	}
	ce = Fn1359(m)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 7
	is = base.F64_convert_i32_u(ce)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = is
	if ce == 0 {
		goto f
	}
	av = c + ce
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(av)+6)))
	switch fx {
	case 0:
		goto by
	case 1:
		goto f
	default:
	}
	fR = *(*int32)(unsafe.Add(a, _consts[50]))
	fS = fx * 24
	fT = fR + fS
	fU = c + fT
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(fU)+6)))
	if 11 < uint32(a7) {
		goto bz
	}
	if a7 == 0 {
		goto f
	}
	mH = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	co = 0
	cp = c + mH + 8
bA:
	mI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if mI == k {
		goto bB
	}
	fV = co + 1
	if a7 != fV {
		co = fV
		cp = cp + 12
		goto bA
	}
f:
	mY = Fn1359(m)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+mY)+5)))
	m1 = Fn1359(m)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	if m0 == 0 {
		goto bC
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c+m1)+8))
	if m3 != 0 {
		goto i
	}
bC:
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	*(*int64)(unsafe.Add(a, uint32(l0))) = dB
	goto b
w:
	H = cr + -1
	mM = Fn1359(m)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	a9 = c + mM
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+6)))
	if f2 != 0 {
		goto bD
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ct = H * 20
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(c+cs+ct+16))))
	if mO&1 == 0 {
		goto bE
	}
	f3 = cs
	f4 = ct + 8
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 6
	f5 = *(*int32)(unsafe.Add(a, uint32(c+f4+f3)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(f5)
	if f5 != 0 {
		goto bG
	}
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	goto b
O:
	if cq == 0 {
		goto f
	}
	cr = cq
	goto w
P:
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bH
	}
	f0 = 2147483647
bI:
	if base.F64_ne(ad, ad) != 0 {
		goto bJ
	}
	f1 = f0
bK:
	cq = f1
	goto O
by:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = is
	a2 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if fy&8 != 0 {
		goto bL
	}
	mr = *(*int32)(unsafe.Add(a, uint32(av)))
	fz = mr * 20
	if fz < 1 {
		goto f
	}
	aw = a2
bM:
	cf = c + aw
	ms = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ms != k {
		goto bN
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	if fA == r {
		az = aw
		goto q
	}
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(cf+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fA)
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dv
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iY
	mt = Fn2625(m, b+1232, b+1216)
	a = m.M
	if mt != 0 {
		az = aw
		goto q
	}
bN:
	fB = aw + 20
	if fB < fz+a2 {
		aw = fB
		goto bM
	}
	goto f
q:
	if az == 0 {
		goto f
	}
	mG = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ad = base.F64_add(base.F64_div(base.F64_convert_i32_s(az-mG), float64(20)), float64(1))
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto P
	}
	cq = base.I32_trunc_sat_f64_s(ad)
	goto O
bL:
	if fy&32 == 0 {
		goto bO
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i0
	fC = b + 1696
	mu = 0
	fD = *(*int32)(unsafe.Add(a, _consts[14]))
	pC = *(*float64)(unsafe.Add(a, uint32(b+1280)))
	a3 = fD + base.I32_trunc_sat_f64_u(pC)
	mv = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cg = fD + mv
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+19)))
	a4 = ch & 31
	fE = *(*int32)(unsafe.Add(a, uint32(a3)))
	fF = int32(1) << (uint(ch) % 32)
	if fF < 16 {
		a5 = mu
		goto Q
	}
	if 15 < uint32(a4) {
		goto bP
	}
	aM = base.F64_convert_i32_u(int32(5) << (uint(a4) % 32))
bQ:
	if base.F64_gt(aM, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(aM, float64(2.147483648e+09)) == 0 {
		goto R
	}
	a5 = base.I32_trunc_sat_f64_s(aM)
Q:
	ci = int32(int64(cg) + int64(int32(20)<<(uint(ch)%32)))
	if a5 == 0 {
		goto bR
	}
	base.MemoryFill(m, ci, int32(0), a5)
bR:
	if fE < 1 {
		goto bS
	}
	a6 = 0
bT:
	mx = *(*int32)(unsafe.Add(a, uint32(cg+a6*20)))
	fG = mx
bU:
	ax = fG & int32(int64(int32(2)<<(uint(a4)%32))+int64(int32(-1)))
	if fF < 32769 {
		goto bV
	}
	fH = 2
	fI = ci + int32(uint32(ax)>>(uint(fH)%32))*20 + ax<<(uint(fH)%32)&12
	my = *(*int32)(unsafe.Add(a, uint32(fI)))
	if my != 0 {
		goto S
	}
	fJ = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	cj = fJ
bW:
	if cj != fE {
		a6 = cj
		goto bT
	}
bS:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(fC))) = dw
	*(*int64)(unsafe.Add(a, uint32(fC)+8)) = dw
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	mB = mA & 223
	*(*uint8)(unsafe.Add(a, uint32(a3)+4)) = uint8(mB)
bO:
	fM = c + a2
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+19)))
	fN = int32(int64(fM) + int64(int32(20)<<(uint(ck)%32)))
	fO = k
bX:
	ay = fO & int32(int64(int32(2)<<(uint(ck)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ck)%32) < 32769 {
		goto bY
	}
	fP = 2
	mC = *(*int32)(unsafe.Add(a, uint32(fN+int32(uint32(ay)>>(uint(fP)%32))*20+ay<<(uint(fP)%32)&12)))
	cl = mC
bZ:
	if cl == 0 {
		goto f
	}
	cm = a2 + -20 + cl*20
	cn = c + cm
	mE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if mE != k {
		goto b0
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if fQ == r {
		az = cm
		goto q
	}
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(cn)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fQ)
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dx
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = i2
	mF = Fn2625(m, b+1264, b+1248)
	a = m.M
	if mF != 0 {
		az = cm
		goto q
	}
b0:
	fO = ay + 1
	goto bX
R:
	mw = Fn2521(m, aM)
	a = m.M
	a5 = mw
	goto Q
bP:
	aM = base.F64_convert_i32_s(int32(10) << (uint(a4) % 32))
	goto bQ
b1:
	fL = a6 + 1
	*(*uint16)(unsafe.Add(a, uint32(fK))) = uint16(fL)
	cj = fL
	goto bW
S:
	fG = ax + 1
	goto bU
bV:
	fK = ci + ax>>3*20 + ax<<1&14
	mz = int32(*(*uint16)(unsafe.Add(a, uint32(fK))))
	if mz == 0 {
		goto b1
	}
	goto S
bY:
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(fN+ay>>3*20+ay<<1&14))))
	cl = mD
	goto bZ
T:
	mK = *(*int32)(unsafe.Add(a, uint32(c+fX+fS)+8))
	fY = c + mK + a8*12
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if fZ == r {
		cr = a8
		goto w
	}
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(fY+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fZ)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dy
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i4
	mL = Fn2625(m, b+1200, b+1184)
	a = m.M
	if mL == 0 {
		goto f
	}
	cr = a8
	goto w
bB:
	a8 = co + 1
	fX = fR
	goto T
bz:
	fW = Fn1616(m, fT, a7, k)
	a = m.M
	if fW == 0 {
		goto f
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[50]))
	a8 = fW
	fX = mJ
	goto T
bH:
	f0 = -2147483648
	goto bI
bJ:
	f1 = 0
	goto bK
b2:
	mX = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	f7 = c + mX
	f8 = H << 3
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(f7+H+f8&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jb
	pD = *(*float64)(unsafe.Add(a, uint32(f7+f8+H&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = pD
	goto b
bE:
	mV = m.G0
	g = mV - 48
	m.G0 = g
	mW = *(*int32)(unsafe.Add(a, _consts[14]))
	f6 = mW + (cs + ct)
	it = *(*float64)(unsafe.Add(a, uint32(f6)+8))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(f6)+17)))
	if aj != 58 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aj
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = it
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aj
	dA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dA
	*(*int64)(unsafe.Add(a, uint32(g))) = dA
	Fn2622(m, g+32, g)
	a = m.M
	i9 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ja
b4:
	m.G0 = g + 48
	goto b
bD:
	mP = 0
	mQ = *(*int32)(unsafe.Add(a, _consts[50]))
	mR = *(*int32)(unsafe.Add(a, uint32(c+mQ+f2*24)+8))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(c+mR+H*12+16))))
	if mS&1 == mP {
		goto b2
	}
	mT = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	f3 = mT
	f4 = H<<3 + H&-8 + 8
	goto bF
bG:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i8
	Fn1724(m, l0, b+1168, b+1152)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	goto b
b3:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*float64)(unsafe.Add(a, uint32(l0))) = it
	goto b4
U:
	lS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lT
	goto b
x:
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lR
	goto U
V:
	lM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lP
	Fn1117(m, b+1472, b+80, b+64)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	goto x
g:
	gt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gt == 5 {
		h = 0
		goto W
	}
	pK = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = base.I32_trunc_sat_f64_u(pK)
	gu = 2147483647
	if uint32(cA) < uint32(gu) {
		goto b5
	}
	U = gu
b6:
	be = *(*int32)(unsafe.Add(a, _consts[14]))
	cB = *(*int32)(unsafe.Add(a, uint32(be+cA)))
	if gt != 67 {
		goto b7
	}
	gv = 1
	gw = cB << (uint(gv) % 32)
	if gv <= gw {
		goto b8
	}
	aD = 374761393
y:
	gS = (int32(uint32(aD)>>15) ^ aD) * -2048144777
	gT = (int32(uint32(gS)>>13) ^ gS) * -1028477379
	h = int32(uint32(gT)>>16) ^ gT
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = B
	kd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kg
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aR
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = B
	cK = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if base.I32_wrap_i64(B) != 7 {
		goto c
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	gU = base.I32_trunc_sat_f64_u(iz)
	if gU == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	z = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	V = l + gU
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(V)+6)))
	if bi != 0 {
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = iz
	nM = *(*int32)(unsafe.Add(a, uint32(V)))
	cL = nM * 20
	aE = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gV = cL + aE
	if base.I32_wrap_i64(w) != 5 {
		goto ca
	}
	if cL < 1 {
		goto c
	}
	gW = base.I32_trunc_sat_f64_u(z)
	gX = 2147483647
	if uint32(gW) < uint32(gX) {
		goto cb
	}
	gY = gX
cc:
	bj = aE
cd:
	gZ = l + bj
	nN = *(*int32)(unsafe.Add(a, uint32(gZ+4)))
	if nN != gY {
		goto ce
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+18))))
	if nO&255 == 5 {
		W = bj
		goto l
	}
ce:
	g0 = bj + 20
	if g0 < gV {
		bj = g0
		goto cd
	}
c:
	if cK != 7 {
		goto cf
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d7
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kq
	hw = base.I32_wrap_i64(d7)
	if hw == 7 {
		goto X
	}
	if hw != 33 {
		goto cg
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ks
	Fn1162(m, b+1680, b+592)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
Y:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kw
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bJ
	if base.I32_wrap_i64(bJ) != 0 {
		am = bJ
		goto Z
	}
	oj = Fn1359(m)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(oj)
	am = 7
Z:
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if am != 7 {
		goto aa
	}
	if base.I32_trunc_sat_f64_u(iB) != 0 {
		goto aa
	}
ch:
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eb
	*(*int64)(unsafe.Add(a, uint32(l0))) = eb
	goto b
ci:
	Fn2532(m, 42, 2872)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aS != 7 {
		al = d
		bH = bG
		goto ac
	}
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		al = d
		bH = bG
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	dI = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dI
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dJ
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jt
	Fn1158(m, b+1664, b+976, b+960)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	pG = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	al = ju
	bH = pG
ac:
	gb = base.I32_wrap_i64(al)
	if gb != 5 {
		goto cj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bH
ad:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jA
	if 11 < uint32(e+-80) {
		goto ck
	}
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jB&4294967167 == 67 {
		goto cl
	}
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dK
cm:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aQ
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jE
	if base.I32_wrap_i64(aQ) != 1 {
		goto g
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aQ
	if aQ == 1 {
		O = v
		goto cn
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jG
	Fn1032(m, b+1696, b+96)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	pH = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	O = pH
cn:
	if base.F64_gt(O, float64(0)) == 0 {
		goto ae
	}
	if base.F64_le(O, float64(2.147483647e+09)) == 0 {
		goto ae
	}
	if base.F64_eq(O, base.F64_trunc(O)) != 0 {
		goto co
	}
ae:
	if base.F64_ne(base.F64_sub(O, base.F64_trunc(O)), float64(0)) != 0 {
		goto z
	}
co:
	bI = float64(0)
	nh = 0
	gc = *(*int32)(unsafe.Add(a, _consts[14]))
	ba = gc + j
	ni = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(gc+(ni-bb)+-4)))
	if bc < nh {
		q = bI
		goto r
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if -1 < gd {
		cw = gd
		goto af
	}
	if 83 <= uint32(e) {
		goto cp
	}
	aA = 1
A:
	cu = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if -1 < cu {
		goto cq
	}
	if bc < bb {
		q = bI
		goto r
	}
	ae = base.F64_floor(base.F64_div(base.F64_convert_i32_s(bc-bb), base.F64_convert_i32_u(aA)))
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	cv = base.I32_trunc_sat_f64_s(ae)
cr:
	if cv < 0 {
		q = bI
		goto r
	}
	cw = cv
af:
	q = base.F64_convert_i32_u(cw)
r:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	gk = base.I32_trunc_sat_f64_s(q)
cs:
	if base.F64_ge(v, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(v, base.F64_convert_i32_s(gk)) == 0 {
		goto z
	}
	gl = e & 255
	switch gl + -67 {
	case 0:
		goto V
	case 1, 2, 3, 4:
		goto ct
	case 5:
		goto cu
	default:
	}
	if gl == 195 {
		goto V
	}
ct:
	jN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jQ
	Fn1152(m, b+1472, b+16, b)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto x
ai:
	pF = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	js = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	iu = pF
	B = js
	goto ab
cv:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jr
	Fn1538(m, b+1680, b+1008)
	a = m.M
	goto ai
B:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jp
	Fn1160(m, b+1680, b+992)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto ai
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bD
	goto B
aS:
	if e != 7 {
		goto cw
	}
	if j != 0 {
		iu = bD
		B = aP
		goto ab
	}
	Fn2532(m, 42, 2872)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if d&4294967167 != 67 {
		goto C
	}
	m7 = *(*int32)(unsafe.Add(a, _consts[14]))
	ga = m7 + j
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+20)))
	if m8&255 != 0 {
		goto C
	}
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dG
	dH = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dH
	jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dG
	m9 = Fn2625(m, b+1136, b+1120)
	a = m.M
	if m9 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	na = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(na)
	goto b
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bF
	if f9&-129 == 67 {
		je = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = je
		jf = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jf
		goto H
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jh
	Fn1013(m, b+1680, b+1072)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto H
cw:
	if e == 0 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bD
	if uint32(e+-38) < 11 {
		goto B
	}
	switch e + -6 {
	case 0, 3:
		goto B
	default:
		goto cv
	}
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bH
	if gb&-129 == 67 {
		jv = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jv
		jw = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jw
		goto ad
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jy
	Fn1013(m, b+1680, b+944)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	goto ad
ck:
	switch e + -67 {
	case 0:
		goto D
	case 1, 2, 3, 4:
		goto g
	case 5:
		goto cx
	default:
	}
	if e == 36 {
		goto D
	}
	if e == 195 {
		goto D
	}
	goto g
cl:
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jD
	Fn1636(m, b+1696, b+752)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto cm
z:
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dN
	goto U
cp:
	if !(85 <= uint32(e)) {
		aA = 2
		goto A
	}
	if !(87 <= uint32(e)) {
		aA = 4
		goto A
	}
	if e == 90 {
		goto cy
	}
	ge = 8
cz:
	if e == 89 {
		goto cA
	}
	gf = ge
cB:
	aA = gf
	goto A
cy:
	ge = 4
	goto cz
cA:
	gf = 2
	goto cB
ag:
	if base.F64_lt(ae, float64(0)) != 0 {
		goto cC
	}
	gg = 2147483647
cD:
	if base.F64_ne(ae, ae) != 0 {
		goto cE
	}
	gh = gg
cF:
	cv = gh
	goto cr
cq:
	if cu*aA+bb <= bc {
		cw = cu
		goto af
	}
	q = bI
	goto r
cC:
	gg = -2147483648
	goto cD
cE:
	gh = 0
	goto cF
ah:
	if base.F64_lt(q, float64(0)) != 0 {
		goto cG
	}
	gi = 2147483647
cH:
	if base.F64_ne(q, q) != 0 {
		goto cI
	}
	gj = gi
cJ:
	gk = gj
	goto cs
cG:
	gi = -2147483648
	goto cH
cI:
	gj = 0
	goto cJ
cu:
	if base.F64_gt(v, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	Q = base.I32_trunc_sat_f64_u(v)
cK:
	if 2147483646 < uint32(Q) {
		goto ak
	}
	if base.F64_ne(v, base.F64_convert_i32_u(Q)) != 0 {
		goto ak
	}
	t = b + 1456
	gn = *(*int32)(unsafe.Add(a, _consts[14]))
	cx = gn + j
	nj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if uint32(nj) <= uint32(Q) {
		goto cL
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uint32(Q) < uint32(nk) {
		goto cM
	}
cL:
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(t))) = dL
m:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jM
	goto x
aj:
	if base.F64_gt(v, float64(0)) != 0 {
		goto cN
	}
	gm = 0
cO:
	Q = gm
	goto cK
cN:
	gm = -1
	goto cO
ak:
	jH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jK
	Fn1152(m, b+1456, b+48, b+32)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto m
cM:
	nl = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	C = *(*int64)(unsafe.Add(a, uint32(gn+nl+Q<<3)))
	if C == 0 {
		dM = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = dM
		*(*int64)(unsafe.Add(a, uint32(t))) = dM
		goto m
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = C
		goto m
	}
	if C&4398046511104 != 0 {
		Fn2513(m, t, C)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto m
D:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iw = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 0
	gr = *(*int32)(unsafe.Add(a, _consts[14]))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+j)))
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j6
	cz = Fn1114(m, b+928)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if cz == -1 {
		goto cP
	}
	if cz < gs {
		goto cQ
	}
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dU
s:
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if base.I32_wrap_i64(d2) != 0 {
		goto cR
	}
	if base.I32_trunc_sat_f64_u(iy) == 0 {
		goto g
	}
cR:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	*(*float64)(unsafe.Add(a, uint32(l0))) = iy
	goto b
cx:
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jS
	I = Fn1114(m, b+816)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if I == -1 {
		goto cS
	}
	cy = *(*int32)(unsafe.Add(a, _consts[14]))
	R = cy + j
	np = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(np) <= uint32(I) {
		goto g
	}
	nq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(nq) <= uint32(I) {
		goto g
	}
	nr = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jT = *(*int64)(unsafe.Add(a, uint32(cy+nr+I<<3)))
	if jT == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(j)
	dl = base.F64_convert_i32_s(I)
	if -1 < I {
		S = I
		goto cT
	}
	if base.F64_gt(dl, float64(0)) != 0 {
		goto cU
	}
	gp = 0
cV:
	S = gp
cT:
	if 2147483646 < uint32(S) {
		goto al
	}
	if base.F64_ne(dl, base.F64_convert_i32_u(S)) != 0 {
		goto al
	}
	ns = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(ns) <= uint32(S) {
		goto cW
	}
	nt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(S) < uint32(nt) {
		goto cX
	}
cW:
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dO
t:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jV
cY:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j0
	goto b
cS:
	nw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if nw != 195 {
		goto g
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j2
	T = b + 1696
	bd = b + 768
	nx = m.G0
	o = nx - 48
	m.G0 = o
	ny = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if ny == 195 {
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(T))) = 0
am:
	m.G0 = o + 48
	pJ = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(pJ, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	nC = *(*int32)(unsafe.Add(a, _consts[14]))
	nD = *(*int32)(unsafe.Add(a, uint32(nC+j)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(nD)
	goto b
cU:
	gp = -1
	goto cV
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dl
	dQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dQ
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dQ
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jY
	Fn1152(m, b+1504, b+800, b+784)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	goto cY
cX:
	nu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cy+nu+S<<3)))
	if D == 0 {
		dP = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dP
		*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dP
		goto t
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1696)) = D
		goto t
	}
	if D&4398046511104 != 0 {
		gq = b + 1696
		*(*int64)(unsafe.Add(a, uint32(gq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto t
cZ:
	nz = *(*int32)(unsafe.Add(a, _consts[14]))
	pI = *(*float64)(unsafe.Add(a, uint32(bd)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+base.I32_trunc_sat_f64_u(pI))))
	if nA != 6 {
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(T))) = 0
		goto am
	}
	dR = 195
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = dR
	dS = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = dS
	j3 = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = j4
	*(*int64)(unsafe.Add(a, uint32(o))) = dS
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dR
	nB = Fn2625(m, o+16, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	if nB != 0 {
		goto c0
	}
	iv = float64(0)
c1:
	*(*float64)(unsafe.Add(a, uint32(T))) = iv
	goto am
c0:
	iv = float64(1)
	goto c1
cP:
	if base.I32_wrap_i64(dT) != 195 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dT
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iw
	nH = *(*int32)(unsafe.Add(a, uint32(gr+base.I32_trunc_sat_f64_u(iw))))
	if nH != 6 {
		goto E
	}
	dZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dZ
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kc
	d0 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dZ
	nI = Fn2625(m, b+848, b+832)
	a = m.M
	if nI == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(gs)
	goto s
cQ:
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(j)
	ix = base.F64_convert_i32_s(cz)
	if e != 195 {
		goto c2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ix
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dV
	dW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dW
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dW
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = j8
	Fn1117(m, b+1680, b+880, b+864)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto s
c2:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ix
	dX = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dX
	dY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dY
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dY
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ka
	Fn1117(m, b+1680, b+912, b+896)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto s
E:
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d1
	goto s
b5:
	U = cA
	goto b6
b7:
	cH = U + cB
	if cB < 4 {
		bh = U
		cI = 374761393
		goto c3
	}
	bg = U
	gM = 374761393
c4:
	gN = bg + 4
	nK = *(*int32)(unsafe.Add(a, uint32(be+4+bg)))
	gO = base.I32_rotl(nK*-1028477379+gM, int32(17)) * 668265263
	if bg+8 <= cH {
		bg = gN
		gM = gO
		goto c4
	}
	bh = gN
	cI = gO
c3:
	if cH == bh {
		cJ = cI
		goto c5
	}
	nL = *(*int32)(unsafe.Add(a, uint32(be+bh)+4))
	gP = -1
	cJ = base.I32_rotl(nL&int32(int64(gP<<(uint((cH-bh)<<3)%32))^int64(gP))*-1028477379+cI, int32(17)) * 668265263
c5:
	gQ = (int32(uint32(cJ)>>15) ^ cJ) * -2048144777
	gR = (int32(uint32(gQ)>>13) ^ gQ) * -1028477379
	h = int32(uint32(gR)>>16) ^ gR
	goto W
b8:
	gx = gw + U
	gy = 0
	gz = gy
	cC = gy
	aB = U + 2
	cD = 374761393
c6:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(be+aB+2))))
	gB = int32(int64(gA&255<<(uint(cC)%32)) | int64(gz))
	gC = cC + 8
	if gC != 32 {
		cE = gB
		bf = gC
		aC = cD
		goto c7
	}
	gD = 0
	cE = gD
	bf = gD
	aC = base.I32_rotl(gB*-1028477379+cD, int32(17)) * 668265263
c7:
	gE = int32(uint32(gA) >> 8)
	if gE == 0 {
		cF = cE
		cG = bf
		goto c8
	}
	gF = int32(int64(gE<<(uint(bf)%32)) | int64(cE))
	gG = bf + 8
	if gG == 32 {
		goto c9
	}
	cF = gF
	cG = gG
c8:
	if gx <= aB {
		goto da
	}
	gJ = cF
	gK = cG
	gL = aC
db:
	gz = gJ
	cC = gK
	aB = aB + 2
	cD = gL
	goto c6
da:
	if cG == 0 {
		aD = aC
		goto y
	}
	aD = base.I32_rotl(cF*-1028477379+aC, int32(17)) * 668265263
	goto y
c9:
	gH = base.I32_rotl(gF*-1028477379+aC, int32(17)) * 668265263
	gI = 0
	if aB < gx {
		gJ = gI
		gK = gI
		gL = gH
		goto db
	}
	aD = gH
	goto y
dc:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lL
	Fn1159(m, l0, b+144, b+128, b+112)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto b
h:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ly
	K = y + -1
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	pZ = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bC = ab + base.I32_trunc_sat_f64_u(pZ)
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if ik != 0 {
		goto dd
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	dk = K * 20
	po = int32(*(*uint8)(unsafe.Add(a, uint32(ab+dj+dk+16))))
	if po&1 == 0 {
		goto de
	}
	il = dk + 8
	im = dj
df:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 6
	in = *(*int32)(unsafe.Add(a, uint32(ab+il+im)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(in)
	if in != 0 {
		goto dg
	}
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
	goto b
dh:
	y = cV + 1
	goto h
an:
	if cY != 0 {
		y = cY
		goto h
	}
	goto c
ao:
	if base.F64_lt(af, float64(0)) != 0 {
		goto di
	}
	hu = 2147483647
dj:
	if base.F64_ne(af, af) != 0 {
		goto dk
	}
	hv = hu
dl:
	cY = hv
	goto an
b9:
	if base.I32_wrap_i64(w) != 5 {
		goto dm
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if hj == 0 {
		goto c
	}
	n4 = 0
	n5 = *(*int32)(unsafe.Add(a, _consts[50]))
	n6 = *(*int32)(unsafe.Add(a, uint32(l+n5+bi*24)+8))
	bo = n6 + l + 17
	cV = n4
dn:
	n7 = *(*int32)(unsafe.Add(a, uint32(bo+-5)))
	if n7 != base.I32_trunc_sat_f64_u(z) {
		goto do
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if n8&255 == 5 {
		goto dh
	}
do:
	hk = cV + 1
	if hj != hk {
		bo = bo + 12
		cV = hk
		goto dn
	}
	goto c
l:
	if W == 0 {
		goto c
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	af = base.F64_add(base.F64_div(base.F64_convert_i32_s(W-n3), float64(20)), float64(1))
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	cY = base.I32_trunc_sat_f64_s(af)
	goto an
ca:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if g1&8 != 0 {
		goto dp
	}
	if cL < 1 {
		goto c
	}
	aF = aE
dq:
	cM = l + aF
	nP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if nP != h {
		goto dr
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cM+4)))
	if g2 == base.I32_trunc_sat_f64_u(z) {
		W = aF
		goto l
	}
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(cM+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(g2)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d3
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kj
	nQ = Fn2625(m, b+656, b+640)
	a = m.M
	if nQ != 0 {
		W = aF
		goto l
	}
dr:
	g3 = aF + 20
	if g3 < gV {
		aF = g3
		goto dq
	}
	goto c
cb:
	gY = gW
	goto cc
dp:
	if g1&32 == 0 {
		goto ds
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kl
	g4 = b + 1696
	nR = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[14]))
	pL = *(*float64)(unsafe.Add(a, uint32(b+704)))
	bk = g5 + base.I32_trunc_sat_f64_u(pL)
	nS = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	cN = g5 + nS
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+19)))
	bl = cO & 31
	g6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	g7 = int32(1) << (uint(cO) % 32)
	if g7 < 16 {
		bm = nR
		goto ap
	}
	if 15 < uint32(bl) {
		goto dt
	}
	aN = base.F64_convert_i32_u(int32(5) << (uint(bl) % 32))
du:
	if base.F64_gt(aN, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(aN, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	bm = base.I32_trunc_sat_f64_s(aN)
ap:
	cP = int32(int64(cN) + int64(int32(20)<<(uint(cO)%32)))
	if bm == 0 {
		goto dv
	}
	base.MemoryFill(m, cP, int32(0), bm)
dv:
	if g6 < 1 {
		goto dw
	}
	bn = 0
dx:
	nU = *(*int32)(unsafe.Add(a, uint32(cN+bn*20)))
	g8 = nU
dy:
	aG = g8 & int32(int64(int32(2)<<(uint(bl)%32))+int64(int32(-1)))
	if g7 < 32769 {
		goto dz
	}
	g9 = 2
	ha = cP + int32(uint32(aG)>>(uint(g9)%32))*20 + aG<<(uint(g9)%32)&12
	nV = *(*int32)(unsafe.Add(a, uint32(ha)))
	if nV != 0 {
		goto ar
	}
	hb = bn + 1
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	cQ = hb
dA:
	if cQ != g6 {
		bn = cQ
		goto dx
	}
dw:
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(g4))) = d4
	*(*int64)(unsafe.Add(a, uint32(g4)+8)) = d4
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	nY = nX & 223
	*(*uint8)(unsafe.Add(a, uint32(bk)+4)) = uint8(nY)
ds:
	he = l + aE
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(he)+19)))
	hf = int32(int64(he) + int64(int32(20)<<(uint(cR)%32)))
	hg = h
dB:
	aH = hg & int32(int64(int32(2)<<(uint(cR)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cR)%32) < 32769 {
		goto dC
	}
	hh = 2
	nZ = *(*int32)(unsafe.Add(a, uint32(hf+int32(uint32(aH)>>(uint(hh)%32))*20+aH<<(uint(hh)%32)&12)))
	cS = nZ
dD:
	if cS == 0 {
		goto c
	}
	cT = aE + -20 + cS*20
	cU = l + cT
	n1 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if n1 != h {
		goto dE
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if hi == base.I32_trunc_sat_f64_u(z) {
		W = cT
		goto l
	}
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(cU)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(hi)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d5
	km = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kn
	n2 = Fn2625(m, b+688, b+672)
	a = m.M
	if n2 != 0 {
		W = cT
		goto l
	}
dE:
	hg = aH + 1
	goto dB
aq:
	nT = Fn2521(m, aN)
	a = m.M
	bm = nT
	goto ap
dt:
	aN = base.F64_convert_i32_s(int32(10) << (uint(bl) % 32))
	goto du
dF:
	hd = bn + 1
	*(*uint16)(unsafe.Add(a, uint32(hc))) = uint16(hd)
	cQ = hd
	goto dA
ar:
	g8 = aG + 1
	goto dy
dz:
	hc = cP + aG>>3*20 + aG<<1&14
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(hc))))
	if nW == 0 {
		goto dF
	}
	goto ar
dC:
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(hf+aH>>3*20+aH<<1&14))))
	cS = n0
	goto dD
dm:
	if bi == 1 {
		goto c
	}
	hl = *(*int32)(unsafe.Add(a, _consts[50]))
	hm = bi * 24
	hn = hl + hm
	ho = l + hn
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ho)+6)))
	if 11 < uint32(bp) {
		goto dG
	}
	if bp == 0 {
		goto c
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ho)+8))
	cW = l + n9 + 8
	cX = 0
dH:
	oa = *(*int32)(unsafe.Add(a, uint32(cW)))
	if oa == h {
		goto dI
	}
	hp = cX + 1
	if bp != hp {
		cW = cW + 12
		cX = hp
		goto dH
	}
	goto c
as:
	oc = *(*int32)(unsafe.Add(a, uint32(l+hr+hm)+8))
	hs = l + oc + bq*12
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if ht == base.I32_trunc_sat_f64_u(z) {
		y = bq
		goto h
	}
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(hs+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(ht)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d6
	ko = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kp
	od = Fn2625(m, b+736, b+720)
	a = m.M
	if od == 0 {
		goto c
	}
	y = bq
	goto h
dI:
	hr = hl
	bq = cX + 1
	goto as
dG:
	hq = Fn1616(m, hn, bp, h)
	a = m.M
	if hq == 0 {
		goto c
	}
	ob = *(*int32)(unsafe.Add(a, _consts[50]))
	hr = ob
	bq = hq
	goto as
di:
	hu = -2147483648
	goto dj
dk:
	hv = 0
	goto dl
aa:
	if h != 212292208 {
		goto at
	}
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ec
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kH
	ed = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ec
	os = Fn2625(m, b+560, b+544)
	a = m.M
	if os == 0 {
		goto at
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kJ
	goto b
cf:
	if B == 0 {
		goto dJ
	}
	if B != 7 {
		goto au
	}
	pN = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(pN) != 0 {
		goto au
	}
dJ:
	Fn1443(m, b+1616, cK)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
dK:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if ea == 0 {
		goto ch
	}
	am = ea
	goto Z
X:
	oh = *(*int32)(unsafe.Add(a, _consts[14]))
	pM = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	hx = oh + base.I32_trunc_sat_f64_u(pM)
	kv = int64(*(*uint8)(unsafe.Add(a, uint32(hx)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kv
	oi = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(oi)
	goto Y
cg:
	kt = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ku
	Fn1160(m, b+1696, b+576)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if og == 7 {
		goto X
	}
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d8
	goto Y
au:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d9
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kx
	hy = base.I32_wrap_i64(d9)
	if hy == 7 {
		goto av
	}
	if hy != 33 {
		goto dL
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kz
	Fn1162(m, b+1680, b+624)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	pO = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bK = kA
	iA = pO
dM:
	if base.I32_wrap_i64(bK) == 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = iA
dN:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kF
	goto dK
aw:
	Fn1443(m, b+1696, cK)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	goto dN
av:
	op = *(*int32)(unsafe.Add(a, _consts[14]))
	pP = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	hz = op + base.I32_trunc_sat_f64_u(pP)
	kD = int64(*(*uint8)(unsafe.Add(a, uint32(hz)+5)))
	oq = *(*int32)(unsafe.Add(a, uint32(hz)+8))
	bK = kD
	iA = base.F64_convert_i32_s(oq)
	goto dM
dL:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kC
	Fn1160(m, b+1696, b+608)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if oo != 7 {
		goto aw
	}
	goto av
at:
	if base.I32_wrap_i64(am) == 33 {
		goto dc
	}
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	bL = am
	ag = iB
dO:
	br = base.I32_wrap_i64(bL)
	if br == 7 {
		bO = bL
		dn = ag
		goto ax
	}
	if br == 36 {
		goto dP
	}
	if br != 72 {
		goto j
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kL
	J = Fn1114(m, b+448)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if J == -1 {
		goto dQ
	}
	cZ = base.I32_trunc_sat_f64_u(ag)
	c0 = f + cZ
	ou = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(ou) <= uint32(J) {
		goto j
	}
	ov = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if uint32(ov) <= uint32(J) {
		goto j
	}
	ow = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	kM = *(*int64)(unsafe.Add(a, uint32(f+ow+J<<3)))
	if kM == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(cZ)
	dm = base.F64_convert_i32_s(J)
	if -1 < J {
		X = J
		goto dR
	}
	if base.F64_gt(dm, float64(0)) != 0 {
		goto dS
	}
	hA = 0
dT:
	X = hA
dR:
	if 2147483646 < uint32(X) {
		goto ay
	}
	if base.F64_ne(dm, base.F64_convert_i32_u(X)) != 0 {
		goto ay
	}
	u = b + 1584
	hB = *(*int32)(unsafe.Add(a, _consts[14]))
	c1 = hB + cZ
	ox = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uint32(ox) <= uint32(X) {
		goto dU
	}
	oy = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if uint32(X) < uint32(oy) {
		goto dV
	}
dU:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ee
	*(*int64)(unsafe.Add(a, uint32(u))) = ee
n:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kR
	goto b
dW:
	y = df + 1
	goto h
F:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(l0))) = et
	goto b
ax:
	c4 = base.I32_trunc_sat_f64_u(dn)
	if bO != 7 {
		goto dX
	}
	if c4 == 0 {
		goto F
	}
dX:
	if c4 == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	A = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	Z = f + c4
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+6)))
	if bt != 0 {
		goto dY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = dn
	oO = *(*int32)(unsafe.Add(a, uint32(Z)))
	c5 = oO * 20
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hE = c5 + aI
	if base.I32_wrap_i64(x) != 5 {
		goto dZ
	}
	if c5 < 1 {
		goto d
	}
	hF = base.I32_trunc_sat_f64_u(A)
	hG = 2147483647
	if uint32(hF) < uint32(hG) {
		goto d0
	}
	hH = hG
d1:
	bu = aI
d2:
	hI = f + bu
	oP = *(*int32)(unsafe.Add(a, uint32(hI+4)))
	if oP != hH {
		goto d3
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+18))))
	if oQ&255 == 5 {
		aa = bu
		goto o
	}
d3:
	hJ = bu + 20
	if hJ < hE {
		bu = hJ
		goto d2
	}
d:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eq
	lh = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lh
	ig = base.I32_wrap_i64(eq)
	if ig == 7 {
		goto az
	}
	if ig != 33 {
		goto d4
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lj
	Fn1162(m, b+1680, b+224)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
aA:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ln
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bP
	if base.I32_wrap_i64(bP) != 0 {
		bQ = bP
		goto d5
	}
	Fn1443(m, b+1696, br)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lp
	pX = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	ii = base.I32_trunc_sat_f64_u(ag)
	if base.I32_trunc_sat_f64_u(pX) == ii {
		goto d6
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	bQ = lq
d5:
	if base.I32_wrap_i64(bQ) == 33 {
		goto d7
	}
	pY = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	es = bQ
	do = pY
	ij = base.I32_trunc_sat_f64_u(ag)
d8:
	if ij != base.I32_trunc_sat_f64_u(do) {
		bL = es
		ag = do
		goto dO
	}
	goto F
j:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k7
	Fn1160(m, b+1696, b+384)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bN
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = k8
	if bN == 0 {
		goto F
	}
	pU = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	bO = bN
	dn = pU
	goto ax
dP:
	iD = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	kW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1624)))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	pS = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 0
	hC = base.I32_trunc_sat_f64_u(pS)
	hD = *(*int32)(unsafe.Add(a, uint32(f+hC)))
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	c2 = Fn1114(m, b+528)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if c2 == -1 {
		goto d9
	}
	if hD <= c2 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(hC)
	iE = base.F64_convert_i32_s(c2)
	if kW != 195 {
		goto ea
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 195
	c3 = b + 1648
eb:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(c3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k3
	Fn1117(m, b+1552, b+512, b+496)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if oM != 0 {
		goto aB
	}
	pT = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	iF = pT
ec:
	if base.I32_trunc_sat_f64_u(iF) == 0 {
		goto j
	}
aB:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k5
	goto b
dQ:
	oB = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if oB != 195 {
		goto j
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kT
	Y = b + 1696
	bs = b + 400
	oC = m.G0
	p = oC - 48
	m.G0 = p
	oD = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if oD == 195 {
		goto ed
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
aC:
	m.G0 = p + 48
	pR = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(pR, float64(0)) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	oH = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ag))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(oH)
	goto b
dS:
	hA = -1
	goto dT
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = dm
	eg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eg
	kN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eg
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kP
	Fn1152(m, b+1584, b+432, b+416)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto n
dV:
	oz = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	E = *(*int64)(unsafe.Add(a, uint32(hB+oz+X<<3)))
	if E == 0 {
		ef = 0
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = ef
		*(*int64)(unsafe.Add(a, uint32(u))) = ef
		goto n
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(u))) = E
		goto n
	}
	if E&4398046511104 != 0 {
		Fn2513(m, u, E)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto n
ed:
	oE = *(*int32)(unsafe.Add(a, _consts[14]))
	pQ = *(*float64)(unsafe.Add(a, uint32(bs)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE+base.I32_trunc_sat_f64_u(pQ))))
	if oF != 6 {
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(Y))) = 0
		goto aC
	}
	eh = 195
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = eh
	ei = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ei
	kU = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = kV
	*(*int64)(unsafe.Add(a, uint32(p))) = ei
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eh
	oG = Fn2625(m, p+16, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	if oG != 0 {
		goto ee
	}
	iC = float64(0)
ef:
	*(*float64)(unsafe.Add(a, uint32(Y))) = iC
	goto aC
ee:
	iC = float64(1)
	goto ef
ea:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 67
	c3 = b + 1632
	goto eb
u:
	el = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = el
	iF = float64(0)
	goto ec
d9:
	if base.I32_wrap_i64(bM) != 195 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iD
	oJ = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(iD))))
	if oJ != 6 {
		goto u
	}
	ej = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ej
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kZ
	ek = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ej
	oK = Fn2625(m, b+480, b+464)
	a = m.M
	if oK == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_s(hD)
	goto aB
aD:
	if di != 0 {
		y = di
		goto h
	}
	goto d
aE:
	if base.F64_lt(ah, float64(0)) != 0 {
		goto eg
	}
	id = 2147483647
eh:
	if base.F64_ne(ah, ah) != 0 {
		goto ei
	}
	ie = id
ej:
	di = ie
	goto aD
dY:
	if base.I32_wrap_i64(x) != 5 {
		goto ek
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if h2 == 0 {
		goto d
	}
	o6 = 0
	o7 = *(*int32)(unsafe.Add(a, _consts[50]))
	o8 = *(*int32)(unsafe.Add(a, uint32(f+o7+bt*24)+8))
	bz = f + 17 + o8
	df = o6
el:
	o9 = *(*int32)(unsafe.Add(a, uint32(bz+-5)))
	if o9 != base.I32_trunc_sat_f64_u(A) {
		goto em
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if pa&255 == 5 {
		goto dW
	}
em:
	h3 = df + 1
	if h2 != h3 {
		bz = bz + 12
		df = h3
		goto el
	}
	goto d
o:
	if aa == 0 {
		goto d
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ah = base.F64_add(base.F64_div(base.F64_convert_i32_s(aa-o5), float64(20)), float64(1))
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto aE
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto aE
	}
	di = base.I32_trunc_sat_f64_s(ah)
	goto aD
dZ:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if hK&8 != 0 {
		goto en
	}
	if c5 < 1 {
		goto d
	}
	aJ = aI
eo:
	c6 = f + aJ
	oR = *(*int32)(unsafe.Add(a, uint32(c6)))
	if oR != h {
		goto ep
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	if hL == base.I32_trunc_sat_f64_u(A) {
		aa = aJ
		goto o
	}
	em = int64(*(*uint8)(unsafe.Add(a, uint32(c6+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(hL)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = em
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = la
	oS = Fn2625(m, b+288, b+272)
	a = m.M
	if oS != 0 {
		aa = aJ
		goto o
	}
ep:
	hM = aJ + 20
	if hM < hE {
		aJ = hM
		goto eo
	}
	goto d
d0:
	hH = hF
	goto d1
en:
	if hK&32 == 0 {
		goto eq
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lc
	hN = b + 1696
	oT = 0
	hO = *(*int32)(unsafe.Add(a, _consts[14]))
	pV = *(*float64)(unsafe.Add(a, uint32(b+336)))
	bv = hO + base.I32_trunc_sat_f64_u(pV)
	oU = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	c7 = hO + oU
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+19)))
	bw = c8 & 31
	hP = *(*int32)(unsafe.Add(a, uint32(bv)))
	hQ = int32(1) << (uint(c8) % 32)
	if hQ < 16 {
		bx = oT
		goto aF
	}
	if 15 < uint32(bw) {
		goto er
	}
	aO = base.F64_convert_i32_u(int32(5) << (uint(bw) % 32))
es:
	if base.F64_gt(aO, float64(-2.147483649e+09)) == 0 {
		goto aG
	}
	if base.F64_lt(aO, float64(2.147483648e+09)) == 0 {
		goto aG
	}
	bx = base.I32_trunc_sat_f64_s(aO)
aF:
	c9 = int32(int64(c7) + int64(int32(20)<<(uint(c8)%32)))
	if bx == 0 {
		goto et
	}
	base.MemoryFill(m, c9, int32(0), bx)
et:
	if hP < 1 {
		goto eu
	}
	by = 0
ev:
	oW = *(*int32)(unsafe.Add(a, uint32(c7+by*20)))
	hR = oW
ew:
	aK = hR & int32(int64(int32(2)<<(uint(bw)%32))+int64(int32(-1)))
	if hQ < 32769 {
		goto ex
	}
	hS = 2
	hT = c9 + int32(uint32(aK)>>(uint(hS)%32))*20 + aK<<(uint(hS)%32)&12
	oX = *(*int32)(unsafe.Add(a, uint32(hT)))
	if oX != 0 {
		goto aH
	}
	hU = by + 1
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
	da = hU
ey:
	if da != hP {
		by = da
		goto ev
	}
eu:
	en = 0
	*(*int64)(unsafe.Add(a, uint32(hN))) = en
	*(*int64)(unsafe.Add(a, uint32(hN)+8)) = en
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	o0 = oZ & 223
	*(*uint8)(unsafe.Add(a, uint32(bv)+4)) = uint8(o0)
eq:
	hX = f + aI
	db = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+19)))
	hY = int32(int64(hX) + int64(int32(20)<<(uint(db)%32)))
	hZ = h
ez:
	aL = hZ & int32(int64(int32(2)<<(uint(db)%32))+int64(int32(-1)))
	if int32(1)<<(uint(db)%32) < 32769 {
		goto eA
	}
	h0 = 2
	o1 = *(*int32)(unsafe.Add(a, uint32(hY+int32(uint32(aL)>>(uint(h0)%32))*20+aL<<(uint(h0)%32)&12)))
	dc = o1
eB:
	if dc == 0 {
		goto d
	}
	dd = aI + -20 + dc*20
	de = f + dd
	o3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if o3 != h {
		goto eC
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if h1 == base.I32_trunc_sat_f64_u(A) {
		aa = dd
		goto o
	}
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(de)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(h1)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eo
	ld = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = le
	o4 = Fn2625(m, b+320, b+304)
	a = m.M
	if o4 != 0 {
		aa = dd
		goto o
	}
eC:
	hZ = aL + 1
	goto ez
aG:
	oV = Fn2521(m, aO)
	a = m.M
	bx = oV
	goto aF
er:
	aO = base.F64_convert_i32_s(int32(10) << (uint(bw) % 32))
	goto es
eD:
	hW = by + 1
	*(*uint16)(unsafe.Add(a, uint32(hV))) = uint16(hW)
	da = hW
	goto ey
aH:
	hR = aK + 1
	goto ew
ex:
	hV = c9 + aK>>3*20 + aK<<1&14
	oY = int32(*(*uint16)(unsafe.Add(a, uint32(hV))))
	if oY == 0 {
		goto eD
	}
	goto aH
eA:
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(hY+aL>>3*20+aL<<1&14))))
	dc = o2
	goto eB
ek:
	if bt == 1 {
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[50]))
	h5 = bt * 24
	h6 = h4 + h5
	h7 = f + h6
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(h7)+6)))
	if 11 < uint32(bA) {
		goto eE
	}
	if bA == 0 {
		goto d
	}
	pb = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	dg = f + pb + 8
	dh = 0
eF:
	pc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if pc == h {
		goto eG
	}
	h8 = dh + 1
	if bA != h8 {
		dg = dg + 12
		dh = h8
		goto eF
	}
	goto d
aI:
	pe = *(*int32)(unsafe.Add(a, uint32(f+ia+h5)+8))
	ib = f + pe + bB*12
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	if ic == base.I32_trunc_sat_f64_u(A) {
		y = bB
		goto h
	}
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(ib+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(ic)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ep
	lf = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lg
	pf = Fn2625(m, b+368, b+352)
	a = m.M
	if pf == 0 {
		goto d
	}
	y = bB
	goto h
eG:
	ia = h4
	bB = dh + 1
	goto aI
eE:
	h9 = Fn1616(m, h6, bA, h)
	a = m.M
	if h9 == 0 {
		goto d
	}
	pd = *(*int32)(unsafe.Add(a, _consts[50]))
	ia = pd
	bB = h9
	goto aI
eg:
	id = -2147483648
	goto eh
ei:
	ie = 0
	goto ej
az:
	pW = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	ih = f + base.I32_trunc_sat_f64_u(pW)
	lm = int64(*(*uint8)(unsafe.Add(a, uint32(ih)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lm
	pj = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(pj)
	goto aA
d4:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ll
	Fn1160(m, b+1696, b+208)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if pi == 7 {
		goto az
	}
	er = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = er
	goto aA
d6:
	pm = Fn1359(m)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 7
	iG = base.F64_convert_i32_u(pm)
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = iG
	es = 7
	do = iG
	ij = ii
	goto d8
d7:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lw
	Fn1159(m, l0, b+192, b+176, b+160)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	goto b
eH:
	px = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ip = ab + px
	iq = K << 3
	lF = int64(*(*uint8)(unsafe.Add(a, uint32(ip+K+iq&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lF
	p0 = *(*float64)(unsafe.Add(a, uint32(ip+iq+K&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = p0
	goto b
de:
	pv = m.G0
	i = pv - 48
	m.G0 = i
	pw = *(*int32)(unsafe.Add(a, _consts[14]))
	io = pw + (dj + dk)
	iH = *(*float64)(unsafe.Add(a, uint32(io)+8))
	an = int64(*(*uint8)(unsafe.Add(a, uint32(io)+17)))
	if an != 58 {
		goto eI
	}
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = an
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = iH
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = an
	ev = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ev
	*(*int64)(unsafe.Add(a, uint32(i))) = ev
	Fn2622(m, i+32, i)
	a = m.M
	lD = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lE
eJ:
	m.G0 = i + 48
	goto b
dd:
	pp = 0
	pq = *(*int32)(unsafe.Add(a, _consts[50]))
	pr = *(*int32)(unsafe.Add(a, uint32(ab+pq+ik*24)+8))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(ab+pr+K*12+16))))
	if ps&1 == pp {
		goto eH
	}
	pt = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	il = K<<3 + K&-8 + 8
	im = pt
	goto df
dg:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lC
	Fn1724(m, l0, b+256, b+240)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto b
eI:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*float64)(unsafe.Add(a, uint32(l0))) = iH
	goto eJ
}
func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, e, dn, i6, i7, do, i8, i9, dp, ja, jb, jc, jd, je, jf, bF int64
	var jg, jh, ji, jj, dq, dr, jk, jl, Z, jm, jn, jo, jp, ds, dt, jq int64
	var jr, js, jt, ju, jv, jw, jx, bG, jy, du, dv, jz, jA, aa, jB, jC int64
	var jD, jE, aI, jF, jG, jH, bH, jI, jJ, jK, jL, jM, jN, jO, dw, dx int64
	var jP, jQ, jR, jS, p, jT, jU, dy, jV, jW, J, bI, dz, dA, jX, jY int64
	var ab, jZ, j0, j1, j2, j3, j4, bJ, j5, dB, dC, dD, j6, j7, dE, j8 int64
	var j9, dF, dG, aJ, bK, y, dH, ka, kb, dI, dJ, dK, dL, kc, kd, ke int64
	var kf, kg, k, kh, ki, dM, kj, kk, kl, km, dN, dO, kn, ko, dP, kp int64
	var kq, kr, dQ, dR, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, dS, kC int64
	var kD, dT, kE, kF, kG, kH, aK, kI, kJ, dU, bL, kK, kL, dV, kM, kN int64
	var kO, kP, kQ, dW, dX, dY, dZ, kR, kS, kT, kU, d0, f, d1, kV, kW int64
	var kX, kY, d2, d3, kZ, k0, d4, k1, k2, d5, k3, k4, k5, k6, k7, d6 int64
	var k8, k9, la, d7, lb, lc, ld, le, lf, lg, lh, bM, li, lj, lk, ll int64
	var lm, d8, d9, ln, lo, aL, lp, lq, lr, ls, lt, lu, lv, lw, ea, lx int64
	var ly, lz, lA, lB, lC, lD, bN, ac, lE, lF, lG, lH, lI, lJ, lK, lL int64
	var lM, lN, lO, lP, lQ, eb, ec, ed, ee, lR, lS, lT, lU, ef, eg, lV int64
	var lW, eh, lX, lY, ei, lZ, l4, l5, l6, l7, ej, l8, l9, bO, ma, mb int64
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, bP, mm, bQ, mn, mo, ek int64
	var mp, mq, mr, ms, mt, mu, mv, mw, el, mx, my, em, mz, mA, mB, mC int64
	var mD, mE, mF, mG, mH, mI, bR, mJ, mK, mL, mM int64
	var mN, b, aM, r, w, K, en, L, g, bS, eo, ep, eq, er, es, bT int32
	var bU, ad, et, eu, ev, ew, bV, aN, ae, ex, ey, ez, bW, bX, eA, eB int32
	var eC, eD, eE, bY, aO, eF, eG, mO, eH, aP, bZ, mP, eI, D, eJ, eK int32
	var af, E, eL, b0, ag, eM, eN, ah, b1, mQ, eO, mR, eP, b2, b3, aQ int32
	var eQ, eR, eS, aR, b4, aS, mS, eT, ai, eU, eV, mT, eW, eX, mU, eY int32
	var b5, mV, mW, eZ, b6, e0, e1, aj, e2, mX, mY, b7, b8, b9, mZ, e3 int32
	var m0, ak, m1, e4, e5, e6, e7, aT, m2, ca, cb, m3, e8, e9, m4, aU int32
	var fa, m5, fb, fc, m6, fd, fe, cc, cd, m7, ff, ce, fg, m8, fh, al int32
	var m9, s, fi, fj, na, fk, fl, fm, nb, fn, fo, nc, fp, fq, nd, ne int32
	var nf, fr, ng, nh, cf, ni, nj, nk, cg, nl, nm, fs, nn, no, np, nq int32
	var ft, nr, ns, nt, fu, nu, nv, nw, nx, fv, ny, nz, nA, fw, fx, fy int32
	var nB, ch, nC, fz, nD, aV, fA, ci, nE, nF, nG, nH, nI, nJ, fB, cj int32
	var fC, fD, fE, t, ck, cl, fF, N, aW, fG, fH, fI, fJ, fK, cm, am int32
	var cn, fL, fM, fN, fO, co, aX, an, fP, fQ, fR, cp, cq, fS, fT, fU int32
	var fV, fW, nK, nL, cr, aY, fX, fY, nM, fZ, aZ, cs, nN, f0, F, f1 int32
	var f2, ao, a0, nO, nP, l, d, z, u, nQ, G, a1, nR, ct, ap, f3 int32
	var f4, f5, f6, a2, f7, nS, nT, f8, f9, aq, cu, nU, ga, nV, gb, gc int32
	var nW, gd, a3, nX, cv, cw, a4, ge, gf, nY, a5, cx, a6, nZ, gg, ar int32
	var gh, gi, n0, gj, gk, n1, gl, cy, n2, n3, gm, cz, gn, gp, as, gq int32
	var n4, n5, cA, cB, cC, n6, gr, n7, O, n8, gs, gt, gu, n9, oa, a7 int32
	var gv, ob, oc, gw, gx, gy, gz, gA, gB, a8, od, cD, cE, oe, gC, gD int32
	var of, gE, gF, og, gG, gH, gI, oh, q, oi, oj, cF, ok, ol, om, on int32
	var cG, oo, op, oq, gJ, or, os, ot, ou, ov, gK, n, gL, gM, gN, gO int32
	var gP, ow, a9, gQ, ox, gR, at, P, oy, A, gS, gT, oz, ba, oA, gU int32
	var oB, cH, gV, gW, oC, oD, gX, oE, gY, gZ, oF, oG, oH, g0, g1, oI int32
	var cI, oJ, oK, oL, cJ, oM, oN, g2, oO, oP, oQ, g3, g4, h, c, B int32
	var Q, bb, oR, cK, au, g5, g6, g7, g8, bc, g9, oS, oT, ha, hb, av int32
	var cL, oU, hc, oV, hd, he, oW, hf, bd, oX, cM, cN, be, hg, hh, oY int32
	var bf, cO, bg, oZ, hi, aw, hj, hk, o0, hl, hm, o1, hn, cP, o2, o3 int32
	var ho, cQ, hp, hq, ax, hr, o4, o5, cR, cS, cT, o6, hs, o7, R, o8 int32
	var ht, o9, pa, pb, bh, cU, pc, pd, hu, hv, hw, hx, hy, bi, pe, cV int32
	var cW, pf, hz, hA, pg, hB, bj, ph, hC, hD, pi, hE, hF, cX, hG, pj int32
	var pk, pl, hH, pm, hI, pn, po, pp, hJ, pq, pr, hK, cY, hL, ps, bk int32
	var pt, hM, bl, hN, hO, pu, hP, ay, hQ, pv, hR, hS, pw, px, py, cZ int32
	var hT, pz, pA, S, hU, hV, c0, T, bm, pB, c1, az, hW, bn, hX, pC int32
	var pD, hY, hZ, aA, c2, pE, h0, pF, h1, h2, pG, h3, bo, pH, c3, c4 int32
	var bp, h4, h5, pI, bq, c5, br, pJ, h6, aB, h7, h8, pK, h9, ia, pL int32
	var ib, c6, pM, pN, ic, c7, id, ie, aC, ig, pO, pP, c8, c9, da, pQ int32
	var ih, pR, U, pS, ii, pT, pU, pV, bs, db, pW, pX, ij, ik, il, im int32
	var in, bt, pY, dc, dd, pZ, io, ip, p0, bu, iq, p1, ir, is, p2, it int32
	var iu, de, iv, p3, p4, p5, iw, p6, ix, p7, p8, iy, iz, df, aD, p9 int32
	var iA, bv, iB, iC, qa, iD, iE, qb, iF, iG, qc, iH, qd, qe, qf, qg int32
	var qh, qi, qj, aE, v, iI, iJ, qk, iK, iL, iM, ql, iN, iO, qm, iP int32
	var iQ, qn, qo, qp, iR, qq, qr, dg, qs, qt, qu, dh, qv, qw, iS, qx int32
	var qy, qz, qA, qB, qC int32
	var qD, bw, H, V, qE, qF, iT, bx, qG, by, qH, bz, qI, bA, qJ, o float64
	var di, bB, qK, bC, iU, qL, dj, iV, C, j, qM, aF, W, qN, iW, iX float64
	var qO, bD, qP, qQ, qR, qS, qT, x, iY, i, qU, aG, X, qV, qW, qX float64
	var iZ, dk, qY, i0, dl, qZ, i1, dm, q0, aH, Y, q1, i2, q2, i3, i4 float64
	var q3, bE, q4, i5 float64
	I = 0
	mN = m.G0
	b = mN - 1760
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = I
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aM = base.I32_wrap_i64(e)
	qD = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(qD)
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 7 {
		goto b
	}
	if r == 0 {
		goto b
	}
	if aM&-129 != 67 {
		goto b
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = base.I32_trunc_sat_f64_u(bw)
	en = 2147483647
	if uint32(K) < uint32(en) {
		goto aI
	}
	L = en
aJ:
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	bS = *(*int32)(unsafe.Add(a, uint32(g+K)))
	if aM != 67 {
		goto aK
	}
	eo = 1
	ep = bS << (uint(eo) % 32)
	if eo <= ep {
		goto aL
	}
	D = 374761393
n:
	eJ = (int32(uint32(D)>>15) ^ D) * -2048144777
	eK = (int32(uint32(eJ)>>13) ^ eJ) * -1028477379
	af = int32(uint32(eK)>>16) ^ eK
	E = g + r
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	switch eL {
	case 0:
		goto aM
	case 1:
		goto b
	default:
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[50]))
	e5 = eL * 24
	e6 = e4 + e5
	e7 = g + e6
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(e7)+6)))
	if 11 < uint32(aT) {
		goto aN
	}
	if aT == 0 {
		goto b
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	ca = 0
	cb = g + m2 + 8
aO:
	m3 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if m3 == af {
		goto aP
	}
	e8 = ca + 1
	if aT == e8 {
		goto b
	}
	ca = e8
	cb = cb + 12
	goto aO
aQ:
	Fn2532(m, 42, 3360)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn2532(m, 42, 3672)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn2532(m, 42, 3632)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 1760
	return
b:
	if w != 33 {
		goto aT
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aM != 7 {
		Z = e
		by = bx
		goto G
	}
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		Z = e
		by = bx
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	dq = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dr
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jk
	Fn1158(m, b+1712, b+96, b+80)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	qG = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	jl = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	Z = jl
	by = qG
G:
	ft = base.I32_wrap_i64(Z)
	if ft != 5 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = by
H:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dt
	jq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ds
	js = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jv
	Fn1163(m, b+1744, b+48, b+32, b+16, b)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	qH = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_eq(qH, float64(0)) != 0 {
		goto aV
	}
	jw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jx
	goto c
aI:
	L = K
	goto aJ
aK:
	bY = L + bS
	if bS < 4 {
		aP = L
		bZ = 374761393
		goto aW
	}
	aO = L
	eF = 374761393
aX:
	eG = aO + 4
	mO = *(*int32)(unsafe.Add(a, uint32(g+4+aO)))
	eH = base.I32_rotl(mO*-1028477379+eF, int32(17)) * 668265263
	if aO+8 <= bY {
		aO = eG
		eF = eH
		goto aX
	}
	aP = eG
	bZ = eH
aW:
	if bY == aP {
		D = bZ
		goto n
	}
	mP = *(*int32)(unsafe.Add(a, uint32(g+aP)+4))
	eI = -1
	D = base.I32_rotl(mP&int32(int64(eI<<(uint((bY-aP)<<3)%32))^int64(eI))*-1028477379+bZ, int32(17)) * 668265263
	goto n
aL:
	eq = ep + L
	er = 0
	es = er
	bT = er
	bU = 374761393
	ad = L + 2
aY:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(g+ad+2))))
	eu = int32(int64(et&255<<(uint(bT)%32)) | int64(es))
	ev = bT + 8
	if ev != 32 {
		bV = eu
		aN = ev
		ae = bU
		goto aZ
	}
	ew = 0
	bV = ew
	aN = ew
	ae = base.I32_rotl(eu*-1028477379+bU, int32(17)) * 668265263
aZ:
	ex = int32(uint32(et) >> 8)
	if ex == 0 {
		bW = bV
		bX = aN
		goto a0
	}
	ey = int32(int64(ex<<(uint(aN)%32)) | int64(bV))
	ez = aN + 8
	if ez == 32 {
		goto a1
	}
	bW = ey
	bX = ez
a0:
	if eq <= ad {
		goto a2
	}
	eC = bW
	eD = bX
	eE = ae
a3:
	es = eC
	bT = eD
	bU = eE
	ad = ad + 2
	goto aY
a2:
	if bX == 0 {
		D = ae
		goto n
	}
	D = base.I32_rotl(bW*-1028477379+ae, int32(17)) * 668265263
	goto n
a1:
	eA = base.I32_rotl(ey*-1028477379+ae, int32(17)) * 668265263
	eB = 0
	if ad < eq {
		eC = eB
		eD = eB
		eE = eA
		goto a3
	}
	D = eA
	goto n
v:
	jc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jd
	m7 = *(*int32)(unsafe.Add(a, _consts[50]))
	qE = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	ff = g + base.I32_trunc_sat_f64_u(qE)
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(ff)+6)))
	if ce != 0 {
		goto a4
	}
	fg = ff + 12
a5:
	m8 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if ce != 0 {
		goto a6
	}
	fh = 20
a7:
	al = cd + -1
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+m8+fh*al+16))))
	if m9&9 != 8 {
		goto b
	}
	je = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jf
	qF = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	s = base.I32_trunc_sat_f64_u(qF)
	fi = g + s
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iT = *(*float64)(unsafe.Add(a, uint32(l3)))
	na = int32(*(*uint16)(unsafe.Add(a, uint32(fi)+6)))
	if na != 0 {
		goto a8
	}
	fk = g + fj + al*20
	*(*uint8)(unsafe.Add(a, uint32(fk)+17)) = uint8(bF)
	*(*float64)(unsafe.Add(a, uint32(fk)+8)) = iT
a9:
	if uint32(base.I32_wrap_i64(bF)) < 3 {
		goto i
	}
	if s == 0 {
		goto i
	}
	nb = 0
	fn = *(*int32)(unsafe.Add(a, _consts[15]))
	if fn == nb {
		goto i
	}
	fo = int32(uint32(s) >> 4)
	if uint32(s) < uint32(fn) {
		goto ba
	}
	nc = *(*int32)(unsafe.Add(a, _consts[16]))
	fp = int32(uint32(s) >> 5)
	fq = nc + fp&134217472 + fp&224
	jg = *(*int64)(unsafe.Add(a, uint32(fq)))
	jh = *(*int64)(unsafe.Add(a, uint32(fq)+16))
	if jg&(int64(1)<<(uint(base.I64_extend_i32_u(fo))%64))&(jh^-1) == 0 {
		goto bb
	}
ba:
	nd = *(*int32)(unsafe.Add(a, _consts[17]))
	ne = 1
	*(*uint8)(unsafe.Add(a, uint32(nd+int32(uint32(s)>>9)))) = uint8(ne)
bb:
	nf = *(*int32)(unsafe.Add(a, _consts[13]))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(nf+fo))))
	if fr == 7 {
		goto i
	}
	if fr == 246 {
		goto i
	}
	ng = 7
	nh = *(*int32)(unsafe.Add(a, _consts[51]))
	cf = int32(uint32(s) >> 13)
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh+cf))))
	switch ni + -1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	}
i:
	ji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jj
	goto c
I:
	if cc == 0 {
		goto b
	}
	cd = cc
	goto v
J:
	if base.F64_lt(V, float64(0)) != 0 {
		goto be
	}
	fd = 2147483647
bf:
	if base.F64_ne(V, V) != 0 {
		goto bg
	}
	fe = fd
bh:
	cc = fe
	goto I
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if eM&8 != 0 {
		goto bi
	}
	eN = b0 * 20
	if eN < 1 {
		goto b
	}
	ah = ag
bj:
	b1 = g + ah
	mQ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if mQ != af {
		goto bk
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	if eO == K {
		ak = ah
		goto s
	}
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(b1+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(eO)
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dn
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = i7
	mR = Fn2625(m, b+1536, b+1520)
	a = m.M
	if mR != 0 {
		ak = ah
		goto s
	}
bk:
	eP = ah + 20
	if eP < eN+ag {
		ah = eP
		goto bj
	}
	goto b
s:
	if ak == 0 {
		goto b
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	V = base.F64_add(base.F64_div(base.F64_convert_i32_s(ak-m1), float64(20)), float64(1))
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto J
	}
	cc = base.I32_trunc_sat_f64_s(V)
	goto I
bi:
	if eM&32 == 0 {
		goto bl
	}
	b2 = g + ag
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+19)))
	aQ = b3 & 31
	eQ = int32(1) << (uint(b3) % 32)
	if eQ < 16 {
		aR = 0
		goto K
	}
	if 15 < uint32(aQ) {
		goto bm
	}
	H = base.F64_convert_i32_u(int32(5) << (uint(aQ) % 32))
bn:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aR = base.I32_trunc_sat_f64_s(H)
K:
	b4 = int32(int64(b2) + int64(int32(20)<<(uint(b3)%32)))
	if aR == 0 {
		goto bo
	}
	base.MemoryFill(m, b4, int32(0), aR)
bo:
	if b0 < 1 {
		goto bp
	}
	aS = 0
bq:
	mS = *(*int32)(unsafe.Add(a, uint32(b2+aS*20)))
	eT = mS
br:
	ai = eT & int32(int64(int32(2)<<(uint(aQ)%32))+int64(int32(-1)))
	if eQ < 32769 {
		goto bs
	}
	eU = 2
	eV = b4 + int32(uint32(ai)>>(uint(eU)%32))*20 + ai<<(uint(eU)%32)&12
	mT = *(*int32)(unsafe.Add(a, uint32(eV)))
	if mT != 0 {
		goto M
	}
	eW = aS + 1
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	b5 = eW
bt:
	if b5 != b0 {
		aS = b5
		goto bq
	}
bp:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	mW = mV & 223
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(mW)
bl:
	eZ = g + ag
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+19)))
	e0 = int32(int64(eZ) + int64(int32(20)<<(uint(b6)%32)))
	e1 = af
bu:
	aj = e1 & int32(int64(int32(2)<<(uint(b6)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b6)%32) < 32769 {
		goto bv
	}
	e2 = 2
	mX = *(*int32)(unsafe.Add(a, uint32(e0+int32(uint32(aj)>>(uint(e2)%32))*20+aj<<(uint(e2)%32)&12)))
	b7 = mX
bw:
	if b7 == 0 {
		goto b
	}
	b8 = ag + -20 + b7*20
	b9 = g + b8
	mZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if mZ != af {
		goto bx
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if e3 == K {
		ak = b8
		goto s
	}
	do = int64(*(*uint8)(unsafe.Add(a, uint32(b9)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(e3)
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = do
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = i9
	m0 = Fn2625(m, b+1568, b+1552)
	a = m.M
	if m0 != 0 {
		ak = b8
		goto s
	}
bx:
	e1 = aj + 1
	goto bu
L:
	if base.F64_lt(H, float64(0)) != 0 {
		goto by
	}
	eR = 2147483647
bz:
	if base.F64_ne(H, H) != 0 {
		goto bA
	}
	eS = eR
bB:
	aR = eS
	goto K
bm:
	H = base.F64_convert_i32_s(int32(10) << (uint(aQ) % 32))
	goto bn
by:
	eR = -2147483648
	goto bz
bA:
	eS = 0
	goto bB
bC:
	eY = aS + 1
	*(*uint16)(unsafe.Add(a, uint32(eX))) = uint16(eY)
	b5 = eY
	goto bt
M:
	eT = ai + 1
	goto br
bs:
	eX = b4 + ai>>3*20 + ai<<1&14
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(eX))))
	if mU == 0 {
		goto bC
	}
	goto M
bv:
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(e0+aj>>3*20+aj<<1&14))))
	b7 = mY
	goto bw
N:
	m5 = *(*int32)(unsafe.Add(a, uint32(g+fa+e5)+8))
	fb = g + m5 + aU*12
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	if fc == K {
		cd = aU
		goto v
	}
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(fb+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(fc)
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dp
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jb
	m6 = Fn2625(m, b+1504, b+1488)
	a = m.M
	if m6 == 0 {
		goto b
	}
	cd = aU
	goto v
aP:
	aU = ca + 1
	fa = e4
	goto N
aN:
	e9 = Fn1616(m, e6, aT, af)
	a = m.M
	if e9 == 0 {
		goto b
	}
	m4 = *(*int32)(unsafe.Add(a, _consts[50]))
	aU = e9
	fa = m4
	goto N
be:
	fd = -2147483648
	goto bf
bg:
	fe = 0
	goto bh
a4:
	fg = g + m7 + ce*24 + 8
	goto a5
a6:
	fh = 12
	goto a7
a8:
	fl = g + fj
	fm = al << 3
	*(*float64)(unsafe.Add(a, uint32(fl+fm+al&-8+8))) = iT
	*(*uint8)(unsafe.Add(a, uint32(fl+al+fm&-64))) = uint8(bF)
	goto a9
O:
	np = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(np+int32(uint32(s)>>4)))) = uint8(ng)
	goto i
bd:
	if s&8191 != 0 {
		goto i
	}
	goto O
bc:
	nj = 0
	nk = *(*int32)(unsafe.Add(a, _consts[52]))
	cg = nk + cf*12
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+2)))
	if nl&8 == nj {
		fs = cf
		goto bD
	}
	nm = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	fs = nm
bD:
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	no = base.I32_rem_u_s(s-fs<<13, nn)
	if no == 0 {
		goto O
	}
	goto i
j:
	Q = c + ch
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+6)))
	if bb != 0 {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = di
	oR = *(*int32)(unsafe.Add(a, uint32(Q)))
	cK = oR * 20
	au = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	g5 = cK + au
	if B == 0 {
		goto bF
	}
	if cK < 1 {
		goto e
	}
	g6 = base.I32_trunc_sat_f64_u(i)
	g7 = 2147483647
	if uint32(g6) < uint32(g7) {
		goto bG
	}
	g8 = g7
bH:
	bc = au
bI:
	g9 = c + bc
	oS = *(*int32)(unsafe.Add(a, uint32(g9+4)))
	if oS != g8 {
		goto bJ
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(g9+18))))
	if oT&255 == 5 {
		R = bc
		goto o
	}
bJ:
	ha = bc + 20
	if ha < g5 {
		bc = ha
		goto bI
	}
e:
	if w != 7 {
		goto bK
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d5
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = k3
	hG = base.I32_wrap_i64(d5)
	if hG == 7 {
		goto P
	}
	if hG != 33 {
		goto bL
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k5
	Fn1162(m, b+1728, b+624)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
Q:
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = la
bM:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ll
	if h == 212292208 {
		goto bN
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	bN = lm
bO:
	if bN == 0 {
		goto l
	}
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cZ = base.I32_trunc_sat_f64_u(i0)
	ac = bN
	dl = i0
R:
	if ac != 7 {
		goto bP
	}
	if cZ == 0 {
		goto l
	}
bP:
	hT = base.I32_wrap_i64(ac)
	if hT == 7 {
		eb = ac
		i1 = dl
		goto S
	}
	if hT != 33 {
		goto bQ
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lL
	Fn1163(m, b+1744, b+528, b+512, b+496, b+480)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lN
	goto c
T:
	f = d0
	i = iY
	h = g3
	c = g4
	B = 1
	goto j
p:
	kh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ki
	u = Fn1114(m, b+1104)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	G = d + ch
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if a1 != 0 {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = di
	nR = *(*int32)(unsafe.Add(a, uint32(G)))
	ct = nR * 20
	ap = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f3 = ct + ap
	if z == 0 {
		goto bS
	}
	if ct < 1 {
		goto t
	}
	f4 = base.I32_trunc_sat_f64_u(j)
	f5 = 2147483647
	if uint32(f4) < uint32(f5) {
		goto bT
	}
	f6 = f5
bU:
	a2 = ap
bV:
	f7 = d + a2
	nS = *(*int32)(unsafe.Add(a, uint32(f7+4)))
	if nS != f6 {
		goto bW
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(f7+18))))
	if nT&255 == 5 {
		O = a2
		goto q
	}
bW:
	f8 = a2 + 20
	if f8 < f3 {
		a2 = f8
		goto bV
	}
t:
	q = 0
g:
	if u == -1 {
		f = k
		i = j
		h = l
		c = d
		B = z
		goto j
	}
	if q != 0 {
		f = k
		i = j
		h = l
		c = d
		B = z
		goto j
	}
	oi = *(*int32)(unsafe.Add(a, _consts[53]))
	if oi != 0 {
		goto bX
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if oj&255 == 0 {
		goto w
	}
bX:
	cF = d + r
	ok = *(*int32)(unsafe.Add(a, uint32(cF)))
	if uint32(ok) <= uint32(u) {
		goto U
	}
	ol = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if uint32(ol) <= uint32(u) {
		goto U
	}
	om = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	kr = *(*int64)(unsafe.Add(a, uint32(d+om+u<<3)))
	if kr != 0 {
		goto w
	}
U:
	dQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dQ
	dR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dR
	ks = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kw
	Fn1304(m, b+1744, b+976, b+960, l, b+944, b+928)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	qN = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_eq(qN, float64(0)) != 0 {
		goto w
	}
	ky = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kz
	goto c
m:
	f1 = (int32(uint32(F)>>15) ^ F) * -2048144777
	f2 = (int32(uint32(f1)>>13) ^ f1) * -1028477379
	ao = int32(uint32(f2)>>16) ^ f2
	if w == 72 {
		goto bY
	}
	f = y
	i = C
	h = ao
	c = t
	B = 0
	goto j
bZ:
	cr = N + aW
	if aW < 4 {
		aZ = N
		cs = 374761393
		goto b0
	}
	aY = N
	fX = 374761393
b1:
	fY = aY + 4
	nM = *(*int32)(unsafe.Add(a, uint32(t+4+aY)))
	fZ = base.I32_rotl(nM*-1028477379+fX, int32(17)) * 668265263
	if aY+8 <= cr {
		aY = fY
		fX = fZ
		goto b1
	}
	aZ = fY
	cs = fZ
b0:
	if cr == aZ {
		F = cs
		goto m
	}
	nN = *(*int32)(unsafe.Add(a, uint32(t+aZ)+4))
	f0 = -1
	F = base.I32_rotl(nN&int32(int64(f0<<(uint((cr-aZ)<<3)%32))^int64(f0))*-1028477379+cs, int32(17)) * 668265263
	goto m
aV:
	Fn2532(m, 42, 46432)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bG
	jy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jy
	if base.I32_wrap_i64(bG) == 7 {
		J = e
		bI = bG
		goto V
	}
	if 11 < uint32(w+-80) {
		goto b2
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aM != 7 {
		aa = e
		bA = bz
		goto W
	}
	if base.I32_trunc_sat_f64_u(bz) == 0 {
		aa = e
		bA = bz
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e
	du = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = du
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dv
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jz
	Fn1158(m, b+1712, b+1440, b+1424)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	qI = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	aa = jA
	bA = qI
W:
	fu = base.I32_wrap_i64(aa)
	if fu != 5 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bA
X:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aI
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jF
	if aI&4294967167 != 67 {
		p = aI
		goto f
	}
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jH
	Fn1636(m, b+1744, b+1392)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if base.I32_wrap_i64(bH) != 1 {
		p = aI
		goto f
	}
	qJ = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = qJ
	jI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bH
	jL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jM
	Fn1157(m, b+1744, b+1360, b+1344, b+1328)
	a = m.M
	nw = m.ExcPending
	if nw == 0 {
		jN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jN
		jO = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = jO
		goto c
	}
a:
	return
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = by
	if ft&-129 == 67 {
		jm = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jm
		jn = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jn
		goto H
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jp
	Fn1013(m, b+1728, b+64)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	goto H
V:
	di = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	ch = base.I32_trunc_sat_f64_u(di)
	if ch == 0 {
		goto b4
	}
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_wrap_i64(J) != 7 {
		ab = J
		bC = bB
		goto Y
	}
	if base.I32_trunc_sat_f64_u(bB) == 0 {
		ab = J
		bC = bB
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = J
	dz = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dz
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dA
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jX
	Fn1158(m, b+1712, b+1312, b+1296)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	qK = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	ab = jY
	bC = qK
Y:
	fz = base.I32_wrap_i64(ab)
	if fz != 5 {
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bC
Z:
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l2))) = j4
	if w != 36 {
		goto b6
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iU = *(*float64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int32)(unsafe.Add(a, _consts[14]))
	fA = *(*int32)(unsafe.Add(a, uint32(aV+r)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bJ
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j5
	ci = Fn1114(m, b+1264)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if ci == -1 {
		goto b7
	}
	if ci < fA {
		goto b8
	}
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dB
x:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if nI != 0 {
		goto b9
	}
	qL = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.I32_trunc_sat_f64_u(qL) == 0 {
		goto ca
	}
b9:
	Fn2532(m, 42, 3016)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	jT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jU
	Fn1160(m, b+1664, b+1376)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if base.I32_wrap_i64(dy) == 7 {
		J = p
		bI = dy
		goto V
	}
	jV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jW
	goto c
b2:
	if w != 9 {
		p = e
		goto f
	}
	if e&4294967167 != 67 {
		p = e
		goto f
	}
	nx = *(*int32)(unsafe.Add(a, _consts[14]))
	fv = nx + r
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+20)))
	if ny&255 != 0 {
		p = e
		goto f
	}
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dw
	dx = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dx
	jP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dw
	nz = Fn2625(m, b+1472, b+1456)
	a = m.M
	if nz == 0 {
		p = e
		goto f
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if nA != 1 {
		p = e
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(o, base.F64_trunc(o)) != 0 {
		p = e
		goto f
	}
	if base.F64_gt(o, float64(2.147483647e+09)) != 0 {
		p = e
		goto f
	}
	if base.F64_lt(o, float64(-2.147483648e+09)) != 0 {
		p = e
		goto f
	}
	if base.F64_ne(o, float64(0)) != 0 {
		goto cb
	}
	if base.F64_lt(base.F64_div(float64(1), o), float64(0)) != 0 {
		p = e
		goto f
	}
cb:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	fy = base.I32_trunc_sat_f64_s(o)
cc:
	*(*int32)(unsafe.Add(a, uint32(fv)+8)) = fy
	jR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jS
	goto c
b3:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bA
	if fu&-129 == 67 {
		jB = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jB
		jC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jC
		goto X
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jE
	Fn1013(m, b+1728, b+1408)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	goto X
aa:
	if base.F64_lt(o, float64(0)) != 0 {
		goto cd
	}
	fw = 2147483647
ce:
	if base.F64_ne(o, o) != 0 {
		goto cf
	}
	fx = fw
cg:
	fy = fx
	goto cc
cd:
	fw = -2147483648
	goto ce
cf:
	fx = 0
	goto cg
b4:
	Fn2532(m, 42, 2984)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bC
	if fz&-129 == 67 {
		jZ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jZ
		j0 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = j0
		goto Z
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j2
	Fn1013(m, b+1728, b+1280)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	goto Z
ab:
	cl = base.I32_trunc_sat_f64_u(C)
	fF = 2147483647
	if uint32(cl) < uint32(fF) {
		goto ch
	}
	N = fF
ci:
	aW = *(*int32)(unsafe.Add(a, uint32(t+cl)))
	if ck != 67 {
		goto bZ
	}
	fG = 1
	fH = aW << (uint(fG) % 32)
	if fG <= fH {
		goto cj
	}
	F = 374761393
	goto m
ca:
	iV = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fE = base.I32_wrap_i64(bK)
	if fE != 5 {
		y = bK
		C = iV
		t = aV
		ck = fE
		goto ab
	}
	d0 = bK
	iY = iV
	g3 = 0
	g4 = aV
	goto T
b6:
	fB = 0
	cj = *(*int32)(unsafe.Add(a, _consts[14]))
	dj = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fC = base.I32_wrap_i64(aJ)
	if fC != 5 {
		y = aJ
		C = dj
		t = cj
		ck = fC
		goto ab
	}
	fD = 1
	if w != 72 {
		f = aJ
		i = dj
		h = fB
		c = cj
		B = fD
		goto j
	}
	k = aJ
	j = dj
	l = fB
	d = cj
	z = fD
	goto p
b7:
	if base.I32_wrap_i64(bJ) != 195 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = iU
	nG = *(*int32)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(iU))))
	if nG != 6 {
		goto y
	}
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dE
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = j9
	dF = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dE
	nH = Fn2625(m, b+1216, b+1200)
	a = m.M
	if nH == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(fA)
	goto x
b8:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(ci)
	dC = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dC
	dD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dD
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j7
	Fn1117(m, b+1632, b+1248, b+1232)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto x
y:
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dG
	goto x
ch:
	N = cl
	goto ci
cj:
	fI = fH + N
	fJ = 0
	fK = fJ
	cm = fJ
	am = N + 2
	cn = 374761393
ck:
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(t+am+2))))
	fM = int32(int64(fL&255<<(uint(cm)%32)) | int64(fK))
	fN = cm + 8
	if fN != 32 {
		co = fM
		aX = fN
		an = cn
		goto cl
	}
	fO = 0
	co = fO
	aX = fO
	an = base.I32_rotl(fM*-1028477379+cn, int32(17)) * 668265263
cl:
	fP = int32(uint32(fL) >> 8)
	if fP == 0 {
		cp = co
		cq = aX
		goto cm
	}
	fQ = int32(int64(fP<<(uint(aX)%32)) | int64(co))
	fR = aX + 8
	if fR == 32 {
		goto cn
	}
	cp = fQ
	cq = fR
cm:
	if fI <= am {
		goto co
	}
	fU = cp
	fV = cq
	fW = an
cp:
	fK = fU
	cm = fV
	am = am + 2
	cn = fW
	goto ck
co:
	if cq == 0 {
		F = an
		goto m
	}
	F = base.I32_rotl(cp*-1028477379+an, int32(17)) * 668265263
	goto m
cn:
	fS = base.I32_rotl(fQ*-1028477379+an, int32(17)) * 668265263
	fT = 0
	if am < fI {
		fU = fT
		fV = fT
		fW = fS
		goto cp
	}
	F = fS
	goto m
bY:
	a0 = 0
	if ck != 195 {
		k = y
		j = C
		l = ao
		d = t
		z = a0
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = y
	if base.I32_wrap_i64(y) != 195 {
		k = y
		j = C
		l = ao
		d = t
		z = a0
		goto p
	}
	if aW != 6 {
		k = y
		j = C
		l = ao
		d = t
		z = a0
		goto p
	}
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dH
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kb
	dI = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dH
	nO = Fn2625(m, b+1184, b+1168)
	a = m.M
	if nO == 0 {
		k = y
		j = C
		l = ao
		d = t
		z = a0
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(r)
	dJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dJ
	dK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dK
	dL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dJ
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ke = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kd
	Fn1115(m, b+1744, b+1152, b+1136, b+1120)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	kf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kg
	goto c
bR:
	if z == 0 {
		goto cq
	}
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gu != 0 {
		goto cr
	}
	q = 0
	goto g
q:
	if O != 0 {
		goto cs
	}
	q = 0
	goto g
bS:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if f9&8 != 0 {
		goto ct
	}
	if ct < 1 {
		goto t
	}
	aq = ap
cu:
	cu = d + aq
	nU = *(*int32)(unsafe.Add(a, uint32(cu)))
	if nU != l {
		goto cv
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cu+4)))
	if ga == base.I32_trunc_sat_f64_u(j) {
		O = aq
		goto q
	}
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(cu+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(ga)
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dM
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kk
	nV = Fn2625(m, b+1008, b+992)
	a = m.M
	if nV != 0 {
		O = aq
		goto q
	}
cv:
	gb = aq + 20
	if gb < f3 {
		aq = gb
		goto cu
	}
	goto t
bT:
	f6 = f4
	goto bU
ct:
	if f9&32 == 0 {
		goto cw
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = km
	gc = b + 1744
	nW = 0
	gd = *(*int32)(unsafe.Add(a, _consts[14]))
	qM = *(*float64)(unsafe.Add(a, uint32(b+1056)))
	a3 = gd + base.I32_trunc_sat_f64_u(qM)
	nX = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cv = gd + nX
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+19)))
	a4 = cw & 31
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	gf = int32(1) << (uint(cw) % 32)
	if gf < 16 {
		a5 = nW
		goto ac
	}
	if 15 < uint32(a4) {
		goto cx
	}
	aF = base.F64_convert_i32_u(int32(5) << (uint(a4) % 32))
cy:
	if base.F64_gt(aF, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(aF, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	a5 = base.I32_trunc_sat_f64_s(aF)
ac:
	cx = int32(int64(cv) + int64(int32(20)<<(uint(cw)%32)))
	if a5 == 0 {
		goto cz
	}
	base.MemoryFill(m, cx, int32(0), a5)
cz:
	if ge < 1 {
		goto cA
	}
	a6 = 0
cB:
	nZ = *(*int32)(unsafe.Add(a, uint32(cv+a6*20)))
	gg = nZ
cC:
	ar = gg & int32(int64(int32(2)<<(uint(a4)%32))+int64(int32(-1)))
	if gf < 32769 {
		goto cD
	}
	gh = 2
	gi = cx + int32(uint32(ar)>>(uint(gh)%32))*20 + ar<<(uint(gh)%32)&12
	n0 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if n0 != 0 {
		goto ae
	}
	gj = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	cy = gj
cE:
	if cy != ge {
		a6 = cy
		goto cB
	}
cA:
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(gc))) = dN
	*(*int64)(unsafe.Add(a, uint32(gc)+8)) = dN
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	n3 = n2 & 223
	*(*uint8)(unsafe.Add(a, uint32(a3)+4)) = uint8(n3)
cw:
	gm = d + ap
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+19)))
	gn = int32(int64(gm) + int64(int32(20)<<(uint(cz)%32)))
	gp = l
cF:
	as = gp & int32(int64(int32(2)<<(uint(cz)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cz)%32) < 32769 {
		goto cG
	}
	gq = 2
	n4 = *(*int32)(unsafe.Add(a, uint32(gn+int32(uint32(as)>>(uint(gq)%32))*20+as<<(uint(gq)%32)&12)))
	cA = n4
cH:
	if cA == 0 {
		goto t
	}
	cB = ap + -20 + cA*20
	cC = d + cB
	n6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if n6 != l {
		goto cI
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if gr == base.I32_trunc_sat_f64_u(j) {
		O = cB
		goto q
	}
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(cC)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(gr)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dO
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ko
	n7 = Fn2625(m, b+1040, b+1024)
	a = m.M
	if n7 != 0 {
		O = cB
		goto q
	}
cI:
	gp = as + 1
	goto cF
ad:
	nY = Fn2521(m, aF)
	a = m.M
	a5 = nY
	goto ac
cx:
	aF = base.F64_convert_i32_s(int32(10) << (uint(a4) % 32))
	goto cy
cJ:
	gl = a6 + 1
	*(*uint16)(unsafe.Add(a, uint32(gk))) = uint16(gl)
	cy = gl
	goto cE
ae:
	gg = ar + 1
	goto cC
cD:
	gk = cx + ar>>3*20 + ar<<1&14
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(gk))))
	if n1 == 0 {
		goto cJ
	}
	goto ae
cG:
	n5 = int32(*(*uint16)(unsafe.Add(a, uint32(gn+as>>3*20+as<<1&14))))
	cA = n5
	goto cH
cs:
	n8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	W = base.F64_add(base.F64_div(base.F64_convert_i32_s(O-n8), float64(20)), float64(1))
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto cK
	}
	if base.F64_lt(W, float64(2.147483648e+09)) != 0 {
		q = base.I32_trunc_sat_f64_s(W)
		goto g
	}
cK:
	if base.F64_lt(W, float64(0)) != 0 {
		goto cL
	}
	gs = 2147483647
cM:
	if base.F64_ne(W, W) != 0 {
		goto cN
	}
	gt = gs
cO:
	q = gt
	goto g
cL:
	gs = -2147483648
	goto cM
cN:
	gt = 0
	goto cO
cq:
	if a1 != 1 {
		goto cP
	}
	q = 0
	goto g
cr:
	n9 = *(*int32)(unsafe.Add(a, _consts[50]))
	oa = *(*int32)(unsafe.Add(a, uint32(d+n9+a1*24)+8))
	a7 = oa + d + 17
	gv = gu
cQ:
	ob = *(*int32)(unsafe.Add(a, uint32(a7+-5)))
	if ob != base.I32_trunc_sat_f64_u(j) {
		goto cR
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if oc&255 == 5 {
		d0 = k
		iY = j
		g3 = l
		g4 = d
		goto T
	}
cR:
	gw = gv + -1
	if gw != 0 {
		a7 = a7 + 12
		gv = gw
		goto cQ
	}
	q = 0
	goto g
cP:
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[50]))
	gz = a1 * 24
	gA = gy + gz
	gB = d + gA
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(gB)+6)))
	if 11 < uint32(a8) {
		goto cS
	}
	if a8 == 0 {
		q = gx
		goto g
	}
	od = *(*int32)(unsafe.Add(a, uint32(gB)+8))
	cD = d + od + 8
	cE = 0
cT:
	oe = *(*int32)(unsafe.Add(a, uint32(cD)))
	if oe == l {
		goto cU
	}
	gC = cE + 1
	if a8 != gC {
		cD = cD + 12
		cE = gC
		goto cT
	}
	q = 0
	goto g
af:
	og = *(*int32)(unsafe.Add(a, uint32(d+gE+gz)+8))
	gG = d + og + gF*12
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	if gH != base.I32_trunc_sat_f64_u(j) {
		goto cV
	}
	f = k
	i = j
	h = l
	c = d
	B = 0
	goto j
cU:
	gE = gy
	gF = cE + 1
	goto af
cS:
	gD = Fn1616(m, gA, a8, l)
	a = m.M
	if gD == 0 {
		q = gx
		goto g
	}
	of = *(*int32)(unsafe.Add(a, _consts[50]))
	gE = of
	gF = gD
	goto af
cV:
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(gG+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(gH)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dP
	kp = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kq
	gI = 0
	oh = Fn2625(m, b+1088, b+1072)
	a = m.M
	if oh == gI {
		q = gI
		goto g
	}
	f = k
	i = j
	h = l
	c = d
	B = 0
	goto j
w:
	cG = d + r
	oo = *(*int32)(unsafe.Add(a, uint32(cG)))
	if uint32(oo) <= uint32(u) {
		goto ag
	}
	op = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if uint32(op) <= uint32(u) {
		goto ag
	}
	oq = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	kA = *(*int64)(unsafe.Add(a, uint32(d+oq+u<<3)))
	if kA != 0 {
		goto ah
	}
ag:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kB
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dS
	gJ = base.I32_wrap_i64(dS)
	if gJ == 7 {
		goto ai
	}
	if gJ != 33 {
		goto cW
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kD
	Fn1276(m, b+1744, b+912)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(dT+-1) {
		goto cX
	}
	iW = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	iX = float64(0)
	bD = base.F64_convert_i32_u(base.F64_gt(iW, iX) | base.F64_lt(iW, iX) ^ 1)
z:
	if base.F64_ne(bD, float64(0)) != 0 {
		goto cY
	}
ah:
	gK = 2147483647
	if uint32(r) < uint32(gK) {
		goto cZ
	}
	n = gK
c0:
	gL = u + 1
	gM = Fn2608(m, n, gL)
	a = m.M
	gN = 2147483647
	if uint32(gM) < uint32(gN) {
		goto c1
	}
	gO = gN
c2:
	gP = d + n
	ow = *(*int32)(unsafe.Add(a, uint32(gP)))
	if u < ow {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = gL
c3:
	a9 = gO + u<<3
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gQ = base.I32_wrap_i64(aK)
	if gQ != 1 {
		goto A
	}
	if aK == 1 {
		gR = l3
		goto c4
	}
	kI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kJ
	Fn1032(m, b+1744, b+864)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	gR = b + 1744
c4:
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dU
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bL
	qP = *(*float64)(unsafe.Add(a, uint32(gR)))
	kK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bL
	at = b + 848
	P = b + 832
	oy = m.G0
	A = oy - 32
	m.G0 = A
	dV = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if dV != bL {
		goto c5
	}
	kM = *(*int64)(unsafe.Add(a, uint32(P)+8))
	qQ = *(*float64)(unsafe.Add(a, uint32(at)))
	qR = *(*float64)(unsafe.Add(a, uint32(P)))
	ba = base.B2i32(kM == 1) & base.F64_eq(qQ, qR)
B:
	m.G0 = A + 32
	if base.F64_ne(base.F64_div(float64(1), qP), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto A
	}
	if ba == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(d+a9))) = -2243003720663040
C:
	kT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kU
	goto c
cY:
	Fn2532(m, 42, 3360)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	qO = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(qO))+4)))
	bD = base.F64_convert_i32_u(ov & 1)
	goto z
cW:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kH
	Fn1160(m, b+1728, b+880)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	ou = *(*int32)(unsafe.Add(a, uint32(b)+1736))
	if ou != 7 {
		goto ah
	}
	goto ai
cX:
	if base.B2i32(dT == 0) != 0 {
		bD = base.F64_convert_i32_u(int32(1))
		goto z
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kF
	os = Fn2518(m, b+896)
	a = m.M
	bD = base.F64_convert_i32_u(base.B2i32(os == 0))
	goto z
cZ:
	n = r
	goto c0
c1:
	gO = gM
	goto c2
A:
	x = *(*float64)(unsafe.Add(a, uint32(l3)))
	dW = aK + -1
	if 3 < uint64(dW) {
		goto D
	}
	switch base.I32_wrap_i64(dW) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto c6
	}
	dX = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(dX) {
		goto c7
	}
	dY = dX
c8:
	*(*int64)(unsafe.Add(a, uint32(d+a9))) = dY
	goto C
c5:
	gS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gT = base.I32_wrap_i64(dV)
	if gT&-129 != 67 {
		goto c9
	}
	if gS&-129 == 67 {
		kN = *(*int64)(unsafe.Add(a, uint32(at)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+24)) = kN
		kO = *(*int64)(unsafe.Add(a, uint32(at)))
		*(*int64)(unsafe.Add(a, uint32(A)+16)) = kO
		kP = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(A))) = kP
		kQ = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = kQ
		oz = Fn2625(m, A+16, A)
		a = m.M
		ba = oz
		goto B
	}
c9:
	if gT != gS {
		ba = 0
		goto B
	}
	qS = *(*float64)(unsafe.Add(a, uint32(at)))
	qT = *(*float64)(unsafe.Add(a, uint32(P)))
	ba = base.B2i32(base.I32_trunc_sat_f64_u(qS) == base.I32_trunc_sat_f64_u(qT))
	goto B
aj:
	oC = 72
	if n == 0 {
		goto k
	}
	oD = 0
	gX = *(*int32)(unsafe.Add(a, _consts[15]))
	if gX == oD {
		goto k
	}
	if uint32(n) < uint32(gX) {
		goto da
	}
	oE = *(*int32)(unsafe.Add(a, _consts[16]))
	gY = int32(uint32(n) >> 5)
	gZ = oE + gY&134217472 + gY&224
	kR = *(*int64)(unsafe.Add(a, uint32(gZ)))
	kS = *(*int64)(unsafe.Add(a, uint32(gZ)+16))
	if kR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(kS^-1) == 0 {
		goto db
	}
da:
	oF = *(*int32)(unsafe.Add(a, _consts[17]))
	oG = 1
	*(*uint8)(unsafe.Add(a, uint32(oF+int32(uint32(n)>>9)))) = uint8(oG)
db:
	oH = *(*int32)(unsafe.Add(a, _consts[13]))
	g0 = oH + int32(uint32(n)>>4)
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0))))
	if g1 == 72 {
		goto k
	}
	if g1 == 246 {
		goto k
	}
	oI = *(*int32)(unsafe.Add(a, _consts[51]))
	cI = int32(uint32(n) >> 13)
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(oI+cI))))
	switch oJ + -1 {
	case 0:
		goto dc
	case 1:
		goto dd
	default:
	}
k:
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(d+a9))) = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	if uint32(gQ) < 3 {
		goto C
	}
	goto aj
c6:
	if base.F64_ge(x, float64(0)) == 0 {
		goto de
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto D
	}
de:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto ak
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto ak
	}
	gW = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
df:
	*(*int64)(unsafe.Add(a, uint32(d+a9))) = base.I64_extend_i32_u(gW) | -2212217395085312
	goto aj
c7:
	dY = 9221120237041090560
	goto c8
ak:
	oA = 0
	gU = Fn2512(m, oA, 4)
	a = m.M
	oB = *(*int32)(unsafe.Add(a, _consts[14]))
	cH = gU + oB
	dZ = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(cH)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(cH))) = base.F64_lt(x, float64(0))
	if uint64(dZ) < 4294967296 {
		goto dg
	}
	gV = 2
dh:
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = gV
	gW = gU
	goto df
dg:
	gV = 1
	goto dh
al:
	*(*uint8)(unsafe.Add(a, uint32(g0))) = uint8(oC)
	goto k
dd:
	if n&8191 != 0 {
		goto k
	}
	goto al
dc:
	oK = 0
	oL = *(*int32)(unsafe.Add(a, _consts[52]))
	cJ = oL + cI*12
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+2)))
	if oM&8 == oK {
		g2 = cI
		goto di
	}
	oN = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	g2 = oN
di:
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(cJ))))
	oP = base.I32_rem_u_s(n-g2<<13, oO)
	if oP == 0 {
		goto al
	}
	goto k
am:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mI
	q4 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	v = base.I32_trunc_sat_f64_u(q4)
	iI = c + v
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(iI)+6)))
	if qk != 0 {
		goto dj
	}
	iK = c + iJ + aE*20
	*(*uint8)(unsafe.Add(a, uint32(iK)+17)) = uint8(bR)
	*(*float64)(unsafe.Add(a, uint32(iK)+8)) = i5
dk:
	if uint32(base.I32_wrap_i64(bR)) < 3 {
		goto h
	}
	if v == 0 {
		goto h
	}
	ql = 0
	iN = *(*int32)(unsafe.Add(a, _consts[15]))
	if iN == ql {
		goto h
	}
	iO = int32(uint32(v) >> 4)
	if uint32(v) < uint32(iN) {
		goto dl
	}
	qm = *(*int32)(unsafe.Add(a, _consts[16]))
	iP = int32(uint32(v) >> 5)
	iQ = qm + iP&134217472 + iP&224
	mJ = *(*int64)(unsafe.Add(a, uint32(iQ)))
	mK = *(*int64)(unsafe.Add(a, uint32(iQ)+16))
	if mJ&(int64(1)<<(uint(base.I64_extend_i32_u(iO))%64))&(mK^-1) == 0 {
		goto dm
	}
dl:
	qn = *(*int32)(unsafe.Add(a, _consts[17]))
	qo = 1
	*(*uint8)(unsafe.Add(a, uint32(qn+int32(uint32(v)>>9)))) = uint8(qo)
dm:
	qp = *(*int32)(unsafe.Add(a, _consts[13]))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(qp+iO))))
	if iR == 7 {
		goto h
	}
	if iR == 246 {
		goto h
	}
	qq = 7
	qr = *(*int32)(unsafe.Add(a, _consts[51]))
	dg = int32(uint32(v) >> 13)
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(qr+dg))))
	switch qs + -1 {
	case 0:
		goto dn
	case 1:
		goto do
	default:
	}
h:
	mL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mM
	goto c
l:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = mw
	el = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = el
	iH = base.I32_wrap_i64(el)
	if iH == 7 {
		goto an
	}
	if iH != 33 {
		goto dp
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = my
	Fn1276(m, b+1744, b+176)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(em+-1) {
		goto dq
	}
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	i4 = float64(0)
	bE = base.F64_convert_i32_u(base.F64_gt(i3, i4) | base.F64_lt(i3, i4) ^ 1)
E:
	if base.F64_ne(bE, float64(0)) != 0 {
		goto aQ
	}
dr:
	mD = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mG
	qi = Fn1545(m, b+128, b+112, h, 14)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	aE = qi
	goto am
u:
	lv = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lw
	pt = *(*int32)(unsafe.Add(a, _consts[50]))
	qY = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	hM = c + base.I32_trunc_sat_f64_u(qY)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(hM)+6)))
	hN = hM + 12
	if bl != 0 {
		goto ds
	}
	hO = hN
dt:
	pu = *(*int32)(unsafe.Add(a, uint32(hO)))
	if bl != 0 {
		goto du
	}
	hP = 20
dv:
	ay = bk + -1
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+pu+hP*ay+16))))
	if hQ&1 == 0 {
		goto dw
	}
	pv = *(*int32)(unsafe.Add(a, uint32(hN)))
	if bl != 0 {
		goto dx
	}
	hR = ay*20 + 8
dy:
	hS = *(*int32)(unsafe.Add(a, uint32(c+hR+pv)+4))
	if hS == 0 {
		goto dz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(hS)
	ea = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ea
	lx = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lB
	Fn1713(m, b+1744, b+704, b+688, b+672)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	lC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lD
	goto c
dA:
	bk = cU + 1
	goto u
ao:
	if cX != 0 {
		bk = cX
		goto u
	}
	goto e
ap:
	if base.F64_lt(X, float64(0)) != 0 {
		goto dB
	}
	hE = 2147483647
dC:
	if base.F64_ne(X, X) != 0 {
		goto dD
	}
	hF = hE
dE:
	cX = hF
	goto ao
bE:
	if B == 0 {
		goto dF
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if ht == 0 {
		goto e
	}
	o9 = 0
	pa = *(*int32)(unsafe.Add(a, _consts[50]))
	pb = *(*int32)(unsafe.Add(a, uint32(c+pa+bb*24)+8))
	bh = pb + c + 17
	cU = o9
dG:
	pc = *(*int32)(unsafe.Add(a, uint32(bh+-5)))
	if pc != base.I32_trunc_sat_f64_u(i) {
		goto dH
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if pd&255 == 5 {
		goto dA
	}
dH:
	hu = cU + 1
	if ht != hu {
		bh = bh + 12
		cU = hu
		goto dG
	}
	goto e
o:
	if R == 0 {
		goto e
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	X = base.F64_add(base.F64_div(base.F64_convert_i32_s(R-o8), float64(20)), float64(1))
	if base.F64_gt(X, float64(-2.147483649e+09)) == 0 {
		goto ap
	}
	if base.F64_lt(X, float64(2.147483648e+09)) == 0 {
		goto ap
	}
	cX = base.I32_trunc_sat_f64_s(X)
	goto ao
bF:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if hb&8 != 0 {
		goto dI
	}
	if cK < 1 {
		goto e
	}
	av = au
dJ:
	cL = c + av
	oU = *(*int32)(unsafe.Add(a, uint32(cL)))
	if oU != h {
		goto dK
	}
	hc = *(*int32)(unsafe.Add(a, uint32(cL+4)))
	if hc == base.I32_trunc_sat_f64_u(i) {
		R = av
		goto o
	}
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(cL+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hc)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d1
	kV = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kW
	oV = Fn2625(m, b+736, b+720)
	a = m.M
	if oV != 0 {
		R = av
		goto o
	}
dK:
	hd = av + 20
	if hd < g5 {
		av = hd
		goto dJ
	}
	goto e
bG:
	g8 = g6
	goto bH
dI:
	if hb&32 == 0 {
		goto dL
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kY
	he = b + 1744
	oW = 0
	hf = *(*int32)(unsafe.Add(a, _consts[14]))
	qU = *(*float64)(unsafe.Add(a, uint32(b+784)))
	bd = hf + base.I32_trunc_sat_f64_u(qU)
	oX = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	cM = hf + oX
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+19)))
	be = cN & 31
	hg = *(*int32)(unsafe.Add(a, uint32(bd)))
	hh = int32(1) << (uint(cN) % 32)
	if hh < 16 {
		bf = oW
		goto aq
	}
	if 15 < uint32(be) {
		goto dM
	}
	aG = base.F64_convert_i32_u(int32(5) << (uint(be) % 32))
dN:
	if base.F64_gt(aG, float64(-2.147483649e+09)) == 0 {
		goto ar
	}
	if base.F64_lt(aG, float64(2.147483648e+09)) == 0 {
		goto ar
	}
	bf = base.I32_trunc_sat_f64_s(aG)
aq:
	cO = int32(int64(cM) + int64(int32(20)<<(uint(cN)%32)))
	if bf == 0 {
		goto dO
	}
	base.MemoryFill(m, cO, int32(0), bf)
dO:
	if hg < 1 {
		goto dP
	}
	bg = 0
dQ:
	oZ = *(*int32)(unsafe.Add(a, uint32(cM+bg*20)))
	hi = oZ
dR:
	aw = hi & int32(int64(int32(2)<<(uint(be)%32))+int64(int32(-1)))
	if hh < 32769 {
		goto dS
	}
	hj = 2
	hk = cO + int32(uint32(aw)>>(uint(hj)%32))*20 + aw<<(uint(hj)%32)&12
	o0 = *(*int32)(unsafe.Add(a, uint32(hk)))
	if o0 != 0 {
		goto as
	}
	hl = bg + 1
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl
	cP = hl
dT:
	if cP != hg {
		bg = cP
		goto dQ
	}
dP:
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(he))) = d2
	*(*int64)(unsafe.Add(a, uint32(he)+8)) = d2
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	o3 = o2 & 223
	*(*uint8)(unsafe.Add(a, uint32(bd)+4)) = uint8(o3)
dL:
	ho = c + au
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+19)))
	hp = int32(int64(ho) + int64(int32(20)<<(uint(cQ)%32)))
	hq = h
dU:
	ax = hq & int32(int64(int32(2)<<(uint(cQ)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cQ)%32) < 32769 {
		goto dV
	}
	hr = 2
	o4 = *(*int32)(unsafe.Add(a, uint32(hp+int32(uint32(ax)>>(uint(hr)%32))*20+ax<<(uint(hr)%32)&12)))
	cR = o4
dW:
	if cR == 0 {
		goto e
	}
	cS = au + -20 + cR*20
	cT = c + cS
	o6 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if o6 != h {
		goto dX
	}
	hs = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if hs == base.I32_trunc_sat_f64_u(i) {
		R = cS
		goto o
	}
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(cT)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hs)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d3
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k0
	o7 = Fn2625(m, b+768, b+752)
	a = m.M
	if o7 != 0 {
		R = cS
		goto o
	}
dX:
	hq = ax + 1
	goto dU
ar:
	oY = Fn2521(m, aG)
	a = m.M
	bf = oY
	goto aq
dM:
	aG = base.F64_convert_i32_s(int32(10) << (uint(be) % 32))
	goto dN
dY:
	hn = bg + 1
	*(*uint16)(unsafe.Add(a, uint32(hm))) = uint16(hn)
	cP = hn
	goto dT
as:
	hi = aw + 1
	goto dR
dS:
	hm = cO + aw>>3*20 + aw<<1&14
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(hm))))
	if o1 == 0 {
		goto dY
	}
	goto as
dV:
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(hp+ax>>3*20+ax<<1&14))))
	cR = o5
	goto dW
dF:
	if bb == 1 {
		goto e
	}
	hv = *(*int32)(unsafe.Add(a, _consts[50]))
	hw = bb * 24
	hx = hv + hw
	hy = c + hx
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(hy)+6)))
	if 11 < uint32(bi) {
		goto dZ
	}
	if bi == 0 {
		goto e
	}
	pe = *(*int32)(unsafe.Add(a, uint32(hy)+8))
	cV = c + pe + 8
	cW = 0
d0:
	pf = *(*int32)(unsafe.Add(a, uint32(cV)))
	if pf == h {
		goto d1
	}
	hz = cW + 1
	if bi != hz {
		cV = cV + 12
		cW = hz
		goto d0
	}
	goto e
at:
	ph = *(*int32)(unsafe.Add(a, uint32(c+hB+hw)+8))
	hC = c + ph + bj*12
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	if hD == base.I32_trunc_sat_f64_u(i) {
		bk = bj
		goto u
	}
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(hC+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hD)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d4
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k2
	pi = Fn2625(m, b+816, b+800)
	a = m.M
	if pi == 0 {
		goto e
	}
	bk = bj
	goto u
d1:
	hB = hv
	bj = cW + 1
	goto at
dZ:
	hA = Fn1616(m, hx, bi, h)
	a = m.M
	if hA == 0 {
		goto e
	}
	pg = *(*int32)(unsafe.Add(a, _consts[50]))
	hB = pg
	bj = hA
	goto at
dB:
	hE = -2147483648
	goto dC
dD:
	hF = 0
	goto dE
bK:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d7
	lb = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lb
	hI = base.I32_wrap_i64(d7)
	if hI == 7 {
		goto au
	}
	if hI != 33 {
		goto d2
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ld
	Fn1162(m, b+1728, b+656)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	qW = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bM = le
	iZ = qW
d3:
	if base.I32_wrap_i64(bM) == 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = iZ
d4:
	li = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lj
	goto bM
P:
	qV = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	hH = c + base.I32_trunc_sat_f64_u(qV)
	k8 = int64(*(*uint8)(unsafe.Add(a, uint32(hH)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k8
	pm = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(pm)
	goto Q
bL:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k7
	Fn1160(m, b+1744, b+608)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	pl = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if pl == 7 {
		goto P
	}
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d6
	goto Q
av:
	Fn1443(m, b+1744, w)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	goto d4
au:
	qX = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	hJ = c + base.I32_trunc_sat_f64_u(qX)
	lh = int64(*(*uint8)(unsafe.Add(a, uint32(hJ)+5)))
	pq = *(*int32)(unsafe.Add(a, uint32(hJ)+8))
	bM = lh
	iZ = base.F64_convert_i32_s(pq)
	goto d3
d2:
	lf = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lg
	Fn1160(m, b+1744, b+640)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	pp = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if pp != 7 {
		goto av
	}
	goto au
bN:
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d8
	d9 = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d9
	ln = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d8
	hK = Fn2625(m, b+592, b+576)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if base.I32_wrap_i64(aL) != 7 {
		goto d5
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cY = base.I32_trunc_sat_f64_u(dk)
	if cY == 0 {
		cZ = cY
		ac = aL
		dl = dk
		goto R
	}
	if hK == 0 {
		cZ = cY
		ac = aL
		dl = dk
		goto R
	}
d6:
	hL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hL < 6 {
		goto aw
	}
	if hL&-129 == 67 {
		goto aw
	}
	lp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ls
	Fn1164(m, b+1744, b+560, b+544)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
aw:
	lt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lu
	goto c
d5:
	if hK == 0 {
		bN = aL
		goto bO
	}
	goto d6
d7:
	Fn2532(m, 42, 3016)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	Fn2532(m, 42, 3632)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	if hQ&8 == 0 {
		goto d7
	}
	aE = ay
	goto am
ds:
	hO = c + pt + bl*24 + 8
	goto dt
du:
	hP = 12
	goto dv
dx:
	hR = ay<<3 + ay&-8 + 8
	goto dy
S:
	S = base.I32_trunc_sat_f64_u(i)
	hU = 2147483647
	if uint32(S) < uint32(hU) {
		goto d8
	}
	hV = hU
d9:
	ec = f & 4294967295
	ed = eb
	dm = i1
ea:
	c0 = base.I32_trunc_sat_f64_u(dm)
	if c0 == 0 {
		goto d
	}
	T = c + c0
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if bm != 0 {
		goto eb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ed
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = dm
	pB = *(*int32)(unsafe.Add(a, uint32(T)))
	c1 = pB * 20
	az = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hW = c1 + az
	if ec != 5 {
		goto ec
	}
	if c1 < 1 {
		goto d
	}
	bn = az
ed:
	hX = c + bn
	pC = *(*int32)(unsafe.Add(a, uint32(hX+4)))
	if pC != hV {
		goto ee
	}
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(hX+18))))
	if pD&255 == 5 {
		U = bn
		goto r
	}
ee:
	hY = bn + 20
	if hY < hW {
		bn = hY
		goto ed
	}
d:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ei
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lZ
	iv = base.I32_wrap_i64(ei)
	if iv == 7 {
		goto ax
	}
	if iv != 33 {
		goto ef
	}
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l5
	Fn1162(m, b+1728, b+288)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
ay:
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = l9
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bO
	ix = base.I32_wrap_i64(bO)
	if ix == 7 {
		bQ = bO
		goto az
	}
	if ix != 33 {
		goto eg
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mh
	Fn1163(m, b+1744, b+256, b+240, b+224, b+208)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mj
	goto c
bQ:
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lP
	Fn1160(m, b+1648, b+464)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	qZ = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	eb = lQ
	i1 = qZ
	goto S
d8:
	hV = S
	goto d9
aA:
	mn = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mo
	p9 = *(*int32)(unsafe.Add(a, _consts[50]))
	q2 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	iA = c + base.I32_trunc_sat_f64_u(q2)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(iA)+6)))
	iB = iA + 12
	if bv != 0 {
		goto eh
	}
	iC = iB
ei:
	qa = *(*int32)(unsafe.Add(a, uint32(iC)))
	if bv != 0 {
		goto ej
	}
	iD = 20
ek:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(c+qa+iD*aD+16))))
	if iE&1 == 0 {
		goto el
	}
	qb = *(*int32)(unsafe.Add(a, uint32(iB)))
	if bv != 0 {
		goto em
	}
	iF = aD*20 + 8
en:
	iG = *(*int32)(unsafe.Add(a, uint32(c+iF+qb)+4))
	if iG == 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(iG)
	ek = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ek
	mp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mt
	Fn1713(m, b+1744, b+336, b+320, b+304)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mv
	goto c
F:
	aD = df + -1
	goto aA
aB:
	if de != 0 {
		df = de
		goto F
	}
	goto d
aC:
	if base.F64_lt(Y, float64(0)) != 0 {
		goto eo
	}
	it = 2147483647
ep:
	if base.F64_ne(Y, Y) != 0 {
		goto eq
	}
	iu = it
er:
	de = iu
	goto aB
eb:
	if ec != 5 {
		goto es
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if ii == 0 {
		goto d
	}
	pT = 0
	pU = *(*int32)(unsafe.Add(a, _consts[50]))
	pV = *(*int32)(unsafe.Add(a, uint32(c+pU+bm*24)+8))
	bs = c + 17 + pV
	db = pT
et:
	pW = *(*int32)(unsafe.Add(a, uint32(bs+-5)))
	if pW != S {
		goto eu
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if pX&255 == 5 {
		aD = db
		goto aA
	}
eu:
	ij = db + 1
	if ii != ij {
		bs = bs + 12
		db = ij
		goto et
	}
	goto d
r:
	if U == 0 {
		goto d
	}
	pS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Y = base.F64_add(base.F64_div(base.F64_convert_i32_s(U-pS), float64(20)), float64(1))
	if base.F64_gt(Y, float64(-2.147483649e+09)) == 0 {
		goto aC
	}
	if base.F64_lt(Y, float64(2.147483648e+09)) == 0 {
		goto aC
	}
	de = base.I32_trunc_sat_f64_s(Y)
	goto aB
ec:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if hZ&8 != 0 {
		goto ev
	}
	if c1 < 1 {
		goto d
	}
	aA = az
ew:
	c2 = c + aA
	pE = *(*int32)(unsafe.Add(a, uint32(c2)))
	if pE != h {
		goto ex
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	if h0 == S {
		U = aA
		goto r
	}
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(c2+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(h0)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ee
	lR = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lS
	pF = Fn2625(m, b+368, b+352)
	a = m.M
	if pF != 0 {
		U = aA
		goto r
	}
ex:
	h1 = aA + 20
	if h1 < hW {
		aA = h1
		goto ew
	}
	goto d
ev:
	if hZ&32 == 0 {
		goto ey
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lU
	h2 = b + 1744
	pG = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[14]))
	q0 = *(*float64)(unsafe.Add(a, uint32(b+416)))
	bo = h3 + base.I32_trunc_sat_f64_u(q0)
	pH = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	c3 = h3 + pH
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+19)))
	bp = c4 & 31
	h4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	h5 = int32(1) << (uint(c4) % 32)
	if h5 < 16 {
		bq = pG
		goto aD
	}
	if 15 < uint32(bp) {
		goto ez
	}
	aH = base.F64_convert_i32_u(int32(5) << (uint(bp) % 32))
eA:
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto aE
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto aE
	}
	bq = base.I32_trunc_sat_f64_s(aH)
aD:
	c5 = int32(int64(c3) + int64(int32(20)<<(uint(c4)%32)))
	if bq == 0 {
		goto eB
	}
	base.MemoryFill(m, c5, int32(0), bq)
eB:
	if h4 < 1 {
		goto eC
	}
	br = 0
eD:
	pJ = *(*int32)(unsafe.Add(a, uint32(c3+br*20)))
	h6 = pJ
eE:
	aB = h6 & int32(int64(int32(2)<<(uint(bp)%32))+int64(int32(-1)))
	if h5 < 32769 {
		goto eF
	}
	h7 = 2
	h8 = c5 + int32(uint32(aB)>>(uint(h7)%32))*20 + aB<<(uint(h7)%32)&12
	pK = *(*int32)(unsafe.Add(a, uint32(h8)))
	if pK != 0 {
		goto aF
	}
	h9 = br + 1
	*(*int32)(unsafe.Add(a, uint32(h8))) = h9
	c6 = h9
eG:
	if c6 != h4 {
		br = c6
		goto eD
	}
eC:
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(h2))) = ef
	*(*int64)(unsafe.Add(a, uint32(h2)+8)) = ef
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	pN = pM & 223
	*(*uint8)(unsafe.Add(a, uint32(bo)+4)) = uint8(pN)
ey:
	ic = c + az
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+19)))
	id = int32(int64(ic) + int64(int32(20)<<(uint(c7)%32)))
	ie = h
eH:
	aC = ie & int32(int64(int32(2)<<(uint(c7)%32))+int64(int32(-1)))
	if int32(1)<<(uint(c7)%32) < 32769 {
		goto eI
	}
	ig = 2
	pO = *(*int32)(unsafe.Add(a, uint32(id+int32(uint32(aC)>>(uint(ig)%32))*20+aC<<(uint(ig)%32)&12)))
	c8 = pO
eJ:
	if c8 == 0 {
		goto d
	}
	c9 = az + -20 + c8*20
	da = c + c9
	pQ = *(*int32)(unsafe.Add(a, uint32(da)))
	if pQ != h {
		goto eK
	}
	ih = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if ih == S {
		U = c9
		goto r
	}
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(da)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(ih)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eg
	lV = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lW
	pR = Fn2625(m, b+400, b+384)
	a = m.M
	if pR != 0 {
		U = c9
		goto r
	}
eK:
	ie = aC + 1
	goto eH
aE:
	pI = Fn2521(m, aH)
	a = m.M
	bq = pI
	goto aD
ez:
	aH = base.F64_convert_i32_s(int32(10) << (uint(bp) % 32))
	goto eA
eL:
	ib = br + 1
	*(*uint16)(unsafe.Add(a, uint32(ia))) = uint16(ib)
	c6 = ib
	goto eG
aF:
	h6 = aB + 1
	goto eE
eF:
	ia = c5 + aB>>3*20 + aB<<1&14
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(ia))))
	if pL == 0 {
		goto eL
	}
	goto aF
eI:
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(id+aC>>3*20+aC<<1&14))))
	c8 = pP
	goto eJ
es:
	if bm == 1 {
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, _consts[50]))
	il = bm * 24
	im = ik + il
	in = c + im
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(in)+6)))
	if 11 < uint32(bt) {
		goto eM
	}
	if bt == 0 {
		goto d
	}
	pY = *(*int32)(unsafe.Add(a, uint32(in)+8))
	dc = c + pY + 8
	dd = 0
eN:
	pZ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if pZ == h {
		goto eO
	}
	io = dd + 1
	if bt != io {
		dc = dc + 12
		dd = io
		goto eN
	}
	goto d
aG:
	p1 = *(*int32)(unsafe.Add(a, uint32(c+iq+il)+8))
	ir = c + p1 + bu*12
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	if is == S {
		df = bu
		goto F
	}
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(ir+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(is)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eh
	lX = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lY
	p2 = Fn2625(m, b+448, b+432)
	a = m.M
	if p2 == 0 {
		goto d
	}
	df = bu
	goto F
eO:
	bu = dd + 1
	iq = ik
	goto aG
eM:
	ip = Fn1616(m, im, bt, h)
	a = m.M
	if ip == 0 {
		goto d
	}
	p0 = *(*int32)(unsafe.Add(a, _consts[50]))
	bu = ip
	iq = p0
	goto aG
eo:
	it = -2147483648
	goto ep
eq:
	iu = 0
	goto er
ax:
	q1 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	iw = c + base.I32_trunc_sat_f64_u(q1)
	l8 = int64(*(*uint8)(unsafe.Add(a, uint32(iw)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = l8
	p6 = *(*int32)(unsafe.Add(a, uint32(iw)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(p6)
	goto ay
ef:
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l7
	Fn1160(m, b+1744, b+272)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if p5 == 7 {
		goto ax
	}
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ej
	goto ay
az:
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	iy = base.I32_trunc_sat_f64_u(i2)
	if iy == c0 {
		goto l
	}
	iz = 0
	if base.B2i32(bQ == 7)&base.B2i32(iy == iz) == iz {
		ed = bQ
		dm = i2
		goto ea
	}
	goto l
eg:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ml
	Fn1160(m, b+1744, b+192)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bP
	mm = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mm
	if bP == 0 {
		goto l
	}
	bQ = bP
	goto az
el:
	if iE&8 == 0 {
		goto aR
	}
	goto l
eh:
	iC = c + p9 + bv*24 + 8
	goto ei
ej:
	iD = 12
	goto ek
em:
	iF = aD<<3 + aD&-8 + 8
	goto en
an:
	q3 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(q3))+4)))
	bE = base.F64_convert_i32_u(qh & 1)
	goto E
dp:
	mB = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mC
	Fn1160(m, b+1728, b+144)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	qg = *(*int32)(unsafe.Add(a, uint32(b)+1736))
	if qg != 7 {
		goto dr
	}
	goto an
dq:
	if base.B2i32(em == 0) != 0 {
		bE = base.F64_convert_i32_u(int32(1))
		goto E
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mA
	qe = Fn2518(m, b+160)
	a = m.M
	bE = base.F64_convert_i32_u(base.B2i32(qe == 0))
	goto E
dj:
	iL = c + iJ
	iM = aE << 3
	*(*float64)(unsafe.Add(a, uint32(iL+iM+aE&-8+8))) = i5
	*(*uint8)(unsafe.Add(a, uint32(iL+aE+iM&-64))) = uint8(bR)
	goto dk
aH:
	qz = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(qz+int32(uint32(v)>>4)))) = uint8(qq)
	goto h
do:
	if v&8191 != 0 {
		goto h
	}
	goto aH
dn:
	qt = 0
	qu = *(*int32)(unsafe.Add(a, _consts[52]))
	dh = qu + dg*12
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+2)))
	if qv&8 == qt {
		iS = dg
		goto eP
	}
	qw = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	iS = qw
eP:
	qx = int32(*(*uint16)(unsafe.Add(a, uint32(dh))))
	qy = base.I32_rem_u_s(v-iS<<13, qx)
	if qy == 0 {
		goto aH
	}
	goto h
	goto h
}
func Fn1618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var ga, k, gb, co, nq, nr, cp, gc, bo, gd, cq, ns, nt, ge, gf, gg int64
	var gh, gi, gj, gk, gl, cr, nu, nv, gm, gn, gp, bp, nw, nx, dK, ny int64
	var nz, gq, cs, bq, dL, gr, gs, gt, l, gu int64
	var nA, b, dM, gv, gw, br, dN, dO, gx, gy, t, v, gz, X, gA, Y int32
	var s, Z, D, dP, bs, d, c, f, g, e, i, j, u, ct, nB, nC int32
	var gB, gC, gD, nD, gE, cu, nE, nF, gF, gG, cv, gH, nG, gI, nH, nI int32
	var bt, bu, ah, gJ, gK, ar, nJ, gL, gM, cw, dQ, nK, gN, gO, P, dR int32
	var cx, dS, nL, gP, dT, dU, nM, gQ, cy, gR, nN, gS, cz, nO, gT, A int32
	var gU, dV, aS, nP, nQ, gV, gW, cA, nR, dW, gX, cB, nS, nT, gY, gZ int32
	var dX, nU, nV, g0, aT, nW, nX, g1, g2, I, cC, g3, g4, g5, g6, g7 int32
	var J, E, g8, dY, dZ, d0, d1, g9, nY, nZ, d2, d3, ha, n0, hb, n1 int32
	var hc, hd, he, hf, hg, hh, hi, hj, n2, n3, hk, hl, hm, cD, n4, n5 int32
	var n6, hn, n7, ho, hp, n8, hq, d4, hr, d5, n9, hs, as, oa, ht, cE int32
	var d6, aU, ob, oc, od, oe, of, og, oh, bv, hu, d7, hv, oi, hw, hx int32
	var hy, hz, hA, oj, ok, ol, om, on, hB, d8, oo, hC, d9, hD, ea, op int32
	var hE, at, oq, hF, cF, eb, aV, or, os, ot, ou, ov, ow, ox, bw, hG int32
	var ec, hH, oy, hI, hJ, hK, hL, hM, oz, hN, oA, oB, hO, hP, hQ, cG int32
	var oC, oD, cH, ed, hR, oE, hS, oF, hT, ee, hU, ef, oG, hV, au, oH int32
	var hW, cI, eg, aW, oI, oJ, oK, oL, oM, oN, oO, bx, hX, eh, hY, oP int32
	var hZ, h0, h1, h2, h3, oQ, ei, oR, oS, h4, oT, oU, h5, h6, h7, by int32
	var ej, oV, h8, ek, h9, el, oW, ia, av, oX, ib, cJ, em, aX, oY, oZ int32
	var o0, o1, o2, o3, o4, bz, ic, en, id, o5, ie, ig, ih, ii, ij, o6 int32
	var ik, o7, o8, il, im, in, cK, io, ip, iq, ir, o9, is, eo, it, ep int32
	var pa, iu, aw, pb, iv, cL, eq, aY, pc, pd, pe, pf, pg, ph, pi, bA int32
	var iw, er, ix, pj, iy, iz, iA, iB, iC, iD, pk, iE, es, iF, et, pl int32
	var iG, ax, pm, iH, cM, eu, aZ, pn, po, pp, pq, pr, ps, pt, bB, iI int32
	var ev, iJ, pu, iK, iL, iM, iN, iO, pv, cN, iP, bC, a0, cO, iQ, pw int32
	var iR, px, iS, ew, iT, ex, py, iU, ay, pz, iV, cP, ey, a1, pA, pB int32
	var pC, pD, pE, pF, pG, bD, iW, ez, iX, pH, iY, iZ, i0, i1, pI, bE int32
	var eA, pJ, i2, pK, i3, eB, i4, eC, pL, i5, az, pM, i6, cQ, eD, a2 int32
	var pN, pO, pP, pQ, pR, pS, pT, bF, i7, eE, i8, pU, i9, ja, jb, jc int32
	var pV, eF, jd, je, pW, pX, bG, bH, ai, jf, jg, eG, jh, ji, cR, jj int32
	var jk, pY, cS, jl, eH, jm, jn, jo, cT, cU, jp, pZ, jq, bI, jr, eI int32
	var aA, bJ, bK, bL, p0, p1, js, jt, K, cV, ju, jv, jw, jx, jy, L int32
	var aj, eJ, eK, eL, jz, p2, p3, eM, eN, p4, jA, a3, bM, bN, eO, bO int32
	var p5, bP, bQ, ak, jB, cW, eP, jC, jD, aB, eQ, eR, p6, jE, a4, jF int32
	var p7, jG, cX, p8, jH, aC, jI, eS, bR, bS, a5, eT, p9, qa, jJ, jK int32
	var al, cY, jL, cZ, jM, jN, eU, qb, jO, jP, bT, a6, jQ, bU, c0, eV int32
	var jR, jS, jT, qc, qd, jU, jV, eW, eX, jW, qe, qf, jX, jY, eY, jZ int32
	var c1, eZ, j0, e0, j1, j2, qg, qh, j3, qi, qj, j4, j5, Q, j6, j7 int32
	var j8, j9, ka, kb, kc, kd, ke, kf, qk, ql, kg, kh, R, ki, kj, kk int32
	var kl, km, kn, ko, kp, kq, kr, qm, ks, qn, qo, a7, qp, kt, qq, qr int32
	var ku, kv, kw, e1, e2, a8, kx, ky, qs, e3, qt, c2, c3, kz, kA, kB int32
	var kC, e4, c4, kD, kE, kF, qu, qv, kG, c5, kH, kI, kJ, e5, kK, kL int32
	var qw, kM, qx, qy, qz, qA, qB, kN, qC, qD, kO, kP, kQ, bV, kR, qE int32
	var e6, aD, kS, c6, bW, a9, kT, kU, ba, bb, kV, qF, qG, kW, kX, aE int32
	var qH, qI, kY, kZ, aF, e7, k0, k1, k2, x, bX, k3, k4, y, bY, qJ int32
	var e8, qK, k5, qL, k6, k7, k8, k9, la, lb, lc, ld, qM, le, e9, fa int32
	var lf, fb, fc, qN, c7, fd, qO, qP, lg, lh, c8, li, fe, qQ, ff, qR int32
	var qS, bZ, qT, fg, qU, lj, qV, lk, ll, lm, ln, lo, lp, lq, lr, qW int32
	var ls, fh, fi, lt, fj, fk, qX, c9, fl, qY, qZ, lu, lv, da, lw, fm int32
	var q0, fn, q1, q2, b0, lx, ly, lz, lA, db, dc, dd, de, fo, lB, fp int32
	var lC, q3, q4, lD, lE, lF, b1, am, an, ao, df, fq, lG, lH, q5, q6 int32
	var lI, lJ, lK, b2, dg, lL, lM, fr, fs, dh, lN, di, ap, aa, bc, q7 int32
	var q8, lO, lP, b3, q9, ra, b4, b5, ft, lQ, ab, ac, ad, fu, dj, lR int32
	var lS, rb, rc, lT, lU, lV, b6, h, q, p, r, bd, be, bf, aq, lW int32
	var lX, lY, w, dk, fv, lZ, dl, l9, ma, mb, fw, dm, mc, md, me, rd int32
	var re, fx, bg, ae, fy, mf, fz, b7, mg, rf, rg, bh, dn, fA, fB, rh int32
	var fC, bi, ri, mh, b8, do, rj, fD, S, fE, mi, dp, mj, mk, ml, fF int32
	var dq, mm, mn, fG, fH, F, fI, rk, mo, rl, mp, mq, rm, mr, rn, aG int32
	var fJ, ms, dr, mt, mu, mv, fK, ds, mw, mx, my, ro, fL, bj, rp, rq int32
	var rr, fM, mz, dt, mA, mB, mC, fN, du, mD, mE, mF, rs, rt, fO, mG int32
	var dv, mH, mI, mJ, fP, dw, mK, mL, dx, mM, mN, mO, ru, mP, fQ, mQ int32
	var fR, rv, mR, aH, rw, mS, dy, fS, bk, rx, ry, rz, rA, rB, rC, rD int32
	var b9, mT, fT, mU, rE, mV, mW, mX, mY, mZ, rF, rG, dz int32
	var dA, rH, n, rI, T, rJ, N, aI, dB, bl, rK, rL, rM, B, rN, fU float64
	var fV, dC, ca, rO, U, rP, O, rQ, dD, bm, rR, cb, m0, rS, cc, m1 float64
	var rT, rU, cd, m2, rV, rW, ce, m3, rX, rY, cf, m4, rZ, cg, m5, r0 float64
	var ch, m6, r1, ci, m7, r2, aJ, dE, bn, m8, fW, C, fX, r3, r4, V float64
	var m9, r5, G, r6, H, na, r7, aK, fY, fZ, f0, nb, f1, aL, aM, f2 float64
	var cj, r8, aN, f3, f4, f5, nc, f6, aO, aP, f7, ck, cl, r9, dF, sa float64
	var sb, nd, af, ne, sc, sd, aQ, aR, se, nf, ng, sf, nh, sg, ni, nj float64
	var sh, nk, dG, cm, f8, si, nl, dH, ag, f9, sj, nm, dI, sk, sl, z float64
	var W, dJ, sm, o, nn, sn, so, sp, sq, no, sr, ss, st, cn, np, su float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nH, nJ, nK, oi, oy, oP, o5, pj, pu, pH, pU, pW, pY, p5, qb, qt
	_, _, _, _, _, _, _ = qK, qL, qN, qU, qV, qX, rE
	ga = 0
	nA = m.G0
	b = nA - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ga
	dM = l5 & 144
	if dM != 0 {
		goto a4
	}
	dA = float64(1)
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dA
	rH = *(*float64)(unsafe.Add(a, _consts[54]))
	gv = base.I32_trunc_sat_f64_u(rH)
	gw = 2147483647
	if uint32(gv) < uint32(gw) {
		goto a6
	}
	br = gw
a7:
	dN = l6 << 3
	dO = br + dN
	gx = l7 << 2
	gy = dO + gx
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	if l6 < 1 {
		goto K
	}
	if dN == 0 {
		goto K
	}
	base.MemoryFill(m, t+br, int32(255), dN)
K:
	v = base.I32_trunc_sat_f64_s(dA)
	gz = t + l0
	X = t + br
	gA = 6
	Y = t + dO
	s = t + l1
	Z = s + 4
	D = t + gy
	dP = D + gx
	bs = 0
	d = bs
	c = l8
	n = dA
	k = 1
	f = bs
	g = bs
	e = bs
	i = bs
a:
	j = gz + f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 8 < uint32(u) {
		goto a8
	}
	switch u + -1 {
	case 0:
		goto a9
	default:
	case 3:
		goto ba
	}
	if uint32(u) < 7 {
		goto bb
	}
	nH = base.B2i32(u != 7)
	if u != 7 {
		aI = float64(0)
		goto bc
	}
	nI = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	aI = base.F64_convert_i32_u(nI)
bc:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if base.F64_gt(aI, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(aI, float64(2.147483648e+09)) == 0 {
		goto L
	}
	ar = base.I32_trunc_sat_f64_s(aI)
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	nJ = base.B2i32(u == 7)
	if u == 7 {
		goto be
	}
	dB = float64(38)
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dB
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	nq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = nr
	Fn2635(m, b+208, b+16, b)
	a = m.M
	bl = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bl, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(bl, float64(2.147483648e+09)) == 0 {
		goto M
	}
	cw = base.I32_trunc_sat_f64_s(bl)
bg:
	dQ = l0 + gA + f
	nK = base.B2i32(bt == 65535)
	if ah != 0 {
		goto N
	}
	if u != 7 {
		goto O
	}
	rK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rK, float64(0)) != 0 {
		goto O
	}
	if ar&-1024 == 55296 {
		goto N
	}
O:
	gN = c + bt
	if gN < l2 {
		goto bh
	}
	gO = l2
bi:
	if bt == 65535 {
		goto bj
	}
	P = gO
bk:
	rL = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rL, float64(0)) != 0 {
		goto bl
	}
	if u == 7 {
		goto bm
	}
	if P <= c {
		A = c
		goto c
	}
	dR = Z + c<<1
	cx = c
bn:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	if 255 < uint32(dS) {
		A = cx
		goto c
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+int32(uint32(dS)>>3)))))
	if int32(uint32(nL)>>(uint(dS&7)%32))&1 == 0 {
		A = cx
		goto c
	}
	gP = cx + 1
	if P != gP {
		dR = dR + 2
		cx = gP
		goto bn
	}
v:
	A = P
c:
	gU = A - c
	if gU < bu {
		goto bo
	}
	dV = c + bu
bp:
	ab = gU
	ac = A
	W = base.F64_convert_i32_s(dV)
	ad = dV
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	fu = ab
	dj = ac
	dJ = W
	lR = ad
bq:
	if bu <= fu {
		goto br
	}
	h = d
	o = dJ
	l = 1
	q = g
	p = e
	r = i
b:
	if p != 0 {
		goto bs
	}
	dz = -1
w:
	m.G0 = b + 224
	return dz
a4:
	dA = float64(0)
	goto a5
a6:
	br = gv
	goto a7
bt:
	dz = -1
	goto w
N:
	if bt == 65535 {
		goto bu
	}
	dg = bt
bv:
	if dg != 0 {
		goto bw
	}
	fu = 0
	dj = c
	dJ = dB
	lR = c
	goto bq
a8:
	if 19 < uint32(u) {
		goto bx
	}
	switch u + -11 {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	case 4:
		goto bC
	case 5:
		goto bD
	case 6:
		goto bE
	case 7:
		goto bF
	case 8:
		goto bG
	default:
	}
	if 10 < base.I32_extend8_s(u) {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	pW = base.B2i32(u != 9)
	if u != 9 {
		aJ = float64(0)
		goto bH
	}
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	aJ = base.F64_convert_i32_u(pX)
bH:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if base.F64_gt(aJ, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(aJ, float64(2.147483648e+09)) == 0 {
		goto P
	}
	eG = base.I32_trunc_sat_f64_s(aJ)
bI:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	if u == 9 {
		goto bJ
	}
	dE = float64(6)
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dE
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	nu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nv
	Fn2635(m, b+208, b+80, b+64)
	a = m.M
	bn = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bn, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(bn, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	cR = base.I32_trunc_sat_f64_s(bn)
bL:
	jj = f + l0
	jk = jj + 8
	pY = base.B2i32(bG == 65535)
	m8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if ai != 0 {
		goto R
	}
	if base.F64_ne(fW, float64(0)) != 0 {
		goto R
	}
	if base.F64_eq(m8, float64(0)) != 0 {
		goto bM
	}
R:
	if bG == 65535 {
		goto bN
	}
	cS = bG
bO:
	if cS != 0 {
		goto bP
	}
	df = c
	f9 = dE
	fq = 0
	lG = c
bQ:
	if bH <= fq {
		goto bR
	}
	h = d
	o = f9
	l = 1
	q = g
	p = e
	r = i
	goto b
ba:
	cu = c - g
	if cu < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= cu {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rJ, float64(0)) != 0 {
		goto bS
	}
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(s+cu<<1)+4)))
	N = base.F64_convert_i32_u(nE)
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = N
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto S
	}
	cv = base.I32_trunc_sat_f64_s(N)
bU:
	gb = 1
	if 255 < cv {
		h = d
		o = N
		l = gb
		q = g
		p = e
		r = i
		goto b
	}
	gH = 1
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(j+cv>>3+gH))))
	if int32(uint32(nG)>>(uint(cv&7)%32))&gH == 0 {
		h = d
		o = N
		l = gb
		q = g
		p = e
		r = i
		goto b
	}
	if g != 0 {
		goto bV
	}
	gI = 1
bW:
	c = gI + c
	n = N
	k = 1
	f = f + 33
	goto a
a9:
	ct = c - g
	if ct < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= ct {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rI, float64(0)) != 0 {
		goto bX
	}
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(s+ct<<1)+4)))
	T = base.F64_convert_i32_u(nB)
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto T
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto T
	}
	gD = base.I32_trunc_sat_f64_s(T)
bZ:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if gD == nD {
		goto b0
	}
	h = d
	o = T
	l = 1
	q = g
	p = e
	r = i
	goto b
bX:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(s+ct)+4)))
	T = base.F64_convert_i32_u(nC)
	goto bY
T:
	if base.F64_lt(T, float64(0)) != 0 {
		goto b1
	}
	gB = 2147483647
b2:
	if base.F64_ne(T, T) != 0 {
		goto b3
	}
	gC = gB
b4:
	gD = gC
	goto bZ
b1:
	gB = -2147483648
	goto b2
b3:
	gC = 0
	goto b4
b0:
	if g != 0 {
		goto b5
	}
	gE = 1
b6:
	c = gE + c
	n = T
	k = 1
	f = f + 2
	goto a
b5:
	gE = -1
	goto b6
bS:
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(s+cu)+4)))
	N = base.F64_convert_i32_u(nF)
	goto bT
S:
	if base.F64_lt(N, float64(0)) != 0 {
		goto b7
	}
	gF = 2147483647
b8:
	if base.F64_ne(N, N) != 0 {
		goto b9
	}
	gG = gF
ca:
	cv = gG
	goto bU
b7:
	gF = -2147483648
	goto b8
b9:
	gG = 0
	goto ca
bV:
	gI = -1
	goto bW
bb:
	switch u + -2 {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
	}
	if 1 < uint32((u+-5)&255) {
		goto cd
	}
	aT = c - g
	if aT < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= aT {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rP = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rP, float64(0)) != 0 {
		goto ce
	}
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(s+aT<<1)+4)))
	O = base.F64_convert_i32_u(nW)
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto U
	}
	I = base.I32_trunc_sat_f64_s(O)
cg:
	cC = 1
	rQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rQ, float64(0)) != 0 {
		J = I
		E = cC
		goto g
	}
	if g != 0 {
		goto x
	}
	if uint32(I+-56320) < 4294966272 {
		goto x
	}
	if l2 <= aT+1 {
		goto x
	}
	g3 = 1
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<(uint(g3)%32)+6))))
	if g4&64512 != 56320 {
		J = I
		E = g3
		goto g
	}
	g7 = I<<10 + g4 + -56613888
ch:
	J = g7
	E = 2
g:
	if u == 5 {
		goto ci
	}
	if g != 0 {
		goto cj
	}
	g8 = E
ck:
	hf = g8
	dD = float64(1)
cl:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	ns = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nt
	hg = hf + c
	Fn2635(m, b+208, b+48, b+32)
	a = m.M
	bm = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bm, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(bm, float64(2.147483648e+09)) == 0 {
		goto V
	}
	c = hg
	n = dD
	k = 1
	f = base.I32_trunc_sat_f64_s(bm)
	goto a
L:
	if base.F64_lt(aI, float64(0)) != 0 {
		goto cm
	}
	gJ = 2147483647
cn:
	if base.F64_ne(aI, aI) != 0 {
		goto co
	}
	gK = gJ
cp:
	ar = gK
	goto bd
cm:
	gJ = -2147483648
	goto cn
co:
	gK = 0
	goto cp
be:
	dB = float64(8)
	goto bf
M:
	if base.F64_lt(bl, float64(0)) != 0 {
		goto cq
	}
	gL = 2147483647
cr:
	if base.F64_ne(bl, bl) != 0 {
		goto cs
	}
	gM = gL
ct:
	cw = gM
	goto bg
cq:
	gL = -2147483648
	goto cr
cs:
	gM = 0
	goto ct
bh:
	gO = gN
	goto bi
bj:
	P = l2
	goto bk
bl:
	if u == 7 {
		goto cu
	}
	if P <= c {
		A = c
		goto c
	}
	cy = c
cv:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cy))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+int32(uint32(gR)>>3)))))
	if int32(uint32(nN)>>(uint(gR&7)%32))&1 == 0 {
		A = cy
		goto c
	}
	gS = cy + 1
	if P != gS {
		cy = gS
		goto cv
	}
	goto v
bm:
	if P <= c {
		A = c
		goto c
	}
	dT = Z + c<<1
	dU = c
cw:
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if ar != nM {
		A = dU
		goto c
	}
	gQ = dU + 1
	if P != gQ {
		dT = dT + 2
		dU = gQ
		goto cw
	}
	goto v
cu:
	if 255 < ar {
		A = c
		goto c
	}
	if P <= c {
		A = c
		goto c
	}
	cz = c
cx:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cz))))
	if ar != nO {
		A = cz
		goto c
	}
	gT = cz + 1
	if P != gT {
		cz = gT
		goto cx
	}
	goto v
bo:
	dV = A
	goto bp
cc:
	cB = c - g
	if cB < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= cB {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rO = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rO, float64(0)) != 0 {
		goto cy
	}
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(s+cB<<1)+4)))
	U = base.F64_convert_i32_u(nS)
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = U
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto W
	}
	dX = base.I32_trunc_sat_f64_s(U)
cA:
	nU = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if dX == nU {
		goto X
	}
	nV = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if dX == nV {
		goto X
	}
	h = d
	o = U
	l = 1
	q = g
	p = e
	r = i
	goto b
cb:
	aS = c - g
	if aS < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= aS {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rM = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rM, float64(0)) != 0 {
		goto cB
	}
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(s+aS<<1)+4)))
	B = base.F64_convert_i32_u(nP)
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = B
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	cA = base.I32_trunc_sat_f64_s(B)
cD:
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if cA == nR {
		goto cE
	}
	h = d
	o = B
	l = 1
	q = g
	p = e
	r = i
	goto b
cB:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(s+aS)+4)))
	B = base.F64_convert_i32_u(nQ)
	goto cC
Y:
	if base.F64_lt(B, float64(0)) != 0 {
		goto cF
	}
	gV = 2147483647
cG:
	if base.F64_ne(B, B) != 0 {
		goto cH
	}
	gW = gV
cI:
	cA = gW
	goto cD
cF:
	gV = -2147483648
	goto cG
cH:
	gW = 0
	goto cI
cE:
	cp = 1
	if uint32(cA) < 55296 {
		ca = B
		bo = cp
		goto k
	}
	rN = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rN, float64(0)) != 0 {
		ca = B
		bo = cp
		goto k
	}
	if 56319 < uint32(cA) {
		ca = B
		bo = cp
		goto k
	}
	if l2 <= aS+1 {
		ca = B
		bo = cp
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(s+aS<<1+6))))
	if 56319 < uint32(dW) {
		goto cJ
	}
	fU = float64(0)
cK:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fU
	if uint32(dW) < 56320 {
		dC = fU
		goto cL
	}
	if uint32(dW) < 57344 {
		goto cM
	}
	fV = float64(0)
cN:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fV
	dC = fV
cL:
	gc = 2
	if base.F64_ne(dC, float64(0)) != 0 {
		h = d
		o = dC
		l = gc
		q = g
		p = e
		r = i
		goto b
	}
	ca = dC
	bo = gc
k:
	if g != 0 {
		goto cO
	}
	gX = 1
cP:
	c = gX + c
	n = ca
	k = bo
	f = f + 3
	goto a
cJ:
	fU = float64(1)
	goto cK
cM:
	fV = float64(1)
	goto cN
cO:
	gX = -1
	goto cP
cy:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(s+cB)+4)))
	U = base.F64_convert_i32_u(nT)
	goto cz
W:
	if base.F64_lt(U, float64(0)) != 0 {
		goto cQ
	}
	gY = 2147483647
cR:
	if base.F64_ne(U, U) != 0 {
		goto cS
	}
	gZ = gY
cT:
	dX = gZ
	goto cA
cQ:
	gY = -2147483648
	goto cR
cS:
	gZ = 0
	goto cT
X:
	if g != 0 {
		goto cU
	}
	g0 = 1
cV:
	c = g0 + c
	n = U
	k = 1
	f = f + 5
	goto a
cU:
	g0 = -1
	goto cV
cd:
	if u != 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = c
	dz = c
	goto w
ce:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(s+aT)+4)))
	O = base.F64_convert_i32_u(nX)
	goto cf
U:
	if base.F64_lt(O, float64(0)) != 0 {
		goto cW
	}
	g1 = 2147483647
cX:
	if base.F64_ne(O, O) != 0 {
		goto cY
	}
	g2 = g1
cZ:
	I = g2
	goto cg
cW:
	g1 = -2147483648
	goto cX
cY:
	g2 = 0
	goto cZ
x:
	if c == g {
		J = I
		E = cC
		goto g
	}
	if g == 0 {
		J = I
		E = cC
		goto g
	}
	if uint32(I+-57344) < 4294966272 {
		J = I
		E = cC
		goto g
	}
	g5 = 1
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(s+aT<<(uint(g5)%32)+2))))
	if g6&64512 != 55296 {
		J = I
		E = g5
		goto g
	}
	g7 = I + g6<<10 + -56613888
	goto ch
ci:
	if J < 256 {
		goto c0
	}
	gd = 1
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if dY == 0 {
		h = d
		o = O
		l = gd
		q = g
		p = e
		r = i
		goto b
	}
	dZ = dY + -1
	d0 = 0
c1:
	d1 = (dZ + d0) >> 1
	g9 = j + 35 + d1<<3
	nY = *(*int32)(unsafe.Add(a, uint32(g9)))
	if nY <= J {
		goto c2
	}
	d2 = d1 + -1
	d3 = d0
c3:
	if d3 <= d2 {
		dZ = d2
		d0 = d3
		goto c1
	}
	h = d
	o = O
	l = gd
	q = g
	p = e
	r = i
	goto b
cj:
	g8 = 0 - E
	goto ck
Z:
	hf = hd
	dD = base.F64_convert_i32_u(he<<3 + 35)
	goto cl
c4:
	if g != 0 {
		goto c5
	}
	hc = E
c6:
	hd = hc
	he = dY
	goto Z
c0:
	ha = 3
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+J>>(uint(ha)%32)+ha))))
	if int32(uint32(n0)>>(uint(J&7)%32))&1 != 0 {
		goto c7
	}
	h = d
	o = O
	l = 1
	q = g
	p = e
	r = i
	goto b
c2:
	nZ = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	if J <= nZ {
		goto c4
	}
	d2 = dZ
	d3 = d1 + 1
	goto c3
c7:
	if g != 0 {
		goto c8
	}
	hb = E
c9:
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	hd = hb
	he = n1
	goto Z
c8:
	hb = 0 - E
	goto c9
c5:
	hc = 0 - E
	goto c6
V:
	if base.F64_lt(bm, float64(0)) != 0 {
		goto da
	}
	hh = 2147483647
db:
	if base.F64_ne(bm, bm) != 0 {
		goto dc
	}
	hi = hh
dd:
	c = hg
	n = dD
	k = 1
	f = hi
	goto a
da:
	hh = -2147483648
	goto db
dc:
	hi = 0
	goto dd
f:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ag
	df = am
	f9 = ag
	fq = an
	lG = ao
	goto bQ
aa:
	am = c
	ag = dE
	an = jl
	ao = c
	goto f
bx:
	if u != 32 {
		goto de
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	p5 = base.B2i32(bO == 65535)
	fX = *(*float64)(unsafe.Add(a, uint32(l4)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ak != 0 {
		goto df
	}
	if base.F64_eq(fX, float64(0)) != 0 {
		goto dg
	}
df:
	jB = 0
	if bO == 65535 {
		goto dh
	}
	cW = bO
di:
	if cW != 0 {
		goto dj
	}
	de = c
	f8 = n
	fo = jB
	dL = k
	lB = c
dk:
	if fo < bQ {
		h = d
		o = f8
		l = dL
		q = g
		p = e
		r = i
		goto b
	}
	fp = f + 8
	if fo <= bQ {
		c = de
		n = f8
		k = dL
		f = fp
		goto a
	}
	lC = e + 1
	q3 = *(*int32)(unsafe.Add(a, _consts[56]))
	if lC*20 <= q3 {
		goto dl
	}
	Fn1041(m, b+208, e)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto d
	}
dl:
	si = *(*float64)(unsafe.Add(a, _consts[57]))
	lD = e*20 + base.I32_trunc_sat_f64_u(si)
	lE = 2147483647
	if uint32(lD) < uint32(lE) {
		goto dm
	}
	lF = lE
dn:
	b1 = t + lF
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = lB
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = fp
	nl = float64(0)
	if base.F64_ne(fX, nl) != 0 {
		goto do
	}
	dH = nl
dp:
	*(*int32)(unsafe.Add(a, uint32(b1))) = ak + 1 | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dH))
	gr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gr
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dH
	c = de
	n = dH
	k = gr
	f = fp
	e = lC
	goto a
bG:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if uint32(iP) <= uint32(cN) {
		je = d
		goto dq
	}
	bC = d
	a0 = X + cN<<3
	cO = cN << 1
	iQ = iP - cN
dr:
	pw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if pw != -1 {
		goto ds
	}
	bE = bC
dt:
	eA = a0 + 4
	pJ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if pJ != -1 {
		goto du
	}
	eF = bE
dv:
	jd = iQ + -1
	if jd != 0 {
		bC = eF
		a0 = a0 + 8
		cO = cO + 2
		iQ = jd
		goto dr
	}
	je = eF
dq:
	d = je
	f = f + 5
	goto a
bC:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	iD = d + 1
	pk = *(*int32)(unsafe.Add(a, _consts[58]))
	if iD<<3 <= pk {
		goto dw
	}
	iE = b + 208
	es = d << 3
	iF = es + 8
	et = *(*int32)(unsafe.Add(a, _consts[58]))
	if iF <= et {
		goto dx
	}
	if et != 0 {
		goto dy
	}
	cg = float64(4096)
dz:
	if base.F64_gt(cg, float64(-2.147483649e+09)) == 0 {
		goto ab
	}
	if base.F64_lt(cg, float64(2.147483648e+09)) == 0 {
		goto ab
	}
	iG = base.I32_trunc_sat_f64_s(cg)
dA:
	ax = iG
dB:
	if ax < iF {
		ax = ax << 1
		goto dB
	}
	if uint32(ax) < 8193 {
		goto dC
	}
	pm = Fn2534(m, ax, 0)
	a = m.M
	bB = pm
y:
	iI = 2147483647
	if uint32(bB) < uint32(iI) {
		goto dD
	}
	ev = iI
dE:
	m5 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m5, float64(0)) != 0 {
		goto ac
	}
	if es == 0 {
		goto ac
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryCopy(m, iJ+ev, iJ+base.I32_trunc_sat_f64_u(m5), es)
ac:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	pu = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(ev)
	*(*int32)(unsafe.Add(a, _consts[58])) = ax
dx:
	gj = 0
	*(*int64)(unsafe.Add(a, uint32(iE)+8)) = gj
	*(*int64)(unsafe.Add(a, uint32(iE))) = gj
dw:
	r0 = *(*float64)(unsafe.Add(a, _consts[59]))
	iK = d<<3 + base.I32_trunc_sat_f64_u(r0)
	iL = 2147483647
	if uint32(iK) < uint32(iL) {
		goto dF
	}
	iM = iL
dG:
	iN = t + iM
	*(*int32)(unsafe.Add(a, uint32(iN))) = iC | 65536
	iO = Y + iC<<2
	pv = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN)+4)) = pv
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	d = iD
	f = f + 3
	goto a
bE:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	ip = Y + io<<2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = d + 1
	o9 = *(*int32)(unsafe.Add(a, _consts[58]))
	if ir<<3 <= o9 {
		goto dH
	}
	is = b + 208
	eo = d << 3
	it = eo + 8
	ep = *(*int32)(unsafe.Add(a, _consts[58]))
	if it <= ep {
		goto dI
	}
	if ep != 0 {
		goto dJ
	}
	cf = float64(4096)
dK:
	if base.F64_gt(cf, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(cf, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	iu = base.I32_trunc_sat_f64_s(cf)
dL:
	aw = iu
dM:
	if aw < it {
		aw = aw << 1
		goto dM
	}
	if uint32(aw) < 8193 {
		goto dN
	}
	pb = Fn2534(m, aw, 0)
	a = m.M
	bA = pb
z:
	iw = 2147483647
	if uint32(bA) < uint32(iw) {
		goto dO
	}
	er = iw
dP:
	m4 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m4, float64(0)) != 0 {
		goto ae
	}
	if eo == 0 {
		goto ae
	}
	ix = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryCopy(m, ix+er, ix+base.I32_trunc_sat_f64_u(m4), eo)
ae:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	pj = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(er)
	*(*int32)(unsafe.Add(a, _consts[58])) = aw
dI:
	gi = 0
	*(*int64)(unsafe.Add(a, uint32(is)+8)) = gi
	*(*int64)(unsafe.Add(a, uint32(is))) = gi
dH:
	rZ = *(*float64)(unsafe.Add(a, _consts[59]))
	iy = d<<3 + base.I32_trunc_sat_f64_u(rZ)
	iz = 2147483647
	if uint32(iy) < uint32(iz) {
		goto dQ
	}
	iA = iz
dR:
	iB = t + iA
	*(*int32)(unsafe.Add(a, uint32(iB)+4)) = iq
	*(*int32)(unsafe.Add(a, uint32(iB))) = io | 65536
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq + 1
	d = ir
	f = f + 3
	goto a
bD:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	ed = cH << 2
	hR = *(*int32)(unsafe.Add(a, uint32(Y+ed)))
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if oE <= hR {
		goto dS
	}
	hS = d + 1
	oF = *(*int32)(unsafe.Add(a, _consts[58]))
	if hS<<3 <= oF {
		goto dT
	}
	hT = b + 208
	ee = d << 3
	hU = ee + 8
	ef = *(*int32)(unsafe.Add(a, _consts[58]))
	if hU <= ef {
		goto dU
	}
	if ef != 0 {
		goto dV
	}
	cd = float64(4096)
dW:
	if base.F64_gt(cd, float64(-2.147483649e+09)) == 0 {
		goto af
	}
	if base.F64_lt(cd, float64(2.147483648e+09)) == 0 {
		goto af
	}
	hV = base.I32_trunc_sat_f64_s(cd)
dX:
	au = hV
dY:
	if au < hU {
		au = au << 1
		goto dY
	}
	if uint32(au) < 8193 {
		goto dZ
	}
	oH = Fn2534(m, au, 0)
	a = m.M
	bx = oH
A:
	hX = 2147483647
	if uint32(bx) < uint32(hX) {
		goto d0
	}
	eh = hX
d1:
	m2 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m2, float64(0)) != 0 {
		goto ag
	}
	if ee == 0 {
		goto ag
	}
	hY = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryCopy(m, hY+eh, hY+base.I32_trunc_sat_f64_u(m2), ee)
ag:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	oP = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(eh)
	*(*int32)(unsafe.Add(a, _consts[58])) = au
dU:
	gg = 0
	*(*int64)(unsafe.Add(a, uint32(hT)+8)) = gg
	*(*int64)(unsafe.Add(a, uint32(hT))) = gg
dT:
	rV = *(*float64)(unsafe.Add(a, _consts[59]))
	hZ = d<<3 + base.I32_trunc_sat_f64_u(rV)
	h0 = 2147483647
	if uint32(hZ) < uint32(h0) {
		goto d2
	}
	h1 = h0
d3:
	h2 = t + h1
	*(*int32)(unsafe.Add(a, uint32(h2))) = cH | 131072
	h3 = D + ed
	oQ = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = oQ
	*(*int32)(unsafe.Add(a, uint32(h3))) = c
	d = hS
	f = f + 12
	goto a
bA:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	d8 = d + 1
	oo = *(*int32)(unsafe.Add(a, _consts[58]))
	if d8<<3 <= oo {
		goto d4
	}
	hC = b + 208
	d9 = d << 3
	hD = d9 + 8
	ea = *(*int32)(unsafe.Add(a, _consts[58]))
	if hD <= ea {
		goto d5
	}
	if ea != 0 {
		goto d6
	}
	cc = float64(4096)
d7:
	if base.F64_gt(cc, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(cc, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	hE = base.I32_trunc_sat_f64_s(cc)
d8:
	at = hE
d9:
	if at < hD {
		at = at << 1
		goto d9
	}
	if uint32(at) < 8193 {
		goto ea
	}
	oq = Fn2534(m, at, 0)
	a = m.M
	bw = oq
B:
	hG = 2147483647
	if uint32(bw) < uint32(hG) {
		goto eb
	}
	ec = hG
ec:
	m1 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m1, float64(0)) != 0 {
		goto ai
	}
	if d9 == 0 {
		goto ai
	}
	hH = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryCopy(m, hH+ec, hH+base.I32_trunc_sat_f64_u(m1), d9)
ai:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	oy = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(ec)
	*(*int32)(unsafe.Add(a, _consts[58])) = at
d5:
	gf = 0
	*(*int64)(unsafe.Add(a, uint32(hC)+8)) = gf
	*(*int64)(unsafe.Add(a, uint32(hC))) = gf
d4:
	rT = *(*float64)(unsafe.Add(a, _consts[59]))
	hI = d<<3 + base.I32_trunc_sat_f64_u(rT)
	hJ = 2147483647
	if uint32(hI) < uint32(hJ) {
		goto ed
	}
	hK = hJ
ee:
	hL = t + hK
	*(*int32)(unsafe.Add(a, uint32(hL))) = hB | 131072
	hM = D + hB<<2
	oz = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = oz
	*(*int32)(unsafe.Add(a, uint32(hM))) = c
	hN = e + 1
	oA = *(*int32)(unsafe.Add(a, _consts[56]))
	if hN*20 <= oA {
		goto ef
	}
	Fn1041(m, b+208, e)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto d
	}
ef:
	rU = *(*float64)(unsafe.Add(a, _consts[57]))
	hO = e*20 + base.I32_trunc_sat_f64_u(rU)
	hP = 2147483647
	if uint32(hO) < uint32(hP) {
		goto eg
	}
	hQ = hP
eh:
	cG = t + hQ
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	oC = *(*int32)(unsafe.Add(a, uint32(j)+7))
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = oC
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = d8
	oD = *(*int32)(unsafe.Add(a, uint32(j)+3))
	d = d8
	f = oD
	e = hN
	goto a
bB:
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	om = *(*int32)(unsafe.Add(a, uint32(D+ol<<2)))
	if c == om {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	on = *(*int32)(unsafe.Add(a, uint32(j)+3))
	f = on
	goto a
bz:
	ok = *(*int32)(unsafe.Add(a, uint32(j)+1))
	f = ok
	goto a
bF:
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	hn = 1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	ho = n6<<(uint(hn)%32) + n7
	hp = d + hn
	n8 = *(*int32)(unsafe.Add(a, _consts[58]))
	if hp<<3 <= n8 {
		goto ei
	}
	hq = b + 208
	d4 = d << 3
	hr = d4 + 8
	d5 = *(*int32)(unsafe.Add(a, _consts[58]))
	if hr <= d5 {
		goto ej
	}
	if d5 != 0 {
		goto ek
	}
	cb = float64(4096)
el:
	if base.F64_gt(cb, float64(-2.147483649e+09)) == 0 {
		goto aj
	}
	if base.F64_lt(cb, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	hs = base.I32_trunc_sat_f64_s(cb)
em:
	as = hs
en:
	if as < hr {
		as = as << 1
		goto en
	}
	if uint32(as) < 8193 {
		goto eo
	}
	oa = Fn2534(m, as, 0)
	a = m.M
	bv = oa
C:
	hu = 2147483647
	if uint32(bv) < uint32(hu) {
		goto ep
	}
	d7 = hu
eq:
	m0 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m0, float64(0)) != 0 {
		goto ak
	}
	if d4 == 0 {
		goto ak
	}
	hv = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryCopy(m, hv+d7, hv+base.I32_trunc_sat_f64_u(m0), d4)
ak:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	oi = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(d7)
	*(*int32)(unsafe.Add(a, _consts[58])) = as
ej:
	ge = 0
	*(*int64)(unsafe.Add(a, uint32(hq)+8)) = ge
	*(*int64)(unsafe.Add(a, uint32(hq))) = ge
ei:
	rS = *(*float64)(unsafe.Add(a, _consts[59]))
	hw = d<<3 + base.I32_trunc_sat_f64_u(rS)
	hx = 2147483647
	if uint32(hw) < uint32(hx) {
		goto er
	}
	hy = hx
es:
	hz = t + hy
	*(*int32)(unsafe.Add(a, uint32(hz))) = ho
	hA = X + ho<<2
	oj = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = oj
	*(*int32)(unsafe.Add(a, uint32(hA))) = c
	d = hp
	f = f + 4
	goto a
by:
	hj = e + 1
	n2 = *(*int32)(unsafe.Add(a, _consts[56]))
	if hj*20 <= n2 {
		goto et
	}
	Fn1041(m, b+208, e)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto d
	}
et:
	rR = *(*float64)(unsafe.Add(a, _consts[57]))
	hk = e*20 + base.I32_trunc_sat_f64_u(rR)
	hl = 2147483647
	if uint32(hk) < uint32(hl) {
		goto eu
	}
	hm = hl
ev:
	cD = t + hm
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(j)+5))
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = n4
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = d
	n5 = *(*int32)(unsafe.Add(a, uint32(j)+1))
	f = n5
	e = hj
	goto a
d:
	return 0
eu:
	hm = hk
	goto ev
aj:
	n9 = Fn2521(m, cb)
	a = m.M
	hs = n9
	goto em
ek:
	cb = base.F64_convert_i32_s(d5)
	goto el
eo:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+7)>>3))+uint32(_consts[61]))))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(ht<<1)+uint32(_consts[10]))))
	d6 = ht * 12
	aU = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[11])))
	ob = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[12])))
	if uint32(ob) <= uint32(aU) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[11]))) = aU + cE
	oc = 0
	od = *(*int32)(unsafe.Add(a, _consts[13]))
	oe = 254
	*(*uint8)(unsafe.Add(a, uint32(od+int32(uint32(aU)>>4)))) = uint8(oe)
	if cE == oc {
		bv = aU
		goto C
	}
	of = 0
	og = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryFill(m, og+aU, of, cE)
	bv = aU
	goto C
ew:
	oh = Fn2534(m, cE, 0)
	a = m.M
	bv = oh
	goto C
ep:
	d7 = bv
	goto eq
er:
	hy = hw
	goto es
ah:
	op = Fn2521(m, cc)
	a = m.M
	hE = op
	goto d8
d6:
	cc = base.F64_convert_i32_s(ea)
	goto d7
ea:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[61]))))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(hF<<1)+uint32(_consts[10]))))
	eb = hF * 12
	aV = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[11])))
	or = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[12])))
	if uint32(or) <= uint32(aV) {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[11]))) = aV + cF
	os = 0
	ot = *(*int32)(unsafe.Add(a, _consts[13]))
	ou = 254
	*(*uint8)(unsafe.Add(a, uint32(ot+int32(uint32(aV)>>4)))) = uint8(ou)
	if cF == os {
		bw = aV
		goto B
	}
	ov = 0
	ow = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryFill(m, ow+aV, ov, cF)
	bw = aV
	goto B
ex:
	ox = Fn2534(m, cF, 0)
	a = m.M
	bw = ox
	goto B
eb:
	ec = bw
	goto ec
ed:
	hK = hI
	goto ee
eg:
	hQ = hO
	goto eh
dS:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+8))
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if uint32(oR) <= uint32(hR) {
		f = ei
		goto a
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if oS&255 == 0 {
		goto ey
	}
	h4 = e + 1
	oT = *(*int32)(unsafe.Add(a, _consts[56]))
	if h4*20 <= oT {
		goto ez
	}
	Fn1041(m, b+208, e)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto d
	}
ez:
	rW = *(*float64)(unsafe.Add(a, _consts[57]))
	h5 = e*20 + base.I32_trunc_sat_f64_u(rW)
	h6 = 2147483647
	if uint32(h5) < uint32(h6) {
		goto eA
	}
	h7 = h6
eB:
	by = t + h7
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(by))) = 7
	f = ei
	e = h4
	goto a
af:
	oG = Fn2521(m, cd)
	a = m.M
	hV = oG
	goto dX
dV:
	cd = base.F64_convert_i32_s(ef)
	goto dW
dZ:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[61]))))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(hW<<1)+uint32(_consts[10]))))
	eg = hW * 12
	aW = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[11])))
	oI = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[12])))
	if uint32(oI) <= uint32(aW) {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[11]))) = aW + cI
	oJ = 0
	oK = *(*int32)(unsafe.Add(a, _consts[13]))
	oL = 254
	*(*uint8)(unsafe.Add(a, uint32(oK+int32(uint32(aW)>>4)))) = uint8(oL)
	if cI == oJ {
		bx = aW
		goto A
	}
	oM = 0
	oN = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryFill(m, oN+aW, oM, cI)
	bx = aW
	goto A
eC:
	oO = Fn2534(m, cI, 0)
	a = m.M
	bx = oO
	goto A
d0:
	eh = bx
	goto d1
d2:
	h1 = hZ
	goto d3
ey:
	ej = d + 1
	oV = *(*int32)(unsafe.Add(a, _consts[58]))
	if ej<<3 <= oV {
		goto eD
	}
	h8 = b + 208
	ek = d << 3
	h9 = ek + 8
	el = *(*int32)(unsafe.Add(a, _consts[58]))
	if h9 <= el {
		goto eE
	}
	if el != 0 {
		goto eF
	}
	ce = float64(4096)
eG:
	if base.F64_gt(ce, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(ce, float64(2.147483648e+09)) == 0 {
		goto al
	}
	ia = base.I32_trunc_sat_f64_s(ce)
eH:
	av = ia
eI:
	if av < h9 {
		av = av << 1
		goto eI
	}
	if uint32(av) < 8193 {
		goto eJ
	}
	oX = Fn2534(m, av, 0)
	a = m.M
	bz = oX
D:
	ic = 2147483647
	if uint32(bz) < uint32(ic) {
		goto eK
	}
	en = ic
eL:
	m3 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m3, float64(0)) != 0 {
		goto am
	}
	if ek == 0 {
		goto am
	}
	id = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryCopy(m, id+en, id+base.I32_trunc_sat_f64_u(m3), ek)
am:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	o5 = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(en)
	*(*int32)(unsafe.Add(a, _consts[58])) = av
eE:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(h8)+8)) = gh
	*(*int64)(unsafe.Add(a, uint32(h8))) = gh
eD:
	rX = *(*float64)(unsafe.Add(a, _consts[59]))
	ie = d<<3 + base.I32_trunc_sat_f64_u(rX)
	ig = 2147483647
	if uint32(ie) < uint32(ig) {
		goto eM
	}
	ih = ig
eN:
	ii = t + ih
	*(*int32)(unsafe.Add(a, uint32(ii))) = cH | 131072
	ij = D + ed
	o6 = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii)+4)) = o6
	*(*int32)(unsafe.Add(a, uint32(ij))) = c
	ik = e + 1
	o7 = *(*int32)(unsafe.Add(a, _consts[56]))
	if ik*20 <= o7 {
		goto eO
	}
	Fn1041(m, b+208, e)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto d
	}
eO:
	rY = *(*float64)(unsafe.Add(a, _consts[57]))
	il = e*20 + base.I32_trunc_sat_f64_u(rY)
	im = 2147483647
	if uint32(il) < uint32(im) {
		goto eP
	}
	in = im
eQ:
	cK = t + in
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	d = ej
	f = f + 12
	e = ik
	goto a
eA:
	h7 = h5
	goto eB
al:
	oW = Fn2521(m, ce)
	a = m.M
	ia = oW
	goto eH
eF:
	ce = base.F64_convert_i32_s(el)
	goto eG
eJ:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av+7)>>3))+uint32(_consts[61]))))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(ib<<1)+uint32(_consts[10]))))
	em = ib * 12
	aX = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[11])))
	oY = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[12])))
	if uint32(oY) <= uint32(aX) {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[11]))) = aX + cJ
	oZ = 0
	o0 = *(*int32)(unsafe.Add(a, _consts[13]))
	o1 = 254
	*(*uint8)(unsafe.Add(a, uint32(o0+int32(uint32(aX)>>4)))) = uint8(o1)
	if cJ == oZ {
		bz = aX
		goto D
	}
	o2 = 0
	o3 = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryFill(m, o3+aX, o2, cJ)
	bz = aX
	goto D
eR:
	o4 = Fn2534(m, cJ, 0)
	a = m.M
	bz = o4
	goto D
eK:
	en = bz
	goto eL
eM:
	ih = ie
	goto eN
eP:
	in = il
	goto eQ
ad:
	pa = Fn2521(m, cf)
	a = m.M
	iu = pa
	goto dL
dJ:
	cf = base.F64_convert_i32_s(ep)
	goto dK
dN:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw+7)>>3))+uint32(_consts[61]))))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(iv<<1)+uint32(_consts[10]))))
	eq = iv * 12
	aY = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[11])))
	pc = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[12])))
	if uint32(pc) <= uint32(aY) {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[11]))) = aY + cL
	pd = 0
	pe = *(*int32)(unsafe.Add(a, _consts[13]))
	pf = 254
	*(*uint8)(unsafe.Add(a, uint32(pe+int32(uint32(aY)>>4)))) = uint8(pf)
	if cL == pd {
		bA = aY
		goto z
	}
	pg = 0
	ph = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryFill(m, ph+aY, pg, cL)
	bA = aY
	goto z
eS:
	pi = Fn2534(m, cL, 0)
	a = m.M
	bA = pi
	goto z
dO:
	er = bA
	goto dP
dQ:
	iA = iy
	goto dR
ab:
	pl = Fn2521(m, cg)
	a = m.M
	iG = pl
	goto dA
dy:
	cg = base.F64_convert_i32_s(et)
	goto dz
dC:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+7)>>3))+uint32(_consts[61]))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(iH<<1)+uint32(_consts[10]))))
	eu = iH * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[11])))
	pn = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[12])))
	if uint32(pn) <= uint32(aZ) {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[11]))) = aZ + cM
	po = 0
	pp = *(*int32)(unsafe.Add(a, _consts[13]))
	pq = 254
	*(*uint8)(unsafe.Add(a, uint32(pp+int32(uint32(aZ)>>4)))) = uint8(pq)
	if cM == po {
		bB = aZ
		goto y
	}
	pr = 0
	ps = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryFill(m, ps+aZ, pr, cM)
	bB = aZ
	goto y
eT:
	pt = Fn2534(m, cM, 0)
	a = m.M
	bB = pt
	goto y
dD:
	ev = bB
	goto dE
dF:
	iM = iK
	goto dG
ds:
	iR = bC + 1
	px = *(*int32)(unsafe.Add(a, _consts[58]))
	if iR<<3 <= px {
		goto eU
	}
	iS = b + 208
	ew = bC << 3
	iT = ew + 8
	ex = *(*int32)(unsafe.Add(a, _consts[58]))
	if iT <= ex {
		goto eV
	}
	if ex != 0 {
		goto eW
	}
	ch = float64(4096)
eX:
	if base.F64_gt(ch, float64(-2.147483649e+09)) == 0 {
		goto an
	}
	if base.F64_lt(ch, float64(2.147483648e+09)) == 0 {
		goto an
	}
	iU = base.I32_trunc_sat_f64_s(ch)
eY:
	ay = iU
eZ:
	if ay < iT {
		ay = ay << 1
		goto eZ
	}
	if uint32(ay) < 8193 {
		goto e0
	}
	pz = Fn2534(m, ay, 0)
	a = m.M
	bD = pz
E:
	iW = 2147483647
	if uint32(bD) < uint32(iW) {
		goto e1
	}
	ez = iW
e2:
	m6 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m6, float64(0)) != 0 {
		goto ao
	}
	if ew == 0 {
		goto ao
	}
	iX = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryCopy(m, iX+ez, iX+base.I32_trunc_sat_f64_u(m6), ew)
ao:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	pH = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(ez)
	*(*int32)(unsafe.Add(a, _consts[58])) = ay
eV:
	gk = 0
	*(*int64)(unsafe.Add(a, uint32(iS)+8)) = gk
	*(*int64)(unsafe.Add(a, uint32(iS))) = gk
eU:
	r1 = *(*float64)(unsafe.Add(a, _consts[59]))
	iY = bC<<3 + base.I32_trunc_sat_f64_u(r1)
	iZ = 2147483647
	if uint32(iY) < uint32(iZ) {
		goto e3
	}
	i0 = iZ
e4:
	i1 = t + i0
	*(*int32)(unsafe.Add(a, uint32(i1))) = cO
	pI = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = pI
	*(*int32)(unsafe.Add(a, uint32(a0))) = -1
	bE = iR
	goto dt
an:
	py = Fn2521(m, ch)
	a = m.M
	iU = py
	goto eY
eW:
	ch = base.F64_convert_i32_s(ex)
	goto eX
e0:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay+7)>>3))+uint32(_consts[61]))))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(iV<<1)+uint32(_consts[10]))))
	ey = iV * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[11])))
	pA = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[12])))
	if uint32(pA) <= uint32(a1) {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[11]))) = a1 + cP
	pB = 0
	pC = *(*int32)(unsafe.Add(a, _consts[13]))
	pD = 254
	*(*uint8)(unsafe.Add(a, uint32(pC+int32(uint32(a1)>>4)))) = uint8(pD)
	if cP == pB {
		bD = a1
		goto E
	}
	pE = 0
	pF = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryFill(m, pF+a1, pE, cP)
	bD = a1
	goto E
e5:
	pG = Fn2534(m, cP, 0)
	a = m.M
	bD = pG
	goto E
e1:
	ez = bD
	goto e2
e3:
	i0 = iY
	goto e4
du:
	i2 = bE + 1
	pK = *(*int32)(unsafe.Add(a, _consts[58]))
	if i2<<3 <= pK {
		goto e6
	}
	i3 = b + 208
	eB = bE << 3
	i4 = eB + 8
	eC = *(*int32)(unsafe.Add(a, _consts[58]))
	if i4 <= eC {
		goto e7
	}
	if eC != 0 {
		goto e8
	}
	ci = float64(4096)
e9:
	if base.F64_gt(ci, float64(-2.147483649e+09)) == 0 {
		goto ap
	}
	if base.F64_lt(ci, float64(2.147483648e+09)) == 0 {
		goto ap
	}
	i5 = base.I32_trunc_sat_f64_s(ci)
fa:
	az = i5
fb:
	if az < i4 {
		az = az << 1
		goto fb
	}
	if uint32(az) < 8193 {
		goto fc
	}
	pM = Fn2534(m, az, 0)
	a = m.M
	bF = pM
F:
	i7 = 2147483647
	if uint32(bF) < uint32(i7) {
		goto fd
	}
	eE = i7
fe:
	m7 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m7, float64(0)) != 0 {
		goto aq
	}
	if eB == 0 {
		goto aq
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryCopy(m, i8+eE, i8+base.I32_trunc_sat_f64_u(m7), eB)
aq:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	pU = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(eE)
	*(*int32)(unsafe.Add(a, _consts[58])) = az
e7:
	gl = 0
	*(*int64)(unsafe.Add(a, uint32(i3)+8)) = gl
	*(*int64)(unsafe.Add(a, uint32(i3))) = gl
e6:
	r2 = *(*float64)(unsafe.Add(a, _consts[59]))
	i9 = bE<<3 + base.I32_trunc_sat_f64_u(r2)
	ja = 2147483647
	if uint32(i9) < uint32(ja) {
		goto ff
	}
	jb = ja
fg:
	jc = t + jb
	*(*int32)(unsafe.Add(a, uint32(jc))) = cO + 1
	pV = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = pV
	*(*int32)(unsafe.Add(a, uint32(eA))) = -1
	eF = i2
	goto dv
ap:
	pL = Fn2521(m, ci)
	a = m.M
	i5 = pL
	goto fa
e8:
	ci = base.F64_convert_i32_s(eC)
	goto e9
fc:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az+7)>>3))+uint32(_consts[61]))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(i6<<1)+uint32(_consts[10]))))
	eD = i6 * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[11])))
	pN = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[12])))
	if uint32(pN) <= uint32(a2) {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[11]))) = a2 + cQ
	pO = 0
	pP = *(*int32)(unsafe.Add(a, _consts[13]))
	pQ = 254
	*(*uint8)(unsafe.Add(a, uint32(pP+int32(uint32(a2)>>4)))) = uint8(pQ)
	if cQ == pO {
		bF = a2
		goto F
	}
	pR = 0
	pS = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryFill(m, pS+a2, pR, cQ)
	bF = a2
	goto F
fh:
	pT = Fn2534(m, cQ, 0)
	a = m.M
	bF = pT
	goto F
fd:
	eE = bF
	goto fe
ff:
	jb = i9
	goto fg
P:
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto fi
	}
	jf = 2147483647
fj:
	if base.F64_ne(aJ, aJ) != 0 {
		goto fk
	}
	jg = jf
fl:
	eG = jg
	goto bI
fi:
	jf = -2147483648
	goto fj
fk:
	jg = 0
	goto fl
bJ:
	dE = base.F64_convert_i32_s(eG<<3 + 40)
	goto bK
Q:
	if base.F64_lt(bn, float64(0)) != 0 {
		goto fm
	}
	jh = 2147483647
fn:
	if base.F64_ne(bn, bn) != 0 {
		goto fo
	}
	ji = jh
fp:
	cR = ji
	goto bL
fm:
	jh = -2147483648
	goto fn
fo:
	ji = 0
	goto fp
fq:
	aA = c
	bJ = eH
	bK = 0
	bL = c
fr:
	if base.F64_eq(m8, float64(0)) != 0 {
		goto fs
	}
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bJ<<1)+4)))
	C = base.F64_convert_i32_u(p0)
ft:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto ar
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto ar
	}
	K = base.I32_trunc_sat_f64_s(C)
fu:
	cV = 1
	if base.F64_eq(fW, float64(0)) != 0 {
		L = K
		aj = cV
		goto h
	}
	if ai != 0 {
		goto G
	}
	if uint32(K+-56320) < 4294966272 {
		goto G
	}
	if l2 <= bJ+1 {
		goto G
	}
	ju = 1
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(s+aA<<(uint(ju)%32)+6))))
	if jv&64512 != 56320 {
		L = K
		aj = ju
		goto h
	}
	jy = K<<10 + jv + -56613888
fv:
	L = jy
	aj = 2
h:
	if u != 9 {
		goto H
	}
	if L < 256 {
		goto fw
	}
	if jm < 0 {
		am = aA
		ag = C
		an = bK
		ao = bL
		goto f
	}
	eJ = 0
	eK = jm
fx:
	eL = int32(uint32(eK+eJ) >> 1)
	jz = t + jj + 40 + eL<<3
	p2 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if p2 <= L {
		goto fy
	}
	eM = eJ
	eN = eL + -1
fz:
	if eM <= eN {
		eJ = eM
		eK = eN
		goto fx
	}
	am = aA
	ag = C
	an = bK
	ao = bL
	goto f
bM:
	jn = c + bG
	if jn < l2 {
		goto fA
	}
	jo = l2
fB:
	if bG == 65535 {
		goto fC
	}
	cT = jo
fD:
	if u != 9 {
		goto fE
	}
	if cT <= c {
		bI = c
		goto as
	}
	cU = c
fF:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cU))))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(t+jk+int32(uint32(jp)>>3)))))
	if int32(uint32(pZ)>>(uint(jp&7)%32))&1 == 0 {
		bI = cU
		goto as
	}
	jq = cU + 1
	if cT != jq {
		cU = jq
		goto fF
	}
fE:
	bI = cT
as:
	jr = bI - c
	if jr < bH {
		goto fG
	}
	eI = c + bH
fH:
	am = bI
	ag = base.F64_convert_i32_s(eI)
	an = jr
	ao = eI
	goto f
bP:
	jl = 0
	eH = c - ai
	if eH < jl {
		goto aa
	}
	if l2 <= eH {
		goto aa
	}
	jm = eG + -1
	goto fq
bN:
	cS = 2147483647
	goto bO
fA:
	jo = jn
	goto fB
fC:
	cT = l2
	goto fD
fG:
	eI = bI
	goto fH
fI:
	am = a3
	ag = C
	an = cS
	ao = bN
	goto f
fs:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+bJ)+4)))
	C = base.F64_convert_i32_u(p1)
	goto ft
ar:
	if base.F64_lt(C, float64(0)) != 0 {
		goto fJ
	}
	js = 2147483647
fK:
	if base.F64_ne(C, C) != 0 {
		goto fL
	}
	jt = js
fM:
	K = jt
	goto fu
fJ:
	js = -2147483648
	goto fK
fL:
	jt = 0
	goto fM
G:
	if aA == ai {
		L = K
		aj = cV
		goto h
	}
	if ai == 0 {
		L = K
		aj = cV
		goto h
	}
	if uint32(K+-57344) < 4294966272 {
		L = K
		aj = cV
		goto h
	}
	jw = 1
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(s+bJ<<(uint(jw)%32)+2))))
	if jx&64512 != 55296 {
		L = K
		aj = jw
		goto h
	}
	jy = K + jx<<10 + -56613888
	goto fv
H:
	if ai != 0 {
		goto fN
	}
	jA = aj
fO:
	a3 = jA + aA
	bM = bK + 1
	if bM == bH {
		goto fP
	}
	bN = bL
fQ:
	if bM == cS {
		goto fI
	}
	eO = a3 - ai
	if eO < 0 {
		am = a3
		ag = C
		an = bM
		ao = bN
		goto f
	}
	if l2 <= eO {
		am = a3
		ag = C
		an = bM
		ao = bN
		goto f
	}
	aA = a3
	bJ = eO
	bK = bM
	bL = bN
	goto fr
fw:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(t+jk+L>>3))))
	if int32(uint32(p4)>>(uint(L&7)%32))&1 == 0 {
		am = aA
		ag = C
		an = bK
		ao = bL
		goto f
	}
	goto H
fy:
	p3 = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	if L <= p3 {
		goto H
	}
	eM = eL + 1
	eN = eK
	goto fz
fN:
	jA = 0 - aj
	goto fO
fP:
	bN = a3
	goto fQ
l:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = cm
	de = db
	f8 = cm
	fo = dc
	dL = bq
	lB = dd
	goto dk
at:
	db = c
	cm = n
	dc = jB
	bq = k
	dd = c
	goto l
de:
	switch u + -22 {
	case 0, 12:
		goto fR
	default:
	}
	eX = u + -20
	if 19 < uint32(eX) {
		goto au
	}
	jW = int32(1) << (uint(eX) % 32)
	if jW&786435 != 0 {
		goto fS
	}
	if jW&32776 == 0 {
		goto au
	}
	if c != l2 {
		goto fT
	}
	c = l2
	f = f + 1
	goto a
av:
	db = jR
	cm = m9
	dc = jS
	bq = 1
	dd = jT
	goto l
fU:
	bR = c
	bS = eP
	a5 = 1
	eT = c
fV:
	if base.F64_eq(r3, float64(0)) != 0 {
		goto fW
	}
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bS<<1)+4)))
	V = base.F64_convert_i32_u(p9)
fX:
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto aw
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto aw
	}
	al = base.I32_trunc_sat_f64_s(V)
fY:
	cY = 1
	if base.F64_eq(fX, float64(0)) != 0 {
		bT = al
		a6 = cY
		goto m
	}
	if base.B2i32(ak != 0)|base.B2i32(uint32(al+-56320) < 4294966272) != 0 {
		goto ax
	}
	if l2 <= bS+1 {
		goto ax
	}
	jL = bR
	cZ = 56320
	jM = 6
fZ:
	jN = 1
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(s+jL<<(uint(jN)%32)+jM))))
	qb = base.B2i32(eU&64512 == cZ)
	if eU&64512 == cZ {
		goto f0
	}
	jO = jN
f1:
	if eU&64512 == cZ {
		goto f2
	}
	jP = al
f3:
	bT = jP
	a6 = jO
m:
	if bT == bP {
		goto f4
	}
	if ak != 0 {
		goto f5
	}
	jQ = a6
f6:
	bU = jQ + bR
	if bQ == a5 {
		goto f7
	}
	c0 = eT
f8:
	gm = 1
	if cW == a5 {
		goto f9
	}
	eV = bU - ak
	if eV < 0 {
		goto ay
	}
	if l2 <= eV {
		goto ay
	}
	bR = bU
	bS = eV
	a5 = a5 + 1
	eT = c0
	goto fV
dg:
	jC = c + bO
	if jC < l2 {
		goto ga
	}
	jD = l2
gb:
	if bO == 65535 {
		goto gc
	}
	aB = jD
gd:
	r4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r4, float64(0)) != 0 {
		goto ge
	}
	if aB <= c {
		aC = c
		goto n
	}
	eQ = c
	eR = Z + c<<1
gf:
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
	if p6 == bP {
		aC = eQ
		goto n
	}
	jE = eQ + 1
	if aB != jE {
		eQ = jE
		eR = eR + 2
		goto gf
	}
az:
	aC = aB
n:
	jI = aC - c
	if jI < bQ {
		goto gg
	}
	eS = c + bQ
gh:
	jR = aC
	m9 = base.F64_convert_i32_s(eS)
	jS = jI
	jT = eS
	goto av
dj:
	eP = c - ak
	if eP < 0 {
		goto at
	}
	if l2 <= eP {
		goto at
	}
	r3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	goto fU
dh:
	cW = 2147483647
	goto di
ga:
	jD = jC
	goto gb
gc:
	aB = l2
	goto gd
ge:
	if 255 < uint32(bP) {
		goto az
	}
	a4 = c
gi:
	jF = a4 + 4
	if aB < jF {
		goto gj
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(Z+a4)))
	jG = p7 ^ bP*16843009
	if (jG^-1)&(jG+-16843009)&-2139062144 == 0 {
		a4 = jF
		goto gi
	}
gj:
	if aB <= a4 {
		aC = a4
		goto n
	}
	cX = a4
gk:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cX))))
	if bP == p8 {
		aC = cX
		goto n
	}
	jH = cX + 1
	if jH < aB {
		cX = jH
		goto gk
	}
	goto az
gg:
	eS = aC
	goto gh
f4:
	jR = bR
	m9 = V
	jS = a5 + -1
	jT = eT
	goto av
ay:
	db = bU
	cm = V
	dc = a5 + 0
	bq = gm
	dd = c0
	goto l
f9:
	db = bU
	cm = V
	dc = cW
	bq = gm
	dd = c0
	goto l
fW:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(s+bS)+4)))
	V = base.F64_convert_i32_u(qa)
	goto fX
aw:
	if base.F64_lt(V, float64(0)) != 0 {
		goto gl
	}
	jJ = 2147483647
gm:
	if base.F64_ne(V, V) != 0 {
		goto gn
	}
	jK = jJ
gp:
	al = jK
	goto fY
gl:
	jJ = -2147483648
	goto gm
gn:
	jK = 0
	goto gp
ax:
	if bR == ak {
		bT = al
		a6 = cY
		goto m
	}
	if ak == 0 {
		bT = al
		a6 = cY
		goto m
	}
	if uint32(al+-57344) < 4294966272 {
		bT = al
		a6 = cY
		goto m
	}
	jL = bS
	cZ = 55296
	jM = 2
	goto fZ
f0:
	jO = 2
	goto f1
f2:
	jP = 65536
	goto f3
f5:
	jQ = 0 - a6
	goto f6
f7:
	c0 = bU
	goto f8
o:
	n = dG
	k = 1
	f = f + 1
	goto a
fR:
	if c == 0 {
		c = 0
		f = f + 1
		goto a
	}
	if u != 34 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	r5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r5, float64(0)) != 0 {
		goto gq
	}
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	G = base.F64_convert_i32_u(qc)
gr:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = G
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto aA
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto aA
	}
	eW = base.I32_trunc_sat_f64_s(G)
gs:
	gn = 1
	switch eW + -10 {
	case 0, 3:
		dG = G
		goto o
	case 1, 2:
		h = d
		o = G
		l = gn
		q = g
		p = e
		r = i
		goto b
	default:
	}
	if 2 <= uint32(eW+-8232) {
		h = d
		o = G
		l = gn
		q = g
		p = e
		r = i
		goto b
	}
	dG = G
	goto o
gq:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(s+c+3))))
	G = base.F64_convert_i32_u(qd)
	goto gr
aA:
	if base.F64_lt(G, float64(0)) != 0 {
		goto gt
	}
	jU = 2147483647
gu:
	if base.F64_ne(G, G) != 0 {
		goto gv
	}
	jV = jU
gw:
	eW = jV
	goto gs
gt:
	jU = -2147483648
	goto gu
gv:
	jV = 0
	goto gw
aB:
	if e6 == 0 {
		f = aD
		goto a
	}
	kS = X + e6<<3
	c6 = *(*int32)(unsafe.Add(a, uint32(kS+-8)))
	if c6 == -1 {
		f = aD
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(kS+-4)))
	if bW == -1 {
		f = aD
		goto a
	}
	if bW <= c6 {
		f = aD
		goto a
	}
	a9 = bW - c6
	if g != 0 {
		goto gx
	}
	if l2 < a9+c {
		goto gy
	}
	nd = float64(0)
gz:
	af = nd
gA:
	cs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = af
	ne = float64(0)
	if base.F64_gt(af, ne)|base.F64_lt(af, ne) != 0 {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	sc = *(*float64)(unsafe.Add(a, uint32(l4)))
	sd = *(*float64)(unsafe.Add(a, uint32(l3)))
	if g != 0 {
		goto gB
	}
	kT = 0
gC:
	kU = c - kT
	ba = c6
	bb = kU
gD:
	kV = base.F64_eq(sd, float64(0))
	if kV != 0 {
		goto gE
	}
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(s+ba<<1)+4)))
	aQ = base.F64_convert_i32_u(qF)
gF:
	if base.F64_gt(aQ, float64(-2.147483649e+09)) == 0 {
		goto aC
	}
	if base.F64_lt(aQ, float64(2.147483648e+09)) == 0 {
		goto aC
	}
	aE = base.I32_trunc_sat_f64_s(aQ)
gG:
	if kV != 0 {
		goto gH
	}
	qH = int32(*(*uint16)(unsafe.Add(a, uint32(s+bb<<1)+4)))
	aR = base.F64_convert_i32_u(qH)
gI:
	if base.F64_gt(aR, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(aR, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	aF = base.I32_trunc_sat_f64_s(aR)
gJ:
	e7 = 1
	k0 = base.F64_eq(sc, float64(0))
	if k0 == 0 {
		goto gK
	}
	x = aE
	bX = 1
p:
	if k0 != 0 {
		y = aF
		bY = e7
		goto q
	}
	if uint32(aF+-56320) < 4294966272 {
		y = aF
		bY = e7
		goto q
	}
	if l2 <= bb+1 {
		y = aF
		bY = e7
		goto q
	}
	k3 = 1
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bb<<(uint(k3)%32)+6))))
	if k4&64512 != 56320 {
		y = aF
		bY = k3
		goto q
	}
	y = aF<<10 + k4 + -56613888
	bY = 2
q:
	if uint32(u) < 38 {
		lx = y
		ly = x
		goto gL
	}
	qJ = m.G0
	e8 = qJ - 16
	m.G0 = e8
	Fn1058(m, e8, v)
	a = m.M
	qK = base.B2i32(v == 2)
	if v == 2 {
		goto gM
	}
	k5 = 33777352
gN:
	qL = base.B2i32(v == 1)
	if v == 1 {
		goto gO
	}
	k6 = k5
gP:
	if v != 0 {
		goto gQ
	}
	k7 = 33777304
gR:
	se = *(*float64)(unsafe.Add(a, uint32(k7)))
	k8 = base.I32_trunc_sat_f64_u(se)
	if v == 2 {
		goto gS
	}
	k9 = 33778200
gT:
	if v == 1 {
		goto gU
	}
	la = k9
gV:
	if v != 0 {
		goto gW
	}
	lb = 33778188
gX:
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = lc + -1
	if ld < 1 {
		goto gY
	}
	qM = 0
	le = *(*int32)(unsafe.Add(a, _consts[14]))
	e9 = qM
	fa = ld
gZ:
	lf = 1
	fb = int32(uint32(fa+e9+lf) >> (uint(lf) % 32))
	fc = *(*int32)(unsafe.Add(a, uint32(le+k8+fb<<4)))
	qN = base.B2i32(x < fc)
	if x < fc {
		goto g0
	}
	c7 = fb
g1:
	if x < fc {
		goto g2
	}
	fd = fa
g3:
	if c7 < fd {
		e9 = c7
		fa = fd
		goto gZ
	}
	lg = c7 << 4
	lh = le
g4:
	c8 = lh + k8 + lg
	li = *(*int32)(unsafe.Add(a, uint32(c8)))
	if x < li {
		bZ = x
		goto r
	}
	fe = x - li
	nf = base.F64_convert_i32_s(fe)
	qQ = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	ng = base.F64_convert_i32_s(ff)
	if fe < 1 {
		goto aE
	}
	if ff < 1 {
		goto aE
	}
	qR = base.I32_rem_u_s(fe, ff)
	nh = base.F64_convert_i32_u(qR)
g5:
	if base.F64_ne(nh, float64(0)) != 0 {
		bZ = x
		goto r
	}
	if base.F64_ge(base.F64_div(nf, ng), base.F64_convert_i32_s(qQ)) != 0 {
		bZ = x
		goto r
	}
	qS = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bZ = qS + x
r:
	m.G0 = e8 + 16
	qT = m.G0
	fg = qT - 16
	m.G0 = fg
	Fn1058(m, fg, v)
	a = m.M
	qU = base.B2i32(v == 2)
	if v == 2 {
		goto g6
	}
	lj = 33777352
g7:
	qV = base.B2i32(v == 1)
	if v == 1 {
		goto g8
	}
	lk = lj
g9:
	if v != 0 {
		goto ha
	}
	ll = 33777304
hb:
	sg = *(*float64)(unsafe.Add(a, uint32(ll)))
	lm = base.I32_trunc_sat_f64_u(sg)
	if v == 2 {
		goto hc
	}
	ln = 33778200
hd:
	if v == 1 {
		goto he
	}
	lo = ln
hf:
	if v != 0 {
		goto hg
	}
	lp = 33778188
hh:
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = lq + -1
	if lr < 1 {
		goto hi
	}
	qW = 0
	ls = *(*int32)(unsafe.Add(a, _consts[14]))
	fh = qW
	fi = lr
hj:
	lt = 1
	fj = int32(uint32(fi+fh+lt) >> (uint(lt) % 32))
	fk = *(*int32)(unsafe.Add(a, uint32(ls+lm+fj<<4)))
	qX = base.B2i32(y < fk)
	if y < fk {
		goto hk
	}
	c9 = fj
hl:
	if y < fk {
		goto hm
	}
	fl = fi
hn:
	if c9 < fl {
		fh = c9
		fi = fl
		goto hj
	}
	lu = c9 << 4
	lv = ls
ho:
	da = lv + lm + lu
	lw = *(*int32)(unsafe.Add(a, uint32(da)))
	if y < lw {
		b0 = y
		goto s
	}
	fm = y - lw
	ni = base.F64_convert_i32_s(fm)
	q0 = *(*int32)(unsafe.Add(a, uint32(da)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(da)+8))
	nj = base.F64_convert_i32_s(fn)
	if fm < 1 {
		goto aF
	}
	if fn < 1 {
		goto aF
	}
	q1 = base.I32_rem_u_s(fm, fn)
	nk = base.F64_convert_i32_u(q1)
hp:
	if base.F64_ne(nk, float64(0)) != 0 {
		b0 = y
		goto s
	}
	if base.F64_ge(base.F64_div(ni, nj), base.F64_convert_i32_s(q0)) != 0 {
		b0 = y
		goto s
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	b0 = q2 + y
s:
	m.G0 = fg + 16
	lx = b0
	ly = bZ
gL:
	if ly != lx {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	lz = bY + bb
	lA = bX + ba
	if lA < bW {
		ba = lA
		bb = lz
		goto gD
	}
	if lz != kU+a9 {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	if g != 0 {
		goto hq
	}
	c = a9 + c
	n = af
	k = 2
	f = aD
	g = 0
	goto a
au:
	switch u + -24 {
	case 0, 1, 12, 13:
		goto hr
	case 2:
		goto hs
	case 3:
		goto ht
	default:
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	case 5:
		goto hu
	case 6:
		goto hv
	case 7:
		goto hw
	}
fS:
	jZ = f + 3
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	switch eX {
	case 0, 18:
		e6 = c1
		aD = jZ
		goto aB
	default:
	}
	eZ = jZ + c1<<1
	if c1 == 0 {
		f = eZ
		goto a
	}
	j0 = c1
	e0 = j + 3
hx:
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
	j2 = X + j1<<3
	qg = *(*int32)(unsafe.Add(a, uint32(j2+-8)))
	if qg == -1 {
		goto aG
	}
	qh = *(*int32)(unsafe.Add(a, uint32(j2+-4)))
	if qh == -1 {
		goto aG
	}
	e6 = j1
	aD = eZ
	goto aB
fT:
	if u != 35 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	r6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r6, float64(0)) != 0 {
		goto hy
	}
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	H = base.F64_convert_i32_u(qe)
hz:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = H
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto aH
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto aH
	}
	eY = base.I32_trunc_sat_f64_s(H)
hA:
	gp = 1
	switch eY + -10 {
	case 0, 3:
		dG = H
		goto o
	case 1, 2:
		h = d
		o = H
		l = gp
		q = g
		p = e
		r = i
		goto b
	default:
	}
	if uint32(eY+-8232) < 2 {
		dG = H
		goto o
	}
	h = d
	o = H
	l = gp
	q = g
	p = e
	r = i
	goto b
hy:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(s+c)+4)))
	H = base.F64_convert_i32_u(qf)
	goto hz
aH:
	if base.F64_lt(H, float64(0)) != 0 {
		goto hB
	}
	jX = 2147483647
hC:
	if base.F64_ne(H, H) != 0 {
		goto hD
	}
	jY = jX
hE:
	eY = jY
	goto hA
hB:
	jX = -2147483648
	goto hC
hD:
	jY = 0
	goto hE
aG:
	j3 = j0 + -1
	if j3 == 0 {
		f = eZ
		goto a
	}
	j0 = j3
	e0 = e0 + 2
	goto hx
hw:
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	kN = e + 1
	qC = *(*int32)(unsafe.Add(a, _consts[56]))
	if kN*20 <= qC {
		goto hF
	}
	Fn1041(m, b+208, e)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto d
	}
hF:
	sb = *(*float64)(unsafe.Add(a, _consts[57]))
	kO = e*20 + base.I32_trunc_sat_f64_u(sb)
	kP = 2147483647
	if uint32(kO) < uint32(kP) {
		goto hG
	}
	kQ = kP
hH:
	bV = t + kQ
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = qB
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = c
	kR = 7
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = f + kR
	*(*int32)(unsafe.Add(a, uint32(bV))) = kR
	qE = *(*int32)(unsafe.Add(a, uint32(j)+3))
	f = qE
	e = kN
	goto a
hv:
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	kM = qw << 2
	qx = *(*int32)(unsafe.Add(a, uint32(D+kM)))
	if c != qx {
		goto hI
	}
	qy = *(*int32)(unsafe.Add(a, uint32(Y+kM)))
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if qz < qy {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
hI:
	qA = *(*int32)(unsafe.Add(a, uint32(j)+5))
	f = qA
	goto a
hu:
	kG = *(*int32)(unsafe.Add(a, uint32(j)+1))
	if g != 0 {
		goto hJ
	}
	c5 = 0
	kH = c + 1
	if l2 <= kH {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	if kI&64512 != 55296 {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(s+kH<<1)+4)))
	if uint32((kJ+8192)&65535) < 64512 {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	if kJ+kI<<10+-56613888 != kG {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	c = c + 2
	f = f + 5
	g = 0
	goto a
ht:
	e2 = i + -1
	a8 = dP + e2*24
	kx = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if qs == 0 {
		goto hK
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if d <= e3 {
		kF = d
		goto hL
	}
	qt = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[14]))
	sa = *(*float64)(unsafe.Add(a, _consts[59]))
	c3 = base.I32_trunc_sat_f64_u(sa) + d<<3 + -8
	kz = d
hM:
	kA = 2147483647
	if uint32(c3) < uint32(kA) {
		goto hN
	}
	kB = kA
hO:
	kC = c2 + kB
	e4 = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 65535 < c4 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(c2+br+c4<<2))) = e4
aI:
	kE = kz + -1
	if e3 < kE {
		c3 = c3 + -8
		kz = kE
		goto hM
	}
	kF = e3
hL:
	h = kF
	o = n
	l = k
	q = ky
	p = kx
	r = e2
	goto b
hs:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	qo = *(*int32)(unsafe.Add(a, uint32(j)+3))
	a7 = dP + i*24
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = qp
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = qo
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(a7))) = c
	kt = e + 1
	qq = *(*int32)(unsafe.Add(a, _consts[56]))
	if kt*20 <= qq {
		goto hQ
	}
	Fn1041(m, b+208, e)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto d
	}
hQ:
	r9 = *(*float64)(unsafe.Add(a, _consts[57]))
	ku = e*20 + base.I32_trunc_sat_f64_u(r9)
	kv = 2147483647
	if uint32(ku) < uint32(kv) {
		goto hR
	}
	kw = kv
hS:
	e1 = t + kw
	*(*int32)(unsafe.Add(a, uint32(e1)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e1))) = 3
	gq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gq
	if qn&255 != 0 {
		goto hT
	}
	dF = float64(0)
hU:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dF
	n = dF
	k = gq
	f = f + 7
	g = base.I32_trunc_sat_f64_s(dF)
	e = kt
	i = i + 1
	goto a
hr:
	na = float64(0)
	if c < 1 {
		cj = na
		goto t
	}
	r7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r7, float64(0)) != 0 {
		goto hV
	}
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	aK = base.F64_convert_i32_u(qi)
hW:
	if base.F64_gt(aK, float64(-2.147483649e+09)) == 0 {
		goto aJ
	}
	if base.F64_lt(aK, float64(2.147483648e+09)) == 0 {
		goto aJ
	}
	Q = base.I32_trunc_sat_f64_s(aK)
hX:
	if Q < 97 {
		goto hY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	if uint32(Q) < 123 {
		goto hZ
	}
	fY = float64(0)
h0:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fY
	j7 = 0
	nb = fY
h1:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	if uint32(Q) < 58 {
		goto h2
	}
	f1 = float64(0)
h3:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f1
	aL = f1
	j8 = j7
	aM = nb
h4:
	if base.F64_gt(aM, float64(-2.147483649e+09)) == 0 {
		goto aK
	}
	if base.F64_lt(aM, float64(2.147483648e+09)) == 0 {
		goto aK
	}
	kb = base.I32_trunc_sat_f64_s(aM)
h5:
	if base.F64_gt(aL, float64(-2.147483649e+09)) == 0 {
		goto aL
	}
	if base.F64_lt(aL, float64(2.147483648e+09)) == 0 {
		goto aL
	}
	ke = base.I32_trunc_sat_f64_s(aL)
h6:
	kf = kb | (j8 | base.B2i32(Q == 95)) | ke
	f2 = base.F64_convert_i32_s(kf)
	if dM == 0 {
		cj = f2
		goto t
	}
	if kf != 0 {
		cj = f2
		goto t
	}
	if uint32(u) < 36 {
		cj = f2
		goto t
	}
	cj = base.F64_convert_i32_u(base.B2i32(Q == 383) | base.B2i32(Q == 8490))
t:
	if l2 <= c {
		ck = na
		goto u
	}
	r8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r8, float64(0)) != 0 {
		goto h7
	}
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	aN = base.F64_convert_i32_u(qk)
h8:
	if base.F64_gt(aN, float64(-2.147483649e+09)) == 0 {
		goto aM
	}
	if base.F64_lt(aN, float64(2.147483648e+09)) == 0 {
		goto aM
	}
	R = base.I32_trunc_sat_f64_s(aN)
h9:
	if R < 97 {
		goto ia
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	if uint32(R) < 123 {
		goto ib
	}
	f3 = float64(0)
ic:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f3
	kj = 0
	nc = f3
id:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	if uint32(R) < 58 {
		goto ie
	}
	f6 = float64(0)
ig:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f6
	kk = kj
	aO = f6
	aP = nc
ih:
	if base.F64_gt(aP, float64(-2.147483649e+09)) == 0 {
		goto aN
	}
	if base.F64_lt(aP, float64(2.147483648e+09)) == 0 {
		goto aN
	}
	kn = base.I32_trunc_sat_f64_s(aP)
ii:
	if base.F64_gt(aO, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(aO, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	kq = base.I32_trunc_sat_f64_s(aO)
ij:
	kr = kn | (kk | base.B2i32(R == 95)) | kq
	f7 = base.F64_convert_i32_s(kr)
	if dM == 0 {
		ck = f7
		goto u
	}
	if kr != 0 {
		ck = f7
		goto u
	}
	if uint32(u) < 36 {
		ck = f7
		goto u
	}
	ck = base.F64_convert_i32_u(base.B2i32(R == 383) | base.B2i32(R == 8490))
u:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = cj
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ck
	bp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	nw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nx
	qm = Fn2638(m, b+144, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	if qm&-3 != 0 {
		goto ik
	}
	cl = float64(1)
il:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.B2i32(u == 24) | base.B2i32(u == 36))
	dK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dK
	ny = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nz
	ks = Fn2638(m, b+112, b+96)
	a = m.M
	if ks != 2 {
		goto im
	}
	h = d
	o = cl
	l = 2
	q = g
	p = e
	r = i
	goto b
hV:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(s+c+3))))
	aK = base.F64_convert_i32_u(qj)
	goto hW
aJ:
	if base.F64_lt(aK, float64(0)) != 0 {
		goto in
	}
	j4 = 2147483647
io:
	if base.F64_ne(aK, aK) != 0 {
		goto ip
	}
	j5 = j4
iq:
	Q = j5
	goto hX
in:
	j4 = -2147483648
	goto io
ip:
	j5 = 0
	goto iq
hY:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	fZ = float64(0)
	if 47 < Q {
		goto ir
	}
	f0 = fZ
is:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f0
	j6 = base.B2i32(uint32(Q+-65) < 26)
	if Q < 48 {
		aL = f0
		j8 = j6
		aM = fZ
		goto h4
	}
	j7 = j6
	nb = fZ
	goto h1
hZ:
	fY = float64(1)
	goto h0
ir:
	f0 = float64(1)
	goto is
h2:
	f1 = float64(1)
	goto h3
aK:
	if base.F64_lt(aM, float64(0)) != 0 {
		goto it
	}
	j9 = 2147483647
iu:
	if base.F64_ne(aM, aM) != 0 {
		goto iv
	}
	ka = j9
iw:
	kb = ka
	goto h5
it:
	j9 = -2147483648
	goto iu
iv:
	ka = 0
	goto iw
aL:
	if base.F64_lt(aL, float64(0)) != 0 {
		goto ix
	}
	kc = 2147483647
iy:
	if base.F64_ne(aL, aL) != 0 {
		goto iz
	}
	kd = kc
iA:
	ke = kd
	goto h6
ix:
	kc = -2147483648
	goto iy
iz:
	kd = 0
	goto iA
h7:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(s+c)+4)))
	aN = base.F64_convert_i32_u(ql)
	goto h8
aM:
	if base.F64_lt(aN, float64(0)) != 0 {
		goto iB
	}
	kg = 2147483647
iC:
	if base.F64_ne(aN, aN) != 0 {
		goto iD
	}
	kh = kg
iE:
	R = kh
	goto h9
iB:
	kg = -2147483648
	goto iC
iD:
	kh = 0
	goto iE
ia:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	f4 = float64(0)
	if 47 < R {
		goto iF
	}
	f5 = f4
iG:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f5
	ki = base.B2i32(uint32(R+-65) < 26)
	if R < 48 {
		kk = ki
		aO = f5
		aP = f4
		goto ih
	}
	kj = ki
	nc = f4
	goto id
ib:
	f3 = float64(1)
	goto ic
iF:
	f5 = float64(1)
	goto iG
ie:
	f6 = float64(1)
	goto ig
aN:
	if base.F64_lt(aP, float64(0)) != 0 {
		goto iH
	}
	kl = 2147483647
iI:
	if base.F64_ne(aP, aP) != 0 {
		goto iJ
	}
	km = kl
iK:
	kn = km
	goto ii
iH:
	kl = -2147483648
	goto iI
iJ:
	km = 0
	goto iK
aO:
	if base.F64_lt(aO, float64(0)) != 0 {
		goto iL
	}
	ko = 2147483647
iM:
	if base.F64_ne(aO, aO) != 0 {
		goto iN
	}
	kp = ko
iO:
	kq = kp
	goto ij
iL:
	ko = -2147483648
	goto iM
iN:
	kp = 0
	goto iO
ik:
	cl = float64(0)
	goto il
im:
	if ks == 0 {
		h = d
		o = cl
		l = 2
		q = g
		p = e
		r = i
		goto b
	}
	n = cl
	k = 2
	f = f + 1
	goto a
hR:
	kw = ku
	goto hS
hT:
	dF = float64(1)
	goto hU
hK:
	qu = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	qv = *(*int32)(unsafe.Add(a, uint32(a8)))
	c = qv
	f = qu
	g = ky
	e = kx
	i = e2
	goto a
hN:
	kB = c3
	goto hO
hP:
	kD = c4 << 2
	if !(131071 < uint32(c4)) {
		*(*int32)(unsafe.Add(a, uint32(c2+dO+kD)+uint32(_consts[62]))) = e4
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c2+gy+kD)+uint32(_consts[63]))) = e4
	goto aI
hJ:
	e5 = c + -2
	if e5 < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(s+e5<<1)+4)))
	if kK&64512 != 55296 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	if uint32((kL+8192)&65535) < 64512 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if kL+kK<<10+-56613888 != kG {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	c = e5
	f = f + 5
	goto a
hG:
	kQ = kO
	goto hH
gx:
	af = base.F64_convert_i32_u(int32(uint32(c-a9) >> 31))
	goto gA
gy:
	nd = float64(1)
	goto gz
gB:
	kT = a9
	goto gC
gE:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(s+ba)+4)))
	aQ = base.F64_convert_i32_u(qG)
	goto gF
aC:
	if base.F64_lt(aQ, float64(0)) != 0 {
		goto iP
	}
	kW = 2147483647
iQ:
	if base.F64_ne(aQ, aQ) != 0 {
		goto iR
	}
	kX = kW
iS:
	aE = kX
	goto gG
iP:
	kW = -2147483648
	goto iQ
iR:
	kX = 0
	goto iS
gH:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(s+bb)+4)))
	aR = base.F64_convert_i32_u(qI)
	goto gI
aD:
	if base.F64_lt(aR, float64(0)) != 0 {
		goto iT
	}
	kY = 2147483647
iU:
	if base.F64_ne(aR, aR) != 0 {
		goto iV
	}
	kZ = kY
iW:
	aF = kZ
	goto gJ
iT:
	kY = -2147483648
	goto iU
iV:
	kZ = 0
	goto iW
gK:
	if !(4294966272 <= uint32(aE+-56320)) {
		x = aE
		bX = 1
		goto p
	}
	if !(ba+1 < bW) {
		x = aE
		bX = 1
		goto p
	}
	k1 = 1
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(s+ba<<(uint(k1)%32)+6))))
	if k2&64512 != 56320 {
		x = aE
		bX = k1
		goto p
	}
	x = aE<<10 + k2 + -56613888
	bX = 2
	goto p
gM:
	k5 = 33777336
	goto gN
gO:
	k6 = 33777320
	goto gP
gQ:
	k7 = k6
	goto gR
gY:
	if lc == 0 {
		bZ = x
		goto r
	}
	qO = 0
	qP = *(*int32)(unsafe.Add(a, _consts[14]))
	lg = qO
	lh = qP
	goto g4
gS:
	k9 = 33778196
	goto gT
gU:
	la = 33778192
	goto gV
gW:
	lb = la
	goto gX
g0:
	c7 = e9
	goto g1
g2:
	fd = fb + -1
	goto g3
aE:
	sf = Fn2679(m, nf, ng)
	a = m.M
	nh = sf
	goto g5
g6:
	lj = 33777336
	goto g7
g8:
	lk = 33777320
	goto g9
ha:
	ll = lk
	goto hb
hi:
	if lq == 0 {
		b0 = y
		goto s
	}
	qY = 0
	qZ = *(*int32)(unsafe.Add(a, _consts[14]))
	lu = qY
	lv = qZ
	goto ho
hc:
	ln = 33778196
	goto hd
he:
	lo = 33778192
	goto hf
hg:
	lp = lo
	goto hh
hk:
	c9 = fh
	goto hl
hm:
	fl = fj + -1
	goto hn
aF:
	sh = Fn2679(m, ni, nj)
	a = m.M
	nk = sh
	goto hp
hq:
	c = c - a9
	n = af
	k = 2
	f = aD
	goto a
dm:
	lF = lD
	goto dn
do:
	dH = float64(4)
	goto dp
bR:
	if fq <= bH {
		c = df
		n = f9
		k = 1
		f = cR
		goto a
	}
	lH = e + 1
	q5 = *(*int32)(unsafe.Add(a, _consts[56]))
	if lH*20 <= q5 {
		goto iX
	}
	Fn1041(m, b+208, e)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto d
	}
iX:
	sj = *(*float64)(unsafe.Add(a, _consts[57]))
	lI = e*20 + base.I32_trunc_sat_f64_u(sj)
	lJ = 2147483647
	if uint32(lI) < uint32(lJ) {
		goto iY
	}
	lK = lJ
iZ:
	b2 = t + lK
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = lG
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = cR
	nm = float64(0)
	if base.F64_ne(fW, nm) != 0 {
		goto i0
	}
	dI = nm
i1:
	*(*int32)(unsafe.Add(a, uint32(b2))) = ai + 1 | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dI))
	gs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gs
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dI
	c = df
	n = dI
	k = gs
	f = cR
	e = lH
	goto a
iY:
	lK = lI
	goto iZ
i0:
	dI = float64(4)
	goto i1
bw:
	lL = 0
	lM = c - ah
	if lM < lL {
		goto aP
	}
	if l2 <= lM {
		goto aP
	}
	sk = *(*float64)(unsafe.Add(a, uint32(l4)))
	sl = *(*float64)(unsafe.Add(a, uint32(l3)))
	fr = 1
	fs = -1
	if ah != 0 {
		goto i2
	}
	dh = fr
i3:
	lN = 0
	di = s + gA + (c<<(uint(fr)%32) - ah<<(uint(fr)%32))
	ap = lN
	aa = c
	bc = c
i4:
	if base.F64_eq(sl, float64(0)) != 0 {
		goto i5
	}
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(di+-2))))
	z = base.F64_convert_i32_u(q7)
i6:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto aQ
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto aQ
	}
	b3 = base.I32_trunc_sat_f64_s(z)
i7:
	if u != 7 {
		goto i8
	}
	if b3 == ar {
		goto i9
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
bu:
	dg = 2147483647
	goto bv
aP:
	ab = lL
	ac = c
	W = dB
	ad = c
	goto e
i2:
	dh = fs
	goto i3
ja:
	ab = dg
	ac = b4
	W = z
	ad = b5
	goto e
i5:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(s-ah+aa+4))))
	z = base.F64_convert_i32_u(q8)
	goto i6
aQ:
	if base.F64_lt(z, float64(0)) != 0 {
		goto jb
	}
	lO = 2147483647
jc:
	if base.F64_ne(z, z) != 0 {
		goto jd
	}
	lP = lO
je:
	b3 = lP
	goto i7
jb:
	lO = -2147483648
	goto jc
jd:
	lP = 0
	goto je
I:
	b4 = aa + dh
	if bu+fs == ap {
		goto jf
	}
	b5 = bc
jg:
	if dg+fs == ap {
		goto ja
	}
	ft = ap + 1
	lQ = dh - ah + aa
	if lQ < 0 {
		ab = ft
		ac = b4
		W = z
		ad = b5
		goto e
	}
	if l2 <= lQ {
		ab = ft
		ac = b4
		W = z
		ad = b5
		goto e
	}
	di = di + dh<<1
	ap = ft
	aa = b4
	bc = b5
	goto i4
i8:
	if b3 <= 255 {
		goto jh
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
i9:
	if base.F64_eq(sk, float64(0))|base.B2i32(uint32(ar+-56320) < 4294966272)|base.B2i32(l2 <= lN-ah+aa+1) != 0 {
		goto I
	}
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	if q9&64512 != 56320 {
		goto I
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
jh:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+b3>>3))))
	if int32(uint32(ra)>>(uint(b3&7)%32))&1 != 0 {
		goto I
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
jf:
	b5 = b4
	goto jg
br:
	gt = 1
	if fu <= bu {
		c = dj
		n = dJ
		k = gt
		f = cw
		goto a
	}
	lS = e + 1
	rb = *(*int32)(unsafe.Add(a, _consts[56]))
	if lS*20 <= rb {
		goto ji
	}
	Fn1041(m, b+208, e)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto d
	}
ji:
	sm = *(*float64)(unsafe.Add(a, _consts[57]))
	lT = e*20 + base.I32_trunc_sat_f64_u(sm)
	lU = 2147483647
	if uint32(lT) < uint32(lU) {
		goto jj
	}
	lV = lU
jk:
	b6 = t + lV
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = lR
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(b6))) = ah + 1
	c = dj
	n = dJ
	k = gt
	f = cw
	e = lS
	goto a
jj:
	lV = lT
	goto jk
bs:
	nn = *(*float64)(unsafe.Add(a, uint32(l3)))
	sn = *(*float64)(unsafe.Add(a, uint32(l4)))
	so = *(*float64)(unsafe.Add(a, _consts[57]))
	bd = q
	be = r
	bf = p
aR:
	aq = bf + -1
	lW = aq*20 + base.I32_trunc_sat_f64_u(so)
	lX = 2147483647
	if uint32(lW) < uint32(lX) {
		goto jl
	}
	lY = lX
jm:
	w = t + lY
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if dk != 0 {
		goto jn
	}
	fv = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fv {
		me = h
		goto jo
	}
	sp = *(*float64)(unsafe.Add(a, _consts[59]))
	lZ = h
	dl = base.I32_trunc_sat_f64_u(sp) + h<<3 + -8
jp:
	l9 = 2147483647
	if uint32(dl) < uint32(l9) {
		goto jq
	}
	ma = l9
jr:
	mb = t + ma
	fw = *(*int32)(unsafe.Add(a, uint32(mb)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 65535 < dm {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(X+dm<<2))) = fw
aS:
	md = lZ + -1
	if fv < md {
		lZ = md
		dl = dl + -8
		goto jp
	}
	me = fv
jo:
	rd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	re = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = me
	c = re
	n = o
	k = l
	f = rd
	g = bd
	e = aq
	i = be
	goto a
jn:
	fx = dk & 3
	if 1 < uint32(fx+-1) {
		goto jt
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bg == ae {
		goto aT
	}
	fy = 1
	mf = base.B2i32(fx == fy)
	if fx != fy {
		fG = fy
		fH = mf
		goto aU
	}
	fz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b7 = gz + fz
ju:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if mg == 18 {
		goto jv
	}
	switch mg + -1 {
	case 0:
		goto jw
	case 1:
		goto jx
	default:
	}
	fG = -1
	fH = 1
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	F = bg + fG
	no = base.F64_convert_i32_s(F)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = no
	if dk&4 == 0 {
		aG = F
		goto j
	}
	if base.F64_eq(nn, float64(0)) != 0 {
		aG = F
		goto j
	}
	if fH == 0 {
		goto jy
	}
	fI = F + -1
	if fI < 0 {
		aG = F
		goto j
	}
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(s+F<<1)+4)))
	if uint32((rk+8192)&65535) < 64512 {
		goto jz
	}
	mo = fI
jA:
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(s+fI<<1)+4)))
	if rl&64512 != 55296 {
		goto jB
	}
	mp = mo
jC:
	aG = mp
j:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aG
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fJ {
		my = h
		goto jD
	}
	sr = *(*float64)(unsafe.Add(a, _consts[59]))
	ms = h
	dr = base.I32_trunc_sat_f64_u(sr) + h<<3 + -8
jE:
	mt = 2147483647
	if uint32(dr) < uint32(mt) {
		goto jF
	}
	mu = mt
jG:
	mv = t + mu
	fK = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 65535 < ds {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(X+ds<<2))) = fK
aV:
	mx = ms + -1
	if fJ < mx {
		ms = mx
		dr = dr + -8
		goto jE
	}
	my = fJ
jD:
	ro = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = my
	c = aG
	n = no
	k = 1
	f = ro
	g = bd
	e = bf
	i = be
	goto a
jl:
	lY = lW
	goto jm
jq:
	ma = dl
	goto jr
js:
	mc = dm << 2
	if !(131071 < uint32(dm)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mc)+uint32(_consts[62]))) = fw
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(D+mc)+uint32(_consts[63]))) = fw
	goto aS
aT:
	if aq != 0 {
		bf = aq
		goto aR
	}
	goto bt
jt:
	if dk != 3 {
		goto jI
	}
	fL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bj = dP + fL*24
	rp = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if rp == 0 {
		goto jJ
	}
	rq = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(bj)))
	fM = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if h <= fM {
		mF = h
		goto jK
	}
	ss = *(*float64)(unsafe.Add(a, _consts[59]))
	mz = h
	dt = base.I32_trunc_sat_f64_u(ss) + h<<3 + -8
jL:
	mA = 2147483647
	if uint32(dt) < uint32(mA) {
		goto jM
	}
	mB = mA
jN:
	mC = t + mB
	fN = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	du = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 65535 < du {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(X+du<<2))) = fN
aW:
	mE = mz + -1
	if fM < mE {
		mz = mE
		dt = dt + -8
		goto jL
	}
	mF = fM
jK:
	rs = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	d = mF
	c = rr
	n = o
	k = l
	f = rs
	g = rq
	e = aq
	i = fL
	goto a
aX:
	if base.F64_eq(sn, float64(0)) != 0 {
		goto aY
	}
	if bh&64512 != 56320 {
		goto aY
	}
	fG = -1
	fH = mf
	goto aU
jx:
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(b7+1))))
	bh = rg
	goto aX
jw:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(b7+1))))
	bh = rf
	goto aX
jv:
	b7 = b7 + 4
	goto ju
aY:
	dn = bg + -1
	if base.F64_eq(nn, float64(0)) != 0 {
		goto jP
	}
	if dn < ae {
		S = dn
		goto i
	}
	fA = s + 2 + bg<<1
	fB = dn
jQ:
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(fA))))
	if bh == rh {
		S = fB
		goto i
	}
	fC = fB + -1
	if ae <= fC {
		fA = fA + -2
		fB = fC
		goto jQ
	}
	S = fC
i:
	if S < ae {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = S
	fE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fE {
		d = h
		c = S
		n = o
		k = l
		f = fz
		g = bd
		e = bf
		i = be
		goto a
	}
	sq = *(*float64)(unsafe.Add(a, _consts[59]))
	mi = h
	dp = base.I32_trunc_sat_f64_u(sq) + h<<3 + -8
jR:
	mj = 2147483647
	if uint32(dp) < uint32(mj) {
		goto jS
	}
	mk = mj
jT:
	ml = t + mk
	fF = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 65535 < dq {
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(X+dq<<2))) = fF
aZ:
	mn = mi + -1
	if fE < mn {
		mi = mn
		dp = dp + -8
		goto jR
	}
	d = fE
	c = S
	n = o
	k = l
	f = fz
	g = bd
	e = bf
	i = be
	goto a
jP:
	if !(uint32(bh) < 256) {
		S = ae + -1
		goto i
	}
	if bg+-4 < ae {
		b8 = dn
		goto a0
	}
	bi = bg
jV:
	ri = *(*int32)(unsafe.Add(a, uint32(s+bi)))
	mh = ri ^ bh*16843009
	if (mh^-1)&(mh+-16843009)&-2139062144 != 0 {
		goto jW
	}
	if ae <= bi+-8 {
		bi = bi + -4
		goto jV
	}
	b8 = bi + -5
a0:
	if b8 < ae {
		S = b8
		goto i
	}
	do = b8
jX:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(Z+do))))
	if bh == rj {
		S = do
		goto i
	}
	fD = do + -1
	if ae <= fD {
		do = fD
		goto jX
	}
	S = fD
	goto i
jW:
	b8 = bi + -1
	goto a0
jS:
	mk = dp
	goto jT
jU:
	mm = dq << 2
	if !(131071 < uint32(dq)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mm)+uint32(_consts[62]))) = fF
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(D+mm)+uint32(_consts[63]))) = fF
	goto aZ
jy:
	if l2 <= F {
		aG = F
		goto j
	}
	mq = s + F<<1
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(mq+2))))
	mr = 64512
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(mq)+4)))
	aG = F + base.B2i32(rm&mr == 55296)&base.B2i32(rn&mr == 56320)
	goto j
jz:
	mo = F
	goto jA
jB:
	mp = F
	goto jC
jF:
	mu = dr
	goto jG
jH:
	mw = ds << 2
	if !(131071 < uint32(ds)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mw)+uint32(_consts[62]))) = fK
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(D+mw)+uint32(_consts[63]))) = fK
	goto aV
jI:
	fO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if fO < h {
		goto jY
	}
	dx = h
jZ:
	mM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	mN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	mO = dx + 1
	ru = *(*int32)(unsafe.Add(a, _consts[58]))
	if mO<<3 <= ru {
		goto j0
	}
	mP = b + 208
	fQ = dx << 3
	mQ = fQ + 8
	fR = *(*int32)(unsafe.Add(a, _consts[58]))
	if mQ <= fR {
		goto j1
	}
	if fR != 0 {
		goto j2
	}
	cn = float64(4096)
j3:
	if base.F64_gt(cn, float64(-2.147483649e+09)) == 0 {
		goto a1
	}
	if base.F64_lt(cn, float64(2.147483648e+09)) == 0 {
		goto a1
	}
	mR = base.I32_trunc_sat_f64_s(cn)
j4:
	aH = mR
j5:
	if aH < mQ {
		aH = aH << 1
		goto j5
	}
	if uint32(aH) < 8193 {
		goto j6
	}
	rw = Fn2534(m, aH, 0)
	a = m.M
	b9 = rw
J:
	mT = 2147483647
	if uint32(b9) < uint32(mT) {
		goto j7
	}
	fT = mT
j8:
	np = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(np, float64(0)) != 0 {
		goto a2
	}
	if fQ == 0 {
		goto a2
	}
	mU = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryCopy(m, mU+fT, mU+base.I32_trunc_sat_f64_u(np), fQ)
a2:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	rE = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(fT)
	*(*int32)(unsafe.Add(a, _consts[58])) = aH
j1:
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(mP)+8)) = gu
	*(*int64)(unsafe.Add(a, uint32(mP))) = gu
j0:
	su = *(*float64)(unsafe.Add(a, _consts[59]))
	mV = dx<<3 + base.I32_trunc_sat_f64_u(su)
	mW = 2147483647
	if uint32(mV) < uint32(mW) {
		goto j9
	}
	mX = mW
ka:
	mY = t + mX
	*(*int32)(unsafe.Add(a, uint32(mY))) = mM + 131072
	mZ = D + mM<<2
	rF = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY)+4)) = rF
	*(*int32)(unsafe.Add(a, uint32(mZ))) = mN
	rG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = mO
	c = mN
	n = o
	k = l
	f = rG
	g = bd
	e = aq
	i = be
	goto a
jJ:
	rt = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if aq != 0 {
		bd = rt
		be = fL
		bf = aq
		goto aR
	}
	dz = -1
	goto w
jM:
	mB = dt
	goto jN
jO:
	mD = du << 2
	if !(131071 < uint32(du)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mD)+uint32(_consts[62]))) = fN
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(D+mD)+uint32(_consts[63]))) = fN
	goto aW
jY:
	st = *(*float64)(unsafe.Add(a, _consts[59]))
	mG = h
	dv = base.I32_trunc_sat_f64_u(st) + h<<3 + -8
kb:
	mH = 2147483647
	if uint32(dv) < uint32(mH) {
		goto kc
	}
	mI = mH
kd:
	mJ = t + mI
	fP = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 65535 < dw {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(X+dw<<2))) = fP
a3:
	mL = mG + -1
	if fO < mL {
		mG = mL
		dv = dv + -8
		goto kb
	}
	dx = fO
	goto jZ
kc:
	mI = dv
	goto kd
ke:
	mK = dw << 2
	if !(131071 < uint32(dw)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mK)+uint32(_consts[62]))) = fP
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(D+mK)+uint32(_consts[63]))) = fP
	goto a3
a1:
	rv = Fn2521(m, cn)
	a = m.M
	mR = rv
	goto j4
j2:
	cn = base.F64_convert_i32_s(fR)
	goto j3
j6:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH+7)>>3))+uint32(_consts[61]))))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(mS<<1)+uint32(_consts[10]))))
	fS = mS * 12
	bk = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[11])))
	rx = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[12])))
	if uint32(rx) <= uint32(bk) {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[11]))) = bk + dy
	ry = 0
	rz = *(*int32)(unsafe.Add(a, _consts[13]))
	rA = 254
	*(*uint8)(unsafe.Add(a, uint32(rz+int32(uint32(bk)>>4)))) = uint8(rA)
	if dy == ry {
		b9 = bk
		goto J
	}
	rB = 0
	rC = *(*int32)(unsafe.Add(a, _consts[14]))
	base.MemoryFill(m, rC+bk, rB, dy)
	b9 = bk
	goto J
kf:
	rD = Fn2534(m, dy, 0)
	a = m.M
	b9 = rD
	goto J
j7:
	fT = b9
	goto j8
j9:
	mX = mV
	goto ka
}
func Fn1681(m *base.Module) {
	return
}
func Fn1702(m *base.Module, l0 int32) {
	return
}

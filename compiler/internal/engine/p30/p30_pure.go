package p30

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p29"
	"unsafe"
)

func Fn3775(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dF, b, dG, dH, aW, c, e, dI, f, ad, dJ, aX, aY, aZ, dK, dL int32
	var dM, a0, g, dN, h, ae, dO, a1, a2, a3, dP, dQ, dR, a4, i, dS int32
	var j, af, dT, a5, a6, a7, dU, dV, dW, a8, k, dX, l, ag, dY, a9 int32
	var ba, bb, dZ, d0, d1, d2, bc, n, d3, o, ah, d4, bd, be, bf, d5 int32
	var d6, d7, bg, p, d8, q, ai, d9, bh, bi, bj, ea, eb, bk, r, ec int32
	var s, aj, ed, bl, bm, bn, ee, ef, bo, t, eg, u, ak, eh, bp, bq int32
	var br, ei, ej, bs, v, ek, w, al, el, bt, bu, bv, em, en, bw, x int32
	var eo, y, am, ep, bx, by, bz, eq, er, es, et, bA, z, eu, A, an int32
	var ev, bB, bC, bD, ew, ex, ey, ez, bE, ao, eA, eB, bF, B, eC, C int32
	var ap, eD, bG, bH, bI, eE, bJ, eF, eG, eH, bK, D, eI, E, aq, eJ int32
	var bL, bM, bN, eK, eL, bO, F, eM, G, ar, eN, bP, bQ, bR, eO, eP int32
	var eQ, bS, H, eR, I, as, eS, bT, bU, bV, eT, eU, eV, eW, eX, eY int32
	var bW, J, eZ, K, at, e0, bX, bY, bZ, e1, e2, b0, L, e3, N, au int32
	var e4, b1, b2, b3, e5, e6, b4, O, e7, P, av, e8, b5, b6, b7, e9 int32
	var fa, fb, b8, Q, fc, R, aw, fd, b9, ca, cb, fe, ff, fg, fh, fi int32
	var fj, cc, S, fk, T, ax, fl, cd, ce, cf, fm, fn, fo, fp, fq, cg int32
	var U, fr, V, ay, fs, ch, ci, cj, ft, fu, fv, ck, W, fw, X, az int32
	var fx, cl, cm, cn, fy, fz, fA, fB, fC, co, Y, fD, Z, aA, fE, cp int32
	var cq, cr, fF, fG, fH, fI, cs, aa, fJ, ab, aB, fK, ct, cu, cv, fL int32
	var fM, fN int32
	var d, fO, fP, fQ, fR, fS, fT, fU, fV, cw, fW, fX, fY, fZ, f0, f1 int64
	var f2, f3, f4, cx, cy, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, cz int64
	var cA, cB, cC, gf, gg, cD, gh, gi, gj, gk, gl, gm, cE, cF, cG, cH int64
	var cI, gn, gp, gq, gr, cJ, gs, gt, gu, gv, gw, gx, cK, cL, cM, cN int64
	var gy, gz, gA, gB, gC, gD, cO, cP, gE, gF, gG, gH, gI, gJ, cQ, cR int64
	var cS, cT, gK, gL, gM, gN, gO, gP, gQ, gR, aC, aD, gS, gT, gU, gV int64
	var gW, gX, gY, gZ, g0, g1, g2, g3, cU, cV, cW, cX, g4, g5, g6, g7 int64
	var g8, g9, ha, hb, aE, aF, hc, hd, he, hf, hg, hh, hi, hj, hk, hl int64
	var hm, hn, ho, hp, aG, aH, cY, ac, cZ, hq, hr, hs, ht, c0, c1, hu int64
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, c2, c3, c4 int64
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, aI, aJ, c5 int64
	var c6, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, aK, aL, c7, c8, h5 int64
	var h6, c9, h7, h8, h9, ia, ib, ic, id, ie, aM, aN, ig, ih, ii, ij int64
	var ik, il, im, in, da, db, io, ip, dc, iq, ir, is, it, iu, iv, aO int64
	var aP, iw, ix, iy, iz, iA, iB, dd, de, iC, iD, iE, iF, df, dg, iG int64
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, dh, di, iU int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, aQ int64
	var aR, dj, dk, ja, jb, jc, jd, je, jf, jg, jh, dl, dm, ji, jj, jk int64
	var jl, jm, jn, jo, jp, aS, aT, dn, do, jq, jr, js, jt, ju, jv, jw int64
	var jx, jy, jz, jA, jB, jC, jD, aU, aV, jE, jF, jG, jH, jI, jJ, jK int64
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, dp, dq, jW, jX, jY int64
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, dr, ds, dt, du, j8, j9, ka int64
	var kb int64
	var kc, kd, ke, kf, kg, kh, dv, dw, ki, kj, dx, dy, kk, kl, km, kn float64
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, dz, dA, kz, kA, kB float64
	var kC, kD, kE, kF, dB, dC, kG, kH, dD, dE, kI, kJ, kK, kL, kM, kN float64
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ float64
	dF = m.G0
	b = dF - 4576
	m.G0 = b
	if 33030144 <= uint32(b+2528) {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dG-(b+2528)) < 131073 {
		goto d
	}
	Fn8678(m, b+2528)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
d:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fP
	aW = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	kc = *(*float64)(unsafe.Add(a, uint32(l2)))
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fQ == 7 {
		goto L
	}
	e = aW
M:
	if e == 0 {
		f = aW
		goto N
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = dI
N:
	if f == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(ad)>>16) != f {
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	aX = c + dJ
	aY = ad & 65535
	aZ = aY << 3
	fR = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fR
	kd = *(*float64)(unsafe.Add(a, uint32(aX+aZ+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kd
O:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fV
	dL = Fn10115(m, 294432)
	a = m.M
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cw
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(dL)
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fY
	Fn9870(m, b+2208, b+1904, b+1888, b+1872)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	a0 = 0
	ke = *(*float64)(unsafe.Add(a, uint32(l2)))
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f1 == 7 {
		goto P
	}
	g = a0
Q:
	if g == 0 {
		h = a0
		goto R
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = dN
R:
	if h == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(ae)>>16) != h {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	a1 = c + dO
	a2 = ae & 65535
	a3 = a2 << 3
	f2 = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = f2
	kf = *(*float64)(unsafe.Add(a, uint32(a1+a3+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kf
S:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cx
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = f6
	Fn9881(m, b+2464, b+1840, b+1824)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f8
	Fn9907(m, b+2208, b+1808)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ga
	a4 = 0
	kg = *(*float64)(unsafe.Add(a, uint32(l2)))
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gb == 7 {
		goto T
	}
	i = a4
U:
	if i == 0 {
		j = a4
		goto V
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = dS
V:
	if j == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(af)>>16) != j {
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	a5 = c + dT
	a6 = af & 65535
	a7 = a6 << 3
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gc
	kh = *(*float64)(unsafe.Add(a, uint32(a5+a7+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kh
W:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cA
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cB
	cC = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cz
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gf
	Fn9870(m, b+2192, b+1776, b+1760, b+1744)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(cD+-1) {
		goto X
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto h
	}
i:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jR
	co = 0
	kW = *(*float64)(unsafe.Add(a, uint32(l2)))
	jS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jS == 7 {
		goto Y
	}
	Y = co
Z:
	if Y == 0 {
		Z = co
		goto aa
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = fD
aa:
	if Z == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[5])))
	if int32(uint32(aA)>>16) != Z {
		goto j
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	cp = c + fE
	cq = aA & 65535
	cr = cq << 3
	jT = int64(*(*uint8)(unsafe.Add(a, uint32(cp+cq+cr&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jT
	kX = *(*float64)(unsafe.Add(a, uint32(cp+cr+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kX
ab:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dp
	jW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jX
	Fn9881(m, b+2384, b+128, b+112)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	if fH == 0 {
		goto ac
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j1
	Fn9166(m, b+2208, b+96, 133880, b+80, 3395976, 1)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = j3
b:
	cs = 0
	kY = *(*float64)(unsafe.Add(a, uint32(l2)))
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j4 == 7 {
		goto ad
	}
	aa = cs
ae:
	if aa == 0 {
		ab = cs
		goto af
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = fJ
af:
	if ab == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[6])))
	if int32(uint32(aB)>>16) != ab {
		goto k
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	ct = c + fK
	cu = aB & 65535
	cv = cu << 3
	j5 = int64(*(*uint8)(unsafe.Add(a, uint32(ct+cu+cv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = j5
	kZ = *(*float64)(unsafe.Add(a, uint32(ct+cv+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kZ
l:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ds
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dt
	du = 4681653990616727552
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dr
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kb
	*(*int64)(unsafe.Add(a, uint32(b))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j8
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	fM = m.ExcPending
	if fM == 0 {
		m.G0 = b + 4576
		return
	}
a:
	return
L:
	e = base.I32_trunc_sat_f64_u(kc)
	goto M
e:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fT
	Fn9162(m, b+2208, b+1920, 266632, 3393312)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto O
P:
	g = base.I32_trunc_sat_f64_u(ke)
	goto Q
f:
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f4
	Fn9162(m, b+2208, b+1856, 244960, 3393384)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto S
T:
	i = base.I32_trunc_sat_f64_u(kg)
	goto U
g:
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ge
	Fn9162(m, b+2208, b+1792, 245184, 3393456)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto W
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a8 = 0
	ki = *(*float64)(unsafe.Add(a, uint32(l2)))
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gj == 7 {
		goto ag
	}
	k = a8
ah:
	if k == 0 {
		l = a8
		goto ai
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = dX
ai:
	if l == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(ag)>>16) != l {
		goto m
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	a9 = c + dY
	ba = ag & 65535
	bb = ba << 3
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gk
	kj = *(*float64)(unsafe.Add(a, uint32(a9+bb+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kj
aj:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cE
	Fn10157(m, b+2432, b+1696, 262944, 3393600)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cG
	cH = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cH
	cI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cI
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gq
	Fn9906(m, b+2160, b+1680, b+1664)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(cJ+-1) {
		goto ak
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto n
	}
o:
	bK = 0
	kC = *(*float64)(unsafe.Add(a, uint32(l2)))
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hR == 7 {
		goto al
	}
	D = bK
am:
	if D == 0 {
		E = bK
		goto an
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = eI
an:
	if E == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[8])))
	if int32(uint32(aq)>>16) != E {
		goto p
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bL = c + eJ
	bM = aq & 65535
	bN = bM << 3
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hS
	kD = *(*float64)(unsafe.Add(a, uint32(bL+bN+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kD
ao:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aI
	c5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c5
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aJ
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hV
	Fn9870(m, b+2208, b+976, b+960, b+944)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hY
ap:
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = h0
	bO = 0
	kE = *(*float64)(unsafe.Add(a, uint32(l2)))
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h1 == 7 {
		goto aq
	}
	F = bO
ar:
	if F == 0 {
		G = bO
		goto as
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = eM
as:
	if G == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+3394680+G<<2&28)))
	if int32(uint32(ar)>>16) != G {
		goto q
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bP = c + eN
	bQ = ar & 65535
	bR = bQ << 3
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(bP+bQ+bR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h2
	kF = *(*float64)(unsafe.Add(a, uint32(bP+bR+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kF
at:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aK
	c7 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c7
	c8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aK
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h5
	Fn9870(m, b+2048, b+912, b+896, b+880)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(c9+-1) {
		goto au
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto r
	}
s:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jz
	ck = 0
	kU = *(*float64)(unsafe.Add(a, uint32(l2)))
	jA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jA == 7 {
		goto av
	}
	W = ck
aw:
	if W == 0 {
		X = ck
		goto ax
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = fw
ax:
	if X == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[9])))
	if int32(uint32(az)>>16) != X {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	cl = c + fx
	cm = az & 65535
	cn = cm << 3
	jB = int64(*(*uint8)(unsafe.Add(a, uint32(cl+cm+cn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jB
	kV = *(*float64)(unsafe.Add(a, uint32(cl+cn+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kV
ay:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	jE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jJ
	Fn9876(m, b+2336, b+240, b+224, b+208, b+192)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	if fA == 0 {
		goto az
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jN
	Fn9166(m, b+2208, b+176, 133880, b+160, 3395832, 1)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = jP
	goto b
X:
	if cD == 0 {
		goto i
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gi
	dW = Fn10003(m, b+1728)
	a = m.M
	if dW == 0 {
		goto i
	}
	goto h
ag:
	k = base.I32_trunc_sat_f64_u(ki)
	goto ah
m:
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gm
	Fn9162(m, b+2208, b+1712, 245536, 3393528)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aj
n:
	bc = 0
	kk = *(*float64)(unsafe.Add(a, uint32(l2)))
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gu == 7 {
		goto aA
	}
	n = bc
aB:
	if n == 0 {
		o = bc
		goto aC
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = d3
aC:
	if o == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[10])))
	if int32(uint32(ah)>>16) != o {
		goto u
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	bd = c + d4
	be = ah & 65535
	bf = be << 3
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gv
	kl = *(*float64)(unsafe.Add(a, uint32(bd+bf+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kl
aD:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cK
	Fn10157(m, b+2208, b+1616, 262944, 3393744)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cM
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gz
	Fn9907(m, b+2208, b+1600)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bg = 0
	km = *(*float64)(unsafe.Add(a, uint32(l2)))
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gA == 7 {
		goto aE
	}
	p = bg
aF:
	if p == 0 {
		q = bg
		goto aG
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = d8
aG:
	if q == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[11])))
	if int32(uint32(ai)>>16) != q {
		goto v
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bh = c + d9
	bi = ai & 65535
	bj = bi << 3
	gB = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gB
	kn = *(*float64)(unsafe.Add(a, uint32(bh+bj+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kn
aH:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cO
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gF
	Fn9881(m, b+2416, b+1568, b+1552)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bk = 0
	ko = *(*float64)(unsafe.Add(a, uint32(l2)))
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gG == 7 {
		goto aI
	}
	r = bk
aJ:
	if r == 0 {
		s = bk
		goto aK
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ec
aK:
	if s == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[12])))
	if int32(uint32(aj)>>16) != s {
		goto w
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bl = c + ed
	bm = aj & 65535
	bn = bm << 3
	gH = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gH
	kp = *(*float64)(unsafe.Add(a, uint32(bl+bn+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kp
aL:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cR
	cS = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cS
	cT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cQ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gK
	Fn9870(m, b+2208, b+1520, b+1504, b+1488)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gN
	bo = 0
	kq = *(*float64)(unsafe.Add(a, uint32(l2)))
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gO == 7 {
		goto aM
	}
	t = bo
aN:
	if t == 0 {
		u = bo
		goto aO
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = eg
aO:
	if u == 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[13])))
	if int32(uint32(ak)>>16) != u {
		goto x
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bp = c + eh
	bq = ak & 65535
	br = bq << 3
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gP
	kr = *(*float64)(unsafe.Add(a, uint32(bp+br+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kr
aP:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aC
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gX
	Fn9876(m, b+2208, b+1456, b+1440, b+1424, b+1408)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gZ
	bs = 0
	ks = *(*float64)(unsafe.Add(a, uint32(l2)))
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g0 == 7 {
		goto aQ
	}
	v = bs
aR:
	if v == 0 {
		w = bs
		goto aS
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = ek
aS:
	if w == 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[14])))
	if int32(uint32(al)>>16) != w {
		goto y
	}
	el = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	bt = c + el
	bu = al & 65535
	bv = bu << 3
	g1 = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g1
	kt = *(*float64)(unsafe.Add(a, uint32(bt+bv+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kt
aT:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cU
	Fn10157(m, b+2208, b+1376, 262944, 3394104)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cW
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = g7
	bw = 0
	ku = *(*float64)(unsafe.Add(a, uint32(l2)))
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g8 == 7 {
		goto aU
	}
	x = bw
aV:
	if x == 0 {
		y = bw
		goto aW
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = eo
aW:
	if y == 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[15])))
	if int32(uint32(am)>>16) != y {
		goto z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bx = c + ep
	by = am & 65535
	bz = by << 3
	g9 = int64(*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g9
	kv = *(*float64)(unsafe.Add(a, uint32(bx+bz+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kv
aX:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aE
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hh
	Fn9876(m, b+2336, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	if es == 0 {
		goto aY
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hl
	Fn9166(m, b+2320, b+1280, 133880, b+1264, 3394248, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bA = 0
	kw = *(*float64)(unsafe.Add(a, uint32(l2)))
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hm == 7 {
		goto aZ
	}
	z = bA
a0:
	if z == 0 {
		A = bA
		goto a1
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = eu
a1:
	if A == 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[16])))
	if int32(uint32(an)>>16) != A {
		goto A
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bB = c + ev
	bC = an & 65535
	bD = bC << 3
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hn
	kx = *(*float64)(unsafe.Add(a, uint32(bB+bD+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kx
a2:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aG
	cY = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cY
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ac
	cZ = 4688803015220527104
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aH
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hq
	Fn9876(m, b+2112, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if ey != 2 {
		goto b
	}
	ky = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	if base.I32_trunc_sat_f64_u(ky) != 0 {
		goto b
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ht
	Fn10157(m, b+2352, b+1168, 133880, 3394392)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if c1 != 1 {
		goto a3
	}
	if c0 != 1 {
		goto c
	}
	if base.F64_ne(dz, dA) != 0 {
		goto c
	}
	goto b
ak:
	if cJ == 0 {
		goto o
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gt
	d2 = Fn10003(m, b+1648)
	a = m.M
	if d2 == 0 {
		goto o
	}
	goto n
aA:
	n = base.I32_trunc_sat_f64_u(kk)
	goto aB
u:
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gx
	Fn9162(m, b+2208, b+1632, 245536, 3393672)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto aD
aE:
	p = base.I32_trunc_sat_f64_u(km)
	goto aF
v:
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gD
	Fn9162(m, b+2208, b+1584, 277096, 3393816)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto aH
aI:
	r = base.I32_trunc_sat_f64_u(ko)
	goto aJ
w:
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gJ
	Fn9162(m, b+2208, b+1536, 268080, 3393888)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto aL
aM:
	t = base.I32_trunc_sat_f64_u(kq)
	goto aN
x:
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gR
	Fn9162(m, b+2208, b+1472, 291896, 3393960)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto aP
aQ:
	v = base.I32_trunc_sat_f64_u(ks)
	goto aR
y:
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g3
	Fn9162(m, b+2208, b+1392, 245536, 3394032)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto aT
aU:
	x = base.I32_trunc_sat_f64_u(ku)
	goto aV
z:
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hb
	Fn9162(m, b+2208, b+1360, 294464, 3394176)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto aX
aY:
	Fn10017(m, 42, 96824)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	z = base.I32_trunc_sat_f64_u(kw)
	goto a0
A:
	ho = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hp
	Fn9162(m, b+2208, b+1248, 244760, 3394320)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto a2
c:
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hD
	bF = 0
	kz = *(*float64)(unsafe.Add(a, uint32(l2)))
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hE == 7 {
		goto a4
	}
	B = bF
a5:
	if B == 0 {
		C = bF
		goto a6
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = eC
a6:
	if C == 0 {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[17])))
	if int32(uint32(ap)>>16) != C {
		goto B
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bG = c + eD
	bH = ap & 65535
	bI = bH << 3
	hF = int64(*(*uint8)(unsafe.Add(a, uint32(bG+bH+bI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hF
	kA = *(*float64)(unsafe.Add(a, uint32(bG+bI+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kA
a7:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c3
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(l1)
	bJ = c + l1
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(bJ)+144)))
	kB = *(*float64)(unsafe.Add(a, uint32(bJ)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c4
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hI
	Fn10157(m, b+2272, b+1072, 234408, 3394536)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hL
	Fn9876(m, b+2208, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto b
a3:
	bE = base.I32_wrap_i64(c0)
	ao = base.I32_wrap_i64(c1)
	if ao&-129 != 67 {
		goto a8
	}
	if bE&-129 == 67 {
		goto a9
	}
a8:
	if ao != bE {
		goto c
	}
	if ao != 4 {
		goto ba
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hx
	eA = Fn10146(m, b+1152, b+1136)
	a = m.M
	if eA != 0 {
		goto c
	}
	goto b
a9:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hB
	eB = Fn10130(m, b+1120, b+1104)
	a = m.M
	if eB != 0 {
		goto b
	}
	goto c
ba:
	if base.I32_trunc_sat_f64_u(dz) != base.I32_trunc_sat_f64_u(dA) {
		goto c
	}
	goto b
a4:
	B = base.I32_trunc_sat_f64_u(kz)
	goto a5
B:
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hH
	Fn9162(m, b+2208, b+1088, 245448, 3394464)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto a7
al:
	D = base.I32_trunc_sat_f64_u(kC)
	goto am
p:
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hU
	Fn9162(m, b+2208, b+992, 269720, 3394608)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto ao
bb:
	Fn10017(m, 42, 96824)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	F = base.I32_trunc_sat_f64_u(kE)
	goto ar
q:
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h4
	Fn9162(m, b+2208, b+928, 264544, 3394680)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto at
r:
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ia
	bS = 0
	kG = *(*float64)(unsafe.Add(a, uint32(l2)))
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ib == 7 {
		goto bc
	}
	H = bS
bd:
	if H == 0 {
		I = bS
		goto be
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = eR
be:
	if I == 0 {
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+3394752+I<<2&28)))
	if int32(uint32(as)>>16) != I {
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bT = c + eS
	bU = as & 65535
	bV = bU << 3
	ic = int64(*(*uint8)(unsafe.Add(a, uint32(bT+bU+bV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ic
	kH = *(*float64)(unsafe.Add(a, uint32(bT+bV+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kH
bf:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aM
	ig = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ij
	Fn9870(m, b+2256, b+832, b+816, b+800)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if eV == 0 {
		goto bg
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = in
	Fn9166(m, b+2352, b+784, 111656, b+768, 3394824, 1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	da = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = da
	db = 4639129828656676864
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = db
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = da
	Fn9906(m, b+2016, b+752, b+736)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(dc+-1) {
		goto bh
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	dE = float64(0)
	if base.F64_gt(dD, dE)|base.F64_lt(dD, dE) == 1 {
		goto D
	}
E:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i5
	cc = 0
	kQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i6 == 7 {
		goto bi
	}
	S = cc
bj:
	if S == 0 {
		T = cc
		goto bk
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = fk
bk:
	if T == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+3395472+T<<2&28)))
	if int32(uint32(ax)>>16) != T {
		goto F
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	cd = c + fl
	ce = ax & 65535
	cf = ce << 3
	i7 = int64(*(*uint8)(unsafe.Add(a, uint32(cd+ce+cf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i7
	kR = *(*float64)(unsafe.Add(a, uint32(cd+cf+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kR
bl:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aQ
	dj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dj
	dk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	ja = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ja
	Fn9870(m, b+2288, b+448, b+432, b+416)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if fo == 0 {
		goto bb
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jf
	Fn9166(m, b+2208, b+400, 111688, b+384, 3395544, 1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jh
bm:
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dl
	dm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dm
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dm
	Fn9166(m, b+2208, b+368, 130528, b+352, 3395616, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jl
	cg = 0
	kS = *(*float64)(unsafe.Add(a, uint32(l2)))
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jm == 7 {
		goto bn
	}
	U = cg
bo:
	if U == 0 {
		V = cg
		goto bp
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = fr
bp:
	if V == 0 {
		goto G
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+3395688+V<<2&28)))
	if int32(uint32(ay)>>16) != V {
		goto G
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	ch = c + fs
	ci = ay & 65535
	cj = ci << 3
	jn = int64(*(*uint8)(unsafe.Add(a, uint32(ch+ci+cj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jn
	kT = *(*float64)(unsafe.Add(a, uint32(ch+cj+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kT
bq:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aS
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dn
	do = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dn
	js = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jt
	Fn9876(m, b+2208, b+320, b+304, b+288, b+272)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jv
	goto ap
au:
	if c9 == 0 {
		goto s
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h8
	eQ = Fn10003(m, b+864)
	a = m.M
	if eQ == 0 {
		goto s
	}
	goto r
bc:
	H = base.I32_trunc_sat_f64_u(kG)
	goto bd
C:
	id = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ie
	Fn9162(m, b+2208, b+848, 269176, 3394752)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto bf
br:
	Fn10017(m, 42, 96824)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn10017(m, 42, 96824)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bW = 0
	kI = *(*float64)(unsafe.Add(a, uint32(l2)))
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if is == 7 {
		goto bs
	}
	J = bW
bt:
	if J == 0 {
		K = bW
		goto bu
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = eZ
bu:
	if K == 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+3394896+K<<2&28)))
	if int32(uint32(at)>>16) != K {
		goto H
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bX = c + e0
	bY = at & 65535
	bZ = bY << 3
	it = int64(*(*uint8)(unsafe.Add(a, uint32(bX+bY+bZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = it
	kJ = *(*float64)(unsafe.Add(a, uint32(bX+bZ+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kJ
bv:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aO
	Fn10157(m, b+2320, b+688, 245384, 3394968)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ix
	b0 = 0
	kK = *(*float64)(unsafe.Add(a, uint32(l2)))
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iy == 7 {
		goto bw
	}
	L = b0
bx:
	if L == 0 {
		N = b0
		goto by
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = e3
by:
	if N == 0 {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+3395040+N<<2&28)))
	if int32(uint32(au)>>16) != N {
		goto I
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	b1 = c + e4
	b2 = au & 65535
	b3 = b2 << 3
	iz = int64(*(*uint8)(unsafe.Add(a, uint32(b1+b2+b3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iz
	kL = *(*float64)(unsafe.Add(a, uint32(b1+b3+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kL
bz:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dd
	Fn10157(m, b+2272, b+656, 3152, 3395112)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	b4 = 0
	kM = *(*float64)(unsafe.Add(a, uint32(l2)))
	iC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iC == 7 {
		goto bA
	}
	O = b4
bB:
	if O == 0 {
		P = b4
		goto bC
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = e7
bC:
	if P == 0 {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+3395184+P<<2&28)))
	if int32(uint32(av)>>16) != P {
		goto J
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	b5 = c + e8
	b6 = av & 65535
	b7 = b6 << 3
	iD = int64(*(*uint8)(unsafe.Add(a, uint32(b5+b6+b7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iD
	kN = *(*float64)(unsafe.Add(a, uint32(b5+b7+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kN
bD:
	df = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = df
	Fn10157(m, b+2224, b+624, 262944, 3395256)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iN
	Fn9876(m, b+2208, b+608, b+592, b+576, b+560)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iP
	b8 = 0
	kO = *(*float64)(unsafe.Add(a, uint32(l2)))
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iQ == 7 {
		goto bE
	}
	Q = b8
bF:
	if Q == 0 {
		R = b8
		goto bG
	}
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = fc
bG:
	if R == 0 {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+3395328+R<<2&28)))
	if int32(uint32(aw)>>16) != R {
		goto K
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	b9 = c + fd
	ca = aw & 65535
	cb = ca << 3
	iR = int64(*(*uint8)(unsafe.Add(a, uint32(b9+ca+cb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iR
	kP = *(*float64)(unsafe.Add(a, uint32(b9+cb+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kP
bH:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dh
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iV
	Fn9881(m, b+2208, b+528, b+512)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = iX
	fg = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if fg == 0 {
		goto br
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i1
	Fn9166(m, b+2304, b+496, 111688, b+480, 3395400, 1)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto bm
bh:
	if dc == 0 {
		goto E
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ir
	eY = Fn10003(m, b+720)
	a = m.M
	if eY == 0 {
		goto E
	}
	goto D
bs:
	J = base.I32_trunc_sat_f64_u(kI)
	goto bt
H:
	iu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iv
	Fn9162(m, b+2208, b+704, 245368, 3394896)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto bv
bw:
	L = base.I32_trunc_sat_f64_u(kK)
	goto bx
I:
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iB
	Fn9162(m, b+2208, b+672, 245536, 3395040)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto bz
bA:
	O = base.I32_trunc_sat_f64_u(kM)
	goto bB
J:
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iF
	Fn9162(m, b+2208, b+640, 245536, 3395184)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto bD
bE:
	Q = base.I32_trunc_sat_f64_u(kO)
	goto bF
K:
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iT
	Fn9162(m, b+2208, b+544, 244736, 3395328)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto bH
bi:
	S = base.I32_trunc_sat_f64_u(kQ)
	goto bj
F:
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i9
	Fn9162(m, b+2208, b+464, 269720, 3395472)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto bl
bn:
	U = base.I32_trunc_sat_f64_u(kS)
	goto bo
G:
	jo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jp
	Fn9162(m, b+2208, b+336, 245008, 3395688)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto bq
av:
	W = base.I32_trunc_sat_f64_u(kU)
	goto aw
t:
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jD
	Fn9162(m, b+2208, b+256, 294464, 3395760)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto ay
az:
	Fn10017(m, 42, 96824)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Y = base.I32_trunc_sat_f64_u(kW)
	goto Z
j:
	jU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jV
	Fn9162(m, b+2208, b+144, 290696, 3395904)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto ab
ad:
	aa = base.I32_trunc_sat_f64_u(kY)
	goto ae
k:
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j7
	Fn9162(m, b+2208, b+64, 245008, 3396048)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var kL, b, kM, kN, kO, kP, j, c, f, kQ, kR, kS, a8, kT, kU, a9 int32
	var ba, kV, kW, kX, bb, bc, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, bd, be, lf, lg, lh, li, lj, lk, ll int32
	var bf, lm, ln, bg, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int32
	var lA, lB, lC, lD, lE, Q, r, lF, lG, lH, bh, lI, lJ, lK, lL, bi int32
	var lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, bj, h, lW, bk, lX, lY int32
	var lZ, l4, l5, l6, l7, bl, l8, l9, ma, mb, mc, md, me, mf, mg, mh int32
	var mi, bm, g, mj, bn, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu int32
	var mv, mw, mx, my, mz, mA, mB, mC, bo, mD, mE, mF, mG, bp, k, mH int32
	var bq, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW int32
	var mX, mY, br, mZ, bs, m0, bt, bu, m1, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, ap int32
	var no, bv, np, bw, bx, nq, nr, ns, nt, nu, nv, nw, by, nx, bz, l int32
	var ny, bA, nz, nA, nB, nC, nD, nE, bB, J, nF, bC, nG, nH, bD, aq int32
	var nI, bE, nJ, nK, bF, n, nL, bG, nM, nN, nO, nP, bH, bI, nQ, nR int32
	var nS, bJ, nT, bK, bL, nU, nV, bM, nW, nX, bN, nY, bO, bP, nZ, n0 int32
	var n1, n2, bQ, n3, bR, bS, n4, n5, n6, bT, n7, bU, n8, bV, n9, bW int32
	var bX, oa, ob, oc, bY, od, bZ, oe, b0, of, b1, b2, og, oh, oi, b3 int32
	var oj, b4, ok, b5, ol, b6, b7, om, on, b8, b9, oo, ca, cb, cc, op int32
	var cd, oq, ce, cf, or, os, ot, cg, ch, ci, ou, cj, ck, cl, ov, cm int32
	var ow, cn, co, ox, oy, oz, cp, cq, cr, oA, cs, ct, cu, oB, cv, oC int32
	var cw, cx, oD, oE, oF, oG, cy, cz, cA, oH, cB, cC, cD, oI, cE, oJ int32
	var cF, cG, oK, oL, oM, oN, cH, cI, cJ, oO, cK, cL, cM, oP, cN, oQ int32
	var cO, cP, oR, oS, oT, oU, cQ, cR, cS, oV, cT, cU, cV, oW, cW, oX int32
	var cX, cY, oY, oZ, o0, cZ, o1, c0, c1, o2, o3, c2, o4, c3, c4, o5 int32
	var o6, o7, o8, o9, c5, pa, c6, pb, c7, c8, pc, pd, pe, pf, pg, c9 int32
	var ph, da, pi, db, dc, pj, pk, pl, pm, pn, po, dd, pp, de, pq, df int32
	var dg, pr, ps, pt, dh, pu, pv, di, pw, dj, px, dk, dl, py, pz, pA int32
	var pB, pC, dm, pD, dn, do, pE, pF, pG, dp, pH, pI, dq, pJ, dr, pK int32
	var ds, dt, pL, pM, pN, pO, pP, pQ, du, o, pR, dv, pS, pT, pU, pV int32
	var pW, pX, pY, pZ, p0, p1, p2, p3, dw, p4, p5, p6, p7, p8, p9, qa int32
	var qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq int32
	var qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG int32
	var dx, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, dy, p, qS, dz int32
	var qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, ar, q6, q7 int32
	var q8, q9, ra, dA, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm int32
	var rn, ro, rp, rq, rr, as, i, rs, rt, dB, at, ru, rv, rw, rx, ry int32
	var dC, dD, au, rz, rA, rB, dE, rC, K, R, rD, rE, rF, dF, rG, rH int32
	var S, rI, rJ, L, dG, rK, rL, dH, dI, s, dJ, dK, av, rM, rN, rO int32
	var rP, rQ, rR, rS, rT, rU, rV, aw, N, rW, rX, dL, rY, dM, dN, rZ int32
	var r0, r1, r2, r3, r4, r5, r6, dO, r7, dP, r8, dQ, dR, r9, sa, e int32
	var sb, sc, sd, se int32
	var d, sf, sg, dS, dT, dU, sh, dV, si, sj, dW, sk, sl, dX, sm, sn int64
	var dY, so, sp, sq, sr, dZ, d0, ss, st, su, sv, sw, sx, T, d1, sy int64
	var sz, d2, d3, sA, sB, d4, sC, sD, sE, sF, d5, d6, sG, sH, d7, d8 int64
	var sI, sJ, sK, sL, d9, ea, sM, sN, eb, sO, sP, sQ, ec, ed, ee, sR int64
	var sS, ef, sT, sU, sV, sW, eg, eh, sX, sY, sZ, s0, s1, s2, U, ei int64
	var s3, s4, ej, s5, s6, s7, s8, ek, el, s9, ta, tb, tc, td, te, V int64
	var W, tf, tg, th, ti, em, en, tj, tk, tl, tm, tn, to, X, ax, eo int64
	var tp, tq, ep, tr, ts, eq, er, tt, tu, es, et, tv, tw, eu, ev, tx int64
	var ty, ew, ex, tz, tA, ey, tB, ez, tC, tD, eA, tE, tF, tG, tH, tI int64
	var tJ, eB, tK, eC, tL, eD, eE, tM, tN, eF, eG, Y, tO, tP, eH, tQ int64
	var tR, tS, tT, eI, tU, tV, tW, eJ, eK, tX, tY, eL, eM, tZ, t0, t1 int64
	var t2, eN, eO, t3, t4, t5, eP, t6, t7, t8, t9, ua, ub, uc, ud, ue int64
	var uf, ug, uh, ui, eQ, uj, eR, uk, eS, eT, ul, um, eU, eV, Z, un int64
	var uo, eW, up, uq, ur, us, eX, ut, uu, uv, eY, eZ, uw, ux, e0, e1 int64
	var uy, uz, uA, uB, e2, e3, uC, uD, uE, uF, uG, uH, uI, uJ, e4, uK int64
	var uL, uM, uN, uO, uP, uQ, e5, uR, uS, e6, uT, uU, uV, uW, e7, e8 int64
	var uX, uY, uZ, u0, u1, u2, aa, u3, u4, u5, u6, u7, u8, e9, u9, va int64
	var vb, fa, fb, vc, vd, fc, ve, fd, fe, vf, vg, vh, vi, vj, vk, ay int64
	var vl, ff, fg, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, fh int64
	var fi, fj, fk, fl, fm, vy, vz, vA, vB, fn, fo, vC, vD, fp, vE, vF int64
	var vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, fq, fr, vT int64
	var vU, vV, vW, vX, vY, ab, vZ, v0, v1, v2, v3, v4, fs, v5, v6, v7 int64
	var ft, fu, v8, v9, fv, wa, fw, fx, wb, wc, wd, we, wf, wg, az, wh int64
	var fy, fz, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, fA, fB int64
	var wu, wv, ww, wx, fC, wy, wz, wA, wB, wC, wD, wE, fD, fE, fF, fG int64
	var fH, fI, wF, wG, wH, wI, wJ, wK, fJ, wL, wM, fK, wN, wO, wP, wQ int64
	var wR, wS, wT, wU, wV, wW, fL, fM, wX, wY, fN, fO, wZ, w0, w1, w2 int64
	var fP, fQ, w3, w4, fR, w5, w6, w7, w8, w9, fS, fT, xa, xb, fU, fV int64
	var xc, xd, xe, xf, fW, fX, xg, xh, aA, xi, xj, xk, xl, xm, fY, fZ int64
	var xn, xo, xp, xq, f0, xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, xB int64
	var xC, xD, ac, f1, f2, f3, xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN int64
	var f4, f5, xO, xP, f6, xQ, xR, xS, xT, xU, xV, xW, xX, xY, f7, xZ int64
	var x0, x1, f8, x2, x3, f9, x4, x5, ga, ad, x6, x7, x8, x9, ya, yb int64
	var yc, yd, ye, gb, gc, yf, yg, gd, yh, yi, yj, ge, yk, yl, gf, ym int64
	var yn, yo, yp, yq, yr, gg, gh, ys, yt, yu, yv, gi, yw, yx, yy, gj int64
	var gk, yz, yA, yB, yC, yD, yE, yF, yG, gl, gm, yH, yI, yJ, yK, gn int64
	var yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, gp, gq, yX, yY int64
	var yZ, y0, gr, y1, y2, y3, gs, gt, y4, y5, y6, gu, y7, y8, gv, y9 int64
	var za, zb, gw, gx, zc, zd, ze, zf, gy, zg, zh, zi, gz, gA, zj, zk int64
	var zl, gB, zm, zn, gC, zo, zp, zq, gD, gE, zr, zs, zt, zu, gF, zv int64
	var zw, zx, gG, gH, zy, zz, zA, gI, zB, zC, gJ, zD, zE, zF, gK, gL int64
	var zG, zH, zI, zJ, gM, zK, zL, zM, zN, zO, zP, gN, zQ, zR, zS, gO int64
	var gP, zT, zU, zV, zW, gQ, zX, zY, zZ, gR, z0, z1, z2, z3, z4, z5 int64
	var gS, z6, z7, z8, gT, gU, z9, Aa, Ab, Ac, gV, Ad, Ae, Af, gW, Ag int64
	var Ah, Ai, Aj, Ak, Al, gX, Am, An, Ao, gY, gZ, Ap, Aq, Ar, As, g0 int64
	var At, Au, Av, g1, Aw, Ax, g2, g3, Ay, Az, AA, AB, AC, AD, g4, AE int64
	var AF, AG, g5, g6, AH, AI, AJ, AK, g7, AL, AM, AN, g8, AO, AP, g9 int64
	var ha, AQ, AR, AS, AT, AU, AV, hb, AW, AX, AY, hc, hd, AZ, A0, A1 int64
	var A2, he, A3, A4, A5, hf, A6, A7, hg, hh, A8, A9, Ba, Bb, Bc, Bd int64
	var hi, Be, Bf, Bg, hj, hk, Bh, Bi, Bj, Bk, hl, Bl, Bm, Bn, hm, hn int64
	var Bo, Bp, Bq, ho, Br, Bs, hp, Bt, Bu, Bv, hq, hr, Bw, Bx, By, Bz int64
	var hs, BA, BB, BC, BD, BE, BF, BG, BH, BI, BJ, BK, BL, ht, hu, BM int64
	var BN, BO, BP, hv, BQ, BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1 int64
	var hw, hx, B2, B3, B4, B5, hy, B6, B7, B8, hz, B9, Ca, hA, Cb, Cc int64
	var Cd, Ce, Cf, Cg, Ch, Ci, Cj, hB, hC, Ck, Cl, Cm, Cn, hD, Co, Cp int64
	var Cq, hE, Cr, Cs, hF, Ct, Cu, Cv, Cw, Cx, Cy, Cz, CA, CB, CC, hG int64
	var hH, CD, CE, CF, CG, hI, CH, CI, CJ, hJ, CK, CL, hK, CM, CN, CO int64
	var CP, CQ, CR, hL, hM, CS, CT, CU, CV, hN, CW, CX, CY, hO, CZ, C0 int64
	var hP, C1, C2, C3, C4, C5, C6, C7, C8, C9, Da, hQ, hR, Db, Dc, Dd int64
	var De, hS, Df, Dg, Dh, Di, Dj, hT, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr int64
	var Ds, hU, hV, Dt, Du, hW, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD, hX int64
	var DE, DF, hY, DG, DH, hZ, DI, DJ, DK, aB, DL, DM, DN, ae, h0, h1 int64
	var h2, h3, h4, DO, DP, DQ, DR, af, DS, DT, DU, DV, DW, DX, DY, DZ int64
	var h5, D0, D1, h6, h7, h8, h9, D2, D3, D4, D5, ia, ib, ic, id, D6 int64
	var D7, D8, D9, Ea, Eb, ie, Ec, Ed, ig, Ee, Ef, Eg, Eh, ih, ii, Ei int64
	var Ej, Ek, El, Em, En, ag, Eo, Ep, Eq, Er, Es, Et, ij, Eu, Ev, ik int64
	var Ew, Ex, Ey, Ez, il, im, EA, EB, EC, ED, EE, EF, ah, EG, EH, in int64
	var io, ip, iq, ir, is, it, iu, EI, EJ, EK, EL, EM, EN, iv, EO, EP int64
	var iw, EQ, ER, ix, iy, iz, iA, ES, ET, iB, EU, EV, iC, ai, EW, EX int64
	var EY, EZ, E0, E1, iD, iE, iF, iG, iH, iI, E2, E3, iJ, E4, E5, iK int64
	var E6, E7, E8, E9, iL, Fa, Fb, iM, iN, iO, iP, iQ, iR, Fc, Fd, iS int64
	var iT, iU, iV, Fe, Ff, Fg, Fh, Fi, Fj, iW, Fk, Fl, iX, Fm, Fn, Fo int64
	var Fp, Fq, Fr, iY, iZ, Fs, Ft, Fu, Fv, i0, Fw, Fx, Fy, Fz, FA, FB int64
	var FC, FD, FE, FF, FG, i1, FH, FI, FJ, FK, FL, FM, FN, FO, FP, i2 int64
	var FQ, FR, FS, aC, FT, i3, i4, FU, FV, FW, FX, FY, FZ, F0, F1, F2 int64
	var F3, F4, F5, aj, i5, i6, i7, i8, i9, F6, F7, F8, F9, Ga, Gb, ak int64
	var Gc, Gd, Ge, Gf, Gg, Gh, Gi, Gj, Gk, Gl, ja, Gm, Gn, jb, jc, aD int64
	var aE, Go, Gp, Gq, Gr, Gs, Gt, jd, je, Gu, Gv, Gw, Gx, Gy, Gz, GA int64
	var GB, al, GC, GD, GE, GF, GG, GH, GI, GJ, jf, GK, GL, GM, GN, jg int64
	var jh, ji, jj, jk, jl, jm, jn, GO, GP, aF, jo, jp, GQ, GR, jq, jr int64
	var js, t, jt, ju, GS, jv, GT, GU, GV, GW, GX, jw, u, jx, jy, GY int64
	var GZ, aG, aH, G1, G2, G3, G4, G5, G6, am, an, G7, G8, G9, Ha, jz int64
	var jA, aI, Hb, Hc, aJ, jB, jC, Hd, He, jD, Hf, Hg, jE, Hh, jF, v int64
	var jG, jH, Hi, Hj, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr, Hs, Ht, Hu, Hv int64
	var Hw, Hx, Hy, Hz, HA, HB, HC, HD, HE, aK, jI, HF, HG, HH, HI, HJ int64
	var HK, HL, HM, O, HN, HO, HP, HQ, HR, HS, HT, jJ, jK, HU, HV, HW int64
	var HX, jL, HY, HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, jM, H9, Ia int64
	var jN, Ib, Ic, Id, Ie, If, Ig, Ih, Ii, Ij, Ik, jO, jP, Il, Im, In int64
	var Io, jQ, Ip, Iq, Ir, Is, It, jR, Iu, Iv, jS, Iw, Ix, Iy, Iz, IA int64
	var IB, IC, ID int64
	var IE, aL, aM, aN, ao, aO, aP, IF, jT, IG, jU, jV, IH, II, IJ, IK float64
	var jW, IL, jX, jY, IM, IN, IO, IP, IQ, aQ, jZ, IR, IS, IT, IU, IV float64
	var aR, j0, IW, IX, IY, IZ, I0, I1, I2, I3, I4, I5, I6, j1, j2, I7 float64
	var I8, I9, Ja, Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj, w, Jk, Jl, Jm float64
	var Jn, j3, Jo, Jp, Jq, Jr, Js, Jt, Ju, Jv, Jw, Jx, Jy, Jz, JA, JB float64
	var JC, JD, JE, JF, JG, JH, JI, JJ, JK, JL, JM, JN, JO, JP, JQ, JR float64
	var JS, JT, JU, JV, JW, JX, JY, JZ, J0, J1, J2, J3, J4, J5, J6, J7 float64
	var J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh, Ki, Kj, Kk, Kl, Km, Kn float64
	var j4, aS, j5, x, j6, aT, j7, Ko, Kp, Kq, Kr, Ks, Kt, Ku, Kv, Kw float64
	var y, j8, aU, j9, z, ka, aV, kb, Kx, Ky, Kz, KA, KB, KC, KD, KE float64
	var KF, A, kc, aW, kd, B, ke, aX, kf, KG, KH, KI, KJ, KK, KL, KM float64
	var KN, KO, C, kg, aY, kh, D, ki, aZ, kj, KP, KQ, KR, KS, KT, KU float64
	var KV, KW, KX, E, kk, a0, kl, F, km, a1, kn, KY, KZ, K0, K1, K2 float64
	var K3, K4, K5, K6, G, ko, a2, kp, H, kq, a3, kr, K7, K8, K9, La float64
	var Lb, Lc, Ld, Le, Lf, I, P, Lg, ks, Lh, Li, Lj, Lk, Ll, Lm, Ln float64
	var Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, LC, LD float64
	var LE, LF, LG, LH, LI, LJ, LK, LL, LM, LN, LO, LP, LQ, LR, LS, LT float64
	var LU, LV, LW, LX, LY, LZ, L0, L2, L3, L5, L6, L7, Ma, Mb, Mc, Md float64
	var Me, Mf, Mg, Mh, Mi, kt, Mj, Mk, Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms float64
	var Mt, Mu, Mv, Mw, ku, kv, kw, Mx, My, kx, ky, a4, kz, a5, kA, Mz float64
	var kB, kC, MA, MB, MC, MD, ME, MF, MG, MH, kD, kE, kF, kG, MI, q float64
	var MJ, kH, kI, a6, a7, kJ, kK, MK, ML, MM, MN, MO, MP, MQ, MR, MS float64
	var MT, MU, MV, MW, MX, MY, MZ, M0, M1, M2, M3, M4, M5, M6 float64
	kL = m.G0
	b = kL - 13616
	m.G0 = b
	if 33030144 <= uint32(b+9456) {
		goto B
	}
	kM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(kM-(b+9456)) < 131073 {
		goto B
	}
	Fn8678(m, b+9456)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
B:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
	sf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = sg
	Fn10157(m, b+9424, b+7504, 3152, 4780968)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = dS
	Fn10157(m, b+11536, b+7488, 139696, 4781040)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = dU
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = sh
	j = base.I32_wrap_i64(dU)
	if j|128 != 195 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	IE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	f = c + base.I32_trunc_sat_f64_u(IE)
	kQ = *(*int32)(unsafe.Add(a, uint32(f)))
	switch kQ + -9 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	case 3:
		goto az
	case 4:
		goto aA
	case 6:
		goto aB
	case 7:
		goto aC
	case 9:
		goto aD
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 13616
	return
a:
	return
aE:
	IC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = IC
	ID = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ID
	goto d
aF:
	Fn10017(m, 42, 96824)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	jR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = jR
	Iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = Iu
	Iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = Iv
	jS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = jR
	sb = Fn10154(m, b+5008, b+4992)
	a = m.M
	if sb != 0 {
		goto g
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if sc == 0 {
		goto aF
	}
	Iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = Iw
	Ix = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Ix
	Iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = Iy
	Iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = Iz
	Fn9166(m, b+11536, b+4976, 3152, b+4960, 4787088, 1)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	IA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = IA
	IB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = IB
	goto d
c:
	Is = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Is
	It = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = It
	goto b
aG:
	jM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = jM
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = H9
	Ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = Ia
	jN = 4683495122837438464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = jM
	r4 = Fn10130(m, b+6000, b+5984)
	a = m.M
	if r4 == 0 {
		goto b
	}
	Ib = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))))
	if Ib != 1 {
		goto b
	}
	Ic = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))))
	if Ic != 1 {
		goto b
	}
	Id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if Id != 1 {
		goto C
	}
	Ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if Ie != 1 {
		goto C
	}
	MW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	MX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	dO = base.F64_le(MW, MX)
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(dO)
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = Ij
	Ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = Ik
	Fn10157(m, b+11536, b+5936, 128032, 4786584)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jO
	dP = 3
	Fn9120(m, b+11536, dP)
	a = m.M
	Il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Il
	Im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Im
	MY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(MY))+24)) = 4693366194634227712
	MZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	r8 = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(MZ))+16)) = uint8(r8)
	M0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	M1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(M0))+32)) = M1
	M2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	In = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(M2))+17)) = uint8(In)
	M3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	M4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(M3))+40)) = M4
	M5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(M5))+18)) = uint8(Io)
	M6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	dQ = c + base.I32_trunc_sat_f64_u(M6)
	*(*uint16)(unsafe.Add(a, uint32(dQ))) = uint16(dP)
	dR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	if dR != 0 {
		goto aI
	}
	r9 = Fn10115(m, 636944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = base.F64_convert_i32_u(r9)
	jQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = jQ
	Ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = Ip
	Iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = Iq
	Ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = Ir
	Fn9394(m, b+11536, b+5920, 2389848, b+5904)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	e = b + 9328
	goto c
p:
	FF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = FF
	FG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = FG
	Fn10157(m, b+11536, b+4880, 607280, 4788312)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = i1
	FH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = FH
	if base.I32_wrap_i64(i1) != 72 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 1
	MD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	qZ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(MD))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(qZ)
aK:
	FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = FM
	FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = FN
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = FO
	FP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = FP
	Fn10157(m, b+11536, b+4848, 151544, 4788384)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i2
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = FQ
	if base.I32_wrap_i64(i2) != 72 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	ME = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	q2 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ME))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(q2)
	ar = b + 9328
D:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 1
	MF = *(*float64)(unsafe.Add(a, uint32(ar)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_add(MF, float64(-1))
aM:
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = F0
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = F1
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = F2
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = F3
	q6 = Fn10154(m, b+4768, b+4752)
	a = m.M
	if q6 != 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
q:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if dx == 81 {
		goto aO
	}
	if dx != 72 {
		goto aP
	}
	Mz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	qH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Mz))+12))
	if qH == 0 {
		goto aQ
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = iD
	Fn10157(m, b+9024, b+3312, 97264, 4788024)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	iF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = iF
	iG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = iH
	E2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = E2
	E3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = E3
	Fn9870(m, b+9264, b+3296, b+3280, b+3264)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
aR:
	E6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = E6
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = E7
E:
	Fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Fo
	Fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Fp
	Fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = Fq
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = Fr
	Fn10157(m, b+11536, b+3152, 128032, 4788168)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = iY
	dy = 3
	Fn9120(m, b+11536, dy)
	a = m.M
	Fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Fs
	Ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Ft
	MA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	p = c + base.I32_trunc_sat_f64_u(MA)
	qS = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(qS)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4693366194634227712
	MB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = MB
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(Fu)
	MC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(a, uint32(p)+40)) = MC
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(Fv)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(dy)
	dz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	if dz != 0 {
		goto aS
	}
	qT = Fn10115(m, 637264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = base.F64_convert_i32_u(qT)
	i0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = i0
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = Fw
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = Fx
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = Fy
	Fn9394(m, b+11536, b+3136, 2390424, b+3120)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
aT:
	qV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if qV == 0 {
		goto aU
	}
	Fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = Fz
	FA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = FA
	FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = FB
	FC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = FC
	Fn9166(m, b+11536, b+3104, 3152, b+3088, 4788240, 1)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	FD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = FE
	goto d
F:
	E0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = E0
	E1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = E1
	goto q
r:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = ai
	EW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = EW
	EX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = EX
	EY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = EY
	EZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = EZ
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ai
	Fn9106(m, b+9296, b+3664, b+3648, b+3632)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	goto F
aV:
	Fn10017(m, 42, 96824)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 97192)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn10017(m, 42, 96824)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn10017(m, 42, 96824)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn10017(m, 42, 96824)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn10017(m, 42, 96824)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn10017(m, 42, 96824)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	iB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = iB
	EU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = EV
	iC = 4693366194634227712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = iC
	*(*int64)(unsafe.Add(a, uint32(b))) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iB
	qy = Fn10130(m, b+16, b)
	a = m.M
	if qy != 0 {
		goto aE
	}
	goto e
H:
	EQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = EQ
	ER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ER
	Fn10157(m, b+11536, b+1616, 597000, 4789896)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ix
	Fn10157(m, b+11536, b+1600, 596928, 4789968)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = iz
	ES = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ES
	ET = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ET
	Fn5573(m, b+11536, l1, b+1584, b+1568)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
a2:
	iv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = iv
	EO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = EO
	EP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = EP
	iw = 4681506106302791680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = iv
	qu = Fn10130(m, b+1648, b+1632)
	a = m.M
	if qu == 0 {
		goto e
	}
	goto H
a3:
	ij = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = ij
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Eu
	Ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Ev
	ik = 4693360284759228416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ij
	qk = Fn10130(m, b+416, b+400)
	a = m.M
	if qk == 0 {
		goto e
	}
	Ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Ex
	Ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Ey
	Ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Ez
	Fn10157(m, b+11536, b+384, 3152, 4789536)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = im
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = il
	Fn10157(m, b+11536, b+368, 183536, 4781112)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	EA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = EA
	EB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = EB
	Fn10157(m, b+13600, b+352, 111736, 4781184)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	EC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = EC
	ED = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = EE
	EF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = EF
	Fn9900(m, b+13584, b+336, b+320)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if ah == 0 {
		goto a4
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if ah != 7 {
		goto I
	}
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto I
	}
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = 0
	kA = float64(0)
a5:
	if base.I32_trunc_sat_f64_u(kA) == 0 {
		goto a6
	}
a7:
	EG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = EG
	EH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = EH
	Fn10157(m, b+11536, b+304, 594632, 4789608)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = io
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = in
	Fn10157(m, b+11536, b+288, 594416, 4789680)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ip
	Fn10157(m, b+11536, b+272, 183536, 4789752)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = is
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ir
	Fn10157(m, b+11536, b+256, 111736, 4789824)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = iu
	EI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = EJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = it
	EK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = EK
	EL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = EL
	Fn9901(m, b+11536, b+240, b+224, b+208)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
a6:
	EM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = EM
	EN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = EN
	goto d
a8:
	ie = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = ie
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Ed
	ig = 4693353069214171136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ie
	qd = Fn10130(m, b+160, b+144)
	a = m.M
	if qd == 0 {
		goto e
	}
	Ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Ef
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Eh
	Fn10157(m, b+11536, b+128, 594416, 4789392)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ih
	Fn10157(m, b+11536, b+112, 183536, 4781112)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Ej
	Fn10157(m, b+13600, b+96, 111736, 4781184)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	Ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Ek
	El = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = El
	Em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Em
	En = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = En
	Fn9900(m, b+13584, b+80, b+64)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if ag == 0 {
		goto a9
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if ag != 7 {
		goto J
	}
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		goto J
	}
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 0
	kz = float64(0)
ba:
	if base.I32_trunc_sat_f64_u(kz) == 0 {
		goto bb
	}
bc:
	qi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if qi == 0 {
		goto aV
	}
	Eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Eo
	Ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Er
	Fn9166(m, b+11536, b+48, 3152, b+32, 4789464, 1)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
bb:
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Es
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Et
	goto d
bd:
	hX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = hX
	DE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = DE
	DF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = DF
	hY = 4681729856919044096
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = hX
	pW = Fn10130(m, b+4944, b+4928)
	a = m.M
	if pW == 0 {
		goto e
	}
	DG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = DH
	Fn10157(m, b+11536, b+4912, 607280, 4787664)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = hZ
	DI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = DI
	if base.I32_wrap_i64(hZ) != 72 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 1
	Mw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	pY = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Mw))))
	ku = base.F64_convert_i32_u(pY)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ku
	kw = ku
bf:
	if base.F64_eq(kw, float64(0)) != 0 {
		goto K
	}
	goto p
bg:
	Di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Di
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Dj
	Fn10157(m, b+11536, b+912, 3152, 4787448)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = hT
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Dk
	if base.I32_wrap_i64(hT) != 72 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 1
	Ms = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	pO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ms))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(pO)
bi:
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Dq
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Ds
	Fn10157(m, b+11536, b+880, 128032, 4787520)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = hU
	du = 3
	Fn9120(m, b+9296, du)
	a = m.M
	Mt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	o = c + base.I32_trunc_sat_f64_u(Mt)
	pR = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(pR)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4693366194634227712
	Mu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = Mu
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(Dt)
	Mv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(o)+40)) = Mv
	Du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(Du)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(du)
	dv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	if dv != 0 {
		goto bj
	}
	pS = Fn10115(m, 637224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = base.F64_convert_i32_u(pS)
	hW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hW
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Dw
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Dx
	Fn9394(m, b+11536, b+864, 2390352, b+848)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
bk:
	pU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if pU == 0 {
		goto aW
	}
	Dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Dy
	Dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = DB
	Fn9166(m, b+11536, b+832, 3152, b+816, 4787592, 1)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	DC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = DD
	goto d
bl:
	*(*uint16)(unsafe.Add(a, uint32(bK)+6)) = uint16(bL)
	e = b + 9328
	goto c
bm:
	hO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = hO
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = CZ
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = C0
	hP = 4683500070639763456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = hO
	pG = Fn10130(m, b+6768, b+6752)
	a = m.M
	if pG == 0 {
		goto b
	}
	C1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = C4
	dp = Fn10151(m, b+6736, b+6720)
	a = m.M
	if dp != 2 {
		dq = dp
		goto bn
	}
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = C5
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = C7
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = C8
	pH = Fn9093(m, b+6704, b+6688)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	dq = pH
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 2
	if dq != 0 {
		goto bo
	}
	kt = float64(1)
bp:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = kt
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = Da
	Fn10157(m, b+11536, b+6672, 128032, 4786944)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hQ
	dr = 3
	Fn9120(m, b+11536, dr)
	a = m.M
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Dc
	Mj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Mj))+24)) = 4693366194634227712
	Mk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	pK = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Mk))+16)) = uint8(pK)
	Ml = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Mm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ml))+32)) = Mm
	Mn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Mn))+17)) = uint8(Dd)
	Mo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Mp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Mo))+40)) = Mp
	Mq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	De = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Mq))+18)) = uint8(De)
	Mr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	ds = c + base.I32_trunc_sat_f64_u(Mr)
	*(*uint16)(unsafe.Add(a, uint32(ds))) = uint16(dr)
	dt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	if dt != 0 {
		goto bq
	}
	pL = Fn10115(m, 637144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = base.F64_convert_i32_u(pL)
	hS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = hS
	Df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = Df
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = Dg
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = Dh
	Fn9394(m, b+11536, b+6656, 2390208, b+6640)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	e = b + 9328
	goto c
br:
	hJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = hJ
	CK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = CL
	hK = 4683499520883949568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = hJ
	pA = Fn10130(m, b+6992, b+6976)
	a = m.M
	if pA == 0 {
		goto b
	}
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = CP
	pB = Fn10154(m, b+6960, b+6944)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_s(pB)
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = CR
	Fn10157(m, b+11536, b+6928, 128032, 4786872)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hL
	dm = 3
	Fn9120(m, b+11536, dm)
	a = m.M
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = CT
	Ma = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ma))+24)) = 4693366194634227712
	Mb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	pD = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Mb))+16)) = uint8(pD)
	Mc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Md = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Mc))+32)) = Md
	Me = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	CU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Me))+17)) = uint8(CU)
	Mf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Mg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Mf))+40)) = Mg
	Mh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	CV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Mh))+18)) = uint8(CV)
	Mi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	dn = c + base.I32_trunc_sat_f64_u(Mi)
	*(*uint16)(unsafe.Add(a, uint32(dn))) = uint16(dm)
	do = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	if do != 0 {
		goto bs
	}
	pE = Fn10115(m, 637104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = base.F64_convert_i32_u(pE)
	hN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = hN
	CW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = CY
	Fn9394(m, b+11536, b+6912, 2390136, b+6896)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	e = b + 9328
	goto c
bt:
	hE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = hE
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = Cs
	hF = 4683498971128135680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = hE
	pt = Fn10130(m, b+6624, b+6608)
	a = m.M
	if pt == 0 {
		goto b
	}
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = Cu
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = Cw
	dh = Fn10151(m, b+6592, b+6576)
	a = m.M
	if dh != 2 {
		di = dh
		goto bu
	}
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = Cz
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = CA
	pu = Fn9093(m, b+6560, b+6544)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	di = pu
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_s(di)
	CB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = CB
	CC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = CC
	Fn10157(m, b+11536, b+6528, 128032, 4786800)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hG
	dj = 3
	Fn9120(m, b+11536, dj)
	a = m.M
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = CD
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = CE
	LX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LX))+24)) = 4693366194634227712
	LY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	px = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LY))+16)) = uint8(px)
	LZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	L0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LZ))+32)) = L0
	L2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(L2))+17)) = uint8(CF)
	L3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	L5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(L3))+40)) = L5
	L6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	CG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(L6))+18)) = uint8(CG)
	L7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	dk = c + base.I32_trunc_sat_f64_u(L7)
	*(*uint16)(unsafe.Add(a, uint32(dk))) = uint16(dj)
	dl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	if dl != 0 {
		goto bv
	}
	py = Fn10115(m, 637064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = base.F64_convert_i32_u(py)
	hI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = hI
	CH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = CJ
	Fn9394(m, b+11536, b+6512, 2390064, b+6496)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	e = b + 9328
	goto c
bw:
	hz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = hz
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = B9
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = Ca
	hA = 4683494573081624576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = hz
	pl = Fn10130(m, b+6224, b+6208)
	a = m.M
	if pl == 0 {
		goto b
	}
	pm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if pm != 1 {
		goto b
	}
	Cb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))))
	if Cb != 1 {
		goto b
	}
	Cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if Cc != 1 {
		goto L
	}
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if Cd != 1 {
		goto L
	}
	LM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	LN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	dd = base.F64_ge(LM, LN)
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(dd)
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = Cj
	Fn10157(m, b+11536, b+6160, 128032, 4786728)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hB
	de = 3
	Fn9120(m, b+11536, de)
	a = m.M
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Cl
	LO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LO))+24)) = 4693366194634227712
	LP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	pq = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LP))+16)) = uint8(pq)
	LQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	LR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LQ))+32)) = LR
	LS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LS))+17)) = uint8(Cm)
	LT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	LU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LT))+40)) = LU
	LV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LV))+18)) = uint8(Cn)
	LW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	df = c + base.I32_trunc_sat_f64_u(LW)
	*(*uint16)(unsafe.Add(a, uint32(df))) = uint16(de)
	dg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	if dg != 0 {
		goto by
	}
	pr = Fn10115(m, 637024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = base.F64_convert_i32_u(pr)
	hD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = hD
	Co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Co
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = Cq
	Fn9394(m, b+11536, b+6144, 2389992, b+6128)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	e = b + 9328
	goto c
bz:
	pe = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if pe != 1 {
		goto b
	}
	BT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))))
	if BT != 1 {
		goto b
	}
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if BU != 1 {
		goto M
	}
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if BV != 1 {
		goto M
	}
	LB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	LC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	c9 = base.F64_gt(LB, LC)
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(c9)
	B0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = B1
	Fn10157(m, b+11536, b+5856, 128032, 4786656)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hw
	da = 3
	Fn9120(m, b+11536, da)
	a = m.M
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = B3
	LD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LD))+24)) = 4693366194634227712
	LE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	pi = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LE))+16)) = uint8(pi)
	LF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	LG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LF))+32)) = LG
	LH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LH))+17)) = uint8(B4)
	LI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	LJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LI))+40)) = LJ
	LK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(LK))+18)) = uint8(B5)
	LL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	db = c + base.I32_trunc_sat_f64_u(LL)
	*(*uint16)(unsafe.Add(a, uint32(db))) = uint16(da)
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	if dc != 0 {
		goto bB
	}
	pj = Fn10115(m, 636984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = base.F64_convert_i32_u(pj)
	hy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = hy
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = B8
	Fn9394(m, b+11536, b+5840, 2389920, b+5824)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	e = b + 9328
	goto c
bC:
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if o7 != 1 {
		goto b
	}
	BD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))))
	if BD != 1 {
		goto b
	}
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if BE != 1 {
		goto N
	}
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if BF != 1 {
		goto N
	}
	Lq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	Lr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	c5 = base.F64_lt(Lq, Lr)
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(c5)
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = BK
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = BL
	Fn10157(m, b+11536, b+5776, 128032, 4786512)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ht
	c6 = 3
	Fn9120(m, b+11536, c6)
	a = m.M
	BM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = BM
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = BN
	Ls = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ls))+24)) = 4693366194634227712
	Lt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	pb = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Lt))+16)) = uint8(pb)
	Lu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Lv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Lu))+32)) = Lv
	Lw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Lw))+17)) = uint8(BO)
	Lx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Ly = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Lx))+40)) = Ly
	Lz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Lz))+18)) = uint8(BP)
	LA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	c7 = c + base.I32_trunc_sat_f64_u(LA)
	*(*uint16)(unsafe.Add(a, uint32(c7))) = uint16(c6)
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	if c8 != 0 {
		goto bE
	}
	pc = Fn10115(m, 636904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = base.F64_convert_i32_u(pc)
	hv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = hv
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = BQ
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = BR
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = BS
	Fn9394(m, b+11536, b+5760, 2389776, b+5744)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	e = b + 9328
	goto c
bF:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bG)
	e = b + 9296
	goto c
bG:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if base.I32_wrap_i64(hm) != 1 {
		goto b
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if hn&4294967295 != 1 {
		goto b
	}
	if hm == 1 {
		cZ = b + 9088
		ho = hn
		goto bH
	}
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = Bo
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = Bp
	Fn9067(m, b+11536, b+5728)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	cZ = b + 11536
	ho = Bq
bH:
	I = *(*float64)(unsafe.Add(a, uint32(cZ)))
	if ho == 1 {
		c0 = b + 9072
		goto bI
	}
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = Bs
	Fn9067(m, b+11536, b+5712)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	c0 = b + 11536
bI:
	P = *(*float64)(unsafe.Add(a, uint32(c0)))
	if base.F64_le(P, float64(2.147483647e+09)) == 0 {
		goto f
	}
	if base.F64_gt(I, float64(0)) == 0 {
		goto f
	}
	if base.F64_le(I, float64(2.147483647e+09)) == 0 {
		goto f
	}
	if base.F64_ge(P, float64(1)) == 0 {
		goto f
	}
	if base.F64_ne(I, base.F64_trunc(I)) != 0 {
		goto f
	}
	c1 = base.I32_trunc_sat_f64_s(P)
	if base.F64_ne(P, base.F64_convert_i32_s(c1)) != 0 {
		goto f
	}
	o2 = base.I32_rem_s(base.I32_trunc_sat_f64_s(I), c1)
	ks = base.F64_convert_i32_s(o2)
bJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ks
	hp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hp
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = Bu
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = Bv
	Fn10157(m, b+11536, b+5696, 128032, 4786368)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = hq
	c2 = 3
	Fn9120(m, b+11536, c2)
	a = m.M
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Bx
	Lh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Lh))+24)) = 4693366194634227712
	Li = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	o4 = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Li))+16)) = uint8(o4)
	Lj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Lk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Lj))+32)) = Lk
	Ll = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ll))+17)) = uint8(By)
	Lm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Ln = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Lm))+40)) = Ln
	Lo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Lo))+18)) = uint8(Bz)
	Lp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	c3 = c + base.I32_trunc_sat_f64_u(Lp)
	*(*uint16)(unsafe.Add(a, uint32(c3))) = uint16(c2)
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	if c4 != 0 {
		goto bK
	}
	o5 = Fn10115(m, 636824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = base.F64_convert_i32_u(o5)
	hs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = hs
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = BA
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = BC
	Fn9394(m, b+11536, b+5680, 2389632, b+5664)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	e = b + 9312
	goto c
bL:
	hf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = hf
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = A6
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = A7
	hg = 4683508316976971776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = hf
	oT = Fn10130(m, b+6880, b+6864)
	a = m.M
	if oT == 0 {
		goto b
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if base.I32_wrap_i64(hh) != 1 {
		goto b
	}
	A8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))))
	if A8 != 1 {
		goto b
	}
	if hh == 1 {
		cQ = b + 9088
		goto bM
	}
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = A9
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = Ba
	Fn9067(m, b+11536, b+6848)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	cQ = b + 11536
bM:
	G = *(*float64)(unsafe.Add(a, uint32(cQ)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto bN
	}
	cS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
bO:
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if Bb == 1 {
		cT = b + 9072
		goto bP
	}
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = Bc
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = Bd
	Fn9067(m, b+13600, b+6832)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	cT = b + 13600
bP:
	H = *(*float64)(unsafe.Add(a, uint32(cT)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto bQ
	}
	cV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
bR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(int32(uint32(cS) >> (uint(cV) % 32)))
	hi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hi
	Be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Be
	Bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = Bg
	Fn10157(m, b+11536, b+6816, 128032, 4786296)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = hj
	cW = 3
	Fn9120(m, b+11536, cW)
	a = m.M
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Bh
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Bi
	K7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(K7))+24)) = 4693366194634227712
	K8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	oX = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(K8))+16)) = uint8(oX)
	K9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	La = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(K9))+32)) = La
	Lb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Lb))+17)) = uint8(Bj)
	Lc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Ld = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Lc))+40)) = Ld
	Le = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Le))+18)) = uint8(Bk)
	Lf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	cX = c + base.I32_trunc_sat_f64_u(Lf)
	*(*uint16)(unsafe.Add(a, uint32(cX))) = uint16(cW)
	cY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[280])))
	if cY != 0 {
		goto bS
	}
	oY = Fn10115(m, 636784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = base.F64_convert_i32_u(oY)
	hl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = hl
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = Bm
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = Bn
	Fn9394(m, b+11536, b+6800, 2389560, b+6784)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	e = b + 9312
	goto c
bT:
	g8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = g8
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = AP
	g9 = 4683507767221157888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = g8
	oM = Fn10130(m, b+6336, b+6320)
	a = m.M
	if oM == 0 {
		goto bw
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if base.I32_wrap_i64(ha) != 1 {
		goto b
	}
	AQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))))
	if AQ != 1 {
		goto b
	}
	if ha == 1 {
		cH = b + 9088
		goto bU
	}
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = AR
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = AS
	Fn9067(m, b+11536, b+6304)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	cH = b + 11536
bU:
	E = *(*float64)(unsafe.Add(a, uint32(cH)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto bV
	}
	cJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
bW:
	AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if AT == 1 {
		cK = b + 9072
		goto bX
	}
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = AV
	Fn9067(m, b+13600, b+6288)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	cK = b + 13600
bX:
	F = *(*float64)(unsafe.Add(a, uint32(cK)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto bY
	}
	cM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
bZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_s(cJ >> (uint(cM) % 32))
	hb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hb
	AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = AW
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = AX
	AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = AY
	Fn10157(m, b+11536, b+6272, 128032, 4786224)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = hc
	cN = 3
	Fn9120(m, b+11536, cN)
	a = m.M
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = A0
	KY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KY))+24)) = 4693366194634227712
	KZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	oQ = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KZ))+16)) = uint8(oQ)
	K0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	K1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(K0))+32)) = K1
	K2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(K2))+17)) = uint8(A1)
	K3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	K4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(K3))+40)) = K4
	K5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(K5))+18)) = uint8(A2)
	K6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	cO = c + base.I32_trunc_sat_f64_u(K6)
	*(*uint16)(unsafe.Add(a, uint32(cO))) = uint16(cN)
	cP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[299])))
	if cP != 0 {
		goto b0
	}
	oR = Fn10115(m, 636744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = base.F64_convert_i32_u(oR)
	he = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = he
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = A3
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = A4
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = A5
	Fn9394(m, b+11536, b+6256, 2389488, b+6240)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	e = b + 9312
	goto c
b1:
	g1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = g1
	Aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = Ax
	g2 = 4683508866732785664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = g1
	oF = Fn10130(m, b+6112, b+6096)
	a = m.M
	if oF == 0 {
		goto aG
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if base.I32_wrap_i64(g3) != 1 {
		goto b
	}
	Ay = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))))
	if Ay != 1 {
		goto b
	}
	if g3 == 1 {
		cy = b + 9088
		goto b2
	}
	Az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = Az
	AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = AA
	Fn9067(m, b+11536, b+6080)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	cy = b + 11536
b2:
	C = *(*float64)(unsafe.Add(a, uint32(cy)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto b3
	}
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
b4:
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if AB == 1 {
		cB = b + 9072
		goto b5
	}
	AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = AD
	Fn9067(m, b+13600, b+6064)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	cB = b + 13600
b5:
	D = *(*float64)(unsafe.Add(a, uint32(cB)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto b6
	}
	cD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
b7:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_s(cA << (uint(cD) % 32))
	g4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g4
	AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = AE
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = AG
	Fn10157(m, b+11536, b+6048, 128032, 4786152)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = g5
	cE = 3
	Fn9120(m, b+11536, cE)
	a = m.M
	AH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = AH
	AI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = AI
	KP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KP))+24)) = 4693366194634227712
	KQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	oJ = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KQ))+16)) = uint8(oJ)
	KR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	KS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KR))+32)) = KS
	KT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KT))+17)) = uint8(AJ)
	KU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	KV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KU))+40)) = KV
	KW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KW))+18)) = uint8(AK)
	KX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	cF = c + base.I32_trunc_sat_f64_u(KX)
	*(*uint16)(unsafe.Add(a, uint32(cF))) = uint16(cE)
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[318])))
	if cG != 0 {
		goto b8
	}
	oK = Fn10115(m, 636704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = base.F64_convert_i32_u(oK)
	g7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = g7
	AL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = AM
	AN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = AN
	Fn9394(m, b+11536, b+6032, 2389416, b+6016)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	e = b + 9312
	goto c
b9:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if base.I32_wrap_i64(gW) != 1 {
		goto b
	}
	Ag = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))))
	if Ag != 1 {
		goto b
	}
	if gW == 1 {
		cp = b + 9088
		goto ca
	}
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = Ai
	Fn9067(m, b+11536, b+5648)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	cp = b + 11536
ca:
	A = *(*float64)(unsafe.Add(a, uint32(cp)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto cb
	}
	cr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
cc:
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if Aj == 1 {
		cs = b + 9072
		goto cd
	}
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = Al
	Fn9067(m, b+13600, b+5632)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	cs = b + 13600
cd:
	B = *(*float64)(unsafe.Add(a, uint32(cs)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto ce
	}
	cu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
cf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_s(cu ^ cr)
	gX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gX
	Am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Am
	An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = An
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = Ao
	Fn10157(m, b+11536, b+5616, 128032, 4786080)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gY
	cv = 3
	Fn9120(m, b+11536, cv)
	a = m.M
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Aq
	KG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KG))+24)) = 4693366194634227712
	KH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	oC = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KH))+16)) = uint8(oC)
	KI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	KJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KI))+32)) = KJ
	KK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KK))+17)) = uint8(Ar)
	KL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	KM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KL))+40)) = KM
	KN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KN))+18)) = uint8(As)
	KO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	cw = c + base.I32_trunc_sat_f64_u(KO)
	*(*uint16)(unsafe.Add(a, uint32(cw))) = uint16(cv)
	cx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[331])))
	if cx != 0 {
		goto cg
	}
	oD = Fn10115(m, 636664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = base.F64_convert_i32_u(oD)
	g0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = g0
	At = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = At
	Au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = Av
	Fn9394(m, b+11536, b+5600, 2389344, b+5584)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	e = b + 9312
	goto c
ch:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if base.I32_wrap_i64(gR) != 1 {
		goto b
	}
	z0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))))
	if z0 != 1 {
		goto b
	}
	if gR == 1 {
		cg = b + 9088
		goto ci
	}
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = z2
	Fn9067(m, b+11536, b+5568)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	cg = b + 11536
ci:
	y = *(*float64)(unsafe.Add(a, uint32(cg)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto cj
	}
	ci = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
ck:
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if z3 == 1 {
		cj = b + 9072
		goto cl
	}
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = z5
	Fn9067(m, b+13600, b+5552)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	cj = b + 13600
cl:
	z = *(*float64)(unsafe.Add(a, uint32(cj)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto cm
	}
	cl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
cn:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_s(cl & ci)
	gS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gS
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = z8
	Fn10157(m, b+11536, b+5536, 128032, 4786008)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gT
	cm = 3
	Fn9120(m, b+11536, cm)
	a = m.M
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Aa
	Kx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Kx))+24)) = 4693366194634227712
	Ky = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	ow = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ky))+16)) = uint8(ow)
	Kz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	KA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Kz))+32)) = KA
	KB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KB))+17)) = uint8(Ab)
	KC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	KD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KC))+40)) = KD
	KE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(KE))+18)) = uint8(Ac)
	KF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	cn = c + base.I32_trunc_sat_f64_u(KF)
	*(*uint16)(unsafe.Add(a, uint32(cn))) = uint16(cm)
	co = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[344])))
	if co != 0 {
		goto co
	}
	ox = Fn10115(m, 636624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = base.F64_convert_i32_u(ox)
	gV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = gV
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = Af
	Fn9394(m, b+11536, b+5520, 2389272, b+5504)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	e = b + 9312
	goto c
O:
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if zN == 1 {
		ca = b + 9072
		goto cp
	}
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = zP
	Fn9067(m, b+13600, b+5472)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	ca = b + 13600
cp:
	x = *(*float64)(unsafe.Add(a, uint32(ca)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto cq
	}
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
cr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_s(cc | b9)
	gN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gN
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = zS
	Fn10157(m, b+11536, b+5456, 128032, 4785936)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gO
	cd = 3
	Fn9120(m, b+11536, cd)
	a = m.M
	zT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = zU
	Ko = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ko))+24)) = 4693366194634227712
	Kp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	oq = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Kp))+16)) = uint8(oq)
	Kq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Kr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Kq))+32)) = Kr
	Ks = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ks))+17)) = uint8(zV)
	Kt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Ku = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Kt))+40)) = Ku
	Kv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Kv))+18)) = uint8(zW)
	Kw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	ce = c + base.I32_trunc_sat_f64_u(Kw)
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(cd)
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[355])))
	if cf != 0 {
		goto cs
	}
	or = Fn10115(m, 636584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = base.F64_convert_i32_u(or)
	gQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = gQ
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = zZ
	Fn9394(m, b+11536, b+5440, 2389200, b+5424)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	e = b + 9312
	goto c
ct:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		b8 = 0
		goto cu
	}
	j4 = float64(4.294967296e+09)
	aS = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), j4)), w)
	if base.F64_lt(aS, float64(0)) != 0 {
		goto cv
	}
	j5 = aS
cw:
	b8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j5))
cu:
	b9 = b8
	goto O
cx:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if base.I32_wrap_i64(gG) != 1 {
		goto b
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if gH&4294967295 != 1 {
		goto b
	}
	if gG == 1 {
		b3 = b + 9088
		gI = gH
		goto cy
	}
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = zz
	Fn9067(m, b+11536, b+5408)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	b3 = b + 11536
	gI = zA
cy:
	Kd = *(*float64)(unsafe.Add(a, uint32(b3)))
	if gI == 1 {
		b4 = b + 9072
		goto cz
	}
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = zC
	Fn9067(m, b+13600, b+5392)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	b4 = b + 13600
cz:
	Ke = *(*float64)(unsafe.Add(a, uint32(b4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_div(Kd, Ke)
	gJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gJ
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = zF
	Fn10157(m, b+11536, b+5376, 128032, 4785864)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gK
	b5 = 3
	Fn9120(m, b+11536, b5)
	a = m.M
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = zH
	Kf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Kf))+24)) = 4693366194634227712
	Kg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	ol = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Kg))+16)) = uint8(ol)
	Kh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Ki = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Kh))+32)) = Ki
	Kj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Kj))+17)) = uint8(zI)
	Kk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Kl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Kk))+40)) = Kl
	Km = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Km))+18)) = uint8(zJ)
	Kn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	b6 = c + base.I32_trunc_sat_f64_u(Kn)
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(b5)
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[368])))
	if b7 != 0 {
		goto cA
	}
	om = Fn10115(m, 636544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = base.F64_convert_i32_u(om)
	gM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = gM
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = zM
	Fn9394(m, b+11536, b+5360, 2389128, b+5344)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	e = b + 9312
	goto c
cB:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if base.I32_wrap_i64(gz) != 1 {
		goto b
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if gA&4294967295 != 1 {
		goto b
	}
	if gz == 1 {
		bY = b + 9088
		gB = gA
		goto cC
	}
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = zk
	Fn9067(m, b+11536, b+5328)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	bY = b + 11536
	gB = zl
cC:
	J2 = *(*float64)(unsafe.Add(a, uint32(bY)))
	if gB == 1 {
		bZ = b + 9072
		goto cD
	}
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = zn
	Fn9067(m, b+13600, b+5312)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	bZ = b + 13600
cD:
	J3 = *(*float64)(unsafe.Add(a, uint32(bZ)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_mul(J2, J3)
	gC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gC
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = zq
	Fn10157(m, b+11536, b+5296, 128032, 4785792)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gD
	b0 = 3
	Fn9120(m, b+11536, b0)
	a = m.M
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = zs
	J4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(J4))+24)) = 4693366194634227712
	J5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	of = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(J5))+16)) = uint8(of)
	J6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	J7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(J6))+32)) = J7
	J8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(J8))+17)) = uint8(zt)
	J9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Ka = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(J9))+40)) = Ka
	Kb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Kb))+18)) = uint8(zu)
	Kc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	b1 = c + base.I32_trunc_sat_f64_u(Kc)
	*(*uint16)(unsafe.Add(a, uint32(b1))) = uint16(b0)
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[381])))
	if b2 != 0 {
		goto cE
	}
	og = Fn10115(m, 636504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = base.F64_convert_i32_u(og)
	gF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = gF
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = zx
	Fn9394(m, b+11536, b+5280, 2389056, b+5264)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	e = b + 9312
	goto c
cF:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if base.I32_wrap_i64(gs) != 1 {
		goto b
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if gt&4294967295 != 1 {
		goto b
	}
	if gs == 1 {
		bT = b + 9088
		gu = gt
		goto cG
	}
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = y5
	Fn9067(m, b+11536, b+5248)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	bT = b + 11536
	gu = y6
cG:
	JR = *(*float64)(unsafe.Add(a, uint32(bT)))
	if gu == 1 {
		bU = b + 9072
		goto cH
	}
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = y8
	Fn9067(m, b+13600, b+5232)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	bU = b + 13600
cH:
	JS = *(*float64)(unsafe.Add(a, uint32(bU)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_sub(JR, JS)
	gv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gv
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = za
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = zb
	Fn10157(m, b+11536, b+5216, 128032, 4785720)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gw
	bV = 3
	Fn9120(m, b+11536, bV)
	a = m.M
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = zd
	JT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JT))+24)) = 4693366194634227712
	JU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	n9 = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JU))+16)) = uint8(n9)
	JV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	JW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JV))+32)) = JW
	JX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JX))+17)) = uint8(ze)
	JY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	JZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JY))+40)) = JZ
	J0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(J0))+18)) = uint8(zf)
	J1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	bW = c + base.I32_trunc_sat_f64_u(J1)
	*(*uint16)(unsafe.Add(a, uint32(bW))) = uint16(bV)
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[394])))
	if bX != 0 {
		goto cI
	}
	oa = Fn10115(m, 636464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = base.F64_convert_i32_u(oa)
	gy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = gy
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = zi
	Fn9394(m, b+11536, b+5200, 2388984, b+5184)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	e = b + 9312
	goto c
cJ:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	bM = base.I32_wrap_i64(gj)
	if bM != 1 {
		goto cK
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if base.I32_wrap_i64(gk) != 1 {
		goto b
	}
	if gj != 1 {
		goto P
	}
	if gk != 1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 1
	Jx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	Jy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_add(Jx, Jy)
cL:
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = yG
	Fn10157(m, b+11536, b+5056, 128032, 4785576)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gl
	bN = 3
	Fn9120(m, b+11536, bN)
	a = m.M
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = yI
	Jz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Jz))+24)) = 4693366194634227712
	JA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	nY = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JA))+16)) = uint8(nY)
	JB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	JC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JB))+32)) = JC
	JD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JD))+17)) = uint8(yJ)
	JE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	JF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JE))+40)) = JF
	JG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JG))+18)) = uint8(yK)
	JH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	bO = c + base.I32_trunc_sat_f64_u(JH)
	*(*uint16)(unsafe.Add(a, uint32(bO))) = uint16(bN)
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[403])))
	if bP != 0 {
		goto cM
	}
	nZ = Fn10115(m, 636384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = base.F64_convert_i32_u(nZ)
	gn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = gn
	yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = yN
	Fn9394(m, b+11536, b+5040, 2388840, b+5024)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	e = b + 9328
	goto c
cN:
	if Q != 195 {
		goto cO
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	bH = nO
cP:
	bI = bH & 65535
	switch bI + -61 {
	case 0:
		goto br
	case 1:
		goto bL
	default:
	}
	if bI != 33 {
		goto b
	}
	ge = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = ge
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = yl
	gf = 4683500620395577344
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = ge
	nQ = Fn10130(m, b+7104, b+7088)
	a = m.M
	if nQ == 0 {
		goto b
	}
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = yp
	nR = Fn10154(m, b+7072, b+7056)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 2
	if nR != 0 {
		goto cQ
	}
	j3 = float64(1)
cR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j3
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = yr
	Fn10157(m, b+11536, b+7040, 128032, 4787016)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gg
	bJ = 3
	Fn9120(m, b+11536, bJ)
	a = m.M
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = yt
	Jo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Jo))+24)) = 4693366194634227712
	Jp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	nT = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Jp))+16)) = uint8(nT)
	Jq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Jr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Jq))+32)) = Jr
	Js = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Js))+17)) = uint8(yu)
	Jt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Ju = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Jt))+40)) = Ju
	Jv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Jv))+18)) = uint8(yv)
	Jw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	bK = c + base.I32_trunc_sat_f64_u(Jw)
	*(*uint16)(unsafe.Add(a, uint32(bK))) = uint16(bJ)
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[422])))
	if bL != 0 {
		goto bl
	}
	nU = Fn10115(m, 637184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = base.F64_convert_i32_u(nU)
	gi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = gi
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = yy
	Fn9394(m, b+11536, b+7024, 2390280, b+7008)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	e = b + 9328
	goto c
cS:
	if Q != 195 {
		goto cT
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	bD = nG
cU:
	aq = bD & 65535
	switch aq + -60 {
	case 0:
		goto b1
	case 1:
		goto bt
	case 2:
		goto bT
	default:
	}
	if aq == 33 {
		goto bm
	}
	if aq != 42 {
		goto b
	}
	f8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = f8
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = x3
	f9 = 4683506117953716224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = f8
	nI = Fn10130(m, b+6480, b+6464)
	a = m.M
	if nI == 0 {
		goto b
	}
	x4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))))
	if x4 != 1 {
		goto b
	}
	x5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))))
	if x5 != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(l1)
	bE = c + l1
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[435]))))
	Jk = *(*float64)(unsafe.Add(a, uint32(bE)+uint32(_consts[436])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Jk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ga
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = ad
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = ya
	Fn9876(m, b+11536, b+6448, b+6432, b+6416, b+6400)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = ye
	Fn10157(m, b+11536, b+6384, 128032, 4786440)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gb
	bF = 3
	Fn9120(m, b+9296, bF)
	a = m.M
	Jl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	n = c + base.I32_trunc_sat_f64_u(Jl)
	nL = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(nL)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4693366194634227712
	Jm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = Jm
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(yf)
	Jn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = Jn
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(yg)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[449])))
	if bG != 0 {
		goto bF
	}
	nM = Fn10115(m, 636864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = base.F64_convert_i32_u(nM)
	gd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = gd
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = yj
	Fn9394(m, b+11536, b+6368, 2389704, b+6352)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	e = b + 9296
	goto c
cV:
	if Q != 195 {
		goto cW
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	bB = nD
cX:
	J = bB & 65535
	if 59 < J {
		goto cY
	}
	switch J + -37 {
	case 0:
		goto bG
	case 1:
		goto ch
	default:
		goto b
	case 5:
		goto cB
	case 6:
		goto cJ
	case 8:
		goto cF
	case 10:
		goto cx
	}
cZ:
	fJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = fJ
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = wM
	fK = 4681728207651602432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = fJ
	m7 = Fn10130(m, b+3072, b+3056)
	a = m.M
	if m7 == 0 {
		goto e
	}
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = wO
	Fn10157(m, b+9392, b+3040, 131160, 4784208)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = wQ
	m9 = Fn10129(m, b+3024, 127800, 1)
	a = m.M
	if m9 != 0 {
		goto c0
	}
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = wS
	na = Fn10129(m, b+2784, 6344, 1)
	a = m.M
	if na == 0 {
		goto c1
	}
	wT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = wW
	Fn10157(m, b+11536, b+2768, 3152, 4784640)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fM
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = wY
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fL
	Fn4060(m, b+9136, b+2752, b+2736)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	fN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = fN
	fO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fN
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = w0
	nd = Fn10154(m, b+2720, b+2704)
	a = m.M
	if nd != 0 {
		goto Q
	}
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = w2
	Fn10157(m, b+11536, b+2688, 139696, 4784712)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fP
	nf = Fn10129(m, b+2672, 595928, 9)
	a = m.M
	if nf == 0 {
		goto Q
	}
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = w4
	Fn10157(m, b+11536, b+2656, 3152, 4784784)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fR
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = w5
	if base.I32_wrap_i64(fR) == 1 {
		goto c2
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
c3:
	vP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = vS
	Fn10157(m, b+11536, b+1520, 3152, 4783488)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fq
	Fn10157(m, b+11536, b+1504, 183536, 4781112)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = vU
	Fn10157(m, b+13600, b+1488, 111736, 4781184)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	vV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = vY
	Fn9900(m, b+13584, b+1472, b+1456)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if ab == 0 {
		goto c4
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if ab != 7 {
		goto R
	}
	if base.I32_trunc_sat_f64_u(aR) != 0 {
		goto R
	}
c4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 0
	j0 = float64(0)
c5:
	if base.I32_trunc_sat_f64_u(j0) == 0 {
		goto s
	}
c6:
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = v0
	Fn10157(m, b+9392, b+1440, 139696, 4783560)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = v2
	mQ = Fn10129(m, b+1424, 595928, 9)
	a = m.M
	if mQ == 0 {
		goto s
	}
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = v4
	Fn10157(m, b+11536, b+1408, 3152, 4783632)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fs
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = v5
	if base.I32_wrap_i64(fs) != 1 {
		goto s
	}
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = v7
	Fn10157(m, b+11536, b+1392, 609552, 4783704)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ft
	mT = Fn10129(m, b+1376, 127384, 2)
	a = m.M
	if mT == 0 {
		goto c7
	}
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = v9
	Fn10157(m, b+11536, b+1360, 3152, 4783776)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = fv
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = wa
	if fv != 1 {
		goto c8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 1
	IW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_add(IW, float64(1))
S:
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = wt
	Fn10157(m, b+11536, b+1248, 128032, 4783920)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fA
	bs = 3
	Fn9120(m, b+11536, bs)
	a = m.M
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = wv
	IY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(IY))+24)) = 4693366194634227712
	IZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	m0 = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(IZ))+16)) = uint8(m0)
	I0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	I1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(I0))+32)) = I1
	I2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(I2))+17)) = uint8(ww)
	I3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	I4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(I3))+40)) = I4
	I5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(I5))+18)) = uint8(wx)
	I6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	bt = c + base.I32_trunc_sat_f64_u(I6)
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(bs)
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[460])))
	if bu != 0 {
		goto c9
	}
	m1 = Fn10115(m, 636264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = base.F64_convert_i32_u(m1)
	fC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fC
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = wA
	Fn9394(m, b+11536, b+1232, 2388624, b+1216)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
da:
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = wE
	Fn10157(m, b+11536, b+1200, 594632, 4783992)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fD
	Fn10157(m, b+11536, b+1184, 183536, 4784064)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fF
	Fn10157(m, b+11536, b+1168, 111736, 4784136)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fI
	wF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = wG
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fH
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = wI
	Fn9901(m, b+11536, b+1152, b+1136, b+1120)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wK
	goto d
db:
	e5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = e5
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = uS
	e6 = 4693483842378399744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = e5
	mo = Fn10130(m, b+2496, b+2480)
	a = m.M
	if mo == 0 {
		goto e
	}
	uT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = uW
	Fn10157(m, b+11536, b+2464, 3152, 4782768)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e7
	Fn10157(m, b+11536, b+2448, 183536, 4781112)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = uY
	Fn10157(m, b+13600, b+2432, 111736, 4781184)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	uZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = u2
	Fn9900(m, b+13584, b+2416, b+2400)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if aa == 0 {
		goto dc
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if aa != 7 {
		goto T
	}
	if base.I32_trunc_sat_f64_u(aQ) != 0 {
		goto T
	}
dc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 0
	jZ = float64(0)
dd:
	if base.I32_trunc_sat_f64_u(jZ) == 0 {
		goto t
	}
de:
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = u4
	Fn10157(m, b+9392, b+2384, 139696, 4782840)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = u6
	mu = Fn10129(m, b+2368, 595928, 9)
	a = m.M
	if mu == 0 {
		goto t
	}
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = u8
	Fn10157(m, b+11536, b+2352, 3152, 4782912)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = e9
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u9
	if base.I32_wrap_i64(e9) != 1 {
		goto t
	}
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = vb
	Fn10157(m, b+11536, b+2336, 609552, 4782984)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fa
	mx = Fn10129(m, b+2320, 127384, 2)
	a = m.M
	if mx == 0 {
		goto df
	}
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = vd
	Fn10157(m, b+11536, b+2304, 3152, 4783056)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = fc
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ve
	if fc != 1 {
		goto dg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 1
	IR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_add(IR, float64(1))
U:
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = vx
	Fn10157(m, b+11536, b+2192, 594632, 4783200)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fh
	Fn10157(m, b+11536, b+2176, 183536, 4783272)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fj
	Fn10157(m, b+11536, b+2160, 111736, 4783344)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fl
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = vB
	Fn10157(m, b+11536, b+2144, 128032, 4783416)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = fn
	bp = 3
	Fn9120(m, b+9264, bp)
	a = m.M
	IT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	k = c + base.I32_trunc_sat_f64_u(IT)
	mH = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(mH)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693366194634227712
	IU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = IU
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(vC)
	IV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = IV
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(vD)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[465])))
	if bq != 0 {
		goto dh
	}
	mI = Fn10115(m, 636224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = base.F64_convert_i32_u(mI)
	fp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fp
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = vG
	Fn9394(m, b+11536, b+2128, 2388552, b+2112)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
di:
	vH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = vM
	Fn9901(m, b+11536, b+2096, b+2080, b+2064)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vO
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
V:
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ue
	Fn10157(m, b+9392, b+1936, 139696, 4782048)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ug
	l6 = Fn10129(m, b+1920, 595928, 9)
	a = m.M
	if l6 == 0 {
		goto h
	}
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ui
	Fn10157(m, b+11536, b+1904, 3152, 4782120)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eQ
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uj
	if eQ&4294967167 != 67 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(l1)
	bl = c + l1
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[468]))))
	IL = *(*float64)(unsafe.Add(a, uint32(bl)+uint32(_consts[469])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = IL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eR
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = uk
	Fn10157(m, b+11536, b+1888, 217808, 4782192)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eS
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = um
	Fn10157(m, b+11536, b+1872, 3152, 4782264)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = eV
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Z
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = uo
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eU
	Fn9870(m, b+8608, b+1856, b+1840, b+1824)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	if 1 < uint64(eW+-1) {
		goto dj
	}
	jX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	jY = float64(0)
	if base.F64_gt(jX, jY)|base.F64_lt(jX, jY) != 1 {
		goto i
	}
W:
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = uv
	Fn10157(m, b+11536, b+1776, 128032, 4782408)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eY
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ux
	Fn10157(m, b+11536, b+1760, 3152, 4782480)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = e0
	if 33030144 <= uint32(b+11536) {
		goto X
	}
	mf = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(mf-(b+11536)) < 131073 {
		goto X
	}
	Fn8678(m, b+11536)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
X:
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = uB
	Fn10157(m, b+11536, b+1744, 111656, 4782552)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e2
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = uD
	Fn10157(m, b+9296, b+1728, 3152, 4782624)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = uF
	bm = 5
	Fn9120(m, b+9248, bm)
	a = m.M
	IM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	g = c + base.I32_trunc_sat_f64_u(IM)
	mj = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(mj)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693429622711255040
	IN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = IN
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(uG)
	IO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = IO
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(uH)
	IP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = IP
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(uI)
	IQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = IQ
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(uJ)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[476])))
	if bn != 0 {
		goto dk
	}
	mk = Fn10115(m, 636168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = base.F64_convert_i32_u(mk)
	e4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e4
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = uM
	Fn9394(m, b+11536, b+1712, 2388480, b+1696)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
dl:
	mm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if mm == 0 {
		goto aZ
	}
	uN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = uQ
	Fn9166(m, b+11536, b+1680, 3152, b+1664, 4782696, 1)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	goto h
Y:
	if base.I32_trunc_sat_f64_u(jW) == 0 {
		goto h
	}
	goto V
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = U
	if base.I32_wrap_i64(U) != 7 {
		goto V
	}
	jW = aM
	goto Y
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
aa:
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = tF
	Fn10157(m, b+9392, b+688, 139696, 4781328)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = tH
	lK = Fn10129(m, b+672, 595928, 9)
	a = m.M
	if lK == 0 {
		goto j
	}
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = tJ
	Fn10157(m, b+11536, b+656, 3152, 4781400)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eB
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = tK
	if eB&4294967167 != 67 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(l1)
	bi = c + l1
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[468]))))
	IG = *(*float64)(unsafe.Add(a, uint32(bi)+uint32(_consts[469])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = IG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eC
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = tL
	Fn10157(m, b+11536, b+640, 217808, 4781472)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eD
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = tN
	Fn10157(m, b+11536, b+624, 3152, 4781544)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = eG
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = tP
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eF
	Fn9870(m, b+8656, b+608, b+592, b+576)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	if 1 < uint64(eH+-1) {
		goto dm
	}
	jU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	jV = float64(0)
	if base.F64_gt(jU, jV)|base.F64_lt(jU, jV) != 1 {
		goto k
	}
ab:
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = tW
	Fn10157(m, b+11536, b+528, 128032, 4781688)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eJ
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = tY
	Fn10157(m, b+11536, b+512, 3152, 4781760)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = eL
	if 33030144 <= uint32(b+11536) {
		goto ac
	}
	lT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(lT-(b+11536)) < 131073 {
		goto ac
	}
	Fn8678(m, b+11536)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
ac:
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t2
	Fn10157(m, b+11536, b+496, 111656, 4781832)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eN
	bj = 4
	Fn9120(m, b+9296, bj)
	a = m.M
	IH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	h = c + base.I32_trunc_sat_f64_u(IH)
	lW = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(lW)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693390796206899200
	II = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = II
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(t3)
	IJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = IJ
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(t4)
	IK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = IK
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(t5)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[485])))
	if bk != 0 {
		goto dn
	}
	lX = Fn10115(m, 636120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = base.F64_convert_i32_u(lX)
	eP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eP
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t8
	Fn9394(m, b+11536, b+480, 2388408, b+464)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
do:
	lZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if lZ == 0 {
		goto a0
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = uc
	Fn9166(m, b+11536, b+448, 3152, b+432, 4781904, 1)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	goto j
ad:
	if base.I32_trunc_sat_f64_u(jT) == 0 {
		goto j
	}
	goto aa
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = T
	if base.I32_wrap_i64(T) != 7 {
		goto aa
	}
	jT = aL
	goto ad
aD:
	if j != 195 {
		goto dp
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bh = lG
dq:
	if bh != 70 {
		goto e
	}
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = ez
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = tD
	eA = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = ez
	lI = Fn10130(m, b+7472, b+7456)
	a = m.M
	if lI != 0 {
		goto H
	}
	goto e
aC:
	if j != 195 {
		goto dr
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bg = lm
ds:
	if bg != 66 {
		goto e
	}
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = ei
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = s4
	ej = 4681477519000469504
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = ei
	lo = Fn10130(m, b+7440, b+7424)
	a = m.M
	if lo == 0 {
		goto e
	}
	s5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = s8
	Fn10157(m, b+11536, b+7408, 127160, 4785072)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = ek
	Fn10157(m, b+11536, b+7392, 183536, 4781112)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = ta
	Fn10157(m, b+13600, b+7376, 111736, 4781184)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	tb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = te
	Fn9900(m, b+13584, b+7360, b+7344)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if V == 0 {
		goto dt
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if V != 7 {
		W = V
		ao = aN
		goto af
	}
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		W = V
		ao = aN
		goto af
	}
dt:
	W = 7
	ao = float64(0)
af:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ao
	tf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = ti
	Fn10157(m, b+11536, b+7328, 131176, 4785144)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = em
	Fn10157(m, b+11536, b+7312, 183536, 4781112)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = tk
	Fn10157(m, b+13600, b+7296, 111736, 4781184)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	tl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = to
	Fn9900(m, b+13584, b+7280, b+7264)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if X == 0 {
		goto du
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if X != 7 {
		ax = X
		aP = aO
		goto ag
	}
	if base.I32_trunc_sat_f64_u(aO) != 0 {
		ax = X
		aP = aO
		goto ag
	}
du:
	ax = 7
	aP = float64(0)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aP
	if base.I32_wrap_i64(W) != 7 {
		goto dv
	}
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto g
	}
dv:
	eo = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = eo
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = tq
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = eo
	lx = Fn10154(m, b+7248, b+7232)
	a = m.M
	if lx != 0 {
		goto g
	}
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = ts
	Fn10157(m, b+11536, b+7216, 139696, 4785216)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = eq
	lz = Fn10129(m, b+7200, 595928, 9)
	a = m.M
	if lz == 0 {
		goto g
	}
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = tu
	Fn10157(m, b+11536, b+7184, 139696, 4785288)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = es
	lB = Fn10129(m, b+7168, 595928, 9)
	a = m.M
	if lB == 0 {
		goto g
	}
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = tw
	Fn10157(m, b+11536, b+7152, 3152, 4785360)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = eu
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = ty
	Fn10157(m, b+11536, b+7136, 3152, 4785432)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ew
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = tA
	Fn10157(m, b+11536, b+7120, 131160, 4785504)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ey
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = tB
	Q = base.I32_wrap_i64(ey)
	if Q|128 != 195 {
		goto b
	}
	IF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	r = c + base.I32_trunc_sat_f64_u(IF)
	lF = *(*int32)(unsafe.Add(a, uint32(r)))
	switch lF + -1 {
	case 0:
		goto cV
	case 1:
		goto cS
	case 2:
		goto cN
	default:
		goto b
	}
aB:
	if j != 195 {
		goto dw
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bf = lk
dx:
	switch bf&65535 + -84 {
	case 0:
		goto bd
	case 1:
		goto cZ
	default:
		goto e
	}
aA:
	if j != 195 {
		goto dy
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bd = ld
dz:
	be = bd & 65535
	if be == 80 {
		goto db
	}
	if be != 67 {
		goto e
	}
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = ee
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = sS
	ef = 4693430309906022400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ee
	lf = Fn10130(m, b+2048, b+2032)
	a = m.M
	if lf == 0 {
		goto e
	}
	sT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = sW
	Fn10157(m, b+11536, b+2016, 111688, 4781976)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eg
	Fn10157(m, b+11536, b+2000, 183536, 4781112)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = sY
	Fn10157(m, b+13600, b+1984, 111736, 4781184)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	sZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = s2
	Fn9900(m, b+13584, b+1968, b+1952)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if U == 0 {
		goto dA
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if U != 7 {
		goto Z
	}
	if base.I32_trunc_sat_f64_u(aM) != 0 {
		goto Z
	}
dA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 0
	jW = float64(0)
	goto Y
az:
	if j != 195 {
		goto dB
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bb = kW
dC:
	bc = bb & 65535
	switch bc + -79 {
	case 0:
		goto a2
	case 1:
		goto dD
	default:
	}
	if bc != 67 {
		goto e
	}
	dX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = dX
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = sn
	dY = 4693393338827538432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dX
	kY = Fn10130(m, b+800, b+784)
	a = m.M
	if kY == 0 {
		goto e
	}
	so = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = so
	sp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = sr
	Fn10157(m, b+11536, b+768, 111688, 4781256)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dZ
	Fn10157(m, b+11536, b+752, 183536, 4781112)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = st
	Fn10157(m, b+13600, b+736, 111736, 4781184)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = sx
	Fn9900(m, b+13584, b+720, b+704)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if T == 0 {
		goto dE
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if T != 7 {
		goto ae
	}
	if base.I32_trunc_sat_f64_u(aL) != 0 {
		goto ae
	}
dE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 0
	jT = float64(0)
	goto ad
ay:
	if j != 195 {
		goto dF
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	a9 = kT
dG:
	ba = a9 & 65535
	if ba == 83 {
		goto a3
	}
	if ba != 76 {
		goto e
	}
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = dV
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sj
	dW = 4693365232561553408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dV
	kV = Fn10130(m, b+192, b+176)
	a = m.M
	if kV == 0 {
		goto e
	}
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sl
	goto d
ax:
	if j != 195 {
		goto dH
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	a8 = kR
dI:
	switch a8&65535 + -76 {
	case 0:
		goto a8
	default:
		goto e
	case 4:
		goto a1
	}
dH:
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	a8 = kS
	goto dI
dF:
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	a9 = kU
	goto dG
dB:
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	bb = kX
	goto dC
dD:
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = d1
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = sz
	d2 = 4693483086464155648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d1
	k3 = Fn10130(m, b+1552, b+1536)
	a = m.M
	if k3 != 0 {
		goto c3
	}
	d3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = d3
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = sB
	d4 = 4693390796206899200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d3
	k4 = Fn10130(m, b+1104, b+1088)
	a = m.M
	if k4 == 0 {
		goto e
	}
	sC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = sF
	Fn10157(m, b+11536, b+1072, 111656, 4787160)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = d6
	sG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = sH
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d5
	Fn4060(m, b+9040, b+1056, b+1040)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	d7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = d7
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d7
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = sJ
	k7 = Fn10154(m, b+1024, b+1008)
	a = m.M
	if k7 != 0 {
		goto u
	}
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = sL
	Fn10157(m, b+11536, b+992, 139696, 4787232)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d9
	k9 = Fn10129(m, b+976, 595928, 9)
	a = m.M
	if k9 == 0 {
		goto u
	}
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = sN
	Fn10157(m, b+11536, b+960, 3152, 4787304)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eb
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = sO
	if eb&4294967167 != 67 {
		goto u
	}
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = sQ
	Fn10157(m, b+11536, b+944, 111688, 4787376)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ec
	lc = Fn10129(m, b+928, 352, 6)
	a = m.M
	if lc != 0 {
		goto bg
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
dy:
	le = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	bd = le
	goto dz
dw:
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	bf = ll
	goto dx
dr:
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	bg = ln
	goto ds
dp:
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	bh = lH
	goto dq
k:
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = tT
	Fn10157(m, b+11536, b+544, 3152, 4781616)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eI
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = tU
	if base.I32_wrap_i64(eI) != 1 {
		goto j
	}
	goto ab
dm:
	if eH == 0 {
		goto k
	}
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = tR
	lP = Fn10003(m, b+560)
	a = m.M
	if lP != 0 {
		goto ab
	}
	goto k
dn:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bk)
	goto do
i:
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = us
	Fn10157(m, b+11536, b+1792, 3152, 4782336)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eX
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ut
	if base.I32_wrap_i64(eX) != 1 {
		goto h
	}
	goto W
dj:
	if eW == 0 {
		goto i
	}
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = uq
	mb = Fn10003(m, b+1808)
	a = m.M
	if mb != 0 {
		goto W
	}
	goto i
dk:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bn)
	goto dl
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
T:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aa
	if base.I32_wrap_i64(aa) != 7 {
		goto de
	}
	jZ = aQ
	goto dd
df:
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = vk
	Fn10157(m, b+11536, b+2256, 3152, 4783128)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ay
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = vl
	if base.I32_wrap_i64(ay) != 4 {
		goto dJ
	}
	ff = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = ff
	fg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = fg
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = vn
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fg
	Fn9070(m, b+11536, 1, b+2224, b+2208)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = vp
dK:
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = vt
	goto U
dg:
	fd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = fd
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = fe
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = vg
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fe
	Fn9558(m, b+11536, b+2288, b+2272)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = vi
	goto U
dJ:
	if ay == 1 {
		bo = b + 9360
		goto dL
	}
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = vr
	Fn9067(m, b+11536, b+2240)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	bo = b + 11536
dL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 1
	IS = *(*float64)(unsafe.Add(a, uint32(bo)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_add(IS, float64(-1))
	goto dK
dh:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bq)
	goto di
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
R:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ab
	if base.I32_wrap_i64(ab) != 7 {
		goto c6
	}
	j0 = aR
	goto c5
c7:
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = wg
	Fn10157(m, b+11536, b+1312, 3152, 4783848)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = az
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = wh
	if base.I32_wrap_i64(az) != 4 {
		goto dM
	}
	fy = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = fy
	fz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = fz
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = wj
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fz
	Fn9070(m, b+11536, 1, b+1280, b+1264)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wl
dN:
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = wp
	goto S
c8:
	fw = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = fw
	fx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = fx
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = wc
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fx
	Fn9558(m, b+11536, b+1344, b+1328)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = we
	goto S
dM:
	if az == 1 {
		br = b + 9360
		goto dO
	}
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = wn
	Fn9067(m, b+11536, b+1296)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	br = b + 11536
dO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 1
	IX = *(*float64)(unsafe.Add(a, uint32(br)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_add(IX, float64(-1))
	goto dN
c9:
	*(*uint16)(unsafe.Add(a, uint32(bt)+6)) = uint16(bu)
	goto da
c1:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
c2:
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = xD
	Fn10157(m, b+11536, b+2640, 3152, 4784856)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ac
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = f1
	if base.I32_wrap_i64(ac) != 4 {
		goto dP
	}
	f2 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = f2
	f3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = f3
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = xF
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = f3
	Fn9070(m, b+11536, 2, b+2608, b+2592)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = xH
dQ:
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = xN
	Fn10157(m, b+11536, b+2576, 128032, 4784928)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f4
	bz = 3
	Fn9120(m, b+9264, bz)
	a = m.M
	Jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	l = c + base.I32_trunc_sat_f64_u(Jh)
	ny = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(ny)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4693366194634227712
	Ji = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = Ji
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(xO)
	Jj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = Jj
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(xP)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[562])))
	if bA != 0 {
		goto dR
	}
	nz = Fn10115(m, 636344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = base.F64_convert_i32_u(nz)
	f6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f6
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = xS
	Fn9394(m, b+11536, b+2560, 2388768, b+2544)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
dS:
	nB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if nB == 0 {
		goto aX
	}
	xT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = xW
	Fn9166(m, b+11536, b+2528, 3152, b+2512, 4785000, 1)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xY
	goto d
c0:
	w6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = w9
	Fn10157(m, b+11536, b+3008, 3152, 4784280)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fT
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = xb
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = fS
	Fn4060(m, b+9168, b+2992, b+2976)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	fU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = fU
	fV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = fU
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = xd
	nj = Fn10154(m, b+2960, b+2944)
	a = m.M
	if nj != 0 {
		goto ah
	}
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = xf
	Fn10157(m, b+11536, b+2928, 139696, 4784352)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fW
	nl = Fn10129(m, b+2912, 595928, 9)
	a = m.M
	if nl == 0 {
		goto ah
	}
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = xh
	Fn10157(m, b+11536, b+2896, 3152, 4784424)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aA
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = xi
	if 1 < uint64(aA+-1) {
		goto dT
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	j2 = float64(0)
	ap = base.F64_gt(j1, j2) | base.F64_lt(j1, j2) ^ 1
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(ap)
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = xm
	Fn10157(m, b+11536, b+2864, 128032, 4784496)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fY
	bv = 3
	Fn9120(m, b+11536, bv)
	a = m.M
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = xo
	I7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(I7))+24)) = 4693366194634227712
	I8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	np = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(I8))+16)) = uint8(np)
	I9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Ja = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(I9))+32)) = Ja
	Jb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Jb))+17)) = uint8(xp)
	Jc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	Jd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Jc))+40)) = Jd
	Je = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Je))+18)) = uint8(xq)
	Jf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	bw = c + base.I32_trunc_sat_f64_u(Jf)
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(bv)
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[567])))
	if bx != 0 {
		goto dU
	}
	nq = Fn10115(m, 636304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = base.F64_convert_i32_u(nq)
	f0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = f0
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = xt
	Fn9394(m, b+11536, b+2848, 2388696, b+2832)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
dV:
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = xv
	ns = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ns == 0 {
		goto aY
	}
	xw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = xz
	Fn9166(m, b+11536, b+2816, 3152, b+2800, 4784568, 1)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xB
	goto d
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
dT:
	if base.B2i32(aA == 0) != 0 {
		ap = 1
		goto ai
	}
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = xk
	nn = Fn10003(m, b+2880)
	a = m.M
	ap = base.B2i32(nn == 0)
	goto ai
dU:
	*(*uint16)(unsafe.Add(a, uint32(bw)+6)) = uint16(bx)
	goto dV
dP:
	if ac == 1 {
		by = b + 9360
		goto dW
	}
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = xJ
	Fn9067(m, b+11536, b+2624)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	by = b + 11536
dW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 1
	Jg = *(*float64)(unsafe.Add(a, uint32(by)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_neg(Jg)
	goto dQ
dR:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(bA)
	goto dS
cW:
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	bB = nE
	goto cX
cY:
	switch J + -60 {
	case 0:
		goto bC
	case 1:
		goto b
	case 2:
		goto bz
	default:
	}
	if J == 94 {
		goto b9
	}
	if J != 124 {
		goto b
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if base.I32_wrap_i64(f7) != 1 {
		goto b
	}
	xZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))))
	if xZ != 1 {
		goto b
	}
	if f7 == 1 {
		bC = b + 9088
		goto dX
	}
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = x1
	Fn9067(m, b+11536, b+5488)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	bC = b + 11536
dX:
	w = *(*float64)(unsafe.Add(a, uint32(bC)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto ct
	}
	b9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
	goto O
cT:
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	bD = nH
	goto cU
cO:
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	bH = nP
	goto cP
cQ:
	j3 = float64(0)
	goto cR
cK:
	if bM&-129 != 67 {
		goto b
	}
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if yO&4294967167 != 67 {
		goto b
	}
	yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = yS
	Fn9558(m, b+11536, b+5168, b+5152)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = yW
	Fn10157(m, b+11536, b+5136, 128032, 4785648)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gp
	bQ = 3
	Fn9120(m, b+11536, bQ)
	a = m.M
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = yY
	JI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JI))+24)) = 4693366194634227712
	JJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	n3 = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JJ))+16)) = uint8(n3)
	JK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	JL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JK))+32)) = JL
	JM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JM))+17)) = uint8(yZ)
	JN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	JO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JN))+40)) = JO
	JP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(JP))+18)) = uint8(y0)
	JQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	bR = c + base.I32_trunc_sat_f64_u(JQ)
	*(*uint16)(unsafe.Add(a, uint32(bR))) = uint16(bQ)
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[578])))
	if bS != 0 {
		goto dY
	}
	n4 = Fn10115(m, 636424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = base.F64_convert_i32_u(n4)
	gr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = gr
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = y3
	Fn9394(m, b+11536, b+5120, 2388912, b+5104)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	e = b + 9328
	goto c
P:
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = yC
	Fn9558(m, b+11536, b+5088, b+5072)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = yE
	goto cL
cM:
	*(*uint16)(unsafe.Add(a, uint32(bO)+6)) = uint16(bP)
	e = b + 9328
	goto c
dY:
	*(*uint16)(unsafe.Add(a, uint32(bR)+6)) = uint16(bS)
	e = b + 9328
	goto c
cI:
	*(*uint16)(unsafe.Add(a, uint32(bW)+6)) = uint16(bX)
	e = b + 9312
	goto c
cE:
	*(*uint16)(unsafe.Add(a, uint32(b1)+6)) = uint16(b2)
	e = b + 9312
	goto c
cA:
	*(*uint16)(unsafe.Add(a, uint32(b6)+6)) = uint16(b7)
	e = b + 9312
	goto c
cv:
	j5 = base.F64_add(aS, j4)
	goto cw
cq:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		cb = 0
		goto dZ
	}
	j6 = float64(4.294967296e+09)
	aT = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), j6)), x)
	if base.F64_lt(aT, float64(0)) != 0 {
		goto d0
	}
	j7 = aT
d1:
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j7))
dZ:
	cc = cb
	goto cr
d0:
	j7 = base.F64_add(aT, j6)
	goto d1
cs:
	*(*uint16)(unsafe.Add(a, uint32(ce)+6)) = uint16(cf)
	e = b + 9312
	goto c
cj:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		ch = 0
		goto d2
	}
	j8 = float64(4.294967296e+09)
	aU = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), j8)), y)
	if base.F64_lt(aU, float64(0)) != 0 {
		goto d3
	}
	j9 = aU
d4:
	ch = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j9))
d2:
	ci = ch
	goto ck
d3:
	j9 = base.F64_add(aU, j8)
	goto d4
cm:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		ck = 0
		goto d5
	}
	ka = float64(4.294967296e+09)
	aV = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), ka)), z)
	if base.F64_lt(aV, float64(0)) != 0 {
		goto d6
	}
	kb = aV
d7:
	ck = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kb))
d5:
	cl = ck
	goto cn
d6:
	kb = base.F64_add(aV, ka)
	goto d7
co:
	*(*uint16)(unsafe.Add(a, uint32(cn)+6)) = uint16(co)
	e = b + 9312
	goto c
cb:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		cq = 0
		goto d8
	}
	kc = float64(4.294967296e+09)
	aW = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), kc)), A)
	if base.F64_lt(aW, float64(0)) != 0 {
		goto d9
	}
	kd = aW
ea:
	cq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kd))
d8:
	cr = cq
	goto cc
d9:
	kd = base.F64_add(aW, kc)
	goto ea
ce:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		ct = 0
		goto eb
	}
	ke = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), ke)), B)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto ec
	}
	kf = aX
ed:
	ct = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kf))
eb:
	cu = ct
	goto cf
ec:
	kf = base.F64_add(aX, ke)
	goto ed
cg:
	*(*uint16)(unsafe.Add(a, uint32(cw)+6)) = uint16(cx)
	e = b + 9312
	goto c
b3:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		cz = 0
		goto ee
	}
	kg = float64(4.294967296e+09)
	aY = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), kg)), C)
	if base.F64_lt(aY, float64(0)) != 0 {
		goto ef
	}
	kh = aY
eg:
	cz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kh))
ee:
	cA = cz
	goto b4
ef:
	kh = base.F64_add(aY, kg)
	goto eg
b6:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		cC = 0
		goto eh
	}
	ki = float64(4.294967296e+09)
	aZ = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), ki)), D)
	if base.F64_lt(aZ, float64(0)) != 0 {
		goto ei
	}
	kj = aZ
ej:
	cC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kj))
eh:
	cD = cC
	goto b7
ei:
	kj = base.F64_add(aZ, ki)
	goto ej
b8:
	*(*uint16)(unsafe.Add(a, uint32(cF)+6)) = uint16(cG)
	e = b + 9312
	goto c
bV:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		cI = 0
		goto ek
	}
	kk = float64(4.294967296e+09)
	a0 = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), kk)), E)
	if base.F64_lt(a0, float64(0)) != 0 {
		goto el
	}
	kl = a0
em:
	cI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kl))
ek:
	cJ = cI
	goto bW
el:
	kl = base.F64_add(a0, kk)
	goto em
bY:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		cL = 0
		goto en
	}
	km = float64(4.294967296e+09)
	a1 = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), km)), F)
	if base.F64_lt(a1, float64(0)) != 0 {
		goto eo
	}
	kn = a1
ep:
	cL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kn))
en:
	cM = cL
	goto bZ
eo:
	kn = base.F64_add(a1, km)
	goto ep
b0:
	*(*uint16)(unsafe.Add(a, uint32(cO)+6)) = uint16(cP)
	e = b + 9312
	goto c
bN:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		cR = 0
		goto eq
	}
	ko = float64(4.294967296e+09)
	a2 = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), ko)), G)
	if base.F64_lt(a2, float64(0)) != 0 {
		goto er
	}
	kp = a2
es:
	cR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kp))
eq:
	cS = cR
	goto bO
er:
	kp = base.F64_add(a2, ko)
	goto es
bQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		cU = 0
		goto et
	}
	kq = float64(4.294967296e+09)
	a3 = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), kq)), H)
	if base.F64_lt(a3, float64(0)) != 0 {
		goto eu
	}
	kr = a3
ev:
	cU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kr))
et:
	cV = cU
	goto bR
eu:
	kr = base.F64_add(a3, kq)
	goto ev
bS:
	*(*uint16)(unsafe.Add(a, uint32(cX)+6)) = uint16(cY)
	e = b + 9312
	goto c
f:
	Lg = Fn17962(m, I, P)
	a = m.M
	ks = Lg
	goto bJ
bK:
	*(*uint16)(unsafe.Add(a, uint32(c3)+6)) = uint16(c4)
	e = b + 9312
	goto c
N:
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = BG
	BH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = BI
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = BJ
	o8 = Fn10149(m, b+5808, b+5792)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	c5 = base.B2i32(o8 == -1)
	goto bD
bE:
	*(*uint16)(unsafe.Add(a, uint32(c7)+6)) = uint16(c8)
	e = b + 9328
	goto c
M:
	BW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = BY
	BZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = BZ
	pf = Fn10149(m, b+5888, b+5872)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	c9 = base.B2i32(pf == 1)
	goto bA
bB:
	*(*uint16)(unsafe.Add(a, uint32(db)+6)) = uint16(dc)
	e = b + 9328
	goto c
L:
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = Cf
	Cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = Ch
	pn = Fn10149(m, b+6192, b+6176)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	dd = base.B2i32(uint32(pn) < 2)
	goto bx
by:
	*(*uint16)(unsafe.Add(a, uint32(df)+6)) = uint16(dg)
	e = b + 9328
	goto c
bv:
	*(*uint16)(unsafe.Add(a, uint32(dk)+6)) = uint16(dl)
	e = b + 9328
	goto c
bs:
	*(*uint16)(unsafe.Add(a, uint32(dn)+6)) = uint16(do)
	e = b + 9328
	goto c
bo:
	kt = float64(0)
	goto bp
bq:
	*(*uint16)(unsafe.Add(a, uint32(ds)+6)) = uint16(dt)
	e = b + 9328
	goto c
bh:
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Dm
	Fn9872(m, b+11536, b+896)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Dn
	Do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Do
	goto bi
bj:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(dv)
	goto bk
K:
	DM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = DN
	Fn10157(m, b+11536, b+3776, 151544, 4787736)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ae
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = h0
	if ae == 0 {
		goto G
	}
	if ae != 7 {
		goto ew
	}
	Mx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.I32_trunc_sat_f64_u(Mx) == 0 {
		goto G
	}
ew:
	p1 = 0
	p2 = *(*int32)(unsafe.Add(a, _consts[601]))
	p3 = Fn10113(m, p2+7734, p1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(p3)
	dw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if dw == 81 {
		goto ex
	}
	if dw != 72 {
		goto ey
	}
	My = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	p4 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(My))+12))
	if p4 == 0 {
		goto ez
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = h1
	Fn10157(m, b+9248, b+3616, 97256, 4787880)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = h3
	DO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = DO
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = DP
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = DQ
	DR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = DR
	Fn9870(m, b+9296, b+3600, b+3584, b+3568)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
eA:
	DW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = DX
	goto q
eB:
	if base.I32_wrap_i64(aB) != 1 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(kv) != 0 {
		goto p
	}
	goto K
be:
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = DJ
	DK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = DK
	Fn9872(m, b+11536, b+4896)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aB
	DL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = DL
	kv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if aB != 1 {
		goto eB
	}
	kw = kv
	goto bf
ey:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ia
	Fn10157(m, b+9008, b+3504, 97256, 6272880)
	a = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ic
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = D7
	D8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = D9
	Fn9870(m, b+11536, b+3488, b+3472, b+3456)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Ea
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Eb
	goto q
ex:
	DY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = DZ
	Fn8778(m, b+7792, b+3760)
	a = m.M
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604])))
	if 1 < uint64(h5+-1) {
		goto eC
	}
	kx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	ky = float64(0)
	if base.F64_gt(kx, ky)|base.F64_lt(kx, ky) == 1 {
		goto aj
	}
	goto r
ez:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = af
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = DS
	DT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = DU
	DV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = DV
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = af
	Fn8733(m, b+9296, b+3552, b+3536, b+3520)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	goto eA
aj:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = h6
	Fn10157(m, b+9248, b+3728, 97256, 4787952)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = h8
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = D3
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = D5
	Fn9870(m, b+9296, b+3712, b+3696, b+3680)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	goto F
eC:
	if h5 == 0 {
		goto r
	}
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = D0
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = D1
	p8 = Fn10003(m, b+3744)
	a = m.M
	if p8 == 0 {
		goto r
	}
	goto aj
J:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = ag
	if base.I32_wrap_i64(ag) != 7 {
		goto bc
	}
	kz = a4
	goto ba
I:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = ah
	if base.I32_wrap_i64(ah) != 7 {
		goto a7
	}
	kA = a5
	goto a5
ak:
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Fn
	goto E
v:
	iW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = iW
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = Fk
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Fl
	iX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = iW
	Fn9179(m, b+9264, b+3344, b+3328)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	goto ak
aP:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = iS
	Fn10157(m, b+8896, b+3216, 97264, 6272952)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	iU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = iU
	iV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = iV
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = Fe
	Ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = Ff
	Fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = Fg
	Fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = Fh
	Fn9870(m, b+11536, b+3200, b+3184, b+3168)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	Fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Fj
	goto E
aO:
	E8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = E8
	E9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = E9
	Fn8778(m, b+7728, b+3440)
	a = m.M
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	if 1 < uint64(iL+-1) {
		goto eD
	}
	kB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[613])))
	kC = float64(0)
	if base.F64_gt(kB, kC)|base.F64_lt(kB, kC) == 1 {
		goto al
	}
	goto v
aQ:
	iJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = iJ
	E4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = E4
	E5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = E5
	iK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = iJ
	Fn9192(m, b+9264, b+3248, b+3232)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	goto aR
al:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = iM
	Fn10157(m, b+9024, b+3408, 97264, 4788096)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	iO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = iO
	iP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = iQ
	Fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = Fd
	Fn9870(m, b+9264, b+3392, b+3376, b+3360)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	goto ak
eD:
	if iL == 0 {
		goto v
	}
	Fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = Fb
	qL = Fn10003(m, b+3424)
	a = m.M
	if qL == 0 {
		goto v
	}
	goto al
aS:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(dz)
	goto aT
aU:
	Fn10017(m, 42, 96824)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	FI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = FJ
	Fn9872(m, b+11536, b+4864)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	FK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = FK
	FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = FL
	goto aK
aL:
	FR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = FR
	FS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = FS
	Fn9872(m, b+11536, b+4832)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aC
	FT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = FT
	if base.I32_wrap_i64(aC) != 4 {
		goto eE
	}
	i3 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = i3
	i4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = i4
	FU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = FU
	FV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = FV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = i4
	Fn9070(m, b+11536, 1, b+4800, b+4784)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	FW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = FW
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = FX
	goto aM
eE:
	if aC == 1 {
		ar = b + 9328
		goto D
	}
	FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = FY
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = FZ
	Fn9067(m, b+11536, b+4816)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	ar = b + 11536
	goto D
aN:
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = F4
	F5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = F5
	Fn10157(m, b+11536, b+4736, 151544, 4788456)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aj
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = i5
	if aj == 0 {
		goto am
	}
	if aj != 7 {
		goto eF
	}
	MG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if base.I32_trunc_sat_f64_u(MG) == 0 {
		goto am
	}
eF:
	q8 = 0
	q9 = *(*int32)(unsafe.Add(a, _consts[601]))
	ra = Fn10113(m, q9+7735, q8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(ra)
	dA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if dA == 81 {
		goto eG
	}
	if dA != 72 {
		goto eH
	}
	MH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	rb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(MH))+12))
	if rb == 0 {
		goto eI
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = i6
	Fn10157(m, b+9296, b+4576, 266656, 4788600)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = i8
	F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = F6
	F7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = F7
	F8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = F8
	F9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = F9
	Fn9870(m, b+11536, b+4560, b+4544, b+4528)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	Ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Ga
	Gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Gb
eJ:
	Gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Gi
	Gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Gj
an:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if 1 < uint64(jf+-1) {
		goto eK
	}
	kF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	kG = float64(0)
	if base.F64_gt(kF, kG)|base.F64_lt(kF, kG) == 1 {
		goto ao
	}
ap:
	GM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = GM
	GN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = GN
	Fn10157(m, b+11536, b+4384, 151544, 4788744)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = jh
	ji = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ji
	jj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = jg
	Fn9878(m, b+11536, b+4368, b+4352)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = jk
	Fn10157(m, b+11536, b+4336, 151264, 4788816)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = jm
	GO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = GO
	GP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = GP
	Fn10157(m, b+11536, b+4320, 607280, 4788888)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aF
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = jo
	jp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = jo
	if base.I32_wrap_i64(aF) == 72 {
		goto eL
	}
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = GQ
	GR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = GR
	Fn9115(m, b+11536, b+4304)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = jq
	Fn10116(m, b+4288)
	a = m.M
eL:
	MI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	as = base.I32_trunc_sat_f64_u(MI)
	i = 0
	q = float64(1)
eM:
	rs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if rs != 72 {
		goto eN
	}
	rt = *(*int32)(unsafe.Add(a, uint32(c+as)))
	if rt <= i {
		goto w
	}
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	at = dB + as
	ru = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(ru) <= uint32(i) {
		goto eO
	}
	rv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(i) < uint32(rv) {
		goto eP
	}
eO:
	js = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = js
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = js
l:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ju
	GS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = GS
	if base.I32_wrap_i64(ju) != 0 {
		goto eQ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = base.F64_convert_i32_u(as)
	jv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = jv
	GT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = GT
	Fn9424(m, b+11536, b+4240, i)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	GU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = GU
	GV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = GV
eQ:
	K = b + 9312
	R = i + 1
x:
	aG = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = aG
	Fn10157(m, b+11536, b+4224, 183536, 4781112)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	G1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = G1
	G2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = G2
	Fn10157(m, b+13600, b+4208, 111736, 4781184)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	G3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = G3
	G4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = G4
	G5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = G5
	G6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = G6
	Fn9900(m, b+13584, b+4192, b+4176)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if am == 0 {
		goto eR
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if am != 7 {
		an = am
		a7 = a6
		goto aq
	}
	if base.I32_trunc_sat_f64_u(a6) != 0 {
		an = am
		a7 = a6
		goto aq
	}
eR:
	an = 7
	a7 = float64(0)
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = an
	if 2 < uint64(an) {
		goto eS
	}
	dF = 1
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	kK = float64(0)
	if base.F64_gt(kJ, kK)|base.F64_lt(kJ, kK) == dF {
		goto ar
	}
	aw = dF
as:
	N = aw
	O = 7
m:
	HN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if HN != 0 {
		goto eT
	}
	MM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if base.I32_trunc_sat_f64_u(MM) == 0 {
		goto eU
	}
eT:
	Fn10117(m)
	a = m.M
	HO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = HO
	HP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = HP
	Fn9116(m, b+11536, b+3872)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
eU:
	if N == 0 {
		goto eV
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
at:
	GI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = GI
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = GJ
	goto an
y:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = al
	GC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = GC
	GD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = GD
	GE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = GE
	GF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = GF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = al
	Fn9629(m, b+11536, b+4624, b+4608, b+4592)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	GG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = GG
	GH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = GH
	goto at
am:
	Fn10017(m, 42, 97192)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = je
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = je
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = jd
	Fn10157(m, b+8896, b+4464, 266656, 6273024)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	Gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = Gu
	Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = Gv
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = Gw
	Gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = Gx
	Gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = Gy
	Gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = Gz
	Fn9870(m, b+11536, b+4448, b+4432, b+4416)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	GA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = GA
	GB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = GB
	goto an
eG:
	Gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = Gk
	Gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = Gl
	Fn8778(m, b+7616, b+4720)
	a = m.M
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684])))
	if 1 < uint64(ja+-1) {
		goto eW
	}
	kD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[685])))
	kE = float64(0)
	if base.F64_gt(kD, kE)|base.F64_lt(kD, kE) == 1 {
		goto au
	}
	goto y
eI:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = ak
	Gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = Gc
	Gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = Gd
	Ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = Ge
	Gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = Gf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = ak
	Fn9195(m, b+11536, b+4512, b+4496, b+4480)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Gg
	Gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Gh
	goto eJ
au:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = jb
	Fn10157(m, b+11536, b+4688, 266656, 4788672)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = aD
	Go = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = Go
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = Gp
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = Gq
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = Gr
	Fn9870(m, b+11536, b+4672, b+4656, b+4640)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	Gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Gs
	Gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Gt
	goto at
eW:
	if ja == 0 {
		goto y
	}
	Gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = Gm
	Gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = Gn
	rf = Fn10003(m, b+4704)
	a = m.M
	if rf == 0 {
		goto y
	}
	goto au
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
eK:
	if jf == 0 {
		goto ap
	}
	GK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = GK
	GL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = GL
	rm = Fn10003(m, b+4400)
	a = m.M
	if rm == 0 {
		goto ap
	}
	goto ao
w:
	N = 0
	O = 0
	goto m
eN:
	GW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = GW
	GX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = GX
	Fn9207(m, b+9008, b+4272)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	MJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	dC = 2
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	au = dD + base.I32_trunc_sat_f64_u(MJ)
	rz = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(rz) <= uint32(dC) {
		goto eX
	}
	rA = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(dC) < uint32(rA) {
		goto eY
	}
eX:
	jw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = jw
n:
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708])))
	if 1 < uint64(jy+-1) {
		goto eZ
	}
	kH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[709])))
	kI = float64(0)
	if base.F64_gt(kH, kI)|base.F64_lt(kH, kI) == 1 {
		goto w
	}
	K = b + 9008
	R = i
	goto x
eP:
	rw = *(*int32)(unsafe.Add(a, uint32(at)+4))
	t = *(*int64)(unsafe.Add(a, uint32(dB+rw+i<<3)))
	if t == 0 {
		jt = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = jt
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = jt
		goto l
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = t
		goto l
	}
	if t&4398046511104 != 0 {
		Fn9998(m, b+11536, t)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
eY:
	rB = *(*int32)(unsafe.Add(a, uint32(au)+4))
	u = *(*int64)(unsafe.Add(a, uint32(dD+rB+16)))
	if u == 0 {
		jx = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = jx
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = jx
		goto n
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = u
		goto n
	}
	if u&4398046511104 != 0 {
		Fn9998(m, b+7568, u)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto n
eZ:
	dE = b + 9008
	if jy == 0 {
		K = dE
		R = i
		goto x
	}
	GY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = GY
	GZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = GZ
	rC = Fn10003(m, b+4256)
	a = m.M
	if rC != 0 {
		goto w
	}
	K = dE
	R = i
	goto x
ar:
	G9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = G9
	Ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = Ha
	Fn10157(m, b+11536, b+4144, 139696, 4788960)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = jz
	S = 1
	aI = 7
	rI = Fn10129(m, b+4128, 595928, 9)
	a = m.M
	if rI == 0 {
		N = S
		O = aI
		goto m
	}
	Hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = Hb
	Hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = Hc
	Fn10157(m, b+11536, b+4112, 3152, 4789032)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aJ
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = jB
	L = base.I32_wrap_i64(aJ)
	if uint32(L+-1) < 2 {
		goto z
	}
	if L == 67 {
		goto z
	}
	if L == 195 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 2
	dG = base.B2i32(2 < uint32(L&-5)) & base.B2i32(L&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_convert_i32_u(dG)
	if dG == 0 {
		N = S
		O = aI
		goto m
	}
	jC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = jC
	Hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = Hd
	He = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = He
	jD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = jC
	rK = Fn10154(m, b+4096, b+4080)
	a = m.M
	if rK == 0 {
		aw = S
		goto as
	}
z:
	Hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = Hf
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = Hg
	Fn10157(m, b+11536, b+4064, 151544, 4789104)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = jE
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	dH = base.I32_wrap_i64(jE)
	if dH != 72 {
		goto e0
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto av
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto av
	}
	s = base.I32_trunc_sat_f64_u(q)
e1:
	if 2147483646 < uint32(s) {
		goto aw
	}
	if base.F64_ne(q, base.F64_convert_i32_u(s)) != 0 {
		goto aw
	}
	MK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	dJ = base.I32_trunc_sat_f64_u(MK)
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	av = dK + dJ
	rM = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(rM) <= uint32(s) {
		goto e2
	}
	rN = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(s) < uint32(rN) {
		goto e3
	}
e2:
	jF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = jF
o:
	rP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if rP != 0 {
		goto e4
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = base.F64_convert_i32_u(dJ)
	jH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = jH
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = Hi
	Fn9424(m, b+11536, b+3952, s)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	Hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Hj
	Hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Hk
e4:
	Hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Hl
	Hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Hm
A:
	HD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = HD
	HE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = HE
	Fn10157(m, b+11536, b+3936, 151264, 4789176)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aK
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = jI
	if base.I32_wrap_i64(aK) != 0 {
		goto e5
	}
	ML = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if base.I32_trunc_sat_f64_u(ML) == 0 {
		N = S
		O = aI
		goto m
	}
e5:
	HF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = HF
	HG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = HG
	HH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = HH
	HI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = HI
	HJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = HJ
	HK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = HK
	Fn9941(m, b+11536, b+3920, b+3904, b+3888)
	a = m.M
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	HL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = HL
	HM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = HM
	i = R
	q = base.F64_add(q, float64(1))
	goto eM
eS:
	G7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = G7
	G8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = G8
	rG = Fn10003(m, b+4160)
	a = m.M
	if rG != 0 {
		goto ar
	}
	aw = 1
	goto as
e0:
	if dH&-129 != 67 {
		goto e6
	}
	Hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = Hr
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = Hs
	Ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = Ht
	Hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = Hu
	Fn9060(m, b+11536, b+4016, b+4000)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	Hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Hv
	Hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Hw
	goto A
av:
	if base.F64_gt(q, float64(0)) != 0 {
		goto e7
	}
	dI = 0
e8:
	s = dI
	goto e1
e7:
	dI = -1
	goto e8
aw:
	Hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = Hn
	Ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = Ho
	Hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = Hp
	Hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = Hq
	Fn9878(m, b+9264, b+3984, b+3968)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto A
e3:
	rO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	v = *(*int64)(unsafe.Add(a, uint32(dK+rO+s<<3)))
	if v == 0 {
		jG = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = jG
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = jG
		goto o
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = v
		goto o
	}
	if v&4398046511104 != 0 {
		Fn9998(m, b+9248, v)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto o
e6:
	Hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = Hx
	Hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = Hy
	Hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = Hz
	HA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = HA
	Fn9878(m, b+11536, b+4048, b+4032)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	HB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = HB
	HC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = HC
	goto A
eV:
	HQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = HQ
	HR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = HR
	HS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = HS
	HT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = HT
	Fn10157(m, b+11536, b+3856, 128032, 4789248)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = jJ
	dL = 3
	Fn9120(m, b+11536, dL)
	a = m.M
	HU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = HU
	HV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = HV
	MN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(MN))+24)) = 4693366194634227712
	MO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	rY = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(MO))+16)) = uint8(rY)
	MP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	MQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(MP))+32)) = MQ
	MR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	HW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(MR))+17)) = uint8(HW)
	MS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	MT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(MS))+40)) = MT
	MU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	HX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(MU))+18)) = uint8(HX)
	MV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	dM = c + base.I32_trunc_sat_f64_u(MV)
	*(*uint16)(unsafe.Add(a, uint32(dM))) = uint16(dL)
	dN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[726])))
	if dN != 0 {
		goto e9
	}
	rZ = Fn10115(m, 637304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = base.F64_convert_i32_u(rZ)
	jL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = jL
	HY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = HY
	HZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = HZ
	H0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = H0
	Fn9394(m, b+11536, b+3840, 2390496, b+3824)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
fa:
	H1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = H1
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = H2
	r1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r1 == 0 {
		goto fb
	}
	H3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = H3
	H4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = H4
	H5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = H5
	H6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = H6
	Fn9166(m, b+11536, b+3808, 3152, b+3792, 4789320, 1)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	H7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H7
	H8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H8
	goto d
e9:
	*(*uint16)(unsafe.Add(a, uint32(dM)+6)) = uint16(dN)
	goto fa
fb:
	Fn10017(m, 42, 96824)
	a = m.M
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	If = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = If
	Ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = Ig
	Ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = Ih
	Ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = Ii
	r5 = Fn10149(m, b+5968, b+5952)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	dO = base.B2i32(r5 < 1)
	goto aH
aI:
	*(*uint16)(unsafe.Add(a, uint32(dQ)+6)) = uint16(dR)
	e = b + 9328
	goto c
}
func Fn4059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bh, a, bi, bj, bk, bl, bm, bn, d, O, u, e, P, bo, bp, Q int32
	var bq, v, br, bs, bt, R, bu, bv, bw, i, r, bx, S, by, bz, T int32
	var w, bA, bB, bC, U, bD, bE, bF, x, bG, bH, V, bI, y, z, W int32
	var A, g, X, bJ, bK, Y, bL, bM, bN, bO, Z, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, B, b3, aa, ab, j, ac, C int32
	var b4, b5, b6, ad, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, ae, h, cv, af int32
	var cw, cx, cy, cz, cA, cB, s, cC, cD, cE, cF, cG, cH int32
	var c, cI, cJ, cK, cL, ag, ah, cM, cN, cO, cP, k, cQ, cR, cS, cT int64
	var l, ai, aj, cU, cV, cW, cX, cY, ak, al, cZ, am, c0, c1, D, an int64
	var ao, c2, c3, ap, aq, E, ar, c4, c5, c6, c7, c8, t, n, as, at int64
	var au, c9, da, av, aw, db, dc, dd, ax, F, de, ay, df, dg, az, G int64
	var H, dh, di, dj, dk, aA, aB, aC, dl, dm, dn, do, o, dp, dq, dr int64
	var ds, p, aD, aE, dt, du, dv, dw, dx, dy, dz, aF, dA, dB, dC, dD int64
	var dE, aG, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, aH, dQ, dR int64
	var dS, I, dT, aI, aJ, dU, dV, dW, dX, dY, dZ, d0, d1, aK, d2, q int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, aL, aM, el, aN, em, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew, aO, aP, ex, ey, aQ, aR, ez, eA, eB, eC, eD, eE, aS, eF, aT int64
	var eG, eH, eI, eJ, eK, aU, aV, eL, eM, eN, eO, aW, aX, eP, eQ, J int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, aY, aZ, e8, e9, a0, a1, fa, fb, fc, fd, fe, a2, ff, fg, fh int64
	var fi, fj, fk, fl, a3, a4, fm, a5, fn, K, L, fo, fp, fq, fr, a6 int64
	var a7, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, a8, a9, fC, fD, fE, fF, fG, fH, N, ba, fI, bb, bc, f float64
	var fJ, fK, fL, fM, fN, bd, be, fO, fP, fQ, fR, fS, bf, bg, fT, fU float64
	var fV, fW, fX float64
	bh = m.G0
	a = bh - 3760
	m.G0 = a
	if 33030144 <= uint32(a+1696) {
		goto u
	}
	bi = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bi-(a+1696)) < 131073 {
		goto u
	}
	Fn8678(m, a+1696)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
u:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	cI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cJ
	Fn10157(m, a+1680, a+1232, 127048, 4779096)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cL
	Fn10157(m, a+1664, a+1216, 622128, 4779168)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ag
	fA = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	ah = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1672)))
	if ah == 72 {
		goto F
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cN
	Fn9115(m, a+1648, a+1200)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cP
	Fn10116(m, a+1184)
	b = m.M
F:
	bn = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	O = base.I32_trunc_sat_f64_u(fA)
	u = d + O
	e = bn
b:
	if ah != 72 {
		goto G
	}
	P = *(*int32)(unsafe.Add(b, uint32(u)))
	if P <= e {
		goto d
	}
	if uint32(P) <= uint32(e) {
		goto e
	}
	bo = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(bo) <= uint32(e) {
		goto e
	}
	bp = *(*int32)(unsafe.Add(b, uint32(u)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bp+e<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = k
f:
	al = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = al
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cZ
	if base.I32_wrap_i64(al) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(O)
	am = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = am
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c0
	Fn9424(m, a+1616, a+1120, e)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
I:
	i = e + 1
g:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c1
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = D
	an = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = an
	r = base.I32_wrap_i64(an)
	if uint32(r+-80) < 12 {
		as = D
		goto v
	}
	fD = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	ao = 0
	if r == 72 {
		t = ao
		goto h
	}
	if r == 195 {
		t = ao
		goto h
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c3
	Fn9115(m, a+3744, a+1104)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ap
	Fn10116(m, a+1088)
	b = m.M
	fE = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	S = base.I32_trunc_sat_f64_u(fE)
	E = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	ar = E & 4294967295
	if ar != 0 {
		goto J
	}
	if S == 0 {
		t = E
		goto h
	}
J:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c5
	Fn8912(m, a+3744, a+1056)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c7
	Fn9207(m, a+3744, a+1040)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	fF = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	x = base.B2i32(ar == 0) | base.B2i32(S != 0)
	N = fF
	G = c8
	H = E
w:
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = G
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = N
	if H != 0 {
		goto K
	}
	if x == 0 {
		goto L
	}
K:
	Fn10117(m)
	b = m.M
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = di
	Fn9116(m, a+3744, a+960)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
L:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dk
	Fn10157(m, a+3744, a+944, 623648, 4779240)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aB
	ba = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = ba
	V = 0
	aC = aB & 4294967295
	if aC == 72 {
		y = V
		goto M
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dm
	Fn9115(m, a+1568, a+928)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = do
	Fn10116(m, a+912)
	b = m.M
	fI = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	y = base.I32_trunc_sat_f64_u(fI)
M:
	z = d + y
	W = base.I32_trunc_sat_f64_u(ba)
	A = d + W
	g = V
x:
	if aC != 72 {
		goto N
	}
	X = *(*int32)(unsafe.Add(b, uint32(A)))
	if X <= g {
		goto i
	}
	if uint32(X) <= uint32(g) {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if uint32(bJ) <= uint32(g) {
		goto j
	}
	bK = *(*int32)(unsafe.Add(b, uint32(A)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+bK+g<<3)))
	if o == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(o) {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = o
k:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = a4
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = fm
	if base.I32_wrap_i64(a4) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(W)
	a5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a5
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = fn
	Fn9424(m, a+1520, a+128, g)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
P:
	s = g + 1
l:
	K = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	fo = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = fp
	Fn4061(m, a+1504, l1, a+112, a+96)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(b, uint32(a)+1512))
	if cD != 7 {
		goto Q
	}
	fX = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	if base.I32_trunc_sat_f64_u(fX) == 0 {
		g = s
		goto x
	}
Q:
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fr
	Fn10157(m, a+3744, a+80, 594416, 4780464)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a6
	Fn10157(m, a+1488, a+64, 183536, 4780536)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ft
	Fn10157(m, a+1472, a+48, 111736, 4780608)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a))) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fz
	Fn9901(m, a+3744, a+32, a+16, a)
	b = m.M
	cH = m.ExcPending
	if cH == 0 {
		g = s
		goto x
	}
a:
	return
e:
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = ak
	goto f
d:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if cW != 0 {
		goto R
	}
	fC = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	if base.I32_trunc_sat_f64_u(fC) == 0 {
		goto S
	}
R:
	Fn10117(m)
	b = m.M
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cY
	Fn9116(m, a+3744, a+1136)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
S:
	m.G0 = a + 3760
	return
G:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cR
	Fn9207(m, a+3744, a+1168)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cT
	fB = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	v = d + base.I32_trunc_sat_f64_u(fB)
	br = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(br) < 3 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(bs) <= 2 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(b, uint32(v)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+bt)+16))
	if l == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(l) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = l
n:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if 1 < uint64(aj+-1) {
		goto U
	}
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) != 1 {
		i = e
		goto g
	}
	goto d
H:
	if k&4398046511104 != 0 {
		Q = a + 3744
		*(*int64)(unsafe.Add(b, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
m:
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ai
	goto n
T:
	if l&4398046511104 != 0 {
		R = a + 1376
		*(*int64)(unsafe.Add(b, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto n
U:
	if aj == 0 {
		i = e
		goto g
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cV
	bu = Fn10003(m, a+1152)
	b = m.M
	if bu == 0 {
		i = e
		goto g
	}
	goto d
c:
	F = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = F
	de = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = de
	if base.I32_wrap_i64(F) != 0 {
		az = F
		goto V
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(T)
	ay = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ay
	df = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = df
	Fn9424(m, a+1584, a+1072, 1)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	az = dg
V:
	fH = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	x = 0
	N = fH
	G = az
	H = t
	goto w
o:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = ax
	goto c
v:
	if r&-129 != 67 {
		goto W
	}
	at = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = at
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = au
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = au
	Fn9060(m, a+3744, a+992, a+976)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
X:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	fG = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	x = 0
	N = fG
	G = dd
	H = as
	goto w
h:
	if r != 72 {
		as = t
		goto v
	}
	T = base.I32_trunc_sat_f64_u(fD)
	w = d + T
	bA = *(*int32)(unsafe.Add(b, uint32(w)))
	if uint32(bA) < 2 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if uint32(bB) <= 1 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(b, uint32(w)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+bC)+8))
	if n == 0 {
		goto o
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(b, uint32(a)+3752)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+3744)) = n
		goto c
	}
	if n&4398046511104 != 0 {
		U = a + 3744
		*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
W:
	av = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = av
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aw
	db = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aw
	Fn9878(m, a+3744, a+1024, a+1008)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto X
j:
	a3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = a3
	goto k
i:
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if dv != 0 {
		goto Y
	}
	if y == 0 {
		goto Z
	}
Y:
	Fn10117(m)
	b = m.M
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dx
	Fn9116(m, a+3744, a+864)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
Z:
	f = float64(0)
aa:
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dz
	Fn10157(m, a+3744, a+848, 622176, 4780680)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aF
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dA
	if base.I32_wrap_i64(aF) != 72 {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 1
	fJ = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	bS = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(fJ))))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(bS)
ac:
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = f
	aG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = aG
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if dF != aG {
		goto ad
	}
	fK = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	if base.F64_lt(f, fK) != 0 {
		goto y
	}
ae:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eE
	Fn10157(m, a+3744, a+784, 622144, 4790256)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	fQ = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = fQ
	aS = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aS
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = eF
	Fn10157(m, a+3744, a+768, 139696, 4790328)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	fR = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = fR
	aT = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aT
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = eG
	cj = Fn10129(m, a+752, 123728, 2)
	b = m.M
	if cj == 0 {
		e = i
		goto b
	}
	eH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eK
	Fn10157(m, a+3744, a+736, 97168, 4790400)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aV
	eL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = eM
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aU
	Fn4060(m, a+1408, a+720, a+704)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(b, uint32(a)+1416))
	if cm != 7 {
		goto af
	}
	fS = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	if base.I32_trunc_sat_f64_u(fS) == 0 {
		e = i
		goto b
	}
af:
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = eO
	Fn10157(m, a+3744, a+688, 139696, 4790472)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aW
	co = Fn10129(m, a+672, 595928, 9)
	b = m.M
	if co == 0 {
		e = i
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4607182418800017408
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eQ
	Fn10157(m, a+3744, a+656, 3152, 4790544)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = J
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = eR
	if 1 < uint64(J+-1) {
		goto ag
	}
	bf = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto z
	}
A:
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = eZ
	Fn10157(m, a+3744, a+608, 127056, 4790688)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = e1
ah:
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = e7
	Fn10157(m, a+3744, a+592, 111736, 4790760)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aY
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = e9
	Fn10157(m, a+3744, a+576, 128032, 4790832)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = a0
	ae = 5
	Fn9120(m, a+3744, ae)
	b = m.M
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fb
	fT = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	h = d + base.I32_trunc_sat_f64_u(fT)
	*(*int64)(unsafe.Add(b, uint32(h)+32)) = 4693384474015039488
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = 4686656218767294464
	cv = 50115
	*(*uint16)(unsafe.Add(b, uint32(h)+16)) = uint16(cv)
	fU = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	*(*float64)(unsafe.Add(b, uint32(h)+40)) = fU
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*uint8)(unsafe.Add(b, uint32(h)+18)) = uint8(fc)
	fV = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	*(*float64)(unsafe.Add(b, uint32(h)+48)) = fV
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*uint8)(unsafe.Add(b, uint32(h)+19)) = uint8(fd)
	fW = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	*(*float64)(unsafe.Add(b, uint32(h)+56)) = fW
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*uint8)(unsafe.Add(b, uint32(h)+20)) = uint8(fe)
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(ae)
	af = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[733])))
	if af != 0 {
		goto ai
	}
	cw = Fn10115(m, 637344)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(cw)
	a2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a2
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fh
	Fn9394(m, a+3744, a+560, 2390568, a+544)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
aj:
	cy = *(*int32)(unsafe.Add(b, uint32(a)+1592))
	if cy == 0 {
		goto ak
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fl
	Fn9166(m, a+3744, a+528, 622144, a+512, 4790904, 1)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	e = i
	goto b
N:
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dq
	Fn9207(m, a+3744, a+896)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ds
	bM = *(*int32)(unsafe.Add(b, uint32(z)))
	if uint32(bM) < 3 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(bN) <= 2 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(b, uint32(z)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+bO)+16))
	if p == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(p) {
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = p
q:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if 1 < uint64(aE+-1) {
		goto am
	}
	bb = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		s = g
		goto l
	}
	goto i
O:
	if o&4398046511104 != 0 {
		Y = a + 3744
		*(*int64)(unsafe.Add(b, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
p:
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aD
	goto q
al:
	if p&4398046511104 != 0 {
		Z = a + 1296
		*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto q
am:
	if aE == 0 {
		s = g
		goto l
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = du
	bP = Fn10003(m, a+880)
	b = m.M
	if bP == 0 {
		s = g
		goto l
	}
	goto i
ab:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dC
	Fn9872(m, a+3744, a+832)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dE
	goto ac
y:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dL
	Fn10157(m, a+1552, a+496, 139696, 4780752)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dN
	bX = Fn10129(m, a+480, 600896, 8)
	b = m.M
	if bX == 0 {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = f
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dP
	Fn10157(m, a+3744, a+464, 622176, 4780824)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aH
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dQ
	if base.I32_wrap_i64(aH) != 72 {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 1
	fL = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	bZ = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(fL))))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(bZ)
	B = a + 1488
B:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 1
	fN = *(*float64)(unsafe.Add(b, uint32(B)))
	bd = base.F64_add(fN, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = bd
	be = bd
ap:
	if base.F64_eq(f, be) != 0 {
		goto C
	}
an:
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d1
	Fn10157(m, a+3744, a+384, 622176, 4780896)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aK
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = f
	aa = base.I32_wrap_i64(aK)
	if aa != 72 {
		goto aq
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto D
	}
	j = base.I32_trunc_sat_f64_u(f)
ar:
	if 2147483646 < uint32(j) {
		goto E
	}
	if base.F64_ne(f, base.F64_convert_i32_u(j)) != 0 {
		goto E
	}
	fO = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	ac = base.I32_trunc_sat_f64_u(fO)
	C = d + ac
	b4 = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(b4) <= uint32(j) {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(b5) <= uint32(j) {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(C)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+b6+j<<3)))
	if q == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(q) {
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = q
s:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aM
	el = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = el
	if base.I32_wrap_i64(aM) != 0 {
		goto at
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(ac)
	aN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aN
	em = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = em
	Fn9424(m, a+3744, a+272, j)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = eo
at:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eq
t:
	er = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = er
	es = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eu
	Fn4003(m, a+1456, l1, a+256, a+240)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(b, uint32(a)+1464))
	if cc != 7 {
		goto au
	}
	fP = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	if base.I32_trunc_sat_f64_u(fP) == 0 {
		goto C
	}
au:
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ew
	Fn10157(m, a+3744, a+224, 594632, 4790040)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aO
	Fn10157(m, a+1536, a+208, 183536, 4790112)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ey
	Fn10157(m, a+3744, a+192, 111736, 4790184)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aR
	ez = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aQ
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eC
	Fn9901(m, a+3744, a+176, a+160, a+144)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
C:
	f = base.F64_add(f, float64(1))
	goto aa
ad:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dJ
	bU = Fn10149(m, a+816, a+800)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != -1 {
		goto ae
	}
	goto y
ao:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dS
	Fn9872(m, a+3744, a+448)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = I
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dT
	if base.I32_wrap_i64(I) != 4 {
		goto av
	}
	aI = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aJ
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aJ
	Fn9070(m, a+3744, 1, a+416, a+400)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dX
	fM = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	be = fM
	goto ap
av:
	if I == 1 {
		B = a + 1488
		goto B
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dZ
	Fn9067(m, a+3744, a+432)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	B = a + 3744
	goto B
r:
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = aL
	goto s
aq:
	if aa&-129 != 67 {
		goto aw
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ec
	Fn9060(m, a+3744, a+336, a+320)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ee
	goto t
D:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ax
	}
	ab = 0
ay:
	j = ab
	goto ar
ax:
	ab = -1
	goto ay
E:
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d6
	Fn9878(m, a+3744, a+304, a+288)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = d8
	goto t
as:
	if q&4398046511104 != 0 {
		ad = a + 3744
		*(*int64)(unsafe.Add(b, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto s
aw:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ei
	Fn9878(m, a+3744, a+368, a+352)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ek
	goto t
z:
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = eV
	Fn10157(m, a+3744, a+624, 127032, 4790616)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eX
	goto ah
ag:
	if J == 0 {
		goto A
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = eT
	cq = Fn10003(m, a+640)
	b = m.M
	if cq == 0 {
		goto A
	}
	goto z
ai:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(af)
	goto aj
ak:
	Fn10017(m, 42, 96824)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bO, b, bP, bQ, bR, ab, d, ac, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, ad, C, h, ae, b9, ca, af int32
	var cb, D, cc, cd, ce, ag, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var u, v, cp, ah, cq, cr, ai, E, cs, ct, cu, aj, cv, cw, cx, F int32
	var cy, cz, cA, ak, G, i, al, cB, cC, am, cD, cE, H, cF, cG, cH int32
	var an, cI, w, cJ, cK, ao, I, e, ap, cL, cM, aq, cN, J, cO, cP int32
	var cQ, ar, cR, cS, cT, t, x, cU, as, cV, at, K, cW, cX, cY, au int32
	var cZ, c0, c1, av, c2, c3, c4, c5, c6, c7, c8 int32
	var c, c9, da, db, dc, aw, dd, de, df, dg, dh, di, dj, dk, ax, ay int64
	var dl, dm, az, aA, dn, do, aB, aC, dp, dq, aD, aE, dr, ds, aF, aG int64
	var dt, du, aH, aI, aJ, aK, dv, dw, dx, dy, k, dz, dA, dB, dC, l int64
	var aL, aM, dD, dE, dF, dG, dH, aN, f, dI, dJ, dK, g, dL, dM, dN int64
	var dO, j, dP, dQ, dR, dS, dT, dU, dV, dW, aO, aP, dX, aQ, dY, dZ int64
	var L, aR, aS, d0, d1, aT, aU, N, aV, d2, d3, d4, d5, d6, z, n int64
	var aW, aX, aY, d7, d8, aZ, a0, d9, ea, eb, a1, O, ec, a2, ed, ee int64
	var a3, P, Q, ef, eg, eh, ei, a4, a5, a6, ej, ek, el, em, o, en int64
	var R, a7, eo, ep, S, eq, er, T, p, a8, a9, es, et, y, eu, ba int64
	var bb, bc, ev, ew, ex, ey, q, ez, eA, eB, eC, r, bd, be, eD, eE int64
	var eF, eG, eH, bf, bg, eI, bh, eJ, eK, U, bi, bj, eL, eM, bk, bl int64
	var V, bm, eN, eO, A, s, W, bn, eP, eQ, bo, bp, bq, eR, eS, eT int64
	var eU, br, bs, eV, bt, eW, eX, eY, X, eZ, e0, bu, e1, e2, e3, e4 int64
	var bv, bw, e5, e6, bx, e7, e8, e9, fa, by, bz, fb, fc, fd, fe, ff int64
	var bA int64
	var bB, bC, fg, fh, bD, bE, fi, fj, fk, fl, fm, fn, Y, bF, fo, bG float64
	var fp, Z, aa, fq, bH, bI, B, bJ, fr, bK, bL, fs, ft, fu, bM, bN float64
	var fv float64
	bO = m.G0
	b = bO - 3920
	m.G0 = b
	if 33030144 <= uint32(b+1872) {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bP-(b+1872)) < 131073 {
		goto B
	}
	Fn8678(m, b+1872)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
B:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	bR = 0
	ab = *(*int32)(unsafe.Add(a, _consts[601]))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = bR
K:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dc
	Fn4059(m, b+1856, l1, b+1248, b+1232)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(aw+-1) {
		goto L
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto C
	}
D:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	m.G0 = b + 3920
	return
a:
	return
C:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dg
	Fn10157(m, b+1840, b+1200, 127048, 4790976)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = di
	Fn5570(m, b+1552, l1, b+1184)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dk
	Fn10157(m, b+1552, b+1168, 127048, 4791048)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ax
	Fn5743(m, b+1552, b+1152)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dm
	Fn10157(m, b+1552, b+1136, 127048, 4791120)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = az
	Fn5744(m, b+1552, b+1120)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = do
	Fn10157(m, b+1552, b+1104, 127048, 4791192)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aB
	Fn5745(m, b+1552, l1, b+1088)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dq
	Fn10157(m, b+1552, b+1072, 127048, 4791264)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aD
	Fn5746(m, b+1552, l1, b+1056)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ds
	Fn10157(m, b+1552, b+1040, 127048, 4791336)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aF
	Fn5747(m, b+1552, l1, b+1024)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = du
	Fn10157(m, b+1552, b+1008, 127048, 4791408)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aH
	Fn10157(m, b+1824, b+992, 622128, 4791480)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aJ
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1832)))
	if aK == 72 {
		goto M
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dw
	Fn9115(m, b+1808, b+976)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dy
	Fn10116(m, b+960)
	a = m.M
M:
	ad = base.I32_trunc_sat_f64_u(fg)
	C = d + ad
	h = 0
E:
	if aK != 72 {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if ae <= h {
		goto e
	}
	if uint32(ae) <= uint32(h) {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(b9) <= uint32(h) {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+ca+h<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = k
g:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aP
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dX
	if base.I32_wrap_i64(aP) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(ad)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dY
	Fn9424(m, b+1776, b+640, h)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
P:
	u = h + 1
h:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dZ
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = L
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aR
	v = base.I32_wrap_i64(aR)
	if uint32(v+-80) < 12 {
		aW = L
		goto F
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	aS = 0
	if v == 72 {
		z = aS
		goto i
	}
	if v == 195 {
		z = aS
		goto i
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d1
	Fn9115(m, b+1552, b+624)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aT
	Fn10116(m, b+608)
	a = m.M
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ah = base.I32_trunc_sat_f64_u(fk)
	N = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	aV = N & 4294967295
	if aV != 0 {
		goto Q
	}
	if ah == 0 {
		z = N
		goto i
	}
Q:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d3
	Fn8912(m, b+1552, b+576)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d5
	Fn9207(m, b+1552, b+560)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	F = base.B2i32(aV == 0) | base.B2i32(ah != 0)
	P = d6
	Y = fl
	Q = N
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = Y
	if Q != 0 {
		goto R
	}
	if F == 0 {
		goto S
	}
R:
	Fn10117(m)
	a = m.M
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eg
	Fn9116(m, b+1552, b+480)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
S:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ei
	Fn10157(m, b+1552, b+464, 623648, 4791552)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a5
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bF
	a6 = a5 & 4294967295
	if a6 == 72 {
		goto T
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ek
	Fn9115(m, b+1728, b+448)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = em
	Fn10116(m, b+432)
	a = m.M
T:
	ak = base.I32_trunc_sat_f64_u(bF)
	G = d + ak
	i = 0
H:
	if a6 != 72 {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if al <= i {
		goto j
	}
	if uint32(al) <= uint32(i) {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(cB) <= uint32(i) {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+cC+i<<3)))
	if o == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(o) {
		goto V
	}
	S = 1
	Z = base.F64_reinterpret_i64(o)
I:
	y = S
	B = Z
	w = i + 1
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eu
	Fn10157(m, b+1552, b+352, 623672, 4791624)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bb
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bJ
	bc = bb & 4294967295
	if bc == 72 {
		goto W
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ew
	Fn9115(m, b+1680, b+336)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ey
	Fn10116(m, b+320)
	a = m.M
W:
	ao = base.I32_trunc_sat_f64_u(bJ)
	I = d + ao
	e = 0
l:
	if bc != 72 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if ap <= e {
		goto m
	}
	if uint32(ap) <= uint32(e) {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(cL) <= uint32(e) {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+cM+e<<3)))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = q
o:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bg
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eI
	if base.I32_wrap_i64(bg) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(ao)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eJ
	Fn9424(m, b+1648, b+256, e)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
Z:
	t = e + 1
p:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eK
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = U
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bi
	x = base.I32_wrap_i64(bi)
	if uint32(x+-80) < 12 {
		W = U
		goto J
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	bj = 0
	if x == 72 {
		A = bj
		goto q
	}
	if x == 195 {
		A = bj
		goto q
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eM
	Fn9115(m, b+1552, b+240)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	Fn10116(m, b+224)
	a = m.M
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	as = base.I32_trunc_sat_f64_u(fu)
	V = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	bm = V & 4294967295
	if bm != 0 {
		goto aa
	}
	if as == 0 {
		A = V
		goto q
	}
aa:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eO
	Fn9207(m, b+1632, b+192)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	av = base.B2i32(bm == 0) | base.B2i32(as != 0)
	bu = V
ab:
	if bu != 0 {
		goto ac
	}
	if av == 0 {
		goto ad
	}
ac:
	Fn10117(m)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e2
	Fn9116(m, b+1552, b+112)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
ad:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e4
	Fn10157(m, b+1552, b+96, 622760, 4791696)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e6
	Fn9886(m, b+1344, b+80, b+64)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(bx+-1) {
		goto ae
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		e = t
		goto l
	}
r:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fa
	Fn10157(m, b+1552, b+32, 623672, 4791768)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b))) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fc
	Fn9905(m, b+1552, b+16, b)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	e = t
	goto l
L:
	if aw == 0 {
		goto D
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = de
	bT = Fn10003(m, b+1216)
	a = m.M
	if bT == 0 {
		goto D
	}
	goto C
f:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aO
	goto g
e:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if dF != 0 {
		goto af
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.I32_trunc_sat_f64_u(fi) == 0 {
		goto ag
	}
af:
	Fn10117(m)
	a = m.M
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dH
	Fn9116(m, b+1552, b+912)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
ag:
	if ac&1 != 0 {
		goto ah
	}
	ch = Fn10113(m, ab+7703, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(ch)
	aN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aN
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	Fn5731(m, b+1552, b+896, l1, b+880, b+864, b+848, b+832)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn10113(m, ab+7657, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(cj)
ai:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dS
	Fn5550(m, b+1552, b+736, l1, b+720, b+704, b+688)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dU
	Fn1991(m, b+1552, l1, b+672)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dW
	Fn5741(m, b+1552, l1, b+656)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ac = 1
	goto K
N:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dA
	Fn9207(m, b+1552, b+944)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dC
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	D = d + base.I32_trunc_sat_f64_u(fh)
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(cc) < 3 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(cd) <= 2 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(D)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+ce)+16))
	if l == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(l) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = l
t:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(aM+-1) {
		goto ak
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		u = h
		goto h
	}
	goto e
O:
	if k&4398046511104 != 0 {
		af = b + 1552
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
s:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aL
	goto t
aj:
	if l&4398046511104 != 0 {
		ag = b + 1520
		*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto t
ak:
	if aM == 0 {
		u = h
		goto h
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dE
	cf = Fn10003(m, b+928)
	a = m.M
	if cf == 0 {
		u = h
		goto h
	}
	goto e
ah:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	Fn5731(m, b+1552, b+816, l1, b+800, b+784, b+768, b+752)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto ai
c:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = O
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ec
	if base.I32_wrap_i64(O) != 0 {
		a3 = O
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(ai)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ed
	Fn9424(m, b+1744, b+592, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	a3 = ee
al:
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	F = 0
	P = a3
	Y = fn
	Q = z
	goto G
u:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a1
	goto c
F:
	if v&-129 != 67 {
		goto am
	}
	aX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aY
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aY
	Fn9060(m, b+1552, b+512, b+496)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
an:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	F = 0
	P = eb
	Y = fm
	Q = aW
	goto G
i:
	if v != 72 {
		aW = z
		goto F
	}
	ai = base.I32_trunc_sat_f64_u(fj)
	E = d + ai
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(cs) < 2 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(ct) <= 1 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+cu)+8))
	if n == 0 {
		goto u
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1552)) = n
		goto c
	}
	if n&4398046511104 != 0 {
		aj = b + 1552
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
am:
	aZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a0
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a0
	Fn9878(m, b+1552, b+544, b+528)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto an
j:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if fd != 0 {
		goto ao
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.I32_trunc_sat_f64_u(fv) == 0 {
		h = u
		goto E
	}
ao:
	Fn10117(m)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ff
	Fn9116(m, b+1552, b+384)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	h = u
	goto E
U:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = er
	Fn9207(m, b+1552, b+416)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	H = d + base.I32_trunc_sat_f64_u(fq)
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(cF) < 3 {
		goto v
	}
	cG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(cG) <= 2 {
		goto v
	}
	cH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+cH)+16))
	if p == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(p) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = p
w:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(a9+-1) {
		goto aq
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) != 1 {
		y = T
		B = aa
		w = i
		goto k
	}
	goto j
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(ak)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eo
	Fn9424(m, b+1552, b+368, i)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	S = ep
	Z = fp
	goto I
V:
	if o&4398046511104 == 0 {
		goto ar
	}
	am = b + 1552
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	en = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	R = en
	bG = fo
as:
	if base.I32_wrap_i64(R) != 0 {
		S = R
		Z = bG
		goto I
	}
	goto b
ar:
	R = int64(uint64(o)>>43) & 255
	bG = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto as
v:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = a8
	goto w
ap:
	if p&4398046511104 != 0 {
		an = b + 1440
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto w
aq:
	if a9 == 0 {
		y = T
		B = aa
		w = i
		goto k
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = et
	cI = Fn10003(m, b+400)
	a = m.M
	if cI != 0 {
		goto j
	}
	y = T
	B = aa
	w = i
	goto k
n:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bf
	goto o
m:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if eF != 0 {
		goto at
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(fs) == 0 {
		i = w
		goto H
	}
at:
	Fn10117(m)
	a = m.M
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eH
	Fn9116(m, b+1552, b+272)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	i = w
	goto H
X:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eA
	Fn9207(m, b+1552, b+304)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eC
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	J = d + base.I32_trunc_sat_f64_u(fr)
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cO) < 3 {
		goto x
	}
	cP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(cP) <= 2 {
		goto x
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+cQ)+16))
	if r == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(r) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = r
y:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(be+-1) {
		goto av
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		t = e
		goto p
	}
	goto m
Y:
	if q&4398046511104 != 0 {
		aq = b + 1552
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
x:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bd
	goto y
au:
	if r&4398046511104 != 0 {
		ar = b + 1408
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto y
av:
	if be == 0 {
		t = e
		goto p
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eE
	cR = Fn10003(m, b+288)
	a = m.M
	if cR == 0 {
		t = e
		goto p
	}
	goto m
z:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e0
	av = 0
	bu = X
	goto ab
d:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bs
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eV
	if base.I32_wrap_i64(bs) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(at)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bt
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eW
	Fn9424(m, b+1600, b+208, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
aw:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eY
	X = A
	goto z
A:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = br
	goto d
J:
	if x&-129 != 67 {
		goto ax
	}
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bn
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eQ
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	Fn9060(m, b+1616, b+144, b+128)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	X = W
	goto z
q:
	if x != 72 {
		W = A
		goto J
	}
	at = base.I32_trunc_sat_f64_u(ft)
	K = d + at
	cW = *(*int32)(unsafe.Add(a, uint32(K)))
	if cW == 0 {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if cX == 0 {
		goto A
	}
	cY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+cY)))
	if s == 0 {
		goto A
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1552)) = s
		goto d
	}
	if s&4398046511104 != 0 {
		au = b + 1552
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto d
ax:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bp
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bq
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	Fn9878(m, b+1552, b+176, b+160)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eU
	X = W
	goto z
ae:
	if bx == 0 {
		goto r
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e8
	c5 = Fn10003(m, b+48)
	a = m.M
	if c5 != 0 {
		e = t
		goto l
	}
	goto r
	goto r
}
func Fn9847(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, b, c, d int32
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(e - b)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		d = c
	} else {
		if base.I64_extend_i32_s(c-b) <= l1 {
			d = c
		} else {
			d = b + base.I32_wrap_i64(l1)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	return
}

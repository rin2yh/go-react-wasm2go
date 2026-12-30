package p15

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p14"
	"unsafe"
)

func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, dJ, aP, ao, u, dK, bn, b, ad, bo, aQ, aR, aS, aT, aU, C int32
	var A, D, E, F, G, Q, ap, aq, ar, as, dL, K, z, dM, aV, R int32
	var S, dN, dO, at, ae, af, dP, dQ, aW, dR, dS, bp, dT, bq, br, dU int32
	var dV, dW, bs, bt, dX, dY, bu, aX, aY, ag, bv, dZ, d0, bw, d1, bx int32
	var d2, by, bz, T, w, aZ, U, V, W, L, X, Y, ah, d3, a0, d4 int32
	var d5, d6, d7, d8, d9, bA, bB, bC, bD, bE, bF, bG, ea, eb, bH, a1 int32
	var a2, ai, bI, ec, ed, bJ, ee, bK, ef, bL, bM, f, c, bN, q, r int32
	var g, h, i, j, k, l, e, n, o, au, s, eg, eh, ei, bO, ej int32
	var ek, bP, el, bQ, bR, em, en, bS, a3, t, eo, ep, eq, er, es, et int32
	var bT, Z, eu, ev, x, bU, a4, ew, ex, ey, bV, ez, eA, eB, eC, eD int32
	var bW, eE, bX, bY, eF, eG, eH, eI, eJ, bZ, eK, eL, eM, b0, aa, eN int32
	var eO, y, b1, a5, eP, eQ, eR, b2, eS, eT, eU, eV, eW, eX, b3, eY int32
	var b4, b5, b6, av, aj, eZ, aw, e0, e1, N, e2, e3, b7, e4, e5, b8 int32
	var e6, b9, ca, e7, e8, a6, cb, e9, fa, fb, fc, fd, I, cc, fe, ff int32
	var cd, fg, fh, fi, ce, fj, fk, a7, fl, fm, ak, fn, a8, fo, cf, fp int32
	var cg, ch, fq, fr, fs, ci, ft, cj, ck, fu, fv, fw, fx, fy, fz, fA int32
	var fB, ax, ab, al, am, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var fC, fD, fE, fF, fG, cl, fH, fI, cm, cn, a9, co, cp, fJ, ba, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var cq, bb, H, bc, ac, cr, f1, f2, f3, J, f4, cs, ct, f5, f6, cu float64
	var d, p, cv, f7, cw, f8, cx, f9, bd, ga, gb, gc, cy, cz, gd, ge float64
	var gf, cA, aJ, gg, gh, gi, gj, gk, gl, gm, gn, gp, cB, be, gq, gr float64
	var gs, cC, gt, cD, cE, cF, gu, gv, cG, gw, cH, gx, bf, cI, gy, gz float64
	var cJ, gA, cK, gB, gC, gD, gE, gF, cL, cM, gG, gH, aK, aL, bg, cN float64
	var gI, gJ, gK float64
	var v, gL, gM, cO, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, cP, gX int64
	var gY, an, bh, cQ, cR, gZ, g0, g1, g2, cS, cT, g3, g4, g5, cU, cV int64
	var g6, g7, g8, bi, g9, ha, hb, cW, hc, hd, he, hf, hg, hh, hi, aM int64
	var cX, hj, cY, hk, hl, cZ, hm, bj, c0, hn, ho, c1, O, c2, c3, hp int64
	var hq, hr, hs, ht, c4, c5, c6, hu, hv, c7, c8, hw, c9, hx, hy, hz int64
	var hA, da, hB, db, hC, hD, hE, hF, hG, hH, dc, aN, hI, hJ, hK, dd int64
	var hL, de, df, hM, hN, hO, hP, hQ, hR, dg, P, dh, di, hS, hT, hU int64
	var hV, hW, dj, hX, hY, hZ, h0, h1, h2, h3, h4, dk, dl, h5, dm, dn int64
	var h6, h7, h8, do, dp, h9, ia, dq, dr, ib, ic, id, ie, ds, ig, ih int64
	var ii, dt, ij, du, dv, ik, il, im, dw, dx, in, io, ip, bk, iq, ir int64
	var dy, is, it, iu, iv, dz, dA, dB, iw, ix, iy, dC, dD, iz, iA, iB int64
	var dE, iC, iD, iE, dF, iF, iG, iH, iI, iJ, iK, iL, iM, dG, iN, iO int64
	var iP, iQ, iR, iS, bl, bm, iT, iU, dH, aO, iV, iW, iX, iY, iZ, i0 int64
	var dI int64
	_, _, _, _, _, _, _, _, _ = dW, dY, dZ, eb, ec, e9, fb, fl, fA
	B = 0
	cq = float64(0)
	dJ = m.G0
	aP = dJ - 1936
	m.G0 = aP
	ao = l0
	u = l1
	dK = l2
	bn = l3
	b = aP
	ad = aP + 1672
	bo = -1
	aQ = B
	aR = B
	aS = B
	aT = B
	aU = B
	bb = cq
	C = B
	A = B
	D = B
	H = cq
	E = B
	F = B
	G = B
	Q = B
	ap = B
	aq = B
	ar = B
	as = B
Q:
	switch bo + -1 {
	case 0:
		T = aQ
		w = aR
		aZ = aS
		U = aT
		V = aU
		J = bb
		W = Q
		L = ap
		X = aq
		Y = ar
		goto n
	case 1:
		f = aQ
		c = aR
		bN = aS
		q = aT
		r = aU
		d = bb
		g = C
		h = D
		p = H
		i = E
		j = F
		k = G
		l = Q
		e = ap
		n = aq
		o = ar
		au = as
		goto o
	default:
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = v
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = v
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	z = K + u
	dM = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+176)) = uint8(dM)
	*(*int64)(unsafe.Add(a, uint32(z)+168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = v
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+128)))
	bc = *(*float64)(unsafe.Add(a, uint32(z)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = base.I64_extend_i32_u(aV) & 255
	R = z + 128
	S = z + 120
	ac = base.F64_convert_i32_u(u)
	if 1 < uint32((aV+-1)&255) {
		goto R
	}
	cr = float64(0)
	if base.F64_gt(bc, cr)|base.F64_lt(bc, cr) == 1 {
		goto p
	}
f:
	f0 = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	if f0 == 0 {
		goto S
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = i0
T:
	m.G0 = b + 1936
	return
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	goto U
b:
	goto V
a:
	fI = int32(m.ExcTag)
	iY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fI == 0 {
		goto W
	}
	m.ExcPending = 1
X:
	return
q:
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1640))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = bg
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bm
	if 1 < uint64(bm+-1) {
		goto Y
	}
	cN = float64(0)
	if base.F64_gt(bg, cN)|base.F64_lt(bg, cN) == 1 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
	fG = 2
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(fG)
Z:
	cl = aI & 1
	if cl != 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = aK
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(cl)
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iX
	Fn2499(m, b+16)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto b
t:
	fn = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(fn)
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = ak
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	a8 = au & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(a8)
	fo = 0
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	if cf == fo {
		goto u
	}
	if uint32(u) < uint32(cf) {
		goto aa
	}
	fp = *(*int32)(unsafe.Add(a, _consts[2]))
	cg = int32(uint32(u) >> 5)
	ch = fp + cg&134217472 + cg&224
	iN = *(*int64)(unsafe.Add(a, uint32(ch)))
	iO = *(*int64)(unsafe.Add(a, uint32(ch)+16))
	if iN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(u)>>4)))%64))&(iO^-1) == 0 {
		goto u
	}
aa:
	fq = *(*int32)(unsafe.Add(a, _consts[3]))
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(fq+int32(uint32(u)>>9)))) = uint8(fr)
u:
	*(*float64)(unsafe.Add(a, uint32(i))) = p
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(g)
	if uint32(g&255) < 3 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(a8)
	fs = 0
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	if ci == fs {
		goto g
	}
	if uint32(u) < uint32(ci) {
		goto ab
	}
	ft = *(*int32)(unsafe.Add(a, _consts[2]))
	cj = int32(uint32(u) >> 5)
	ck = ft + cj&134217472 + cj&224
	iP = *(*int64)(unsafe.Add(a, uint32(ck)))
	iQ = *(*int64)(unsafe.Add(a, uint32(ck)+16))
	if iP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(u)>>4)))%64))&(iQ^-1) == 0 {
		goto g
	}
ab:
	fu = *(*int32)(unsafe.Add(a, _consts[3]))
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(fu+int32(uint32(u)>>9)))) = uint8(fv)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	fw = 2
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(fw)
	fx = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if fx != 1 {
		goto ac
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(a8)
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b))) = iS
	Fn2499(m, b)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto b
h:
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = fm + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = 3
	ak = a7
	goto t
ad:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = cJ
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dA
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dB
	if dA != 72 {
		goto ae
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cJ))))
	cd = 0
	cK = base.F64_convert_i32_u(fe)
af:
	if cd != 0 {
		goto v
	}
	if base.F64_ne(cK, float64(0)) != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 0
ag:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iB
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dE
	if base.I32_wrap_i64(dE) != 7 {
		goto ah
	}
	gB = *(*float64)(unsafe.Add(a, uint32(b)+1464))
	if base.I32_trunc_sat_f64_u(gB) == 0 {
		goto ai
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	iC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = iC
	gC = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = I
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iE
	Fn2612(m, b+1080, b+128, 71064, 1092320)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dF
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iF
	if dF != 1 {
		goto aj
	}
	ce = b + 1584
ak:
	gD = *(*float64)(unsafe.Add(a, uint32(ce)))
	iI = *(*int64)(unsafe.Add(a, uint32(l)))
	if iI != 1 {
		goto al
	}
	gE = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	cL = gE
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	cM = base.F64_sub(gD, cL)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = I
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iM
	Fn406(m, b+1032, u, b+80, cM)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = 0
	dG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dG
	gG = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dG
	a7 = I
	goto h
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = 4607182418800017408
	dz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dz
	gz = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dz
	a7 = cc
	goto h
x:
	gy = *(*float64)(unsafe.Add(a, uint32(c)+296))
	if base.I32_trunc_sat_f64_u(gy) == 0 {
		goto ad
	}
	cc = I
	goto w
y:
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	if fd != 7 {
		cc = t
		goto w
	}
	I = t
	goto x
an:
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = fc + -1
	iu = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iu
	iv = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iv
	ax = T
	ab = w
	al = U
	am = V
	aK = J
	ay = C
	az = A
	aA = D
	aL = H
	aB = E
	aC = F
	aD = G
	aE = W
	aF = L
	aG = X
	aH = Y
	aI = ah
	goto q
o:
	if bN != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	s = au & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g2
	Fn404(m, b+1400, u, b+832)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	cv = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = cv
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cS
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cT
	if cS != 72 {
		goto ap
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cv))))
	bO = 0
	cw = base.F64_convert_i32_u(eh)
aq:
	if bO != 0 {
		goto z
	}
	if base.F64_ne(cw, float64(0)) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 0
ar:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g8
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bi
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = f8
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(bi)
	if uint32(base.I32_wrap_i64(bi)) < 3 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	ek = 0
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	if bP == ek {
		goto i
	}
	if uint32(u) < uint32(bP) {
		goto as
	}
	el = *(*int32)(unsafe.Add(a, _consts[2]))
	bQ = int32(uint32(u) >> 5)
	bR = el + bQ&134217472 + bQ&224
	g9 = *(*int64)(unsafe.Add(a, uint32(bR)))
	ha = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	if g9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(u)>>4)))%64))&(ha^-1) == 0 {
		goto i
	}
as:
	em = *(*int32)(unsafe.Add(a, _consts[3]))
	en = 1
	*(*uint8)(unsafe.Add(a, uint32(em+int32(uint32(u)>>9)))) = uint8(en)
i:
	cx = *(*float64)(unsafe.Add(a, uint32(c)+296))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	if bS != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(cx) != 0 {
		goto A
	}
	hb = *(*int64)(unsafe.Add(a, uint32(e)))
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	cI = f9
	cb = A
	dy = hb
at:
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cI
	*(*int64)(unsafe.Add(a, uint32(e))) = dy
	I = cb
	goto x
n:
	ah = base.B2i32(aZ == 0)
	if aZ != 0 {
		goto an
	}
	d3 = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+112)) = uint8(d3)
	*(*int64)(unsafe.Add(a, uint32(w)+104)) = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+96)))
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(a0) & 255
	f4 = *(*float64)(unsafe.Add(a, uint32(w)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = f4
	if 1 < uint32((a0+-1)&255) {
		goto au
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto B
	}
j:
	d8 = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+272)) = uint8(d8)
	*(*int64)(unsafe.Add(a, uint32(w)+264)) = 4607182418800017408
	d9 = 0
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	bB = bA + 1
	*(*int32)(unsafe.Add(a, _consts[4])) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = d9
	bC = w + 288
	bD = w + 280
	bE = w + 272
	bF = w + 264
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+288)))
	cu = *(*float64)(unsafe.Add(a, uint32(w)+280))
	ea = *(*int32)(unsafe.Add(a, _consts[7]))
	if bA < ea {
		bK = bB
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = bF
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = J
	eb = 0
	bH = *(*int32)(unsafe.Add(a, _consts[4]))
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if bH <= a1 {
		bI = a1
		goto av
	}
	a2 = a1
aw:
	if a2 != 0 {
		goto ax
	}
	ai = 8
ay:
	if ai < bH {
		a2 = ai
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = ai
	bI = ai
av:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[8]))
	bJ = Fn906(m, ed, bI*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = bJ
	if bJ != 0 {
		goto az
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = S
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(z)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cO
	f1 = *(*float64)(unsafe.Add(a, uint32(z)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = f1
	at = as & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = ad
	ae = z + 192
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = ae
	af = z + 184
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cO
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gN
	Fn2612(m, b+1648, b+944, 70936, 1090880)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(at)
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gR
	Fn1693(m, b+1448, b+928, b+912)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gT
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*float64)(unsafe.Add(a, uint32(z)+200)) = f2
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*uint8)(unsafe.Add(a, uint32(z)+208)) = uint8(gU)
	aW = b + 1688
	dR = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if uint32(dR) < 3 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(at)
	dS = 0
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	if bp == dS {
		goto k
	}
	if uint32(u) < uint32(bp) {
		goto aA
	}
	dT = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = int32(uint32(u) >> 5)
	br = dT + bq&134217472 + bq&224
	gV = *(*int64)(unsafe.Add(a, uint32(br)))
	gW = *(*int64)(unsafe.Add(a, uint32(br)+16))
	if gV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(u)>>4)))%64))&(gW^-1) == 0 {
		goto k
	}
aA:
	dU = *(*int32)(unsafe.Add(a, _consts[3]))
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(dU+int32(uint32(u)>>9)))) = uint8(dV)
k:
	dW = 0
	bs = *(*int32)(unsafe.Add(a, _consts[4]))
	bt = bs + 1
	*(*int32)(unsafe.Add(a, _consts[4])) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = 4607182418800017408
	cP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cP
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cP
	dX = *(*int32)(unsafe.Add(a, _consts[7]))
	if bs < dX {
		bx = bt
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(at)
	dY = 0
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	if bu <= aX {
		bv = aX
		goto aB
	}
	aY = aX
aC:
	if aY != 0 {
		goto aD
	}
	ag = 8
aE:
	if ag < bu {
		aY = ag
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = ag
	bv = ag
aB:
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[8]))
	bw = Fn906(m, d0, bv*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = bw
	if bw != 0 {
		goto aF
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if aV&255 == 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = ac
	dN = as & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(dN)
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gM
	dO = Fn2487(m, b+960)
	a = m.M
	if dO == 0 {
		goto f
	}
	goto p
D:
	d2 = *(*int32)(unsafe.Add(a, _consts[8]))
	by = d2 + bx*164 + -164
	bz = b + 980
	if bz == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	T = K
	w = z
	aZ = 0
	U = R
	V = S
	J = ac
	W = aW
	L = ad
	X = ae
	Y = af
	goto n
aF:
	d1 = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = d1
	goto D
aD:
	ag = aY << 1
	goto aE
aG:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	d5 = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+96)) = uint8(d5)
	an = 0
	*(*int64)(unsafe.Add(a, uint32(w)+88)) = an
	bh = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = an
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(w)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cQ
	f5 = *(*float64)(unsafe.Add(a, uint32(w)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = f5
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(w)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cR
	f6 = *(*float64)(unsafe.Add(a, uint32(w)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cQ
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = an
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cR
	Fn1682(m, b+1416, b+880, b+864, b+848)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+256)) = uint8(d7)
	*(*int64)(unsafe.Add(a, uint32(w)+248)) = -4616189618054758400
	goto j
au:
	if a0&255 == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = J
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gY
	d4 = Fn2487(m, b+896)
	a = m.M
	if d4 == 0 {
		goto j
	}
	goto B
C:
	ef = *(*int32)(unsafe.Add(a, _consts[8]))
	bL = ef + bK*164 + -164
	bM = b + 980
	if bM == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	f = T
	c = w
	bN = 0
	q = U
	r = V
	d = J
	g = bG
	h = bC
	p = cu
	i = bD
	j = bE
	k = bF
	l = W
	e = L
	n = X
	o = Y
	au = ah
	goto o
az:
	ee = *(*int32)(unsafe.Add(a, _consts[4]))
	bK = ee
	goto C
ax:
	ai = a2 << 1
	goto ay
aH:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = fa + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = 1
	is = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = is
	it = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = it
	ak = A
	goto t
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g4
	Fn1690(m, b+1728, b+816)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bO = base.B2i32(g5 != 1)
	cw = f7
	goto aq
z:
	cU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cU
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cU
	Fn1683(m, b+1384, b+800, b+784)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto ar
A:
	a3 = bS
	bd = cx
	t = A
E:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	cW = base.I64_extend_i32_u(a3) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cW
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hc
	Fn2612(m, b+1600, b+768, 71080, 1091600)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if hd != 1 {
		goto F
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if he != 1 {
		goto F
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.F64_gt(ga, gb) != 0 {
		goto G
	}
c:
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cZ
	gd = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cZ
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hm
	Fn2612(m, b+1336, b+672, 71024, 1091744)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bj
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bj
	bT = base.I32_wrap_i64(bj)
	if bT != 33 {
		goto aI
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ho
	Z = b + 1320
	eu = 0
	ev = m.G0
	x = ev - 48
	m.G0 = x
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	ge = *(*float64)(unsafe.Add(a, uint32(b+656)))
	a4 = bU + base.I32_trunc_sat_f64_u(ge)
	ew = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ew == eu {
		goto aJ
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if ex != 0 {
		goto aK
	}
aJ:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = c1
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = c1
d:
	c3 = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = c3
	hp = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = hp
	bV = base.I32_wrap_i64(c3)
	if bV == 33 {
		goto aL
	}
	if bV != 6 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4665034322607079424
H:
	m.G0 = x + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ht
	ez = Fn2593(m, b+640, 7560, 8)
	a = m.M
	aJ = base.F64_convert_i32_s(ez)
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	if base.F64_eq(aJ, float64(0)) != 0 {
		goto aO
	}
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c4
	gg = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = gg
	if c4 != 0 {
		goto aP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto b
aQ:
	cI = d
	cb = N
	dy = 37
	goto at
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = d
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cX
	gc = *(*float64)(unsafe.Add(a, uint32(c)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gc
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cX
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	Fn1693(m, b+1368, b+720, b+704)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	if 1 < uint64(cY+-1) {
		goto aR
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1368))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto c
	}
	goto y
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hi
	ep = Fn2606(m, b+752, b+736)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep != 1 {
		goto c
	}
	goto G
aR:
	if cY == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hl
	es = Fn2487(m, b+688)
	a = m.M
	if es != 0 {
		goto y
	}
	goto c
aI:
	if bT == 6 {
		goto aS
	}
	cA = float64(0)
aT:
	aJ = cA
	goto aN
aK:
	ey = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	O = *(*int64)(unsafe.Add(a, uint32(bU+ey)))
	if O == 0 {
		c2 = 0
		*(*int64)(unsafe.Add(a, uint32(x)+40)) = c2
		*(*int64)(unsafe.Add(a, uint32(x)+32)) = c2
		goto d
	}
	if !(18444492273895866367 < uint64(O)) {
		*(*int64)(unsafe.Add(a, uint32(x)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(x)+32)) = O
		goto d
	}
	if O&4398046511104 != 0 {
		Fn2482(m, x+32, O)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto d
aM:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4665051914793123840
	goto H
aL:
	hq = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = hr
	Fn1283(m, x+32, x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 195
	gf = *(*float64)(unsafe.Add(a, uint32(x)+32))
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gf))
	goto H
aS:
	cA = float64(1)
	goto aT
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	du = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = du
	cG = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cG
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dv
	if du != 72 {
		goto aU
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cG))))
	b7 = 0
	cH = base.F64_convert_i32_u(e2)
aV:
	if b7 != 0 {
		goto J
	}
	if base.F64_ne(cH, float64(0)) != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
aW:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ip
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bk
	gx = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = gx
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(bk)
	if uint32(base.I32_wrap_i64(bk)) < 3 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	e5 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b8 == e5 {
		goto l
	}
	if uint32(u) < uint32(b8) {
		goto aX
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[2]))
	b9 = int32(uint32(u) >> 5)
	ca = e6 + b9&134217472 + b9&224
	iq = *(*int64)(unsafe.Add(a, uint32(ca)))
	ir = *(*int64)(unsafe.Add(a, uint32(ca)+16))
	if iq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(u)>>4)))%64))&(ir^-1) == 0 {
		goto l
	}
aX:
	e7 = *(*int32)(unsafe.Add(a, _consts[3]))
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e7+int32(uint32(u)>>9)))) = uint8(e8)
l:
	bf = *(*float64)(unsafe.Add(a, uint32(c)+296))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	if a6 != 7 {
		a3 = a6
		bd = bf
		t = N
		goto E
	}
	if base.I32_trunc_sat_f64_u(bf) != 0 {
		a3 = a6
		bd = bf
		t = N
		goto E
	}
	goto aQ
aO:
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dt
	gv = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dt
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ij
	Fn403(m, b+1128, b, b+624)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	N = t
	goto I
aP:
	c5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c5
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c5
	Fn1531(m, b+1584, b+608, 71024, b+592, 1091816, 1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	c7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c7
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c7
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c8
	gh = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = gh
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c8
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hw
	Fn2612(m, b+1568, b+576, 71104, 1091888)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(i))) = gi
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c9)
	if uint32(base.I32_wrap_i64(c9)) < 3 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	eD = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	if bW == eD {
		goto m
	}
	if uint32(u) < uint32(bW) {
		goto aY
	}
	eE = *(*int32)(unsafe.Add(a, _consts[2]))
	bX = int32(uint32(u) >> 5)
	bY = eE + bX&134217472 + bX&224
	hx = *(*int64)(unsafe.Add(a, uint32(bY)))
	hy = *(*int64)(unsafe.Add(a, uint32(bY)+16))
	if hx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(u)>>4)))%64))&(hy^-1) == 0 {
		goto m
	}
aY:
	eF = *(*int32)(unsafe.Add(a, _consts[3]))
	eG = 1
	*(*uint8)(unsafe.Add(a, uint32(eF+int32(uint32(u)>>9)))) = uint8(eG)
m:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = d
	da = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = da
	gj = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = da
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hB
	Fn2612(m, b+1288, b+560, 71080, 1091960)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = db
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hC
	if db != 1 {
		goto K
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if hD != 1 {
		goto K
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bZ = base.F64_le(gk, gl)
aZ:
	dc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dc
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(bZ)
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dc
	Fn1682(m, b+1496, b+512, b+496, b+480)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dd
	gm = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = gm
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dd
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hL
	Fn2612(m, b+1256, b+464, 70936, 1092032)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = df
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hN
	Fn1693(m, b+1240, b+448, b+432)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hP
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+1504))
	if b0 != 33 {
		goto a0
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hR
	aa = b + 1224
	eN = 0
	eO = m.G0
	y = eO - 48
	m.G0 = y
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	gn = *(*float64)(unsafe.Add(a, uint32(b+416)))
	a5 = b1 + base.I32_trunc_sat_f64_u(gn)
	eP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if eP == eN {
		goto a1
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if eQ != 0 {
		goto a2
	}
a1:
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = dg
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = dg
e:
	di = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = di
	hS = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = hS
	b2 = base.I32_wrap_i64(di)
	if b2 == 33 {
		goto a3
	}
	if b2 != 6 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4665034322607079424
L:
	m.G0 = y + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hW
	eS = Fn2593(m, b+400, 7560, 8)
	a = m.M
	be = base.F64_convert_i32_s(eS)
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = be
	if base.F64_eq(be, float64(0)) != 0 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = d
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dj
	gq = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = gq
	if dj != 0 {
		goto a7
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	Fn2501(m, 42, 67560)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto b
K:
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hH
	eI = Fn2606(m, b+544, b+528)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bZ = base.B2i32(eI < 1)
	goto aZ
a0:
	if b0 == 6 {
		goto a8
	}
	cB = float64(0)
a9:
	be = cB
	goto a5
a2:
	eR = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	P = *(*int64)(unsafe.Add(a, uint32(b1+eR)))
	if P == 0 {
		dh = 0
		*(*int64)(unsafe.Add(a, uint32(y)+40)) = dh
		*(*int64)(unsafe.Add(a, uint32(y)+32)) = dh
		goto e
	}
	if !(18444492273895866367 < uint64(P)) {
		*(*int64)(unsafe.Add(a, uint32(y)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(y)+32)) = P
		goto e
	}
	if P&4398046511104 != 0 {
		Fn2482(m, y+32, P)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto e
a4:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4665051914793123840
	goto L
a3:
	hT = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = hU
	Fn1283(m, y+32, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 195
	gp = *(*float64)(unsafe.Add(a, uint32(y)+32))
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gp))
	goto L
a8:
	cB = float64(1)
	goto a9
a6:
	dl = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dl
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dl
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = d
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h5
	gs = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = gs
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dm
	cC = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = cC
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dn
	if dm != 72 {
		goto ba
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cC))))
	b3 = 0
	cD = base.F64_convert_i32_u(eW)
bb:
	if b3 != 0 {
		goto M
	}
	if base.F64_ne(cD, float64(0)) != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 0
bc:
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1176))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if dr != 1 {
		goto bd
	}
	av = base.B2i32(dq == 1) & base.F64_eq(cE, cF)
	aj = t
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_s(av)
	if av == 0 {
		aw = aj
		goto O
	}
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ds
	gu = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ds
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ig
	Fn403(m, b+1160, b, b+304)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	aw = aj
O:
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ii
	Fn404(m, b+1144, u, b+288)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	N = aw
	goto I
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h0
	Fn1531(m, b+1208, b+224, 71024, b+208, 1092104, 1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = h2
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h4
	Fn404(m, b+1192, u, b+192)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = 4607182418800017408
	dk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dk
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dk
	a7 = t
	goto h
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h7
	Fn1690(m, b+1760, b+384)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	b3 = base.B2i32(h8 != 1)
	cD = gt
	goto bb
M:
	do = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = do
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = do
	Fn1683(m, b+1176, b+368, b+352)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto bc
bd:
	b4 = base.I32_wrap_i64(dq)
	b5 = base.I32_wrap_i64(dr)
	if b5&-129 != 67 {
		goto be
	}
	if b4&-129 == 67 {
		*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(b)+1860)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
		*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
		*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
		*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
		ib = *(*int64)(unsafe.Add(a, uint32(b)+1608))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = ib
		ic = *(*int64)(unsafe.Add(a, uint32(b)+1600))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = ic
		id = *(*int64)(unsafe.Add(a, uint32(b)+1176))
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = id
		ie = *(*int64)(unsafe.Add(a, uint32(b)+1184))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = ie
		b6 = Fn2594(m, b+336, b+320)
		a = m.M
		av = b6
		aj = b6
		goto N
	}
be:
	if b5 != b4 {
		*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+1552)) = 0
		aw = t
		goto O
	}
	av = base.B2i32(base.I32_trunc_sat_f64_u(cE) == base.I32_trunc_sat_f64_u(cF))
	aj = t
	goto N
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = il
	Fn1690(m, b+1792, b+272)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	gw = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	b7 = base.B2i32(im != 1)
	cH = gw
	goto aV
J:
	dw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dw
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	in = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dw
	Fn1683(m, b+1112, b+256, b+240)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto aW
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = I
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ix
	Fn1690(m, b+1824, b+176)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	gA = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	cd = base.B2i32(iy != 1)
	cK = gA
	goto af
v:
	dC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dC
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = I
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dC
	Fn1683(m, b+1096, b+160, b+144)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto ag
aj:
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iH
	Fn1001(m, b+1064, b+112)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ce = b + 1064
	goto ak
al:
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(s)
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iK
	Fn1001(m, b+1048, b+96)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	gF = *(*float64)(unsafe.Add(a, uint32(b)+1048))
	cL = gF
	goto am
ac:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if fz == 3 {
		goto bf
	}
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bl
	gH = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bl
bf:
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = fB + -1
	ax = f
	ab = c
	al = q
	am = r
	aK = d
	ay = g
	az = ak
	aA = h
	aL = p
	aB = i
	aC = j
	aD = k
	aE = l
	aF = e
	aG = n
	aH = o
	aI = au
	goto q
r:
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dH
	gI = *(*float64)(unsafe.Add(a, uint32(ab)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gI
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = az
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = aF
	fE = aI & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dH
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn1693(m, b+1000, b+48, b+32)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto Z
Y:
	if bm == 0 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1867)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+1868)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+1896)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1924)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = aK
	fC = aI & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1895)) = uint8(fC)
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iU
	fD = Fn2487(m, b+64)
	a = m.M
	if fD == 0 {
		goto s
	}
	goto r
W:
	cm = int32(iY)
	m.G0 = b
	cn = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = b + 980
	cp = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cp == 0 {
		goto P
	}
	if co == 0 {
		goto P
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if fJ == co {
		goto bg
	}
	ba = 0
bh:
	if ba != 0 {
		gJ = *(*float64)(unsafe.Add(a, uint32(b)+1928))
		fK = *(*int32)(unsafe.Add(a, uint32(b)+1924))
		fL = *(*int32)(unsafe.Add(a, uint32(b)+1920))
		fM = *(*int32)(unsafe.Add(a, uint32(b)+1916))
		fN = *(*int32)(unsafe.Add(a, uint32(b)+1912))
		fO = *(*int32)(unsafe.Add(a, uint32(b)+1908))
		fP = *(*int32)(unsafe.Add(a, uint32(b)+1904))
		fQ = *(*int32)(unsafe.Add(a, uint32(b)+1900))
		fR = *(*int32)(unsafe.Add(a, uint32(b)+1896))
		fS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1895)))
		fT = *(*int32)(unsafe.Add(a, uint32(b)+1888))
		fU = *(*int32)(unsafe.Add(a, uint32(b)+1884))
		fV = *(*int32)(unsafe.Add(a, uint32(b)+1880))
		gK = *(*float64)(unsafe.Add(a, uint32(b)+1872))
		fW = *(*int32)(unsafe.Add(a, uint32(b)+1868))
		fX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1867)))
		fY = *(*int32)(unsafe.Add(a, uint32(b)+1860))
		bo = ba
		aQ = fK
		aR = fL
		aS = cn
		aT = fN
		aU = fM
		bb = gJ
		C = fX
		A = fY
		D = fW
		H = gK
		E = fV
		F = fU
		G = fT
		Q = fR
		ap = fQ
		aq = fP
		ar = fO
		as = fS
		goto Q
	}
	Fn20(m, a9, cn)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	ba = cp
	goto bh
S:
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(ao))) = dI
	goto T
}
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var c, aJ, L, dK, dL, dM, dN, dO, dP, dQ, N, dR, dS, dT, dU, O int64
	var dV, dW, dX, dY, dZ, g, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, aK, ef, eg, eh, aL, ei, ej, ek, aM, el, aN int64
	var em, en, aO, aP, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF, aQ, eG, eH, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, f, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, aR, e7, e8, aS, aT, aU, P, e9, aV, fa, fb, aW, aX int64
	var fc, fd, fe, ff, fg, fh, aY, aZ, a0, a1, x, fi, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, Q, fs, ft, fu, fv, fw, a2, fx, fy, h, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, R, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, a3, a4, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, a5, a6, ga, gb, gc, gd, S, ge, gf int64
	var gg, gh, gi, gj, gk, gl, gm, T, a7, gn, gp, gq, gr, U, gs, gt int64
	var gu, gv, gw, y, gx, gy, gz, a8, gA, gB, gC, gD, gE, gF, V, gG int64
	var gH, gI, a9, ba, gJ, gK, gL, gM, gN, bb, gO, gP, gQ, gR, gS, gT int64
	var gU, W, gV, gW, gX, gY, gZ, X, g0, g1, g2, g3, g4, g5, g6, bc int64
	var bd, g7, g8, be, bf, g9, ha, Y, hb, bg, hc, hd, he, hf, hg, hh int64
	var z, hi, hj, hk, Z, hl, hm, hn, ho, hp, hq, hr, hs, aa, ht, hu int64
	var hv, hw, bh, bi, hx, hy, bj, hz, hA, hB, bk, hC, hD, hE, hF, hG int64
	var bl, bm, bn, hH, hI, bo, hJ, hK, hL, bp, hM, hN, hO, hP, hQ, i int64
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, bq, br, h4 int64
	var h5, h6, h7, h8, h9, bs, bt, ia, ib, bu, ic, id, ie, ig, ih, ii int64
	var ij, ik, il, im, in, io, ip, ab, iq, ir, is, it, iu, iv, iw, ix int64
	var iy, iz, iA, iB, iC, iD, ac, iE, iF, iG, iH, iI, iJ, iK, bv, bw int64
	var iL, iM, iN, bx, by, iO, iP, iQ, iR, bz, bA, iS, iT, iU, iV, iW int64
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc int64
	var jd, je, jf, bB, bC, jg, jh, ji, jj, jk, jl, bD, bE, jm, jn, bF int64
	var jo, jp, jq, jr, js, jt, ad, ju, jv, jw, jx, jy, jz, jA, jB, jC int64
	var jD, bG, jE, jF, jG, jH, jI, jJ, jK, bH, bI, jL, bJ, bK, jM, jN int64
	var jO, jP, bL, bM, jQ, jR, jS, jT, jU, jV, jW, jX, ae, jY, jZ, j0 int64
	var j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, bN, kc, kd, ke, kf int64
	var kg, kh, bO, af, ki, kj, kk, kl, km, kn, ko, kp int64
	var kq, b, kr, ks, j, d, kt, ku, kv, A, kw, kx, ky, kz, ag, bP int32
	var bQ, k, ah, kA, kB, kC, bR, kD, kE, kF, kG, kH, kI, kJ, kK, kL int32
	var kM, kN, kO, bS, bT, bU, kP, bV, bW, bX, kQ, kR, kS, kT, kU, kV int32
	var kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, bY int32
	var bZ, b0, b1, b2, lb, lc, ld, le, lf, lg, b3, b4, lh, B, li, lj int32
	var b5, b6, lk, C, ll, lm, ln, b7, b8, lo, D, lp, lq, lr, b9, ca int32
	var ls, E, lt, lu, lv, cb, cc, cd, lw, lx, ly, lz, lA, ai, lB, lC int32
	var lD, lE, lF, ce, cf, lG, F, lH, lI, cg, ch, lJ, G, aj, lK, lL int32
	var lM, ci, cj, ck, lN, lO, lP, lQ, cl, cm, cn, lR, lS, lT, lU, lV int32
	var co, cp, cq, cr, lW, ak, lX, lY, cs, lZ, ma, mb, mc, md, me, ct int32
	var cu, cv, mf, cw, cx, cy, cz, al, H, mg, mh, mi, mj, w, mk, cA int32
	var I, cB, cC, ml, cD, mm, cE, cF, mn, mo, mp, J, mq, mr, ms, am int32
	var mt, mu, cG, mv, mw, mx, my, an, mz, mA, cH, mB, mC, l, mD, K int32
	var cI, mE, mF, mG, mH, mI, mJ, ao, mK, mL, cJ, mM, mN, mO, mP, mQ int32
	var mR, mS, ap, aq, ar, mT int32
	var mU, e, mV, mW, mX, mY, as, mZ, n, m0, m1, m2, m3, cK, cL, o float64
	var cM, at, cN, p, cO, au, cP, cQ, cR, m4, cS, cT, cU, cV, cW, q float64
	var cX, av, cY, cZ, c0, m5, m6, m7, c1, c2, aw, c3, c4, c5, c6, c7 float64
	var ax, c8, c9, da, ay, db, dc, dd, r, de, az, df, dg, dh, aA, di float64
	var m8, dj, dk, aB, dl, aC, dm, dn, do, s, dp, aD, dq, t, dr, aE float64
	var ds, u, dt, aF, du, m9, na, dv, nb, dw, dx, v, dy, aG, dz, dA float64
	var dB, nc, dC, dD, dE, nd, ne, nf, dF, ng, nh, ni, nj, dG, nk, nl float64
	var aH, nm, nn, no, dH, np, nq, aI, nr, ns, dI, dJ, nt float64
	_, _ = kr, lS
	c = 0
	kq = m.G0
	b = kq - 3456
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if aJ != 7 {
		goto am
	}
	mU = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(mU) == 0 {
		goto an
	}
am:
	kr = 0
	ks = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l2
	kt = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	e = base.F64_convert_i32_u(l2)
	L = aJ
B:
	dK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dL
	Fn2612(m, b+3440, b+2624, 87784, 1353752)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if dM != 1 {
		goto C
	}
	mV = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	if base.F64_ne(mV, float64(5)) != 0 {
		goto C
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = dO
	Fn2612(m, b+3328, b+2608, 87856, 1353824)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dQ
	mW = *(*float64)(unsafe.Add(a, uint32(l10)))
	A = base.I32_trunc_sat_f64_u(mW)
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l10)+8)))
	if N != 7 {
		goto ao
	}
	if A == 0 {
		goto D
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = e
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dR
	mX = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = mX
	if N != 72 {
		goto ap
	}
	kw = *(*int32)(unsafe.Add(a, uint32(j+A)))
	as = base.F64_convert_i32_u(kw)
	O = 1
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = as
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if dV != 1 {
		goto E
	}
	if O != 1 {
		goto E
	}
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if base.F64_lt(mZ, as) != 0 {
		goto F
	}
D:
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if bl == 0 {
		goto ar
	}
	bm = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bn
	hH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bn
	Fn1139(m, b+3440, b+1392, b+1376, -1554927784)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bo
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hJ
	if bo == 1 {
		cl = b + 3120
		goto as
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hL
	Fn1001(m, b+3424, b+1360)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	cl = b + 3424
as:
	t = *(*float64)(unsafe.Add(a, uint32(cl)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	cn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
au:
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_s(cn | 32)
	hM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bp
	Fn1531(m, b+3440, b+1344, 32800, b+1328, 1355624, 1)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = hQ
	i = bl
c:
	lS = base.B2i32(i != 9)
	if i != 9 {
		goto av
	}
	hR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hS
	Fn1099(m, b+3440, b+1296)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = hU
aw:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if hZ == 1 {
		co = b + 3328
		goto ax
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h1
	Fn1001(m, b+3440, b+1280)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	co = b + 3440
ax:
	u = *(*float64)(unsafe.Add(a, uint32(co)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	cq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
az:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 2
	cr = int32(uint32(cq)>>2) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(cr)
	if cr == 0 {
		goto aA
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	if lW != 1 {
		goto G
	}
	m9 = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	if base.F64_ne(m9, float64(0)) != 0 {
		goto G
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = h3
H:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ip
	Fn462(m, b+3440, b+1168, b+1152, b+1136)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
aA:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ab
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = iq
	if 1 < uint64(ab+-1) {
		goto aB
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	dx = float64(0)
	if base.F64_gt(dw, dx)|base.F64_lt(dw, dx) == 1 {
		goto I
	}
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ac
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = iE
	if 1 < uint64(ac+-1) {
		goto aC
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) != 1 {
		goto g
	}
h:
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bN
	nr = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = nr
	if bN != 1 {
		goto aD
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = kd
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 1
	ns = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	dI = base.F64_add(ns, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = dI
	mQ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3664)) = uint8(mQ)
	*(*float64)(unsafe.Add(a, uint32(d)+3656)) = dI
b:
	kg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kh
	Fn2612(m, b+3440, b+32, 87808, 1356416)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = bO
	*(*float64)(unsafe.Add(a, uint32(l6))) = dJ
	af = bO & 4294967295
	if af != 7 {
		L = af
		goto B
	}
	if base.I32_trunc_sat_f64_u(dJ) != 0 {
		L = af
		goto B
	}
an:
	mS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if mS == 0 {
		goto aF
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kl
	ap = b + 16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq < 6 {
		goto J
	}
	if aq&2147483519 == 67 {
		goto J
	}
	nt = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(aq != 7)|base.B2i32(base.I32_trunc_sat_f64_u(nt) != 0) != 0 {
		ar = ap
		goto aG
	}
J:
	ar = b
aG:
	km = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kn
aH:
	m.G0 = b + 3456
	return
ar:
	Fn2501(m, 42, 67560)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
K:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = cS
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fd
	Fn2612(m, b+3424, b+2432, 103904, 1335680)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fh
	Fn1693(m, b+3440, b+2416, b+2400)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	aY = 4681826064186474496
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aZ
	Fn1510(m, b+3408, b+2384, -1907177079)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = a1
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a0
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fj
	Fn1682(m, b+3408, b+2368, b+2352, b+2336)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fp
	Fn461(m, b+3264, b+2320, b+2304, b+2288)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fr
	Fn2612(m, b+3440, b+2272, 82616, 1353896)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = Q
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fs
	if 1 < uint64(Q+-1) {
		goto aI
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) != 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = 4607182418800017408
k:
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if h != 9 {
		goto aJ
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fA
	Fn1099(m, b+3440, b+2192)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fC
aK:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if fH == 1 {
		bY = b + 3328
		goto aL
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fJ
	Fn1001(m, b+3440, b+2176)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	bY = b + 3440
aL:
	q = *(*float64)(unsafe.Add(a, uint32(bY)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aM
	}
	b0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 2
	b1 = int32(uint32(b0) >> 2)
	b2 = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u((b1 ^ -1) & b2)
	if b1&b2 != 0 {
		goto L
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fL
	Fn2612(m, b+3440, b+2160, 107744, 1354112)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = R
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = fM
	if 1 < uint64(R+-1) {
		goto aO
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) == 1 {
		goto M
	}
N:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fQ
	Fn2612(m, b+3440, b+2128, 107736, 1354184)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = fR
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = m5
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fT
	Fn2612(m, b+3440, b+2112, 107736, 1354256)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = fU
	m6 = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = m6
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fW
	Fn2612(m, b+3440, b+2096, 108584, 1354328)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fX
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = m7
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fZ
	Fn2612(m, b+3216, b+2080, 108584, 1354400)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if a4 != 1 {
		goto aP
	}
	B = base.B2i32(a3 != 1) | base.F64_ne(c1, c2)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 2
	aw = base.F64_convert_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = aw
	c3 = float64(0)
	if base.F64_gt(aw, c3)|base.F64_lt(aw, c3) != 0 {
		goto aQ
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f5
	Fn2612(m, b+3184, b+2032, 108576, 1354472)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f9
	Fn2612(m, b+3152, b+2016, 108576, 1354544)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if a6 != 1 {
		goto aR
	}
	C = base.B2i32(a5 != 1) | base.F64_ne(c4, c5)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(C)
aQ:
	S = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = S
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ge
	if 1 < uint64(S+-1) {
		goto aS
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	c7 = float64(0)
	if base.F64_gt(c6, c7)|base.F64_lt(c6, c7) != 1 {
		goto n
	}
O:
	U = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = U
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gs
	if 1 < uint64(U+-1) {
		goto aT
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		goto o
	}
P:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = gF
L:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = V
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gG
	if 1 < uint64(V+-1) {
		goto aU
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto Q
	}
p:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gU
	Fn2612(m, b+3440, b+1712, 30064, 1354976)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = W
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gV
	if 1 < uint64(W+-1) {
		goto aV
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto R
	}
S:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g3
	Fn2612(m, b+3440, b+1648, 107736, 1355120)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g4
	m8 = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = m8
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g6
	Fn2612(m, b+3440, b+1632, 107736, 1355192)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bc
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g8
	Fn2612(m, b+3440, b+1616, 85048, 1355264)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = be
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ha
	Fn2612(m, b+3440, b+1600, 85048, 1355336)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = Y
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = hb
	dj = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	dk = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if bg != 1 {
		goto aW
	}
	F = base.B2i32(Y != 1) | base.F64_ne(dj, dk)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	aB = base.F64_convert_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = aB
	dl = float64(0)
	if base.F64_gt(aB, dl)|base.F64_lt(aB, dl) != 0 {
		goto aX
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hh
	Fn2612(m, b+3440, b+1552, 85032, 1355408)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = z
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hk
	aC = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	Fn2612(m, b+3440, b+1536, 85032, 1355480)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = Z
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = aC
	dm = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if z != 1 {
		goto aY
	}
	G = base.B2i32(Z != 1) | base.F64_ne(aC, dm)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(G)
aX:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = hr
	aj = b + 3168
aZ:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = hs
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aa
	ht = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = hu
	if 1 < uint64(aa+-1) {
		goto a0
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) == 1 {
		goto T
	}
	i = h
	goto c
d:
	P = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = P
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = e9
	if base.I32_wrap_i64(P) != 0 {
		aW = P
		goto a1
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(A)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aV
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fa
	Fn1583(m, b+3280, b+2448, k)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	aW = fb
a1:
	m4 = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	aX = aW
	cS = m4
	goto K
s:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aU
	goto d
C:
	ed = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ee
	Fn2612(m, b+3440, b+416, 87784, 1356056)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aK
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ef
	if aK != 1 {
		goto U
	}
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	if base.F64_ne(m1, float64(22)) != 0 {
		goto U
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eh
	Fn2612(m, b+3440, b+400, 87936, 1356128)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aL
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ei
	if base.I32_wrap_i64(aL) != 7 {
		goto b
	}
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if base.I32_trunc_sat_f64_u(m2) != 0 {
		goto b
	}
U:
	ej = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ek
	Fn2612(m, b+3440, b+384, 87784, 1356200)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aM
	el = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = el
	if aM != 1 {
		goto e
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if base.F64_ne(m3, float64(30)) != 0 {
		goto e
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	if 1 < uint64(aN+-1) {
		goto a2
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l11)))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto V
	}
e:
	eL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eO
	Fn2612(m, b+3440, b+224, 87840, 1356344)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eQ
	kT = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	if kT == 6 {
		goto a3
	}
	kU = Fn2579(m, ks+589, l2)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(kU)
a3:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	eT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e6
	Fn463(m, b+3200, b+208, l2, b+192, b+176, b+160, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if 1 < uint64(aR+-1) {
		goto a4
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto W
	}
	goto b
ap:
	dS = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dT
	Fn1690(m, b+3440, b+2592)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	mY = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	as = mY
	O = dU
	goto aq
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = e
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	n = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = base.I64_extend_i32_u(ag) & 255
	bP = base.I32_wrap_i64(N)
	if bP != 72 {
		goto a5
	}
	if ag&255 != 1 {
		goto t
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto X
	}
	k = base.I32_trunc_sat_f64_u(n)
a6:
	if 2147483646 < uint32(k) {
		goto Y
	}
	if base.F64_ne(n, base.F64_convert_i32_u(k)) != 0 {
		goto Y
	}
	ah = j + A
	kA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(kA) <= uint32(k) {
		goto s
	}
	kB = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(kB) <= uint32(k) {
		goto s
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+kC+k<<3)))
	if g == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(g) {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = g
	goto d
E:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dZ
	ky = Fn2606(m, b+2576, b+2560)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	if ky != -1 {
		goto D
	}
	goto F
u:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	aX = ec
	cS = m0
	goto K
t:
	d8 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eb
	Fn1683(m, b+3440, b+2512, b+2496)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto u
a5:
	if bP&-129 != 67 {
		goto t
	}
	if ag&255 != 1 {
		goto t
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d7
	Fn1086(m, b+3440, b+2544, b+2528)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto u
X:
	if base.F64_gt(n, float64(0)) != 0 {
		goto a8
	}
	bQ = 0
a9:
	k = bQ
	goto a6
a8:
	bQ = -1
	goto a9
Y:
	d0 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d3
	Fn1683(m, b+3440, b+2480, b+2464)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	goto u
a7:
	if g&4398046511104 != 0 {
		bR = b + 3440
		*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
V:
	kK = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if kK == 0 {
		goto ba
	}
	aO = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aP
	eo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	Fn1139(m, b+3440, b+352, b+336, -1554927784)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = er
	if L != 9 {
		goto bb
	}
	es = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = et
	Fn1099(m, b+3440, b+304)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ev
bc:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if eA == 1 {
		bS = b + 3056
		goto bd
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eC
	Fn1001(m, b+3424, b+288)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	bS = b + 3424
bd:
	o = *(*float64)(unsafe.Add(a, uint32(bS)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto be
	}
	bU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
bf:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if eD == 1 {
		bV = b + 3040
		goto bg
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eF
	Fn1001(m, b+3408, b+272)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	bV = b + 3408
bg:
	p = *(*float64)(unsafe.Add(a, uint32(bV)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto bh
	}
	bX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
bi:
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_s(bX&32 | bU)
	eG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	Fn1531(m, b+3440, b+256, 32800, b+240, 1356272, 1)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = eK
	goto b
a2:
	if aN == 0 {
		goto e
	}
	em = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = en
	kJ = Fn2487(m, b+368)
	a = m.M
	if kJ == 0 {
		goto e
	}
	goto V
ba:
	Fn2501(m, 42, 67560)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	ew = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ex
	Fn2612(m, b+3440, b+320, 32800, 1479896)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ez
	goto bc
be:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		bT = 0
		goto bj
	}
	cM = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cM)), o)
	if base.F64_lt(at, float64(0)) != 0 {
		goto bk
	}
	cN = at
bl:
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cN))
bj:
	bU = bT
	goto bf
bk:
	cN = base.F64_add(at, cM)
	goto bl
bh:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bW = 0
		goto bm
	}
	cO = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cO)), p)
	if base.F64_lt(au, float64(0)) != 0 {
		goto bn
	}
	cP = au
bo:
	bW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cP))
bm:
	bX = bW
	goto bi
bn:
	cP = base.F64_add(au, cO)
	goto bo
W:
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aS
	aT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aS
	goto b
a4:
	if aR == 0 {
		goto b
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e8
	kX = Fn2487(m, b+48)
	a = m.M
	if kX == 0 {
		goto b
	}
	goto W
i:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fw
	Fn2612(m, b+3312, b+2240, 82616, 1353968)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(a2+-1) {
		goto bp
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto j
	}
	goto k
aI:
	if Q == 0 {
		goto i
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fu
	k5 = Fn2487(m, b+2256)
	a = m.M
	if k5 != 0 {
		goto j
	}
	goto i
bp:
	if a2 == 0 {
		goto k
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fy
	k7 = Fn2487(m, b+2224)
	a = m.M
	if k7 == 0 {
		goto k
	}
	goto j
aJ:
	fD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fE
	Fn2612(m, b+3440, b+2208, 32800, 1354040)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fG
	goto aK
aM:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bZ = 0
		goto bq
	}
	cX = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cX)), q)
	if base.F64_lt(av, float64(0)) != 0 {
		goto br
	}
	cY = av
bs:
	bZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cY))
bq:
	b0 = bZ
	goto aN
br:
	cY = base.F64_add(av, cX)
	goto bs
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = 4607182418800017408
	goto L
aO:
	if R == 0 {
		goto N
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fO
	lc = Fn2487(m, b+2144)
	a = m.M
	if lc == 0 {
		goto N
	}
	goto M
aP:
	b3 = base.I32_wrap_i64(a3)
	b4 = base.I32_wrap_i64(a4)
	if b4&-129 != 67 {
		goto bt
	}
	if b3&-129 == 67 {
		f0 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
		*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f0
		f1 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
		*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f1
		f2 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f2
		f3 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f3
		lh = Fn2594(m, b+2064, b+2048)
		a = m.M
		B = base.B2i32(lh == 0)
		goto l
	}
bt:
	if b4 != b3 {
		B = 1
		goto l
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(c1) != base.I32_trunc_sat_f64_u(c2))
	goto l
aR:
	b5 = base.I32_wrap_i64(a5)
	b6 = base.I32_wrap_i64(a6)
	if b6&-129 != 67 {
		goto bu
	}
	if b5&-129 == 67 {
		ga = *(*int64)(unsafe.Add(a, uint32(b)+3192))
		*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ga
		gb = *(*int64)(unsafe.Add(a, uint32(b)+3184))
		*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gb
		gc = *(*int64)(unsafe.Add(a, uint32(b)+3152))
		*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gc
		gd = *(*int64)(unsafe.Add(a, uint32(b)+3160))
		*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gd
		lk = Fn2594(m, b+2000, b+1984)
		a = m.M
		C = base.B2i32(lk == 0)
		goto m
	}
bu:
	if b6 != b5 {
		C = 1
		goto m
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(c4) != base.I32_trunc_sat_f64_u(c5))
	goto m
n:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gi
	Fn2612(m, b+3168, b+1952, 85048, 1354616)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gm
	Fn2612(m, b+3440, b+1936, 85048, 1354688)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	T = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = ax
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if a7 != 1 {
		goto bv
	}
	D = base.B2i32(T != 1) | base.F64_ne(c8, ax)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(D)
	goto O
aS:
	if S == 0 {
		goto n
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gg
	ll = Fn2487(m, b+1968)
	a = m.M
	if ll != 0 {
		goto O
	}
	goto n
bv:
	b7 = base.I32_wrap_i64(T)
	b8 = base.I32_wrap_i64(a7)
	if b8&-129 != 67 {
		goto bw
	}
	if b7&-129 == 67 {
		gn = *(*int64)(unsafe.Add(a, uint32(b)+3176))
		*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gn
		gp = *(*int64)(unsafe.Add(a, uint32(b)+3168))
		*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gp
		gq = *(*int64)(unsafe.Add(a, uint32(b)+3440))
		*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gq
		gr = *(*int64)(unsafe.Add(a, uint32(b)+3448))
		*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gr
		lo = Fn2594(m, b+1920, b+1904)
		a = m.M
		D = base.B2i32(lo == 0)
		goto v
	}
bw:
	if b8 != b7 {
		D = 1
		goto v
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(c8) != base.I32_trunc_sat_f64_u(ax))
	goto v
o:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gw
	Fn2612(m, b+3440, b+1872, 85032, 1354760)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = y
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gz
	ay = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	Fn2612(m, b+3136, b+1856, 85032, 1354832)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = ay
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	db = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if y != 1 {
		goto bx
	}
	E = base.B2i32(a8 != 1) | base.F64_ne(ay, db)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(E)
	goto P
aT:
	if U == 0 {
		goto o
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gu
	lp = Fn2487(m, b+1888)
	a = m.M
	if lp != 0 {
		goto P
	}
	goto o
bx:
	b9 = base.I32_wrap_i64(a8)
	ca = base.I32_wrap_i64(y)
	if ca&-129 != 67 {
		goto by
	}
	if b9&-129 == 67 {
		gA = *(*int64)(unsafe.Add(a, uint32(b)+3448))
		*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gA
		gB = *(*int64)(unsafe.Add(a, uint32(b)+3440))
		*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gB
		gC = *(*int64)(unsafe.Add(a, uint32(b)+3136))
		*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gC
		gD = *(*int64)(unsafe.Add(a, uint32(b)+3144))
		*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gD
		ls = Fn2594(m, b+1840, b+1824)
		a = m.M
		E = base.B2i32(ls == 0)
		goto w
	}
by:
	if ca != b9 {
		E = 1
		goto w
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(ay) != base.I32_trunc_sat_f64_u(db))
	goto w
bz:
	Fn2501(m, 42, 67560)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if h == 0 {
		goto bz
	}
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = a9
	ba = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ba
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a9
	Fn1139(m, b+3120, b+1792, b+1776, -1554927784)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if gL == 1 {
		cb = b + 3120
		goto bA
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gN
	Fn1001(m, b+3424, b+1760)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	cb = b + 3424
bA:
	r = *(*float64)(unsafe.Add(a, uint32(cb)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bB
	}
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bC:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_s(cd | 4)
	gO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bb
	Fn1531(m, b+3440, b+1744, 32800, b+1728, 1354904, 1)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = gS
	goto p
aU:
	if V == 0 {
		goto p
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gI
	lt = Fn2487(m, b+1808)
	a = m.M
	if lt == 0 {
		goto p
	}
	goto Q
bB:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		cc = 0
		goto bD
	}
	de = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), de)), r)
	if base.F64_lt(az, float64(0)) != 0 {
		goto bE
	}
	df = az
bF:
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(df))
bD:
	cd = cc
	goto bC
bE:
	df = base.F64_add(az, de)
	goto bF
R:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gZ
	Fn2612(m, b+3440, b+1680, 30064, 1355048)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	X = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = aA
	if 1 < uint64(X+-1) {
		goto bG
	}
	di = float64(0)
	ai = base.F64_gt(aA, di) | base.F64_lt(aA, di) ^ 1
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(ai)
	aj = b + 3264
	goto aZ
aV:
	if W == 0 {
		goto S
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gX
	ly = Fn2487(m, b+1696)
	a = m.M
	if ly == 0 {
		goto S
	}
	goto R
bG:
	if base.B2i32(X == 0) != 0 {
		ai = 1
		goto Z
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = g1
	lA = Fn2487(m, b+1664)
	a = m.M
	ai = base.B2i32(lA == 0)
	goto Z
aW:
	ce = base.I32_wrap_i64(Y)
	cf = base.I32_wrap_i64(bg)
	if cf&-129 != 67 {
		goto bH
	}
	if ce&-129 == 67 {
		hc = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hc
		hd = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hd
		he = *(*int64)(unsafe.Add(a, uint32(b)+3184))
		*(*int64)(unsafe.Add(a, uint32(b)+1568)) = he
		hf = *(*int64)(unsafe.Add(a, uint32(b)+3192))
		*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hf
		lG = Fn2594(m, b+1584, b+1568)
		a = m.M
		F = base.B2i32(lG == 0)
		goto q
	}
bH:
	if cf != ce {
		F = 1
		goto q
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(dj) != base.I32_trunc_sat_f64_u(dk))
	goto q
aY:
	cg = base.I32_wrap_i64(Z)
	ch = base.I32_wrap_i64(z)
	if ch&-129 != 67 {
		goto bI
	}
	if cg&-129 == 67 {
		hm = *(*int64)(unsafe.Add(a, uint32(b)+3448))
		*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hm
		hn = *(*int64)(unsafe.Add(a, uint32(b)+3440))
		*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hn
		ho = *(*int64)(unsafe.Add(a, uint32(b)+3136))
		*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ho
		hp = *(*int64)(unsafe.Add(a, uint32(b)+3144))
		*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hp
		lJ = Fn2594(m, b+1520, b+1504)
		a = m.M
		G = base.B2i32(lJ == 0)
		goto r
	}
bI:
	if ch != cg {
		G = 1
		goto r
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aC) != base.I32_trunc_sat_f64_u(dm))
	goto r
T:
	if h == 0 {
		goto bJ
	}
	bh = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bi
	hx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bi
	Fn1139(m, b+3440, b+1472, b+1456, -1554927784)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bj
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hz
	if bj == 1 {
		ci = b + 3120
		goto bK
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hB
	Fn1001(m, b+3424, b+1440)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	ci = b + 3424
bK:
	s = *(*float64)(unsafe.Add(a, uint32(ci)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bL
	}
	ck = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bM:
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_s(ck | 32)
	hC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bk
	Fn1531(m, b+3440, b+1424, 32800, b+1408, 1355552, 1)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = hG
	i = h
	goto c
a0:
	if aa == 0 {
		i = h
		goto c
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hw
	lK = Fn2487(m, b+1488)
	a = m.M
	if lK == 0 {
		i = h
		goto c
	}
	goto T
bJ:
	Fn2501(m, 42, 67560)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		cj = 0
		goto bN
	}
	dp = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), dp)), s)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto bO
	}
	dq = aD
bP:
	cj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dq))
bN:
	ck = cj
	goto bM
bO:
	dq = base.F64_add(aD, dp)
	goto bP
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		cm = 0
		goto bQ
	}
	dr = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), dr)), t)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto bR
	}
	ds = aE
bS:
	cm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ds))
bQ:
	cn = cm
	goto au
bR:
	ds = base.F64_add(aE, dr)
	goto bS
av:
	hV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hW
	Fn2612(m, b+3440, b+1312, 32800, 1355696)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = hY
	goto aw
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		cp = 0
		goto bT
	}
	dt = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), dt)), u)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto bU
	}
	du = aF
bV:
	cp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(du))
bT:
	cq = cp
	goto az
bU:
	du = base.F64_add(aF, dt)
	goto bV
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if ak < 6 {
		goto x
	}
	na = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.B2i32(ak == 7)&base.B2i32(base.I32_trunc_sat_f64_u(na) == 0) != 0 {
		goto x
	}
	if ak|128 == 195 {
		goto x
	}
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bq
	br = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = br
	h4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	h5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h4
	Fn1127(m, b+3440, b+1264, b+1248)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = h7
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = e
	bs = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bt
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bt
	Fn1168(m, b+3440, b+1232, b+1216)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bu
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ic
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	dv = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = base.I64_extend_i32_u(cs) & 255
	if bu != 1 {
		goto aa
	}
	if cs&255 != 1 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	nb = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_add(dv, nb)
	goto H
x:
	h8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = h9
	goto bW
aa:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ih
	Fn1501(m, b+3440, b+1200, b+1184)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ij
	goto H
I:
	if i != 9 {
		goto bX
	}
	it = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iu
	Fn1099(m, b+3440, b+1088)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = iw
bY:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if iB == 1 {
		ct = b + 3312
		goto bZ
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iD
	Fn1001(m, b+3440, b+1072)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	ct = b + 3440
bZ:
	v = *(*float64)(unsafe.Add(a, uint32(ct)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto b0
	}
	cv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
b1:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(int32(uint32(cv)>>2) & 1)
	goto f
aB:
	if ab == 0 {
		goto f
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = is
	mb = Fn2487(m, b+1120)
	a = m.M
	if mb == 0 {
		goto f
	}
	goto I
bX:
	ix = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iy
	Fn2612(m, b+3440, b+1104, 32800, 1355768)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = iA
	goto bY
b0:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		cu = 0
		goto b2
	}
	dy = float64(4.294967296e+09)
	aG = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), dy)), v)
	if base.F64_lt(aG, float64(0)) != 0 {
		goto b3
	}
	dz = aG
b4:
	cu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dz))
b2:
	cv = cu
	goto b1
b3:
	dz = base.F64_add(aG, dy)
	goto b4
g:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3648)))
	if cw == 7 {
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = 0
	J = cw
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	dE = *(*float64)(unsafe.Add(a, uint32(d)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = base.I64_extend_i32_u(J) & 255
	if J&255 != 72 {
		goto b6
	}
	mq = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(dE))+12))
	if mq == 0 {
		goto b7
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bv
	Fn2612(m, b+3440, b+832, 68512, 1355840)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iL
	nd = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = nd
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	if ms != 1 {
		goto ac
	}
	ne = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	if base.F64_ne(ne, float64(0)) != 0 {
		goto ac
	}
	iM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iN
ad:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i2
	Fn2612(m, b+3072, b+720, 87976, 1355912)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jc
	Fn2439(m, b+3440, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = je
b8:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jK
	goto h
aC:
	if ac == 0 {
		goto g
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iG
	mf = Fn2487(m, b+1056)
	a = m.M
	if mf != 0 {
		goto h
	}
	goto g
b5:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 2
	nc = *(*float64)(unsafe.Add(a, uint32(d)+3640))
	cx = base.I32_trunc_sat_f64_u(nc)
	if cx != 0 {
		goto b9
	}
	dC = float64(1)
ca:
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = dC
	if cx != 0 {
		J = 7
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = e
	cy = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(cy<<1)+uint32(_consts[12]))))
	al = cy * 12
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[13])))
	mg = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[14])))
	if uint32(mg) <= uint32(H) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[13]))) = H + cz
	mh = *(*int32)(unsafe.Add(a, _consts[15]))
	mi = 72
	*(*uint8)(unsafe.Add(a, uint32(mh+int32(uint32(H)>>4)))) = uint8(mi)
	w = H
cc:
	mk = 0
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	I = cA + w
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = mk
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 4
	cB = w + 16
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	base.MemoryFill(m, cA+cB, int32(0), int32(32))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(j+w))) = cC
	dD = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = dD
	*(*float64)(unsafe.Add(a, uint32(d)+3640)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 72
	ml = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+3648)) = uint8(ml)
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	if cD == cC {
		goto ae
	}
	if uint32(l2) < uint32(cD) {
		goto cd
	}
	mm = *(*int32)(unsafe.Add(a, _consts[2]))
	cE = int32(uint32(l2) >> 5)
	cF = mm + cE&134217472 + cE&224
	iH = *(*int64)(unsafe.Add(a, uint32(cF)))
	iI = *(*int64)(unsafe.Add(a, uint32(cF)+16))
	if iH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l2)>>4)))%64))&(iI^-1) == 0 {
		goto ae
	}
cd:
	mn = *(*int32)(unsafe.Add(a, _consts[3]))
	mo = 1
	*(*uint8)(unsafe.Add(a, uint32(mn+int32(uint32(l2)>>9)))) = uint8(mo)
ae:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = iK
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3648)))
	J = mp
	goto ab
b9:
	dC = float64(0)
	goto ca
cb:
	mj = Fn2503(m, cz, 72)
	a = m.M
	w = mj
	goto cc
b6:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bH
	Fn2612(m, b+3040, b+1040, 68512, 1479752)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	if mJ != 1 {
		goto af
	}
	nm = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	if base.F64_ne(nm, float64(0)) != 0 {
		goto af
	}
	jL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	nn = *(*float64)(unsafe.Add(a, uint32(l8)))
	ae = jL
	aI = nn
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = aI
	jY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jZ
	Fn2612(m, b+2992, b+928, 87976, 1479824)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = j9
	Fn2439(m, b+3440, b+912, b+896, b+880, b+864, b+848)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = kb
	goto h
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = e
	my = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	if my != 1 {
		goto ah
	}
	nh = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	if base.F64_ne(nh, float64(0)) != 0 {
		goto ah
	}
	jf = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	ni = *(*float64)(unsafe.Add(a, uint32(l8)))
	ad = jf
	aH = ni
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = aH
	ju = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jv
	Fn2612(m, b+3440, b+528, 87976, 1355984)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jx
	l = Fn2481(m, kt, 72)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	K = j + l
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = l + 16
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = cI
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jz
	Fn2575(m, l, cI, b+512)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jB
	Fn2575(m, l, 1, b+496)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jD
	Fn2575(m, l, 2, b+480)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(l)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jG
	Fn1136(m, b+3440, b+464, b+448)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jI
	goto b8
ac:
	am = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if am < 6 {
		goto y
	}
	nf = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(am == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nf) == 0) != 0 {
		goto y
	}
	if am|128 == 195 {
		goto y
	}
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bx
	by = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = by
	iO = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bx
	Fn1127(m, b+3088, b+816, b+800)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = e
	bz = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bA
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bA
	Fn1168(m, b+3056, b+784, b+768)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	dF = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = base.I64_extend_i32_u(cG) & 255
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if iU != 1 {
		goto aj
	}
	if cG&255 != 1 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	ng = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_add(dF, ng)
	goto ad
y:
	iQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = iR
	goto ce
aj:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iY
	Fn1501(m, b+3104, b+752, b+736)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	goto ad
ah:
	an = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if an < 6 {
		goto z
	}
	nj = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(an == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nj) == 0) != 0 {
		goto z
	}
	if an|128 == 195 {
		goto z
	}
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bB
	bC = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bC
	jg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	jh = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jg
	Fn1127(m, b+3440, b+624, b+608)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = jj
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = e
	bD = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bE
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	Fn1168(m, b+3440, b+592, b+576)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bF
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jo
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	dG = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = base.I64_extend_i32_u(cH) & 255
	if bF != 1 {
		goto ak
	}
	if cH&255 != 1 {
		goto ak
	}
	nk = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	ad = 1
	aH = base.F64_add(dG, nk)
	goto ai
z:
	jk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = jl
	goto cf
ak:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = js
	Fn1501(m, b+3440, b+560, b+544)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	nl = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	ad = jt
	aH = nl
	goto ai
af:
	ao = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if ao < 6 {
		goto A
	}
	no = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(ao == 7)&base.B2i32(base.I32_trunc_sat_f64_u(no) == 0) != 0 {
		goto A
	}
	if ao|128 == 195 {
		goto A
	}
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bJ
	bK = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bK
	jM = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bJ
	Fn1127(m, b+3008, b+1024, b+1008)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = e
	bL = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bL
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bM
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bM
	Fn1168(m, b+2976, b+992, b+976)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = dH
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = base.I64_extend_i32_u(cJ) & 255
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if jS != 1 {
		goto al
	}
	if cJ&255 != 1 {
		goto al
	}
	np = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	ae = 1
	aI = base.F64_add(dH, np)
	goto ag
A:
	jO = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jP
	goto cg
al:
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jW
	Fn1501(m, b+3440, b+960, b+944)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	nq = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	ae = jX
	aI = nq
	goto ag
aD:
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kf
	Fn989(m, b+3440, b+432)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto aE
aF:
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kp
	goto aH
}
func Fn606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, p, c9, da, aP, q, aQ, aR, db, dc, dd, de, df, dg, dh, di int64
	var dj, ac, aS, dk, aT, dl, dm, dn, do, r, aU, aV, dp, dq, dr, ds int64
	var dt, du, aW, dv, dw, dx, dy, dz, dA, aX, aY, dB, dC, dD, dE, aZ int64
	var dF, dG, dH, dI, dJ, dK, a0, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var ad, dU, dV, dW, a1, dX, dY, a2, dZ, d0, d1, a3, a4, a5, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, a6, a7, eb, ec, ed, a8, a9, ba, bb int64
	var bc, ee, ef, eg, eh, ei, ej, bd, be, ek, el, em, en, eo, bf, bg int64
	var ep, eq, er, es, bh, et, bi, ae, eu, bj, ev, bk, ew, ex, ey, ez int64
	var s, bl, bm, eA, eB, eC, eD, eE, eF, bn, eG, eH, eI, eJ, eK, eL int64
	var E, bo, eM, eN, eO, eP, eQ, eR, t, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, bp, bq, e9, br, fa, fb int64
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, O, bs, ft, fu, bt, u, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, bu, bv, fN, bw, fO, fP, fQ int64
	var bx, by, fR, fS, fT, fU, af, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int64
	var bz, bA, f4, bB, f5, f6, f7, f8, v, bC, bD, f9, ga, gb, gc, gd int64
	var ge, bE, gf, gg, ag, gh, gi, bF, bG, gj, gk, gl, gm, ah, gn, gp int64
	var gq, gr, gs, F, bH, gt, gu, gv, gw, gx, w, gy, ai, bI, gz, gA int64
	var aj, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP int64
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, bJ, bK, bL, i, bM int64
	var bN, bO, g1, h, g2, g3, g4, g5 int64
	var g6, b, ak, A, g7, g8, d, bP, al, g9, ha, hb, bQ, bR, bS, hc int32
	var am, bT, e, G, bU, P, hd, he, hf, hg, hh, hi, Q, hj, hk, hl int32
	var hm, hn, ho, hp, bV, an, ao, ap, hq, bW, aq, bX, R, ar, as, hr int32
	var hs, ht, bY, at, hu, hv, hw, hx, hy, hz, hA, hB, hC, au, bZ, hD int32
	var hE, hF, hG, hH, hI, hJ, hK, hL, hM, b0, hN, b1, S, hO, hP, hQ int32
	var hR, b2, hS, b3, b4, b5, H, b6, T, hT, hU, hV, hW, hX, hY, U int32
	var hZ, h0, h1, h2, h3, h4, h5, b7, av, V, aw, h6, ax, b8, b9, ay int32
	var az, ca, cb, cc, j, k, aA, h7, h8, h9, cd, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, B, im, f, ce, cf, in, aB, io, cg, ch int32
	var ci, x, cj, aC, ip, iq, ir, ck, is, it, iu, iv, iw, ix, iy, cl int32
	var y, iz, iA, iB, cm, iC, iD, iE, iF, cn, co, iG, W, iH, iI, iJ int32
	var cp, iK, iL, cq, l, I, cr, X, iM, iN, iO, iP, iQ, iR, Y, iS int32
	var cs, iT, iU, iV, iW, iX, iY, ct, cu, aD, aE, Z, iZ, cv, aF, aG int32
	var aH, aI, n, o, aJ, i0, i1, i2, cw, i3, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, C, jg, g, cx, cy, jh, aK, ji, cz, cA int32
	var cB, z, jj, jk, jl, cC, jm, jn, jo, jp, jq, cD, jr, cE, cF, cG int32
	var aL, aa, js, jt, ju, J, ab, cH, jv, jw, jx, jy int32
	var jz, jA, jB, cI, jC, jD, cJ, aM, cK, cL, cM, cN, aN, cO, jE, jF float64
	var cP, cQ, jG, jH, jI, jJ, K, jK, cR, jL, cS, cT, cU, cV, jM, jN float64
	var jO, cW, jP, L, jQ, cX, cY, N, cZ, c0, c1, c2, jR, jS, jT, c3 float64
	var c4, D, c5, c6, jU, c7, jV, jW, c8, jX, aO float64
	_, _, _, _, _, _ = hf, hm, hV, h2, iO, iV
	c = 0
	g6 = m.G0
	b = g6 - 2192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c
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
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if p == c {
		goto g
	}
	if p != 7 {
		goto ac
	}
	jz = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(jz) == 0 {
		goto g
	}
ac:
	ak = base.I32_wrap_i64(p)
	if ak != 33 {
		goto ad
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = da
	A = b + 1984
	g7 = 0
	g8 = m.G0
	d = g8 - 48
	m.G0 = d
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	jA = *(*float64)(unsafe.Add(a, uint32(b+1584)))
	al = bP + base.I32_trunc_sat_f64_u(jA)
	g9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if g9 == g7 {
		goto ae
	}
	ha = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if ha != 0 {
		goto af
	}
ae:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aP
h:
	aR = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aR
	db = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = db
	bQ = base.I32_wrap_i64(aR)
	if bQ == 33 {
		goto ag
	}
	if bQ != 6 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665034322607079424
H:
	m.G0 = d + 48
	de = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = df
	bR = Fn2593(m, b+1568, 7576, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	if bR != 0 {
		goto ai
	}
	cI = float64(1)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cI
	if bR != 0 {
		goto g
	}
ak:
	jr = *(*int32)(unsafe.Add(a, _consts[0]))
	cE = 72
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cF<<1)+uint32(_consts[12]))))
	aL = cF * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[13])))
	js = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[14])))
	if uint32(js) <= uint32(aa) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[13]))) = aa + cG
	jt = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(jt+int32(uint32(aa)>>4)))) = uint8(cE)
	J = aa
am:
	ab = jr + J
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = J + 16
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = cH
	bK = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bK
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bK
	Fn2574(m, J, cH, b+1552)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = i
	bM = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = i
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(J)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bO
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = g1
	Fn776(m, b+2176, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = h
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = g3
	Fn984(m, b+1888, b+1472, b+1456, b+1440, b+1424)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g5
	Fn2499(m, b+1408)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dh
	Fn2612(m, b+2176, b+1392, 72952, 1154816)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dj
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ac == 0 {
		goto I
	}
	jC = *(*float64)(unsafe.Add(a, uint32(l4)))
	am = base.I32_trunc_sat_f64_u(jC)
	if ac != 7 {
		goto an
	}
	if am == 0 {
		goto I
	}
an:
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aS
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dk
	bT = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = aS & 4294967295
	if aT != 7 {
		Q = bT
		goto p
	}
	jD = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	G = base.I32_trunc_sat_f64_u(jD)
	bU = e + G
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+6)))
	if P == 0 {
		Q = G
		goto p
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dm
	hd = Fn1158(m, b+1376)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if hd != 0 {
		Q = G
		goto p
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[0]))
	hh = *(*int32)(unsafe.Add(a, _consts[17]))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(hg+hh+P*24)+22)))
	if hi == 0 {
		goto ao
	}
	Q = G
p:
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = do
	Fn1005(m, b+1824, b+1360)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	hk = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cJ))))
	bV = Q
	an = bT
	ao = 65536
	aM = cJ
	ap = hk
ap:
	hq = *(*int32)(unsafe.Add(a, _consts[18]))
	if ap == 0 {
		b5 = an
		goto aq
	}
	bW = e + l1
	aq = e + base.I32_trunc_sat_f64_u(aM)
	bX = 0
	R = bX
	ar = an
	as = bX
ar:
	if ao != 65536 {
		goto as
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(hr) <= uint32(R) {
		goto q
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(hs) <= uint32(R) {
		goto q
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+(as+ht))))
	if r == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(r) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = r
r:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dq
au:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(e+bV)+6)))
	if ao == hw {
		goto i
	}
	if aT != 7 {
		goto av
	}
	hx = *(*int32)(unsafe.Add(a, _consts[18]))
	if hx == hq {
		goto i
	}
av:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = du
	Fn1523(m, b+1808, b+1344, b+1328)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(aW+-1) {
		goto aw
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto i
	}
f:
	b3 = ar + 12
	b4 = R + 1
	if ap != b4 {
		R = b4
		ar = b3
		as = as + 8
		goto ar
	}
	b5 = b3
aq:
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bj
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ev
	bk = bj & 4294967295
	if bk != 7 {
		U = 0
		goto s
	}
	jL = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	H = base.I32_trunc_sat_f64_u(jL)
	b6 = e + H
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b6)+6)))
	if T == 0 {
		U = H
		goto s
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ex
	hT = Fn1158(m, b+816)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if hT != 0 {
		U = H
		goto s
	}
	hV = 0
	hW = *(*int32)(unsafe.Add(a, _consts[0]))
	hX = *(*int32)(unsafe.Add(a, _consts[17]))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(hW+hX+T*24)+22)))
	if hY == 0 {
		goto ax
	}
	U = H
s:
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ez
	Fn1005(m, b+1824, b+800)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	h0 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cS))))
	b7 = b5
	cT = cS
	av = h0
	V = 65536
	aw = U
ay:
	h6 = *(*int32)(unsafe.Add(a, _consts[18]))
	if av == 0 {
		goto t
	}
	ax = e + am
	b8 = e + l1
	b9 = e + aw
	ay = e + base.I32_trunc_sat_f64_u(cT)
	az = base.I32_wrap_i64(p)
	ca = base.I32_wrap_i64(ac)
	cb = -129
	cc = 67
	j = b7 + e + 9
	k = 0
	aA = e
az:
	if V != 65536 {
		goto aA
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(h7) <= uint32(k) {
		goto u
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(h8) <= uint32(k) {
		goto u
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	s = *(*int64)(unsafe.Add(a, uint32(aA+h9)))
	if s == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(s) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = s
v:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eB
aC:
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(b9)+6)))
	if V == ic {
		goto j
	}
	if bk != 7 {
		goto aD
	}
	id = *(*int32)(unsafe.Add(a, _consts[18]))
	if id == h6 {
		goto j
	}
aD:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eF
	Fn1523(m, b+1664, b+784, b+768)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(bn+-1) {
		goto aE
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto j
	}
b:
	cp = k + 1
	if av != cp {
		j = j + 12
		k = cp
		aA = aA + 8
		goto az
	}
t:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	m.G0 = b + 2192
	return
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	bS = base.B2i32(uint32(ak&-5) < 3) | base.B2i32(ak&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(bS)
	if bS != 0 {
		goto ak
	}
	goto g
af:
	hb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	q = *(*int64)(unsafe.Add(a, uint32(bP+hb)))
	if q == 0 {
		aQ = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aQ
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aQ
		goto h
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
		goto h
	}
	if q&4398046511104 != 0 {
		Fn2482(m, d+32, q)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto h
ah:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665051914793123840
	goto H
ag:
	dc = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dd
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	jB = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(jB))
	goto H
ai:
	cI = float64(0)
	goto aj
a:
	return
I:
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bA
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = f4
	cq = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = bA & 4294967295
	if bB != 7 {
		Y = cq
		goto w
	}
	jR = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	I = base.I32_trunc_sat_f64_u(jR)
	cr = l + I
	X = int32(*(*uint16)(unsafe.Add(a, uint32(cr)+6)))
	if X == 0 {
		Y = I
		goto w
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f6
	iM = Fn1158(m, b+320)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	if iM != 0 {
		Y = I
		goto w
	}
	iO = 0
	iP = *(*int32)(unsafe.Add(a, _consts[0]))
	iQ = *(*int32)(unsafe.Add(a, _consts[17]))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iP+iQ+X*24)+22)))
	if iR == 0 {
		goto aF
	}
	Y = I
w:
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f8
	Fn1005(m, b+1824, b+304)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	jS = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	cs = base.I32_trunc_sat_f64_u(jS)
	iT = *(*int32)(unsafe.Add(a, uint32(l+cs)))
	ct = cq
	cu = cs
	aD = Y
	aE = iT
	Z = 65536
aG:
	iZ = *(*int32)(unsafe.Add(a, _consts[18]))
	if aE == 0 {
		goto t
	}
	cv = l + aD
	aF = l + cu
	jT = *(*float64)(unsafe.Add(a, uint32(l3)))
	aG = base.I32_trunc_sat_f64_u(jT)
	aH = l + aG
	aI = base.I32_wrap_i64(p)
	n = ct + l + 9
	o = 0
	aJ = l
aH:
	if Z != 65536 {
		goto aI
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(i0) <= uint32(o) {
		goto x
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(i1) <= uint32(o) {
		goto x
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	v = *(*int64)(unsafe.Add(a, uint32(aJ+i2)))
	if v == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(v) {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = v
y:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ga
aK:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(cv)+6)))
	if Z == i5 {
		goto k
	}
	if bB != 7 {
		goto aL
	}
	i6 = *(*int32)(unsafe.Add(a, _consts[18]))
	if i6 == iZ {
		goto k
	}
aL:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ge
	Fn1523(m, b+1616, b+288, b+272)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(bE+-1) {
		goto aM
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto k
	}
c:
	cD = o + 1
	if aE != cD {
		n = n + 12
		o = cD
		aJ = aJ + 8
		goto aH
	}
	goto t
ao:
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	ho = *(*int32)(unsafe.Add(a, _consts[17]))
	hp = *(*int32)(unsafe.Add(a, uint32(hn+ho+P*24)+8))
	bV = G
	an = hp + 8
	ao = P
	aM = float64(0)
	ap = hl
	goto ap
aN:
	Fn2501(m, 42, 67560)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn2501(m, 42, 67560)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aV
	goto r
as:
	at = e + ar
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(at+8))))
	if hu&4 == 0 {
		goto f
	}
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(at+9))))
	if aU == 5 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aU
	hv = *(*int32)(unsafe.Add(a, uint32(at+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(hv)
	goto au
at:
	if r&4398046511104 != 0 {
		bY = b + 1824
		*(*int64)(unsafe.Add(a, uint32(bY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto r
i:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dA
	Fn2612(m, b+2096, b+1296, 67016, 1469168)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aY
	dB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dC = *(*int64)(unsafe.Add(a, uint32(l4)))
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dB
	Fn1682(m, b+2128, b+1280, b+1264, b+1248)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(aZ+-1) {
		goto aP
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	cN = float64(0)
	au = base.F64_gt(cM, cN) | base.F64_lt(cM, cN) ^ 1
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 2
	aN = base.F64_convert_i32_u(au)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = aN
	cO = float64(0)
	if base.F64_gt(aN, cO)|base.F64_lt(aN, cO) != 0 {
		goto aQ
	}
	if p != 0 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 0
K:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dT
aQ:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ad
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dU
	if 1 < uint64(ad+-1) {
		goto aS
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) != 1 {
		goto z
	}
	goto f
aw:
	if aW == 0 {
		goto f
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dw
	hz = Fn2487(m, b+1312)
	a = m.M
	if hz == 0 {
		goto f
	}
	goto i
aP:
	if base.B2i32(aZ == 0) != 0 {
		au = 1
		goto J
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dG
	hC = Fn2487(m, b+1232)
	a = m.M
	au = base.B2i32(hC == 0)
	goto J
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	jE = *(*float64)(unsafe.Add(a, uint32(l3)))
	bZ = base.B2i32(p != 7) | base.B2i32(base.I32_trunc_sat_f64_u(jE) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(bZ)
	if bZ != 1 {
		goto K
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dK
	Fn2612(m, b+1824, b+1216, 67016, 1469240)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	jF = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = jF
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a0
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dM
	Fn1682(m, b+2080, b+1200, b+1184, b+1168)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dR
	goto K
z:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a1
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dY
	a2 = 4681155362093531136
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a1
	Fn1696(m, b+1792, b+1136, b+1120)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if dZ != 1 {
		goto L
	}
	jG = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_ne(jG, float64(0)) != 0 {
		goto L
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d1
	Fn2612(m, b+1824, b+1104, 93416, 1154888)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	jH = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = jH
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a4
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a3
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d3
	Fn1689(m, b+1824, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d8
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(l1)
	hS = 2
	*(*uint8)(unsafe.Add(a, uint32(bW)+912)) = uint8(hS)
	*(*int64)(unsafe.Add(a, uint32(bW)+904)) = 4607182418800017408
	goto f
aS:
	if ad == 0 {
		goto z
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dW
	hF = Fn2487(m, b+1152)
	a = m.M
	if hF != 0 {
		goto f
	}
	goto z
L:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ea
	hJ = Fn2593(m, b+1024, 93432, 5)
	a = m.M
	if hJ == 0 {
		goto aU
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hK == 0 {
		goto aN
	}
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a6
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a7
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eb
	Fn1531(m, b+1824, b+1008, 93448, b+992, 1154960, 1)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	jI = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	ae = ed
	cR = jI
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ae
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eu
	goto aT
aU:
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if hM != 1 {
		goto aW
	}
	b0 = base.I32_wrap_i64(a8)
	if b0 == 72 {
		goto aX
	}
	if b0 != 0 {
		goto aY
	}
	Fn2501(m, 42, 67560)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	jK = *(*float64)(unsafe.Add(a, uint32(b2)))
	ae = bi
	cR = jK
	goto aV
aW:
	if a8 == 0 {
		goto aO
	}
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bf
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bg
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	er = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ep
	Fn1126(m, b+1824, b+976, b+960, b+944)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bh
	et = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = et
	bi = bh
	b2 = b + 2032
	goto M
N:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	bi = eo
	b2 = b + 2048
	goto M
aY:
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bd
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = be
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bd
	Fn1126(m, b+2048, b+864, b+848, b+832)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	goto N
aX:
	jJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_gt(K, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto O
	}
	S = base.I32_trunc_sat_f64_u(K)
aZ:
	if 2147483646 < uint32(S) {
		goto P
	}
	if base.F64_ne(K, base.F64_convert_i32_u(S)) != 0 {
		goto P
	}
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a9
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a9
	Fn2578(m, base.I32_trunc_sat_f64_u(jJ), S, b+880)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 0
a0:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ej
	goto N
O:
	if base.F64_gt(K, float64(0)) != 0 {
		goto a1
	}
	b1 = 0
a2:
	S = b1
	goto aZ
a1:
	b1 = -1
	goto a2
P:
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bb
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bc
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bb
	Fn1126(m, b+2032, b+928, b+912, b+896)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto a0
ax:
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	h2 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[0]))
	h4 = *(*int32)(unsafe.Add(a, _consts[17]))
	h5 = *(*int32)(unsafe.Add(a, uint32(h3+h4+T*24)+8))
	b7 = h5 + 8
	cT = aM
	av = h1
	V = T
	aw = H
	goto ay
u:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bm
	goto v
aA:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if ia&4 == 0 {
		goto b
	}
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bl == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bl
	ib = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(ib)
	goto aC
aB:
	if s&4398046511104 != 0 {
		cd = b + 1824
		*(*int64)(unsafe.Add(a, uint32(cd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto v
j:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eJ
	if az == 72 {
		goto a3
	}
	if az != 7 {
		goto a4
	}
	jM = *(*float64)(unsafe.Add(a, uint32(l3)))
	if aw != base.I32_trunc_sat_f64_u(jM) {
		goto d
	}
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(b9)+6)))
	if V != ih {
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	jN = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if ii != base.I32_trunc_sat_f64_u(jN) {
		goto d
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ij != ik {
		goto d
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if il&1 != 0 {
		goto d
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eL
	B = b + 1824
	im = m.G0
	f = im - 48
	m.G0 = f
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	jO = *(*float64)(unsafe.Add(a, uint32(b+688)))
	cf = ce + base.I32_trunc_sat_f64_u(jO)
	in = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aB = ce + in
	io = int32(*(*uint16)(unsafe.Add(a, uint32(cf)+6)))
	if io != 0 {
		goto a5
	}
	cg = aB + k*20
	cW = *(*float64)(unsafe.Add(a, uint32(cg)+8))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(cg)+17)))
	if E != 58 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = E
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = cW
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = E
	bo = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bo
	*(*int64)(unsafe.Add(a, uint32(f))) = bo
	Fn2591(m, f+32, f)
	a = m.M
	eM = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(B))) = eN
Q:
	m.G0 = f + 48
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eQ
a7:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fm
	Fn2612(m, b+2000, b+608, 67016, 1469312)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fp
	Fn1682(m, b+1824, b+592, b+576, b+560)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = O
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = O
	if 1 < uint64(O+-1) {
		goto a8
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto R
	}
A:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = af
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fV
	if 1 < uint64(af+-1) {
		goto a9
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto S
	}
	goto b
aE:
	if bn == 0 {
		goto b
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eH
	ig = Fn2487(m, b+752)
	a = m.M
	if ig == 0 {
		goto b
	}
	goto j
l:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fg
	goto a7
m:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bq
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e9
	if base.I32_wrap_i64(bq) != 0 {
		goto ba
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(cj)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = br
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fa
	Fn1583(m, b+1824, b+704, x)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fc
ba:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fe
	goto l
B:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bp
	goto m
d:
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e6
	Fn1683(m, b+1824, b+672, b+656)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e8
	goto l
a4:
	if az&cb != cc {
		goto d
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if eW != 1 {
		goto d
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e0
	Fn1086(m, b+1824, b+640, b+624)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e2
	goto l
a3:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if eR != 1 {
		goto d
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.F64_gt(L, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(L, float64(4.294967296e+09)) == 0 {
		goto T
	}
	x = base.I32_trunc_sat_f64_u(L)
bb:
	if 2147483646 < uint32(x) {
		goto U
	}
	if base.F64_ne(L, base.F64_convert_i32_u(x)) != 0 {
		goto U
	}
	jQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	cj = base.I32_trunc_sat_f64_u(jQ)
	aC = e + cj
	ip = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(ip) <= uint32(x) {
		goto B
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(iq) <= uint32(x) {
		goto B
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+ir+x<<3)))
	if t == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(t) {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = t
	goto m
a5:
	ch = k << 3
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(aB+k+ch&-64))))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = eO
	jP = *(*float64)(unsafe.Add(a, uint32(aB+ch+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(B))) = jP
	goto Q
a6:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = E
	*(*float64)(unsafe.Add(a, uint32(B))) = cW
	goto Q
T:
	if base.F64_gt(L, float64(0)) != 0 {
		goto bd
	}
	ci = 0
be:
	x = ci
	goto bb
bd:
	ci = -1
	goto be
U:
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eV
	Fn1683(m, b+2112, b+736, b+720)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto l
bc:
	if t&4398046511104 != 0 {
		ck = b + 1824
		*(*int64)(unsafe.Add(a, uint32(ck)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ck))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto m
R:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if ca != 72 {
		goto bf
	}
	if bt != 1 {
		goto C
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.F64_gt(N, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(N, float64(4.294967296e+09)) == 0 {
		goto V
	}
	y = base.I32_trunc_sat_f64_u(N)
bg:
	if 2147483646 < uint32(y) {
		goto W
	}
	if base.F64_ne(N, base.F64_convert_i32_u(y)) != 0 {
		goto W
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(iz) <= uint32(y) {
		goto D
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(iA) <= uint32(y) {
		goto D
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	u = *(*int64)(unsafe.Add(a, uint32(e+iB+y<<3)))
	if u == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(u) {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = u
E:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bv
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fN
	if base.I32_wrap_i64(bv) != 0 {
		goto bi
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(am)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bw
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fO
	Fn1583(m, b+2064, b+432, y)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
bi:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fQ
F:
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	by = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if by != 1 {
		goto bj
	}
	W = base.B2i32(bx != 1) | base.F64_ne(cZ, c0)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(W)
	goto A
a8:
	if O == 0 {
		goto A
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fu
	iy = Fn2487(m, b+544)
	a = m.M
	if iy == 0 {
		goto A
	}
	goto R
D:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bu
	goto E
C:
	fH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fK
	Fn1683(m, b+1824, b+496, b+480)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fM
	goto F
bf:
	if ca&cb != cc {
		goto C
	}
	if bt != 1 {
		goto C
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fE
	Fn1086(m, b+1824, b+528, b+512)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fG
	goto F
V:
	if base.F64_gt(N, float64(0)) != 0 {
		goto bk
	}
	cl = 0
bl:
	y = cl
	goto bg
bk:
	cl = -1
	goto bl
W:
	fv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fy
	Fn1683(m, b+1824, b+464, b+448)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fA
	goto F
bh:
	if u&4398046511104 != 0 {
		cm = b + 1824
		*(*int64)(unsafe.Add(a, uint32(cm)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto E
bj:
	cn = base.I32_wrap_i64(bx)
	co = base.I32_wrap_i64(by)
	if co&-129 != 67 {
		goto bm
	}
	if cn&-129 == 67 {
		fR = *(*int64)(unsafe.Add(a, uint32(b)+2088))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = fR
		fS = *(*int64)(unsafe.Add(a, uint32(b)+2080))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = fS
		fT = *(*int64)(unsafe.Add(a, uint32(b)+2128))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = fT
		fU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = fU
		iG = Fn2594(m, b+416, b+400)
		a = m.M
		W = base.B2i32(iG == 0)
		goto G
	}
bm:
	if co != cn {
		W = 1
		goto G
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(cZ) != base.I32_trunc_sat_f64_u(c0))
	goto G
S:
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f3
	Fn605(m, b+1824, l1, b+368, b+352, b+336)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(l1)
	iJ = 2
	*(*uint8)(unsafe.Add(a, uint32(b8)+912)) = uint8(iJ)
	bz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b8)+904)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bz
	goto b
a9:
	if af == 0 {
		goto b
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fX
	iH = Fn2487(m, b+384)
	a = m.M
	if iH == 0 {
		goto b
	}
	goto S
aF:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	iV = 0
	iW = *(*int32)(unsafe.Add(a, _consts[0]))
	iX = *(*int32)(unsafe.Add(a, _consts[17]))
	iY = *(*int32)(unsafe.Add(a, uint32(iW+iX+X*24)+8))
	ct = iY + 8
	cu = 0
	aD = I
	aE = iU
	Z = X
	goto aG
x:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bD
	goto y
aI:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if i3&4 == 0 {
		goto c
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bC == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bC
	i4 = *(*int32)(unsafe.Add(a, uint32(n+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(i4)
	goto aK
aJ:
	if v&4398046511104 != 0 {
		cw = b + 1824
		*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto y
k:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	D = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gi
	Fn2612(m, b+1824, b+240, 67016, 1469384)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gk = *(*int64)(unsafe.Add(a, uint32(l3)))
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gj
	Fn1682(m, b+1824, b+224, b+208, b+192)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ah
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gn
	if 1 < uint64(ah+-1) {
		goto bn
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto X
	}
	goto c
aM:
	if bE == 0 {
		goto c
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gg
	i8 = Fn2487(m, b+256)
	a = m.M
	if i8 == 0 {
		goto c
	}
	goto k
X:
	if aI == 72 {
		goto bo
	}
	if aI != 7 {
		goto bp
	}
	if aD != aG {
		goto e
	}
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(cv)+6)))
	if Z != jc {
		goto e
	}
	jd = *(*int32)(unsafe.Add(a, uint32(n+-5)))
	if jd != base.I32_trunc_sat_f64_u(D) {
		goto e
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.I32_wrap_i64(ag) != je {
		goto e
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if jf&1 != 0 {
		goto e
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gs
	C = b + 1824
	jg = m.G0
	g = jg - 48
	m.G0 = g
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	jU = *(*float64)(unsafe.Add(a, uint32(b+112)))
	cy = cx + base.I32_trunc_sat_f64_u(jU)
	jh = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aK = cx + jh
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(cy)+6)))
	if ji != 0 {
		goto bq
	}
	cz = aK + o*20
	c7 = *(*float64)(unsafe.Add(a, uint32(cz)+8))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(cz)+17)))
	if F != 58 {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = F
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = c7
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = F
	bH = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bH
	*(*int64)(unsafe.Add(a, uint32(g))) = bH
	Fn2591(m, g+32, g)
	a = m.M
	gt = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(C))) = gu
Y:
	m.G0 = g + 48
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gx
bs:
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g0
	Fn605(m, b+1824, l1, b+32, b+16, b)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto c
bn:
	if ah == 0 {
		goto c
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gq
	jb = Fn2487(m, b+176)
	a = m.M
	if jb == 0 {
		goto c
	}
	goto X
n:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gU
	goto bs
e:
	gN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gQ
	Fn1683(m, b+1824, b+96, b+80)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gS
	goto n
bp:
	if aI&-129 != 67 {
		goto e
	}
	if ag != 1 {
		goto e
	}
	gH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gK
	Fn1086(m, b+1824, b+64, b+48)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gM
	goto n
bo:
	if ag != 1 {
		goto e
	}
	if base.F64_gt(D, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	z = base.I32_trunc_sat_f64_u(D)
bt:
	if 2147483646 < uint32(z) {
		goto aa
	}
	if base.F64_ne(D, base.F64_convert_i32_u(z)) != 0 {
		goto aa
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(jj) <= uint32(z) {
		goto o
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(jk) <= uint32(z) {
		goto o
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	w = *(*int64)(unsafe.Add(a, uint32(l+jl+z<<3)))
	if w == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(w) {
		goto bu
	}
	aj = 1
	aO = base.F64_reinterpret_i64(w)
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = aO
	goto n
bq:
	cA = o << 3
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(aK+o+cA&-64))))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = gv
	jV = *(*float64)(unsafe.Add(a, uint32(aK+cA+o&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(C))) = jV
	goto Y
br:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = F
	*(*float64)(unsafe.Add(a, uint32(C))) = c7
	goto Y
Z:
	if base.F64_gt(D, float64(0)) != 0 {
		goto bv
	}
	cB = 0
bw:
	z = cB
	goto bt
bv:
	cB = -1
	goto bw
aa:
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gE
	Fn1683(m, b+1824, b+160, b+144)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gG
	goto n
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(aG)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gz
	Fn1583(m, b+1824, b+128, z)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	jX = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aj = gA
	aO = jX
	goto ab
bu:
	if w&4398046511104 == 0 {
		goto bx
	}
	cC = b + 1824
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	jW = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	ai = gy
	c8 = jW
by:
	if base.I32_wrap_i64(ai) != 0 {
		aj = ai
		aO = c8
		goto ab
	}
	goto o
bx:
	ai = int64(uint64(w)>>43) & 255
	c8 = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto by
al:
	ju = Fn2503(m, cG, cE)
	a = m.M
	J = ju
	goto am
}
func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, eX, eY, a3, a4, ah, eZ, e0, e1, a5, a6, e2, e3, a7, a8, a9 int64
	var e4, e5, e6, ba, e7, bb, bc, e8, e9, fa, fb, bd, be, bf, bg, bh int64
	var bi, fc, fd, fe, ff, bj, fg, fh, fi, fj, bk, bl, v, fk, fl, fm int64
	var fn, ai, bm, fo, fp, aj, ak, al, fq, bn, fr, fs, ft, fu, bo, fv int64
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, bp, bq, fF, br, fG, fH, fI int64
	var fJ, bs, bt, o, bu, fK, fL, bv, bw, I, am, fM, fN, an, bx, fO int64
	var fP, by, fQ, fR, fS, ao, fT, bz, fU, fV, fW, fX, bA, fY, fZ, f0 int64
	var f1, f2, bB, f3, f4, bC, f5, f6, f7, f8, ap, f9, ga, gb, gc, gd int64
	var ge, gf, gg, gh, gi, gj, bD, bE, aq, gk, gl, bF, gm, gn, gp, gq int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, p, gC, gD, gE, ar int64
	var bG, gF, gG, bH, gH, gI, bI, bJ, gJ, gK, bK, bL, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, bM, q, bN, bO, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, bP, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, as, bQ, hl, hm, bR, r, bS, bT, hn, ho, hp int64
	var hq, hr, hs, ht, bU, hu, hv, bV, bW, at, au, hw, hx, hy, hz, hA int64
	var hB, hC, hD, hE, hF, bX, bY, av, aw, hG, hH, hI, hJ, hK, hL, hM int64
	var hN, hO, hP, bZ, b0, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, b1 int64
	var ax, h0, b2, b3, J, h1, h2, h3, h4, h5, h6, h7, h8, b4, b5, b6 int64
	var b7, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, b8, b9, ik, il, im int64
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, ay, ca, cb, cc, iy int64
	var iz, iA, iB, iC, cd, iD, iE, iF, iG, iH, ce, cf, iI, iJ, cg, iK int64
	var iL, iM, ch, iN, iO, iP, ci, cj, iQ, iR, ck, iS, iT, iU, iV, iW int64
	var iX, iY, iZ, i0, cl, cm, cn, co, az, aA, i1, i2, i3, i4, i5, i6 int64
	var i7, i8, cp, i9, ja, jb, jc, jd, je, jf, cq, cr, jg, jh, ji, jj int64
	var jk, jl, jm, jn, jo, jp, jq, jr, js, jt, cs, ct, ju, jv, cu, cv int64
	var jw, jx, cw, cx, jy, jz, jA, jB, jC, jD, cy, jE, jF, jG, cz, cA int64
	var jH, jI, jJ, jK, jL, jM, cB, cC, jN, jO, jP, jQ, aB, cD, jR, jS int64
	var cE, cF, aC, cG, jT, jU, cH, cI, cJ, cK, jV, jW, jX, jY, jZ, j0 int64
	var j1, j2, j3, j4, j5, j6, cL, j7, cM, cN, j8, j9, ka, kb, kc, kd int64
	var ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt int64
	var ku, kv, kw, kx, cO, ky, cP, cQ, kz, kA, kB, kC, cR, kD, kE, kF int64
	var kG, kH, kI, kJ, kK, kL, kM, kN, kO, cS int64
	var kP, b, l, f, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var k2, k3, k4, k5, cT, k6, k7, cU, cV, cW, k8, cX, k9, la, lb, lc int32
	var ld, aD, le, lf, lg, lh, cY, cZ, c0, w, li, c1, c2, c3, lj, c4 int32
	var lk, c5, c6, c7, c8, ll, c9, da, db, dc, dd, lm, K, de, ln, L int32
	var lo, lp, lq, df, lr, ls, dg, lt, dh, di, aE, N, lu, lv, lw, lx int32
	var O, ly, lz, P, dj, dk, dl, k, lA, lB, lC, dm, lD, lE, lF, lG int32
	var lH, lI, Q, lJ, lK, lL, aF, lM, lN, lO, lP, x, lQ, lR, d, dn int32
	var aG, lS, lT, lU, do, dp, lV, lW, lX, lY, dq, dr, ds, lZ, l6, l7 int32
	var R, l8, y, l9, ma, e, dt, aH, mb, mc, md, du, dv, me, mf, mg int32
	var mh, mi, mj, mk, ml, G, dw, mm, dx, dy, aI, S, mn, mo, mp, mq int32
	var T, mr, ms, U, dz, dA, dB, mt, mu, mv, mw, mx, dC, my, mz, mA int32
	var dD, dE, dF, mB, mC, mD, dG, dH, dI, mE, mF, dJ, dK, dL, aJ, V int32
	var mG, mH, mI, mJ, z, mK, dM, W, dN, mL, mM, mN, mO, mP, mQ, X int32
	var mR, Y, dO, mS, mT, mU, mV, mW, mX, mY, mZ, m0, dP, m1, dQ, dR int32
	var aK, Z, m2, m3, m4, m5, aa, m6, m7, ab, dS, dT, dU, h, m8, m9 int32
	var dV, na, nb, nc, nd, ne, nf, aL, dW, dX, dY, dZ, ng, nh, ni, nj int32
	var nk, nl, nm, nn, no, np, nq, d0, nr, ns, nt, nu, nv, nw, nx, d1 int32
	var d2, d3, d4, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK int32
	var nL int32
	var n, d5, nM, nN, d6, A, nO, d7, ac, ad, d8, d9, nP, s, i, B float64
	var ea, aM, eb, g, ae, af, ec, aN, aO, ag, ed, nQ, t, ee, aP, ef float64
	var eg, aQ, eh, ei, aR, C, ej, aS, ek, el, aT, em, en, aU, eo, ep float64
	var eq, aV, er, es, et, nR, eu, nS, nT, nU, H, ev, ew, ex, nV, nW float64
	var D, ey, aW, ez, eA, nX, nY, eB, eC, eD, nZ, n0, eE, E, eF, aX float64
	var eG, F, eH, aY, eI, eJ, n1, n2, n3, n4, n5, n6, eK, aZ, eL, eM float64
	var a0, eN, eO, j, n7, n8, n9, eP, eQ, eR, oa, u, eS, a1, eT, eU float64
	var a2, eV, eW float64
	_, _, _, _ = k8, lj, lJ, l8
	c = 0
	kP = m.G0
	b = kP - 3088
	m.G0 = b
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
	n = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = n
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + l1
	*(*int64)(unsafe.Add(a, uint32(f)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	kQ = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+2560)) = uint8(kQ)
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = eY
	Fn2612(m, b+3056, b+2432, 87960, 1427768)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = n
	kS = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+2576)) = uint8(kS)
	*(*int64)(unsafe.Add(a, uint32(f)+2568)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = a3
	Fn2612(m, b+3072, b+2416, 105784, 1427840)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ah
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = e1
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	Fn2612(m, b+3072, b+2400, 105808, 1427912)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = a5
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e3
	Fn2612(m, b+3072, b+2384, 91576, 1427984)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a7
	Fn2612(m, b+2992, b+2368, 68600, 1428056)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = a9
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e4
	if base.I32_wrap_i64(a9) != 7 {
		goto K
	}
	nM = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(nM) == 0 {
		o = ah
		s = d5
		goto c
	}
K:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e6
	Fn2612(m, b+3072, b+2352, 91576, 1428128)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ba
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = e7
	if base.I32_wrap_i64(ba) == 0 {
		goto L
	}
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bb
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bc
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bc
	Fn1531(m, b+3072, b+2336, 68600, b+2320, 1428200, 1)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fb
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = be
	Fn2612(m, b+3072, b+2304, 4208, 1428272)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bf
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+2984))
	if k0 == 0 {
		goto M
	}
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bh
	bi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bi
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bi
	Fn1531(m, b+3072, b+2288, 4208, b+2272, 1428344, 1)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ff
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	switch k2 {
	case 0:
		goto N
	default:
	case 7:
		goto O
	}
P:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fj
	Fn1531(m, b+3072, b+2256, 4208, b+2240, 1428416, 1)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bk
	v = ah
	A = d5
Q:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fn
	Fn2612(m, b+3072, b+2224, 87824, 1428488)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ai
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bm
	if base.I32_wrap_i64(ai) == 7 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 4607182418800017408
S:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fp
	Fn2612(m, b+3072, b+2208, 87960, 1428560)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aj
	Fn2612(m, b+2928, b+2192, 105808, 1428632)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = al
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fq
	ac = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if al != 1 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	cU = base.B2i32(bn != 1) | base.F64_ne(ac, ad)
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(cU)
	if cU != 0 {
		goto d
	}
	o = v
	s = A
c:
	aD = base.I32_trunc_sat_f64_u(s)
	bu = o & 4294967295
	if bu != 7 {
		goto U
	}
	if aD == 0 {
		goto q
	}
U:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fL
	Fn2612(m, b+3072, b+2048, 88784, 1428920)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = I
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bv
	lf = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	i = float64(0)
h:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fN
	Fn2612(m, b+3072, b+2032, 90368, 1428992)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = an
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = an
	if an == 1 {
		cY = b + 2992
		goto V
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fP
	Fn1001(m, b+3072, b+2016)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	cY = b + 3072
V:
	B = *(*float64)(unsafe.Add(a, uint32(cY)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	c0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
X:
	w = c0 & -536870913
	g = base.F64_convert_i32_s(w)
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = g
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = by
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fS
	Fn2612(m, b+3072, b+2000, 90368, 1429064)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ao
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fT
	ae = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	af = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if bz != 1 {
		goto Y
	}
	c1 = base.B2i32(ao != 1) | base.F64_ne(ae, af)
	ec = base.F64_convert_i32_u(c1)
	if c1 == 0 {
		aR = ec
		goto i
	}
	ag = ec
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = n
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bA
	ed = *(*float64)(unsafe.Add(a, uint32(f)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = ed
	if bA == 1 {
		t = ed
		goto Z
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fZ
	Fn1001(m, b+3072, b+1936)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	t = nQ
Z:
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	c6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
ab:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		c8 = w
		goto ac
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		c7 = 0
		goto ad
	}
	eg = float64(4.294967296e+09)
	aQ = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), eg)), g)
	if base.F64_lt(aQ, float64(0)) != 0 {
		goto ae
	}
	eh = aQ
af:
	c7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eh))
ad:
	c8 = c7
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	if base.F64_eq(g, base.F64_convert_i32_s(c8&c6)) != 0 {
		goto ag
	}
	ei = float64(0)
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = ei
	aU = ag
ai:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if 1 < uint64(bB+-1) {
		goto aj
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) == 1 {
		goto r
	}
s:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jt
	Fn2612(m, b+3072, b+496, 87784, 1430288)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cs
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jv
	Fn2612(m, b+3072, b+480, 91392, 1430360)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cu
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jx
	Fn2612(m, b+3072, b+464, 71024, 1430432)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cw
	dP = b + 3072
	m1 = 5
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(dQ<<1)+uint32(_consts[12]))))
	aK = dQ * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[13])))
	m2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[14])))
	if uint32(m2) <= uint32(Z) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[13]))) = Z + dR
	m3 = *(*int32)(unsafe.Add(a, _consts[15]))
	m4 = 7
	*(*uint8)(unsafe.Add(a, uint32(m3+int32(uint32(Z)>>4)))) = uint8(m4)
	aa = Z
al:
	*(*int64)(unsafe.Add(a, uint32(dP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dP))) = base.F64_convert_i32_u(aa)
	m6 = 0
	m7 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = m7 + aa
	*(*uint16)(unsafe.Add(a, uint32(ab)+2)) = uint16(m1)
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(m6)
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = 65536
	dS = aa + 16
	dT = 2147483647
	if uint32(dS) < uint32(dT) {
		goto am
	}
	dU = dT
an:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = dU
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jz
	n1 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	h = l + base.I32_trunc_sat_f64_u(n1)
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = n2
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(jA)
	n3 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = n3
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(jB)
	n4 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = n4
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(jC)
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = n5
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(jD)
	m8 = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(m8)
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 0
	m9 = 5
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(m9)
	dV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	if dV != 0 {
		goto ao
	}
	na = Fn2581(m, 110816)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(na)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cy
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jG
	Fn1456(m, b+3072, b+448, 1072952, b+432)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
ap:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	switch nd {
	case 0:
		goto aq
	default:
	case 7:
		goto ar
	}
as:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jM
	Fn1531(m, b+3072, b+416, 4208, b+400, 1430504, 1)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cB
	aL = b + 2752
at:
	jN = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jO
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	dX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
av:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		dZ = w
		goto aw
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		dY = 0
		goto ax
	}
	eM = float64(4.294967296e+09)
	a0 = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), eM)), g)
	if base.F64_lt(a0, float64(0)) != 0 {
		goto ay
	}
	eN = a0
az:
	dY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eN))
ax:
	dZ = dY
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	eO = base.F64_convert_i32_s(dZ | dX)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = eO
	j = eO
k:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jQ
	Fn2612(m, b+3072, b+384, 4208, 1430576)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aB
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cD
	if base.I32_wrap_i64(aB) != 7 {
		i = j
		goto h
	}
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(n7) != 0 {
		i = j
		goto h
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jS
	Fn2612(m, b+3072, b+368, 91576, 1430648)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cE
	Fn2612(m, b+3072, b+352, 68600, 1430720)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aC
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cG
	if base.I32_wrap_i64(aC) != 7 {
		goto aA
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(n8) == 0 {
		goto aB
	}
aA:
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jU
	nj = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	Fn2612(m, b+3072, b+336, 4208, 1430792)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cH
	if nj == 0 {
		goto aC
	}
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cJ
	cK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cK
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cK
	Fn1531(m, b+3072, b+320, 4208, b+304, 1430864, 1)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jY
	nm = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if nm == 0 {
		goto aD
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j2
	Fn1531(m, b+3072, b+288, 105808, b+272, 1430936, 1)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j6
	Fn2612(m, b+3072, b+256, 91576, 1431008)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cL
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = j7
	if base.I32_wrap_i64(cL) == 0 {
		goto aE
	}
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cM
	cN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cN
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cN
	Fn1531(m, b+3072, b+240, 68600, b+224, 1431080, 1)
	a = m.M
	np = m.ExcPending
	if np == 0 {
		ka = *(*int64)(unsafe.Add(a, uint32(b)+3080))
		*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ka
		kb = *(*int64)(unsafe.Add(a, uint32(b)+3072))
		*(*int64)(unsafe.Add(a, uint32(b)+2832)) = kb
		i = j
		goto h
	}
a:
	return
L:
	Fn2501(m, 42, 67560)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2501(m, 42, 67560)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn2501(m, 42, 67560)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn2501(m, 42, 67560)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2501(m, 42, 67560)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	nN = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.I32_trunc_sat_f64_u(nN) != 0 {
		goto P
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bj
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = d6
	v = bj
	A = d6
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	nO = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	cT = base.I32_trunc_sat_f64_u(nO)
	if cT != 0 {
		goto aH
	}
	d7 = float64(0)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = d7
	if cT == 0 {
		o = v
		s = A
		goto c
	}
	goto S
aH:
	d7 = float64(1)
	goto aI
d:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	switch k9 {
	case 0:
		goto aJ
	default:
	case 7:
		goto aK
	}
aL:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fE
	Fn1531(m, b+3072, b+2112, 4208, b+2096, 1428776, 1)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bp
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2952)))
	br = fF
aM:
	if base.I32_wrap_i64(br) == 0 {
		goto aG
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fJ
	Fn1531(m, b+3072, b+2080, 105808, b+2064, 1428848, 1)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bs
	o = v
	s = A
	goto c
T:
	cV = base.I32_wrap_i64(bn)
	cW = base.I32_wrap_i64(al)
	if cW&-129 != 67 {
		goto aN
	}
	if cV&-129 == 67 {
		goto aO
	}
aN:
	if cW == cV {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4607182418800017408
	goto d
aO:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fu
	cX = Fn2594(m, b+2176, b+2160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	if cX != 0 {
		goto aQ
	}
	d9 = float64(1)
aR:
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = d9
	if cX != 0 {
		o = v
		s = A
		goto c
	}
	goto d
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	k8 = base.B2i32(base.I32_trunc_sat_f64_u(ac) != base.I32_trunc_sat_f64_u(ad))
	if base.I32_trunc_sat_f64_u(ac) != base.I32_trunc_sat_f64_u(ad) {
		goto aS
	}
	d8 = float64(0)
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = d8
	if base.I32_trunc_sat_f64_u(ac) != base.I32_trunc_sat_f64_u(ad) {
		goto d
	}
	o = v
	s = A
	goto c
aS:
	d8 = float64(1)
	goto aT
aQ:
	d9 = float64(0)
	goto aR
aJ:
	Fn2501(m, 42, 67560)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	nP = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(nP) != 0 {
		goto aL
	}
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2952)))
	if bo == 0 {
		goto aF
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fy
	Fn1531(m, b+2880, b+2144, 105784, b+2128, 1428704, 1)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = fA
	br = bo
	goto aM
aU:
	Fn2501(m, 42, 67560)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn2501(m, 42, 67560)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn2501(m, 42, 67560)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn2501(m, 42, 67560)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn2501(m, 42, 67560)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn2501(m, 42, 67560)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	*(*int64)(unsafe.Add(a, uint32(l0))) = cS
	m.G0 = b + 3088
	return
aB:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if nq == 7 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 0
t:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if nr == 0 {
		goto aW
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kh
	Fn1531(m, b+3072, b+208, 88784, b+192, 1431152, 1)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kn
	Fn1531(m, b+3072, b+176, 105784, b+160, 1431224, 1)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kt
	Fn1531(m, b+3072, b+144, 105808, b+128, 1431296, 1)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = kv
	if bu != 7 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	if aD != 0 {
		goto aY
	}
	eQ = float64(1)
aZ:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = eQ
	if aD != 0 {
		goto u
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kx
	Fn2612(m, b+3072, b+112, 91576, 1431368)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cO
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ky
	if base.I32_wrap_i64(cO) == 0 {
		goto aV
	}
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cP
	cQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cQ
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	Fn1531(m, b+3072, b+96, 88040, b+80, 1431440, 1)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kC
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = n
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cR
	eR = *(*float64)(unsafe.Add(a, uint32(f)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = eR
	if cR == 1 {
		u = eR
		goto a0
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kE
	Fn1001(m, b+3072, b+64)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	oa = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	u = oa
a0:
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto a1
	}
	d2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
a2:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto a3
	}
	d4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	eW = base.F64_convert_i32_s(d4 | d2)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = eW
	ny = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2608)) = uint8(ny)
	*(*float64)(unsafe.Add(a, uint32(f)+2600)) = eW
	nz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if nz == 0 {
		goto aU
	}
	kF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kI
	Fn1531(m, b+3072, b+48, 88040, b+32, 1431512, 1)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b))) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kO
	Fn1531(m, b+3072, b+16, 87936, b, 1431584, 1)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	goto q
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		cZ = 0
		goto a5
	}
	ea = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), ea)), B)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto a6
	}
	eb = aM
a7:
	cZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eb))
a5:
	c0 = cZ
	goto X
a6:
	eb = base.F64_add(aM, ea)
	goto a7
i:
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if f0 == 1 {
		c9 = l5
		goto a8
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f2
	Fn1001(m, b+3072, b+1952)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	c9 = b + 3072
a8:
	C = *(*float64)(unsafe.Add(a, uint32(c9)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto a9
	}
	db = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
ba:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		dd = w
		goto bb
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		dc = 0
		goto bc
	}
	el = float64(4.294967296e+09)
	aT = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), el)), g)
	if base.F64_lt(aT, float64(0)) != 0 {
		goto bd
	}
	em = aT
be:
	dc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(em))
bc:
	dd = dc
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	if base.F64_eq(g, base.F64_convert_i32_s(dd&db)) != 0 {
		goto bf
	}
	en = float64(0)
bg:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = en
	aU = aR
	goto ai
Y:
	c2 = base.I32_wrap_i64(ao)
	c3 = base.I32_wrap_i64(bz)
	if c3&-129 != 67 {
		goto bh
	}
	if c2&-129 == 67 {
		goto bi
	}
bh:
	if c3 != c2 {
		ag = float64(1)
		goto j
	}
	lj = base.B2i32(base.I32_trunc_sat_f64_u(ae) != base.I32_trunc_sat_f64_u(af))
	if base.I32_trunc_sat_f64_u(ae) != base.I32_trunc_sat_f64_u(af) {
		goto bj
	}
	aN = float64(0)
bk:
	if base.I32_trunc_sat_f64_u(ae) != base.I32_trunc_sat_f64_u(af) {
		ag = aN
		goto j
	}
	aR = aN
	goto i
bi:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fX
	c4 = Fn2594(m, b+1984, b+1968)
	a = m.M
	if c4 != 0 {
		goto bl
	}
	aO = float64(1)
bm:
	if c4 != 0 {
		aR = aO
		goto i
	}
	ag = aO
	goto j
bj:
	aN = float64(1)
	goto bk
bl:
	aO = float64(0)
	goto bm
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		c5 = 0
		goto bn
	}
	ee = float64(4.294967296e+09)
	aP = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), ee)), t)
	if base.F64_lt(aP, float64(0)) != 0 {
		goto bo
	}
	ef = aP
bp:
	c5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ef))
bn:
	c6 = c5
	goto ab
bo:
	ef = base.F64_add(aP, ee)
	goto bp
ae:
	eh = base.F64_add(aQ, eg)
	goto af
ag:
	ei = float64(1)
	goto ah
a9:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		da = 0
		goto bq
	}
	ej = float64(4.294967296e+09)
	aS = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), ej)), C)
	if base.F64_lt(aS, float64(0)) != 0 {
		goto br
	}
	ek = aS
bs:
	da = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ek))
bq:
	db = da
	goto ba
br:
	ek = base.F64_add(aS, ej)
	goto bs
bd:
	em = base.F64_add(aT, el)
	goto be
bf:
	en = float64(1)
	goto bg
r:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	if w != 0 {
		goto bt
	}
	eq = float64(0)
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = eq
	if w == 0 {
		goto bv
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 37
	aV = *(*float64)(unsafe.Add(a, uint32(f)+2248))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2256)))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = aV
	er = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if bC != 1 {
		goto bw
	}
	L = base.B2i32(K == 1) & base.F64_eq(er, aV)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_s(L)
bv:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ap
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = f9
	if 1 < uint64(ap+-1) {
		goto bx
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	et = float64(0)
	if base.F64_gt(es, et)|base.F64_lt(es, et) == 1 {
		goto v
	}
m:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if lq == 7 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = 4607182418800017408
bz:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gf
	Fn2612(m, b+2912, b+1856, 87784, 1429136)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gj
	Fn2612(m, b+3072, b+1840, 91392, 1429208)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bD
	dg = b + 2816
	lt = 5
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	di = int32(*(*uint16)(unsafe.Add(a, uint32(dh<<1)+uint32(_consts[12]))))
	aE = dh * 12
	N = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[13])))
	lu = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[14])))
	if uint32(lu) <= uint32(N) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[13]))) = N + di
	lv = *(*int32)(unsafe.Add(a, _consts[15]))
	lw = 7
	*(*uint8)(unsafe.Add(a, uint32(lv+int32(uint32(N)>>4)))) = uint8(lw)
	O = N
bB:
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dg))) = base.F64_convert_i32_u(O)
	ly = 0
	lz = *(*int32)(unsafe.Add(a, _consts[0]))
	P = lz + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(lt)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(ly)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	dj = O + 16
	dk = 2147483647
	if uint32(dj) < uint32(dk) {
		goto bC
	}
	dl = dk
bD:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dl
	nS = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	k = l + base.I32_trunc_sat_f64_u(nS)
	lA = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(lA)
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aq
	nT = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = nT
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(gk)
	nU = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = nU
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(gl)
	lB = 1799
	*(*uint16)(unsafe.Add(a, uint32(k)+19)) = uint16(lB)
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = aq
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = aq
	lC = 5
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(lC)
	dm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	if dm != 0 {
		goto bE
	}
	lD = Fn2581(m, 110760)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(lD)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bF
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gp
	Fn1456(m, b+3072, b+1824, 1072880, b+1808)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
bF:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if lG == 0 {
		goto bG
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gt
	Fn1531(m, b+2800, b+1792, 4208, b+1776, 1429280, 1)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = gv
bH:
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gB
	Fn2612(m, b+3072, b+1760, 87784, 1429352)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = p
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gC
	H = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	if p != 1 {
		goto bI
	}
	if base.F64_eq(H, float64(1)) != 0 {
		goto w
	}
	if base.F64_eq(H, float64(3)) != 0 {
		goto x
	}
	if base.F64_eq(H, float64(0)) != 0 {
		goto n
	}
	if base.F64_eq(H, float64(2)) != 0 {
		goto y
	}
b:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ix
	Fn2612(m, b+3072, b+912, 71024, 1429856)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ay
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ca
	if base.I32_wrap_i64(ay) == 7 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = 4607182418800017408
bK:
	my = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if my == 0 {
		goto bL
	}
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cb
	cc = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cc
	iy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cb
	Fn1139(m, b+2768, b+896, b+880, -1554927784)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if iA == 1 {
		dD = b + 2768
		goto bM
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iC
	Fn1001(m, b+2560, b+864)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	dD = b + 2560
bM:
	E = *(*float64)(unsafe.Add(a, uint32(dD)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto bN
	}
	dF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
bO:
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_s(dF | 64)
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cd
	Fn1531(m, b+3072, b+848, 32800, b+832, 1429928, 1)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = aU
	if base.F64_eq(aU, float64(0)) != 0 {
		goto bP
	}
	ce = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ce
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cf
	iI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cf
	Fn1139(m, b+3072, b+816, b+800, -1554927784)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cg
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iK
	if cg == 1 {
		dG = b + 2768
		goto bQ
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iM
	Fn1001(m, b+2560, b+784)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	dG = b + 2560
bQ:
	F = *(*float64)(unsafe.Add(a, uint32(dG)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto bR
	}
	dI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
bS:
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_s(dI | 8192)
	iN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ch
	Fn1531(m, b+3072, b+768, 32800, b+752, 1430000, 1)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ci
bP:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iR
	Fn2612(m, b+3072, b+736, 97344, 1430072)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ck
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = iS
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	dJ = base.I32_wrap_i64(ck)
	if dJ == 72 {
		goto bT
	}
	if dJ != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(eJ) != 0 {
		goto z
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = iU
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(dK<<1)+uint32(_consts[12]))))
	aJ = dK * 12
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[13])))
	mG = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[14])))
	if uint32(mG) <= uint32(V) {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[13]))) = V + dL
	mH = *(*int32)(unsafe.Add(a, _consts[15]))
	mI = 72
	*(*uint8)(unsafe.Add(a, uint32(mH+int32(uint32(V)>>4)))) = uint8(mI)
	z = V
bV:
	mK = 0
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	W = dM + z
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = mK
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 4
	dN = z + 16
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	base.MemoryFill(m, dM+dN, int32(0), int32(32))
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iW
	Fn2575(m, z, 0, b+608)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l+z))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(z)
	mM = *(*int32)(unsafe.Add(a, uint32(b)+2840))
	if mM == 0 {
		goto bW
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i0
	Fn1531(m, b+3072, b+592, 97344, b+576, 1430144, 1)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cl
	j = i
	goto k
aj:
	if bB == 0 {
		goto s
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f4
	lm = Fn2487(m, b+1920)
	a = m.M
	if lm == 0 {
		goto s
	}
	goto r
bt:
	eq = float64(1)
	goto bu
bw:
	de = base.I32_wrap_i64(bC)
	if de&-129 != 67 {
		goto bX
	}
	if K&127 == 67 {
		f5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
		*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f5
		f6 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
		*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f6
		f7 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
		*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f7
		f8 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
		*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f8
		ln = Fn2594(m, b+1904, b+1888)
		a = m.M
		L = ln
		goto l
	}
bX:
	if de != K {
		L = 0
		goto l
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(er) == base.I32_trunc_sat_f64_u(aV))
	goto l
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = n
	lp = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+2560)) = uint8(lp)
	*(*int64)(unsafe.Add(a, uint32(f)+2552)) = 4607182418800017408
	goto m
bx:
	if ap == 0 {
		goto m
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gb
	lo = Fn2487(m, b+1872)
	a = m.M
	if lo == 0 {
		goto m
	}
	goto v
A:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iv
	goto b
B:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = it
	goto A
o:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b9
	ik = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	il = *(*int64)(unsafe.Add(a, uint32(l4)))
	im = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ik
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ip
	Fn1689(m, b+3072, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ir
	goto B
bY:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b4
	Fn2612(m, b+2752, b+1008, 67040, 1480688)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = b7
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b6
	ib = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ih
	Fn2439(m, b+3072, b+992, b+976, b+960, b+944, b+928)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ij
	goto A
e:
	b1 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = b1
	ax = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ax
	eD = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	switch base.I32_wrap_i64(ax) {
	case 0:
		goto bZ
	default:
	case 7:
		goto b0
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = n
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = h0
	nZ = *(*float64)(unsafe.Add(a, uint32(f)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = nZ
	dw = b + 3072
	mm = 2
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(dx<<1)+uint32(_consts[12]))))
	aI = dx * 12
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[13])))
	mn = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[14])))
	if uint32(mn) <= uint32(S) {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[13]))) = S + dy
	mo = *(*int32)(unsafe.Add(a, _consts[15]))
	mp = 7
	*(*uint8)(unsafe.Add(a, uint32(mo+int32(uint32(S)>>4)))) = uint8(mp)
	T = S
b2:
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dw))) = base.F64_convert_i32_u(T)
	mr = 0
	ms = *(*int32)(unsafe.Add(a, _consts[0]))
	U = ms + T
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(mm)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(mr)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65536
	dz = T + 16
	dA = 2147483647
	if uint32(dz) < uint32(dA) {
		goto b3
	}
	dB = dA
b4:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dB
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = b3
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = J
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b3
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h6
	Fn2439(m, b+3072, b+1328, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = h8
	goto b
D:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hZ
	G = b + 2896
	goto e
p:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b0
	hQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hR = *(*int64)(unsafe.Add(a, uint32(l4)))
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hQ
	hU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hV
	Fn1689(m, b+3072, b+1520, b+1504, b+1488, b+1472)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = hX
	goto D
b5:
	Fn2501(m, 42, 67560)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn2501(m, 42, 67560)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	nR = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	df = base.I32_trunc_sat_f64_u(nR)
	if df != 0 {
		goto b6
	}
	eu = float64(0)
b7:
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = eu
	if df == 0 {
		goto bH
	}
	goto bz
b6:
	eu = float64(1)
	goto b7
bA:
	lx = Fn2503(m, di, 7)
	a = m.M
	O = lx
	goto bB
bC:
	dl = dj
	goto bD
bE:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(dm)
	goto bF
n:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hk
	Fn2612(m, b+3072, b+1664, 91392, 1429712)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = as
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bQ
	R = base.I32_wrap_i64(as)
	if R == 33 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 2
	l8 = base.B2i32(R == 6)
	if R == 6 {
		goto b9
	}
	eA = float64(0)
ca:
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = eA
	if R == 6 {
		goto cb
	}
	G = b + 2784
	goto e
x:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = g1
	lV = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if lV != 9 {
		goto cc
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = g3
	Fn1099(m, b+3072, b+1728)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = g5
cd:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ha
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bP
	if bP == 1 {
		dq = b + 2896
		goto ce
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hc
	Fn1001(m, b+3072, b+1712)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	dq = b + 3072
ce:
	D = *(*float64)(unsafe.Add(a, uint32(dq)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto cf
	}
	ds = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_s(ds&-65665 | 128)
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if lZ == 0 {
		goto b5
	}
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hg
	Fn1531(m, b+3072, b+1696, 32800, b+1680, 1429640, 1)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hi
	goto n
w:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gE
	Fn2612(m, b+3072, b+1248, 91392, 1429424)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ar
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bG
	aF = base.I32_wrap_i64(ar)
	if aF == 33 {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 2
	lM = base.B2i32(aF == 6)
	if aF == 6 {
		goto ci
	}
	ev = float64(0)
cj:
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = ev
	if lM == 0 {
		goto E
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gG
	Fn1507(m, b+2656, b+1232)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(bH+-1) {
		goto ck
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ex = float64(0)
	if base.F64_gt(ew, ex)|base.F64_lt(ew, ex) == 1 {
		goto F
	}
	goto o
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = n
	lK = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+2576)) = uint8(lK)
	*(*int64)(unsafe.Add(a, uint32(f)+2568)) = 4607182418800017408
	goto b
bI:
	Q = base.I32_trunc_sat_f64_u(H)
	lJ = base.B2i32(base.I32_wrap_i64(p) != 1)
	if base.I32_wrap_i64(p) != 1 {
		goto cl
	}
	if Q == 1 {
		goto w
	}
cl:
	if base.I32_wrap_i64(p) != 1 {
		goto cm
	}
	if Q == 3 {
		goto x
	}
cm:
	if base.I32_wrap_i64(p) != 1 {
		goto cn
	}
	if Q == 0 {
		goto n
	}
cn:
	if base.I32_wrap_i64(p) != 1 {
		goto b
	}
	if Q != 2 {
		goto b
	}
	goto y
E:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gZ
	goto b
ch:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gS
	x = b + 2672
	lQ = 0
	lR = m.G0
	d = lR - 48
	m.G0 = d
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	nV = *(*float64)(unsafe.Add(a, uint32(b+1040)))
	aG = dn + base.I32_trunc_sat_f64_u(nV)
	lS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if lS == lQ {
		goto co
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if lT != 0 {
		goto cp
	}
co:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bM
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bM
f:
	bO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bO
	gT = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gT
	do = base.I32_wrap_i64(bO)
	if do == 33 {
		goto cq
	}
	if do != 6 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665034322607079424
G:
	m.G0 = d + 48
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gX
	dp = Fn2593(m, b+1024, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_s(dp)
	if dp != 0 {
		goto bY
	}
	goto E
ci:
	ev = float64(1)
	goto cj
F:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bI
	Fn2612(m, b+2832, b+1200, 67040, 1429496)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gK
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bK
	gL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gQ
	Fn2439(m, b+2896, b+1184, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto B
ck:
	if bH == 0 {
		goto o
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gI
	lN = Fn2487(m, b+1216)
	a = m.M
	if lN == 0 {
		goto o
	}
	goto F
cp:
	lU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	q = *(*int64)(unsafe.Add(a, uint32(dn+lU)))
	if q == 0 {
		bN = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bN
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bN
		goto f
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
		goto f
	}
	if q&4398046511104 != 0 {
		Fn2482(m, d+32, q)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto f
cr:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665051914793123840
	goto G
cq:
	gU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gV
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	nW = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(nW))
	goto G
cc:
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g7
	Fn2612(m, b+3072, b+1744, 32800, 1429568)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = g9
	goto cd
cf:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		dr = 0
		goto cs
	}
	ey = float64(4.294967296e+09)
	aW = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), ey)), D)
	if base.F64_lt(aW, float64(0)) != 0 {
		goto ct
	}
	ez = aW
cu:
	dr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ez))
cs:
	ds = dr
	goto cg
ct:
	ez = base.F64_add(aW, ey)
	goto cu
cv:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bX
	Fn2612(m, b+3072, b+1424, 67040, 1480760)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = av
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = av
	hI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hN
	Fn2439(m, b+3072, b+1408, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hP
	G = b + 2896
	goto e
cb:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ht
	Fn1507(m, b+2624, b+1648)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(bU+-1) {
		goto cw
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	eC = float64(0)
	if base.F64_gt(eB, eC)|base.F64_lt(eB, eC) == 1 {
		goto H
	}
	goto p
b8:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hm
	y = b + 2640
	l9 = 0
	ma = m.G0
	e = ma - 48
	m.G0 = e
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	nX = *(*float64)(unsafe.Add(a, uint32(b+1456)))
	aH = dt + base.I32_trunc_sat_f64_u(nX)
	mb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if mb == l9 {
		goto cx
	}
	mc = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if mc != 0 {
		goto cy
	}
cx:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bR
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bR
g:
	bT = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bT
	hn = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hn
	du = base.I32_wrap_i64(bT)
	if du == 33 {
		goto cz
	}
	if du != 6 {
		goto cA
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665034322607079424
I:
	m.G0 = e + 48
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hr
	dv = Fn2593(m, b+1440, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_s(dv)
	if dv != 0 {
		goto cv
	}
	G = b + 2784
	goto e
b9:
	eA = float64(1)
	goto ca
cy:
	md = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	r = *(*int64)(unsafe.Add(a, uint32(dt+md)))
	if r == 0 {
		bS = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bS
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bS
		goto g
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = r
		goto g
	}
	if r&4398046511104 != 0 {
		Fn2482(m, e+32, r)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto g
cA:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665051914793123840
	goto I
cz:
	ho = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hp
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	nY = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(nY))
	goto I
H:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bV
	Fn2612(m, b+3072, b+1616, 67040, 1429784)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = at
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = at
	hy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hD
	Fn2439(m, b+3072, b+1600, b+1584, b+1568, b+1552, b+1536)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = hF
	goto D
cw:
	if bU == 0 {
		goto p
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hv
	me = Fn2487(m, b+1632)
	a = m.M
	if me == 0 {
		goto p
	}
	goto H
bZ:
	if base.I32_trunc_sat_f64_u(eD) == 0 {
		goto b
	}
	goto C
b0:
	if base.I32_trunc_sat_f64_u(eD) != 0 {
		goto C
	}
	goto b
b1:
	mq = Fn2503(m, dy, 7)
	a = m.M
	T = mq
	goto b2
b3:
	dB = dz
	goto b4
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	dC = base.I32_trunc_sat_f64_u(n0)
	if dC != 0 {
		goto cB
	}
	eE = float64(0)
cC:
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = eE
	if dC == 0 {
		j = i
		goto k
	}
	goto bK
cB:
	eE = float64(1)
	goto cC
bW:
	Fn2501(m, 42, 67560)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn2501(m, 42, 67560)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		dE = 0
		goto cD
	}
	eF = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), eF)), E)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto cE
	}
	eG = aX
cF:
	dE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eG))
cD:
	dF = dE
	goto bO
cE:
	eG = base.F64_add(aX, eF)
	goto cF
bR:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		dH = 0
		goto cG
	}
	eH = float64(4.294967296e+09)
	aY = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), eH)), F)
	if base.F64_lt(aY, float64(0)) != 0 {
		goto cH
	}
	eI = aY
cI:
	dH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eI))
cG:
	dI = dH
	goto bS
cH:
	eI = base.F64_add(aY, eH)
	goto cI
J:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jp
	j = i
	goto k
z:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cq
	Fn2612(m, b+2736, b+560, 68512, 1480832)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jl
	Fn1682(m, b+3072, b+544, b+528, b+512)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = jn
	goto J
bT:
	mO = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(eJ))+12))
	if mO == 0 {
		goto cJ
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cn
	Fn2612(m, b+3072, b+720, 68512, 1430216)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i4
	Fn1682(m, b+3072, b+704, b+688, b+672)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = i6
cK:
	je = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = jf
	goto J
bU:
	mJ = Fn2503(m, dL, 72)
	a = m.M
	z = mJ
	goto bV
cJ:
	X = Fn2481(m, lf, 72)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	Y = l + X
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = X + 16
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dO
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i8
	Fn2575(m, X, dO, b+656)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(X)
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cp
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jb
	Fn1136(m, b+3072, b+640, b+624)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jd
	goto cK
ak:
	m5 = Fn2503(m, dR, 7)
	a = m.M
	aa = m5
	goto al
am:
	dU = dS
	goto an
ao:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(dV)
	goto ap
aq:
	Fn2501(m, 42, 67560)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if base.I32_trunc_sat_f64_u(n6) != 0 {
		goto as
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cz
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = jI
	aL = b + 2864
	goto at
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		dW = 0
		goto cL
	}
	eK = float64(4.294967296e+09)
	aZ = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), eK)), i)
	if base.F64_lt(aZ, float64(0)) != 0 {
		goto cM
	}
	eL = aZ
cN:
	dW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eL))
cL:
	dX = dW
	goto av
cM:
	eL = base.F64_add(aZ, eK)
	goto cN
ay:
	eN = base.F64_add(a0, eM)
	goto az
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	n9 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	d0 = base.I32_trunc_sat_f64_u(n9)
	if d0 != 0 {
		goto cO
	}
	eP = float64(1)
cP:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = eP
	if d0 != 0 {
		goto t
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kd
	goto t
cO:
	eP = float64(0)
	goto cP
aY:
	eQ = float64(0)
	goto aZ
a1:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		d1 = 0
		goto cQ
	}
	eS = float64(4.294967296e+09)
	a1 = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), eS)), u)
	if base.F64_lt(a1, float64(0)) != 0 {
		goto cR
	}
	eT = a1
cS:
	d1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eT))
cQ:
	d2 = d1
	goto a2
cR:
	eT = base.F64_add(a1, eS)
	goto cS
a3:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		d3 = 0
		goto cT
	}
	eU = float64(4.294967296e+09)
	a2 = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), eU)), j)
	if base.F64_lt(a2, float64(0)) != 0 {
		goto cU
	}
	eV = a2
cV:
	d3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eV))
cT:
	d4 = d3
	goto a4
cU:
	eV = base.F64_add(a2, eU)
	goto cV
}
func Fn812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var br, gp, b, d, P, gq, Q, am, gr, bs, bt, bu, gs, gt, gu, gv int32
	var gw, gx, an, ao, ap, bv, bw, bx, aq, R, gy, gz, gA, gB, K, gC int32
	var by, S, bz, T, bA, U, gD, V, ar, gE, bB, bC, bD, gF, gG, bE int32
	var gH, gI, gJ, gK, gL, gM, gN, bF, W, gO, X, as, gP, bG, bH, bI int32
	var gQ, gR, gS, bJ, Y, gT, Z, at, gU, bK, bL, bM, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, bN, bO, aa, g5, ab, au, g6, bP, bQ, bR int32
	var g7, g8, g9, bS, bT, ha, hb, hc, hd, he, hf, hg, hh, ac, hi, ad int32
	var av, hj, bU, bV, bW, hk, hl, hm, hn, ho, hp, hq, aw, ax, ay, hr int32
	var hs, ht, hu, hv, bX, bY, bZ, hw, b0, b1, b2, hx, hy, hz, hA, hB int32
	var b3, b4, b5, hC, b6, b7, b8, hD, hE, hF, hG, hH, hI, hJ, b9, ca int32
	var cb, hK, cc, ae, cd, ce, cf, hL, hM, hN, cg, ch, ci, hO, cj, ck int32
	var cl, az, hP, hQ, hR, hS, cm, cn, co, hT, cp, cq, cr, hU, hV, hW int32
	var hX, cs, ct, cu, hY, cv, cw, cx, cy, cz, hZ, cA, cB, h0, h1, h2 int32
	var h3, h4, L, k, h5, f, cC, cD, h6, af, cE, N, l, h7, g, cF int32
	var cG, h8, ag, h9, ia, ah, aA, ib, ic, id, cH, cI, cJ, ie, cK, cL int32
	var cM, ai, ig, ih, ii, cN, cO, cP, ij, cQ, cR, cS, ik, il, im, in int32
	var io, ip, iq, ir, n, is, aB, aC, aD, it, iu, iv, cT, cU, iw, cV int32
	var cW, cX, cY, cZ, ix, iy, iz, iA, iB, iC, iD, iE, O, o, iF, h int32
	var c0, c1, iG, aj, iH, iI, iJ, c2, c3, c4, iK, c5, c6, c7, iL, iM int32
	var iN, iO, aE, ak, iP, iQ, iR, c8, c9, da, iS, db, dc, dd, iT, aF int32
	var aG, aH int32
	var c, iU, iV, iW, iX, de, df, dg, dh, iY, iZ, i0, i1, i2, i3, i4 int64
	var i5, i6, i7, i8, i9, ja, jb, di, dj, jc, jd, je, dk, e, dl, jf int64
	var jg, jh, ji, jj, jk, jl, jm, jn, aI, jo, jp, jq, jr, dm, dn, do int64
	var js, jt, ju, jv, jw, jx, dp, dq, jy, jz, jA, jB, dr, jC, jD, jE int64
	var ds, jF, jG, jH, dt, jI, jJ, jK, du, jL, jM, jN, dv, dw, jO, jP int64
	var dx, dy, aJ, jQ, dz, dA, jR, jS, jT, jU, jV, jW, dB, dC, dD, dE int64
	var aK, aL, jX, jY, jZ, j0, aM, dF, dG, j1, j2, j3, j4, dH, dI, dJ int64
	var dK, dL, dM, dN, j5, j6, dO, j7, j8, aN, j9, ka, kb, dP, dQ, kc int64
	var kd, ke, kf, dR, dS, dT, kg, kh, ki, kj, aO, dU, i, dV, dW, dX int64
	var dY, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, aP, aQ, kv, kw int64
	var kx, ky, kz, kA, dZ, d0, kB, kC, kD, kE, kF, kG, kH, kI, kJ, aR int64
	var aS, kK, kL, kM, kN, kO, kP, d1, d2, d3, d4, kQ, kR, kS, kT, kU int64
	var kV, kW, kX, d5, d6, aT, aU, kY, kZ, k0, k1, d7, d8, aV, aW, k2 int64
	var k3, k4, k5, k6, k7, d9, ea, eb, ec, k8, k9, la, lb, lc, ld, le int64
	var lf, lg, lh, ed, ee, ef, eg, li, lj, lk, ll, lm, ln, lo, lp, aX int64
	var lq, lr, ls, lt, lu, eh, ei, ej, ek, lv, lw, lx, ly, lz, lA, lB int64
	var lC, aY, lD, lE, lF, lG, lH, el, em, en, eo, lI, lJ, lK, lL, lM int64
	var lN, lO, lP, lQ, lR, ep, eq, lS, lT, lU, lV, er, es, lW, lX, lY int64
	var lZ, et, l5, l6, eu, l7, l8, ev, ew, ex, ey, l9, ma, mb, mc, md int64
	var me, ez, mf, mg, mh, mi, mj, mk, ml, mm, mn, eA, mo, mp, mq, mr int64
	var ms, eB, eC, eD, eE, mt, mu, mv, mw, eF, eG, eH, eI, eJ, eK, mx int64
	var my, mz, mA, mB, mC, mD, mE, mF, mG, eL, eM, eN, eO, mH, mI, mJ int64
	var mK, mL, mM, mN, mO, mP, mQ, eP, eQ, eR, eS, mR, mS, mT, mU, aZ int64
	var mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, eT, m8, m9 int64
	var eU, eV, eW, eX, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl int64
	var eY, eZ, e0, e1, nm, nn, no, np, nq, nr, ns, nt, nu, e2, e3, nv int64
	var nw, e4, e5, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int64
	var nK, e6, a0, nL, nM, e7, nN, nO, nP, nQ, nR, e8, e9, nS, nT, nU int64
	var nV, nW, nX, nY, nZ, n0, n1, fa, fb, fc, fd, n2, n3, fe, ff, fg int64
	var fh, n4, n5, n6, n7, a1, a2, fi, fj, n8, n9, oa, ob, oc, od, oe int64
	var of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or int64
	var os, ot, ou, ov, ow, ox, oy, a3, oz, oA, fk, fl, oB, oC, oD, oE float64
	var oF, oG, oH, oI, oJ, oK, a4, fm, fn, fo, oL, oM, fp, fq, oN, al float64
	var oO, p, fr, a5, fs, q, ft, a6, fu, r, fv, a7, fw, s, fx, a8 float64
	var fy, t, fz, a9, fA, u, fB, ba, fC, v, fD, bb, fE, w, fF, bc float64
	var fG, fH, fI, x, fJ, bd, fK, y, fL, be, fM, fN, fO, z, fP, bf float64
	var fQ, A, fR, bg, fS, fT, fU, fV, fW, fX, fY, fZ, f0, oP, oQ, oR float64
	var oS, oT, oU, oV, oW, B, f1, bh, f2, C, f3, bi, f4, D, f5, bj float64
	var f6, E, f7, bk, f8, f9, ga, gb, oX, oY, j, gc, bl, gd, F, ge float64
	var bm, gf, oZ, o0, o1, o2, o3, G, gg, bn, gh, H, gi, bo, gj, I float64
	var gk, bp, gl, J, gm, bq, gn, o4 float64
	br = 0
	c = 0
	gp = m.G0
	b = gp - 3392
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	os = *(*float64)(unsafe.Add(a, uint32(l3)))
	iU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iU == 7 {
		goto N
	}
	P = br
O:
	if P == 0 {
		Q = br
		goto P
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(d+P)+6)))
	Q = gq
P:
	if Q == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+Q<<2&28)+uint32(_consts[22])))
	if int32(uint32(am)>>16) != Q {
		goto r
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d+P)+12))
	bs = d + gr
	bt = am & 65535
	bu = bt << 3
	iV = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = iV
	ot = *(*float64)(unsafe.Add(a, uint32(bs+bu+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = ot
Q:
	de = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = de
	Fn779(m, b+3360, b+2560)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+3368))
	if gu != 7 {
		goto s
	}
	ou = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if base.I32_trunc_sat_f64_u(ou) != 0 {
		goto s
	}
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dg
	dh = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	Fn1510(m, b+3344, b+48, -1202919206)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iZ
	Fn2612(m, b+3328, b+32, 103560, 1293776)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gx == 0 {
		goto R
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i3
	an = b + 16
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if ao < 6 {
		goto t
	}
	if ao&2147483519 == 67 {
		goto t
	}
	ov = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.B2i32(ao != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ov) != 0) != 0 {
		ap = an
		goto S
	}
t:
	ap = b
S:
	i4 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i5
c:
	m.G0 = b + 3392
	return
N:
	P = base.I32_trunc_sat_f64_u(os)
	goto O
r:
	iW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iX
	Fn1525(m, b+3376, b+2576, 98544, 1293704)
	a = m.M
	gs = m.ExcPending
	if gs == 0 {
		goto Q
	}
a:
	return
s:
	bv = 0
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[12]))))
	aq = bw * 12
	R = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[13])))
	gy = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	if uint32(gy) <= uint32(R) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[13]))) = R + bx
	gz = *(*int32)(unsafe.Add(a, _consts[15]))
	gA = 72
	*(*uint8)(unsafe.Add(a, uint32(gz+int32(uint32(R)>>4)))) = uint8(gA)
	K = R
U:
	gC = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	S = by + K
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = gC
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 4
	bz = K + 16
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(S))) = bv
	base.MemoryFill(m, by+bz, int32(0), int32(32))
	T = d + K
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(K)
	ow = *(*float64)(unsafe.Add(a, uint32(l3)))
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i8 == 7 {
		goto V
	}
	U = bA
W:
	if U == 0 {
		V = bv
		goto X
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(d+U)+6)))
	V = gD
X:
	if V == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+V<<2&28)+uint32(_consts[23])))
	if int32(uint32(ar)>>16) != V {
		goto u
	}
	gE = *(*int32)(unsafe.Add(a, uint32(d+U)+12))
	bB = d + gE
	bC = ar & 65535
	bD = bC << 3
	i9 = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = i9
	ox = *(*float64)(unsafe.Add(a, uint32(bB+bD+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = ox
Y:
	di = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = di
	Fn2612(m, b+3328, b+2528, 87840, 1293920)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(l1)
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jd
	bE = d + l1
	je = int64(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[24]))))
	oy = *(*float64)(unsafe.Add(a, uint32(bE)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = je
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[9]))
	gJ = Fn2579(m, gI+136, l1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(gJ)
	dk = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dk
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e
	dl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = e
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = e
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e
	Fn778(m, b+3376, b+2512, l1, b+2496, b+2480, b+2464, b+2448, b+2432, b+2416, b+2400, b+2384)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jn
	Fn783(m, b+3376, b, b+2368)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	gN = *(*int32)(unsafe.Add(a, uint32(T)))
	if gN != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = a3
	bF = 0
	oz = *(*float64)(unsafe.Add(a, uint32(l3)))
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jo == 7 {
		goto aa
	}
	W = bF
ab:
	if W == 0 {
		X = bF
		goto ac
	}
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(d+W)+6)))
	X = gO
ac:
	if X == 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+X<<2&28)+uint32(_consts[26])))
	if int32(uint32(as)>>16) != X {
		goto v
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d+W)+12))
	bG = d + gP
	bH = as & 65535
	bI = bH << 3
	jp = int64(*(*uint8)(unsafe.Add(a, uint32(bG+bH+bI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = jp
	oA = *(*float64)(unsafe.Add(a, uint32(bG+bI+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = oA
ad:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dm
	Fn780(m, b+3376, b+848)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if 1 < uint64(do+-1) {
		goto ae
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	fl = float64(0)
	if base.F64_gt(fk, fl)|base.F64_lt(fk, fl) == 1 {
		goto w
	}
f:
	bO = 0
	oJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	jT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jT == 7 {
		goto af
	}
	aa = bO
ag:
	if aa == 0 {
		ab = bO
		goto ah
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(d+aa)+6)))
	ab = g5
ah:
	if ab == 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+ab<<2&28)+uint32(_consts[27])))
	if int32(uint32(au)>>16) != ab {
		goto x
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(d+aa)+12))
	bP = d + g6
	bQ = au & 65535
	bR = bQ << 3
	jU = int64(*(*uint8)(unsafe.Add(a, uint32(bP+bQ+bR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = jU
	oK = *(*float64)(unsafe.Add(a, uint32(bP+bR+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = oK
ai:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dE
	Fn2612(m, b+3376, b+656, 98672, 1295216)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aK
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	jZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j0
	Fn1682(m, b+3376, b+640, b+624, b+608)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aM
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = a4
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fm = *(*float64)(unsafe.Add(a, uint32(l4)))
	fn = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if dG != 1 {
		goto aj
	}
	if dF != 1 {
		goto g
	}
	if base.F64_ne(fn, fm) != 0 {
		goto g
	}
y:
	dH = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dH
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dI
	Fn1510(m, b+3376, b+560, -1202919206)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dJ
	Fn2612(m, b+3376, b+544, 103600, 1295288)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = dL
	ak = b + 3296
z:
	fi = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fi
	fj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fj
	n8 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = n9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fj
	Fn1510(m, b+3344, b+144, -1202919206)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ob
	Fn2612(m, b+3376, b+128, 103808, 1296512)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if oe == 1 {
		c8 = b + 3232
		goto ak
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = og
	Fn1001(m, b+3376, b+112)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	c8 = b + 3376
ak:
	I = *(*float64)(unsafe.Add(a, uint32(c8)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	da = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
am:
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if oh == 1 {
		db = b + 3328
		goto an
	}
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oj
	Fn1001(m, b+2928, b+96)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	db = b + 2928
an:
	J = *(*float64)(unsafe.Add(a, uint32(db)))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	dd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_s(dd | da)
	iT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iT == 0 {
		goto aq
	}
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = om
	on = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = on
	aF = b + 80
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if aG < 6 {
		goto A
	}
	if aG&2147483519 == 67 {
		goto A
	}
	o4 = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.B2i32(aG != 7)|base.B2i32(base.I32_trunc_sat_f64_u(o4) != 0) != 0 {
		aH = aF
		goto ar
	}
A:
	aH = b + 64
ar:
	oo = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = op
	goto c
R:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i7
	goto c
T:
	gB = Fn2503(m, bx, 72)
	a = m.M
	K = gB
	goto U
V:
	U = base.I32_trunc_sat_f64_u(ow)
	goto W
u:
	ja = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jb
	Fn1525(m, b+3376, b+2544, 98544, 1293848)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto Y
g:
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = a4
	eY = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = eY
	eZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aM
	Fn1510(m, b+3376, b+528, -1202919206)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e0
	Fn2612(m, b+3376, b+512, 103632, 1295360)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = nn
	if aM == 1 {
		j = a4
		goto as
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = np
	Fn1001(m, b+3376, b+496)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	oY = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	j = oY
as:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	cU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
au:
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if nq == 1 {
		cV = b + 3280
		goto av
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ns
	Fn1001(m, b+2928, b+480)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	cV = b + 2928
av:
	F = *(*float64)(unsafe.Add(a, uint32(cV)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	cX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	cY = cX & cU
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_s(cY)
	cZ = b + 3264
	if cY == 0 {
		ak = cZ
		goto z
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nu
	Fn781(m, b+3216, l1, b+464)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	e2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = e2
	e3 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e2
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nw
	Fn1683(m, b+3312, b+448, b+432)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+3320))
	if iz != 7 {
		goto B
	}
	oZ = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if base.I32_trunc_sat_f64_u(oZ) != 0 {
		goto B
	}
	e4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = e4
	e5 = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e4
	Fn1510(m, b+3184, b+176, -1202919206)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ny
	Fn2612(m, b+3168, b+160, 103744, 1296152)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	aE = b + 3168
ay:
	a1 = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = a1
	ak = cZ
	goto z
Z:
	dN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = dN
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = j6
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dN
	Fn1683(m, b+3344, b+2352, b+2336)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = j8
	Fn783(m, b+3360, b, b+2320)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(T)))
	fo = base.F64_convert_i32_u(hf)
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fo
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_add(fo, float64(-1))
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aN
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aN
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = kb
	Fn1683(m, b+3376, b+2304, b+2288)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dP
	Fn783(m, b+3232, b, b+2272)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	oL = *(*float64)(unsafe.Add(a, uint32(l3)))
	kc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kc == 7 {
		goto az
	}
	ac = 0
aA:
	if ac == 0 {
		ad = gH
		goto aB
	}
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(d+ac)+6)))
	ad = hi
aB:
	if ad == 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+ad<<2&28)+uint32(_consts[28])))
	if int32(uint32(av)>>16) != ad {
		goto C
	}
	hj = *(*int32)(unsafe.Add(a, uint32(d+ac)+12))
	bU = d + hj
	bV = av & 65535
	bW = bV << 3
	kd = int64(*(*uint8)(unsafe.Add(a, uint32(bU+bV+bW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = kd
	oM = *(*float64)(unsafe.Add(a, uint32(bU+bW+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = oM
aC:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dR
	Fn780(m, b+3376, b+2240)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if 1 < uint64(dT+-1) {
		goto aD
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	fq = float64(0)
	if base.F64_gt(fp, fq)|base.F64_lt(fp, fq) == 1 {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = a3
	i = aI
	al = a3
aE:
	if i == 0 {
		goto aF
	}
	if i != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(al) != 0 {
		goto F
	}
aF:
	dV = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dV
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dW
	Fn1510(m, b+3376, b+928, -1202919206)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dX
	Fn2612(m, b+3376, b+912, 103560, 1296728)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = kl
	hq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hq == 0 {
		goto aG
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kp
	aw = b + 896
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if ax < 6 {
		goto G
	}
	if ax&2147483519 == 67 {
		goto G
	}
	oO = *(*float64)(unsafe.Add(a, uint32(aw)))
	if base.B2i32(ax != 7)|base.B2i32(base.I32_trunc_sat_f64_u(oO) != 0) != 0 {
		ay = aw
		goto aH
	}
G:
	ay = b + 880
aH:
	kq = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kr
	goto c
aa:
	W = base.I32_trunc_sat_f64_u(oz)
	goto ab
v:
	jq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jr
	Fn1525(m, b+3376, b+864, 98544, 1294424)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto ad
w:
	bJ = 0
	oB = *(*float64)(unsafe.Add(a, uint32(l3)))
	ju = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ju == 7 {
		goto aI
	}
	Y = bJ
aJ:
	if Y == 0 {
		Z = bJ
		goto aK
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(d+Y)+6)))
	Z = gT
aK:
	if Z == 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+Z<<2&28)+uint32(_consts[29])))
	if int32(uint32(at)>>16) != Z {
		goto H
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d+Y)+12))
	bK = d + gU
	bL = at & 65535
	bM = bL << 3
	jv = int64(*(*uint8)(unsafe.Add(a, uint32(bK+bL+bM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = jv
	oC = *(*float64)(unsafe.Add(a, uint32(bK+bM+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = oC
aL:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dp
	Fn2612(m, b+3296, b+800, 4488, 1294568)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = jz
aM:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+3368))
	if gX != 7 {
		goto aN
	}
	oD = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if base.I32_trunc_sat_f64_u(oD) == 0 {
		goto h
	}
aN:
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jB
	Fn2612(m, b+3376, b+784, 87784, 1294640)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dr
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jC
	if dr != 1 {
		goto aO
	}
	oE = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	if base.F64_eq(oE, float64(4)) != 0 {
		goto aP
	}
aO:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jE
	Fn2612(m, b+3376, b+736, 87784, 1294856)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ds
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jF
	if ds != 1 {
		goto aQ
	}
	oF = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	if base.F64_eq(oF, float64(3)) != 0 {
		goto h
	}
aQ:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jH
	Fn2612(m, b+3376, b+720, 87784, 1294928)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dt
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jI
	if dt != 1 {
		goto aR
	}
	oG = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	if base.F64_eq(oG, float64(5)) != 0 {
		goto h
	}
aR:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jK
	Fn2612(m, b+3376, b+704, 87784, 1295000)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = du
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jL
	if du != 1 {
		goto aS
	}
	oH = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	if base.F64_eq(oH, float64(27)) != 0 {
		goto h
	}
aS:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jN
	Fn2612(m, b+3376, b+688, 4488, 1295072)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dv
	goto aM
ae:
	if do == 0 {
		goto f
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jt
	gS = Fn2487(m, b+832)
	a = m.M
	if gS == 0 {
		goto f
	}
	goto w
aI:
	Y = base.I32_trunc_sat_f64_u(oB)
	goto aJ
H:
	jw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jx
	Fn1525(m, b+3376, b+816, 98544, 1294496)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto aL
I:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 2
	oI = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	bN = base.B2i32(dA != 7) | base.B2i32(base.I32_trunc_sat_f64_u(oI) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(bN)
	if bN != 1 {
		goto f
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jS
	goto f
h:
	dz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = 0
	dA = dz
	goto I
aP:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jP
	Fn2612(m, b+3376, b+768, 87856, 1294712)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dx
	Fn2612(m, b+3280, b+752, 72688, 1294784)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aJ
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = jQ
	if aJ != 0 {
		dA = aJ
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = 0
	goto f
af:
	aa = base.I32_trunc_sat_f64_u(oJ)
	goto ag
x:
	jV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jW
	Fn1525(m, b+3376, b+672, 98544, 1295144)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto ai
aj:
	bS = base.I32_wrap_i64(dF)
	bT = base.I32_wrap_i64(dG)
	if bT&-129 != 67 {
		goto aT
	}
	if bS&-129 == 67 {
		goto aU
	}
aT:
	if bT != bS {
		goto g
	}
	if base.I32_trunc_sat_f64_u(fn) == base.I32_trunc_sat_f64_u(fm) {
		goto y
	}
	goto g
aU:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j4
	ha = Fn2594(m, b+592, b+576)
	a = m.M
	if ha == 0 {
		goto g
	}
	goto y
az:
	ac = base.I32_trunc_sat_f64_u(oL)
	goto aA
C:
	ke = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kf
	Fn1525(m, b+3376, b+2256, 98544, 1296584)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto aC
D:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kj
	Fn2612(m, b+3376, b+2208, 103856, 1296656)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aO
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aO
	oN = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	i = aO
	al = oN
	goto aE
aD:
	if dT == 0 {
		goto E
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = kh
	hm = Fn2487(m, b+2224)
	a = m.M
	if hm == 0 {
		goto E
	}
	goto D
F:
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = i
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ku
	Fn2612(m, b+3376, b+2192, 98672, 1296800)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aP
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ky
	Fn1682(m, b+3376, b+2176, b+2160, b+2144)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = kA
	dZ = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dZ
	d0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d0
	Fn1510(m, b+3264, b+2128, -1202919206)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = kC
	Fn2612(m, b+3216, b+2112, 103632, 1296872)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if kD == 1 {
		bX = b + 3280
		goto aV
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = kF
	Fn1001(m, b+3376, b+2096)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	bX = b + 3376
aV:
	p = *(*float64)(unsafe.Add(a, uint32(bX)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aW
	}
	bZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aX:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if kG == 1 {
		b0 = b + 3216
		goto aY
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kI
	Fn1001(m, b+2928, b+2080)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	b0 = b + 2928
aY:
	q = *(*float64)(unsafe.Add(a, uint32(b0)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aZ
	}
	b2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = i
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = kJ
	Fn2612(m, b+3376, b+2064, 98672, 1296944)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aR
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = kN
	Fn1682(m, b+3376, b+2048, b+2032, b+2016)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = kP
	d1 = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d1
	d2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d2
	Fn1510(m, b+3376, b+2000, -1202919206)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d3
	Fn2612(m, b+3376, b+1984, 103632, 1297016)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if kS == 1 {
		b3 = b + 3280
		goto a1
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = kU
	Fn1001(m, b+3376, b+1968)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	b3 = b + 3376
a1:
	r = *(*float64)(unsafe.Add(a, uint32(b3)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto a2
	}
	b5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
a3:
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if kV == 1 {
		b6 = b + 3216
		goto a4
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kX
	Fn1001(m, b+2928, b+1952)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	b6 = b + 2928
a4:
	s = *(*float64)(unsafe.Add(a, uint32(b6)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto a5
	}
	b8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
a6:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d6
	Fn2612(m, b+3376, b+1936, 98672, 1297088)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aU
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aT
	k0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = k1
	Fn1682(m, b+3104, b+1920, b+1904, b+1888)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d7
	Fn2612(m, b+3376, b+1872, 98672, 1297160)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aW
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aV
	k4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = k5
	Fn1682(m, b+3088, b+1856, b+1840, b+1824)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = k7
	d9 = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d9
	ea = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ea
	Fn1510(m, b+3376, b+1808, -1202919206)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eb
	Fn2612(m, b+3376, b+1792, 103632, 1297232)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if la == 1 {
		b9 = b + 3344
		goto a7
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = lc
	Fn1001(m, b+3376, b+1776)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	b9 = b + 3376
a7:
	t = *(*float64)(unsafe.Add(a, uint32(b9)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto a8
	}
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
a9:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if ld == 1 {
		cc = b + 3296
		goto ba
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = lf
	Fn1001(m, b+2928, b+1760)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	cc = b + 2928
ba:
	ae = b2 & bZ
	u = *(*float64)(unsafe.Add(a, uint32(cc)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bb
	}
	ce = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	cf = ce & cb
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_s(cf)
	if cf != 0 {
		goto bd
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = lh
	ed = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ed
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ee
	Fn1510(m, b+3376, b+1744, -1202919206)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ef
	Fn2612(m, b+3200, b+1728, 103632, 1297304)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if li == 1 {
		cg = b + 3264
		goto be
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lk
	Fn1001(m, b+3376, b+1712)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	cg = b + 3376
be:
	v = *(*float64)(unsafe.Add(a, uint32(cg)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bf
	}
	ci = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bg:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if ll == 1 {
		cj = b + 3200
		goto bh
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ln
	Fn1001(m, b+2928, b+1696)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	cj = b + 2928
bh:
	w = *(*float64)(unsafe.Add(a, uint32(cj)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bi
	}
	cl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_s(cl & ci)
bd:
	az = b8 & b5
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = lp
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_s(ae)
	if ae == 0 {
		goto bk
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_s(az)
bk:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aX
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lq
	if 1 < uint64(aX+-1) {
		goto bl
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	fI = float64(0)
	if base.F64_gt(fH, fI)|base.F64_lt(fH, fI) == 1 {
		goto J
	}
j:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aY
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = lD
	if 1 < uint64(aY+-1) {
		goto bm
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	fO = float64(0)
	if base.F64_gt(fN, fO)|base.F64_lt(fN, fO) == 1 {
		goto K
	}
k:
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lR
	if ae == 0 {
		goto d
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fT = *(*float64)(unsafe.Add(a, uint32(l4)))
	fU = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if eq != 1 {
		goto bn
	}
	if ep != 1 {
		goto d
	}
	if base.F64_ne(fU, fT) != 0 {
		goto d
	}
b:
	ev = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ev
	ew = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ew
	Fn1510(m, b+3376, b+1424, -1202919206)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ex
	Fn2612(m, b+3376, b+1408, 103632, 1297520)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ma
	aA = b + 3296
bo:
	eF = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eF
	eH = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = eH
	eI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eI
	Fn1510(m, b+3376, b+1296, -1202919206)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eJ
	Fn2612(m, b+3376, b+1280, 103560, 1297664)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if mz == 1 {
		cH = b + 3344
		goto bp
	}
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mB
	Fn1001(m, b+3376, b+1264)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	cH = b + 3376
bp:
	B = *(*float64)(unsafe.Add(a, uint32(cH)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto bq
	}
	cJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
br:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if mC == 1 {
		cK = b + 3296
		goto bs
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = mE
	Fn1001(m, b+2928, b+1248)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	cK = b + 2928
bs:
	C = *(*float64)(unsafe.Add(a, uint32(cK)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto bt
	}
	cM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
bu:
	ai = b + 3360
	if cM&cJ != 0 {
		n = ai
		goto i
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = mG
	eL = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eL
	eM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eM
	Fn1510(m, b+3376, b+1232, -1202919206)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eN
	Fn2612(m, b+3376, b+1216, 103808, 1297736)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if mJ == 1 {
		cN = b + 3280
		goto bv
	}
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mL
	Fn1001(m, b+3376, b+1200)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	cN = b + 3376
bv:
	D = *(*float64)(unsafe.Add(a, uint32(cN)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto bw
	}
	cP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
bx:
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if mM == 1 {
		cQ = b + 3216
		goto by
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = mO
	Fn1001(m, b+2928, b+1184)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	cQ = b + 2928
by:
	E = *(*float64)(unsafe.Add(a, uint32(cQ)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto bz
	}
	cS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
bA:
	if cS&cP != 0 {
		n = ai
		goto i
	}
	mP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mQ
	Fn2611(m, b+3376, b+1168, 98544, 1299176, 1)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eP
	eR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eR
	eS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eS
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = mS
	Fn1683(m, b+3376, b+1152, b+1136)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = mU
	im = *(*int32)(unsafe.Add(a, uint32(T)))
	f9 = base.F64_convert_i32_u(im)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f9
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_add(f9, float64(-1))
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aZ
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mW
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aZ
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mX
	Fn1683(m, b+3168, b+1120, b+1104)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = m7
	Fn813(m, b+3376, l1, b+1088, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if 1 < uint64(eT+-1) {
		goto bB
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	gb = float64(0)
	if base.F64_gt(ga, gb)|base.F64_lt(ga, gb) != 1 {
		goto l
	}
	n = ai
i:
	nc = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = nd
	is = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if is == 0 {
		goto bC
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = nh
	aB = b + 960
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if aC < 6 {
		goto L
	}
	if aC&2147483519 == 67 {
		goto L
	}
	oX = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.B2i32(aC != 7)|base.B2i32(base.I32_trunc_sat_f64_u(oX) != 0) != 0 {
		aD = aB
		goto bD
	}
L:
	aD = b + 944
bD:
	ni = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nj
	goto c
aG:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kt
	goto c
aW:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bY = 0
		goto bE
	}
	fr = float64(4.294967296e+09)
	a5 = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), fr)), p)
	if base.F64_lt(a5, float64(0)) != 0 {
		goto bF
	}
	fs = a5
bG:
	bY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fs))
bE:
	bZ = bY
	goto aX
bF:
	fs = base.F64_add(a5, fr)
	goto bG
aZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		b1 = 0
		goto bH
	}
	ft = float64(4.294967296e+09)
	a6 = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), ft)), q)
	if base.F64_lt(a6, float64(0)) != 0 {
		goto bI
	}
	fu = a6
bJ:
	b1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fu))
bH:
	b2 = b1
	goto a0
bI:
	fu = base.F64_add(a6, ft)
	goto bJ
a2:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		b4 = 0
		goto bK
	}
	fv = float64(4.294967296e+09)
	a7 = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), fv)), r)
	if base.F64_lt(a7, float64(0)) != 0 {
		goto bL
	}
	fw = a7
bM:
	b4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fw))
bK:
	b5 = b4
	goto a3
bL:
	fw = base.F64_add(a7, fv)
	goto bM
a5:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		b7 = 0
		goto bN
	}
	fx = float64(4.294967296e+09)
	a8 = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), fx)), s)
	if base.F64_lt(a8, float64(0)) != 0 {
		goto bO
	}
	fy = a8
bP:
	b7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fy))
bN:
	b8 = b7
	goto a6
bO:
	fy = base.F64_add(a8, fx)
	goto bP
a8:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		ca = 0
		goto bQ
	}
	fz = float64(4.294967296e+09)
	a9 = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), fz)), t)
	if base.F64_lt(a9, float64(0)) != 0 {
		goto bR
	}
	fA = a9
bS:
	ca = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fA))
bQ:
	cb = ca
	goto a9
bR:
	fA = base.F64_add(a9, fz)
	goto bS
bb:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		cd = 0
		goto bT
	}
	fB = float64(4.294967296e+09)
	ba = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), fB)), u)
	if base.F64_lt(ba, float64(0)) != 0 {
		goto bU
	}
	fC = ba
bV:
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fC))
bT:
	ce = cd
	goto bc
bU:
	fC = base.F64_add(ba, fB)
	goto bV
bf:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		ch = 0
		goto bW
	}
	fD = float64(4.294967296e+09)
	bb = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), fD)), v)
	if base.F64_lt(bb, float64(0)) != 0 {
		goto bX
	}
	fE = bb
bY:
	ch = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fE))
bW:
	ci = ch
	goto bg
bX:
	fE = base.F64_add(bb, fD)
	goto bY
bi:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		ck = 0
		goto bZ
	}
	fF = float64(4.294967296e+09)
	bc = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), fF)), w)
	if base.F64_lt(bc, float64(0)) != 0 {
		goto b0
	}
	fG = bc
b1:
	ck = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fG))
bZ:
	cl = ck
	goto bj
b0:
	fG = base.F64_add(bc, fF)
	goto b1
J:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = lu
	eh = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eh
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ei
	Fn1510(m, b+3376, b+1664, -1202919206)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ej
	Fn2612(m, b+3376, b+1648, 103776, 1297376)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if lx == 1 {
		cm = b + 3296
		goto b2
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lz
	Fn1001(m, b+3376, b+1632)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	cm = b + 3376
b2:
	x = *(*float64)(unsafe.Add(a, uint32(cm)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto b3
	}
	co = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
b4:
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if lA == 1 {
		cp = b + 3264
		goto b5
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lC
	Fn1001(m, b+2928, b+1616)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	cp = b + 2928
b5:
	y = *(*float64)(unsafe.Add(a, uint32(cp)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto b6
	}
	cr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_s(cr & co)
	goto j
bl:
	if aX == 0 {
		goto j
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ls
	hP = Fn2487(m, b+1680)
	a = m.M
	if hP == 0 {
		goto j
	}
	goto J
b3:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		cn = 0
		goto b8
	}
	fJ = float64(4.294967296e+09)
	bd = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), fJ)), x)
	if base.F64_lt(bd, float64(0)) != 0 {
		goto b9
	}
	fK = bd
ca:
	cn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fK))
b8:
	co = cn
	goto b4
b9:
	fK = base.F64_add(bd, fJ)
	goto ca
b6:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		cq = 0
		goto cb
	}
	fL = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), fL)), y)
	if base.F64_lt(be, float64(0)) != 0 {
		goto cc
	}
	fM = be
cd:
	cq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fM))
cb:
	cr = cq
	goto b7
cc:
	fM = base.F64_add(be, fL)
	goto cd
K:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = lH
	el = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = el
	em = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = em
	Fn1510(m, b+3376, b+1584, -1202919206)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = en
	Fn2612(m, b+3376, b+1568, 103744, 1297448)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if lK == 1 {
		cs = b + 3280
		goto ce
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lM
	Fn1001(m, b+3376, b+1552)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	cs = b + 3376
ce:
	z = *(*float64)(unsafe.Add(a, uint32(cs)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto cf
	}
	cu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
cg:
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if lN == 1 {
		cv = b + 3216
		goto ch
	}
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lP
	Fn1001(m, b+2928, b+1536)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	cv = b + 2928
ch:
	A = *(*float64)(unsafe.Add(a, uint32(cv)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto ci
	}
	cx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_s(cx & cu)
	goto k
bm:
	if aY == 0 {
		goto k
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lF
	hU = Fn2487(m, b+1600)
	a = m.M
	if hU == 0 {
		goto k
	}
	goto K
cf:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		ct = 0
		goto ck
	}
	fP = float64(4.294967296e+09)
	bf = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), fP)), z)
	if base.F64_lt(bf, float64(0)) != 0 {
		goto cl
	}
	fQ = bf
cm:
	ct = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fQ))
ck:
	cu = ct
	goto cg
cl:
	fQ = base.F64_add(bf, fP)
	goto cm
ci:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		cw = 0
		goto cn
	}
	fR = float64(4.294967296e+09)
	bg = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), fR)), A)
	if base.F64_lt(bg, float64(0)) != 0 {
		goto co
	}
	fS = bg
cp:
	cw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fS))
cn:
	cx = cw
	goto cj
co:
	fS = base.F64_add(bg, fR)
	goto cp
m:
	if ae != 0 {
		goto cq
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = me
	L = b + 1392
	k = b + 1376
	h5 = m.G0
	f = h5 - 32
	m.G0 = f
	ez = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if ez != 1 {
		goto cr
	}
	mf = *(*int64)(unsafe.Add(a, uint32(k)+8))
	oP = *(*float64)(unsafe.Add(a, uint32(L)))
	oQ = *(*float64)(unsafe.Add(a, uint32(k)))
	af = base.B2i32(mf == 1) & base.F64_eq(oP, oQ)
n:
	m.G0 = f + 32
	if af != 0 {
		goto cs
	}
cq:
	cE = b + 3104
	if az != 0 {
		ah = cE
		goto M
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = mn
	N = b + 1360
	l = b + 1344
	h7 = m.G0
	g = h7 - 32
	m.G0 = g
	eA = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if eA != 1 {
		goto ct
	}
	mo = *(*int64)(unsafe.Add(a, uint32(l)+8))
	oT = *(*float64)(unsafe.Add(a, uint32(N)))
	oU = *(*float64)(unsafe.Add(a, uint32(l)))
	ag = base.B2i32(mo == 1) & base.F64_eq(oT, oU)
o:
	m.G0 = g + 32
	if ag == 0 {
		ah = cE
		goto M
	}
cs:
	eB = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eB
	eC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eC
	Fn1510(m, b+3376, b+1328, -1202919206)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eD
	Fn2612(m, b+3376, b+1312, 103808, 1297592)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = mu
	ah = b + 3280
M:
	mv = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = mw
	aA = b + 3328
	goto bo
d:
	if az == 0 {
		goto e
	}
	er = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fV = *(*float64)(unsafe.Add(a, uint32(l4)))
	fW = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	es = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if es != 1 {
		goto cu
	}
	if er != 1 {
		goto e
	}
	if base.F64_ne(fW, fV) != 0 {
		goto e
	}
	goto b
bn:
	cy = base.I32_wrap_i64(ep)
	cz = base.I32_wrap_i64(eq)
	if cz&-129 != 67 {
		goto cv
	}
	if cy&-129 == 67 {
		goto cw
	}
cv:
	if cz != cy {
		goto d
	}
	if base.I32_trunc_sat_f64_u(fU) != base.I32_trunc_sat_f64_u(fT) {
		goto d
	}
	goto b
cw:
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = lV
	hZ = Fn2594(m, b+1520, b+1504)
	a = m.M
	if hZ != 0 {
		goto b
	}
	goto d
e:
	et = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if 1 < uint64(et+-1) {
		goto cx
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	fY = float64(0)
	if base.F64_gt(fX, fY)|base.F64_lt(fX, fY) != 1 {
		goto p
	}
	goto b
cu:
	cA = base.I32_wrap_i64(er)
	cB = base.I32_wrap_i64(es)
	if cB&-129 != 67 {
		goto cy
	}
	if cA&-129 == 67 {
		goto cz
	}
cy:
	if cB != cA {
		goto e
	}
	if base.I32_trunc_sat_f64_u(fW) != base.I32_trunc_sat_f64_u(fV) {
		goto e
	}
	goto b
cz:
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lZ
	h0 = Fn2594(m, b+1488, b+1472)
	a = m.M
	if h0 != 0 {
		goto b
	}
	goto e
p:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if 1 < uint64(eu+-1) {
		goto cA
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	f0 = float64(0)
	if base.F64_gt(fZ, f0)|base.F64_lt(fZ, f0) == 1 {
		goto b
	}
	goto m
cx:
	if et == 0 {
		goto p
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = l6
	h1 = Fn2487(m, b+1456)
	a = m.M
	if h1 != 0 {
		goto b
	}
	goto p
cA:
	if eu == 0 {
		goto m
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = l8
	h2 = Fn2487(m, b+1440)
	a = m.M
	if h2 == 0 {
		goto m
	}
	goto b
cr:
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cD = base.I32_wrap_i64(ez)
	if cD&-129 != 67 {
		goto cB
	}
	if cC&-129 == 67 {
		mg = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = mg
		mh = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = mh
		mi = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(f))) = mi
		mj = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = mj
		h6 = Fn2594(m, f+16, f)
		a = m.M
		af = h6
		goto n
	}
cB:
	if cD != cC {
		af = 0
		goto n
	}
	oR = *(*float64)(unsafe.Add(a, uint32(L)))
	oS = *(*float64)(unsafe.Add(a, uint32(k)))
	af = base.B2i32(base.I32_trunc_sat_f64_u(oR) == base.I32_trunc_sat_f64_u(oS))
	goto n
ct:
	cF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cG = base.I32_wrap_i64(eA)
	if cG&-129 != 67 {
		goto cC
	}
	if cF&-129 == 67 {
		mp = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = mp
		mq = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = mq
		mr = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(g))) = mr
		ms = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ms
		h8 = Fn2594(m, g+16, g)
		a = m.M
		ag = h8
		goto o
	}
cC:
	if cG != cF {
		ag = 0
		goto o
	}
	oV = *(*float64)(unsafe.Add(a, uint32(N)))
	oW = *(*float64)(unsafe.Add(a, uint32(l)))
	ag = base.B2i32(base.I32_trunc_sat_f64_u(oV) == base.I32_trunc_sat_f64_u(oW))
	goto o
bq:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		cI = 0
		goto cD
	}
	f1 = float64(4.294967296e+09)
	bh = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), f1)), B)
	if base.F64_lt(bh, float64(0)) != 0 {
		goto cE
	}
	f2 = bh
cF:
	cI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f2))
cD:
	cJ = cI
	goto br
cE:
	f2 = base.F64_add(bh, f1)
	goto cF
bt:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		cL = 0
		goto cG
	}
	f3 = float64(4.294967296e+09)
	bi = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), f3)), C)
	if base.F64_lt(bi, float64(0)) != 0 {
		goto cH
	}
	f4 = bi
cI:
	cL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f4))
cG:
	cM = cL
	goto bu
cH:
	f4 = base.F64_add(bi, f3)
	goto cI
bw:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		cO = 0
		goto cJ
	}
	f5 = float64(4.294967296e+09)
	bj = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), f5)), D)
	if base.F64_lt(bj, float64(0)) != 0 {
		goto cK
	}
	f6 = bj
cL:
	cO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f6))
cJ:
	cP = cO
	goto bx
cK:
	f6 = base.F64_add(bj, f5)
	goto cL
bz:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		cR = 0
		goto cM
	}
	f7 = float64(4.294967296e+09)
	bk = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), f7)), E)
	if base.F64_lt(bk, float64(0)) != 0 {
		goto cN
	}
	f8 = bk
cO:
	cR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f8))
cM:
	cS = cR
	goto bA
cN:
	f8 = base.F64_add(bk, f7)
	goto cO
l:
	eU = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eU
	eV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eV
	Fn1510(m, b+3376, b+992, -1202919206)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eW
	Fn2612(m, b+3376, b+976, 103808, 1299248)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = nb
	n = b + 3216
	goto i
bB:
	if eT == 0 {
		goto l
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = m9
	ip = Fn2487(m, b+1008)
	a = m.M
	if ip != 0 {
		n = ai
		goto i
	}
	goto l
bC:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nl
	goto c
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		cT = 0
		goto cP
	}
	gc = float64(4.294967296e+09)
	bl = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), gc)), j)
	if base.F64_lt(bl, float64(0)) != 0 {
		goto cQ
	}
	gd = bl
cR:
	cT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gd))
cP:
	cU = cT
	goto au
cQ:
	gd = base.F64_add(bl, gc)
	goto cR
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		cW = 0
		goto cS
	}
	ge = float64(4.294967296e+09)
	bm = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), ge)), F)
	if base.F64_lt(bm, float64(0)) != 0 {
		goto cT
	}
	gf = bm
cU:
	cW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gf))
cS:
	cX = cW
	goto ax
cT:
	gf = base.F64_add(bm, ge)
	goto cU
B:
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nA
	Fn783(m, b+3184, b, b+416)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nC
	Fn2612(m, b+3168, b+400, 98672, 1296224)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nI
	Fn1682(m, b+3376, b+384, b+368, b+352)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(l4))) = nK
	e6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = e6
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e6
	nL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = nM
	O = b + 336
	o = b + 320
	iF = m.G0
	h = iF - 32
	m.G0 = h
	e7 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if e7 != a0 {
		goto cV
	}
	nN = *(*int64)(unsafe.Add(a, uint32(o)+8))
	o0 = *(*float64)(unsafe.Add(a, uint32(O)))
	o1 = *(*float64)(unsafe.Add(a, uint32(o)))
	aj = base.B2i32(nN == 1) & base.F64_eq(o0, o1)
q:
	m.G0 = h + 32
	if aj != 0 {
		goto cW
	}
	e8 = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = e8
	e9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = e9
	nS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = nT
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e9
	Fn1510(m, b+3136, b+304, -1202919206)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nV
	Fn2612(m, b+3120, b+288, 103776, 1296296)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if nW == 1 {
		c2 = b + 3152
		goto cX
	}
	nX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nY
	Fn1001(m, b+3376, b+272)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	c2 = b + 3376
cX:
	G = *(*float64)(unsafe.Add(a, uint32(c2)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto cY
	}
	c4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
cZ:
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if nZ == 1 {
		c5 = b + 3120
		goto c0
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n1
	Fn1001(m, b+2928, b+256)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	c5 = b + 2928
c0:
	H = *(*float64)(unsafe.Add(a, uint32(c5)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto c1
	}
	c7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
c2:
	if c7&c4 == 0 {
		goto c3
	}
cW:
	fa = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fa
	fb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fb
	Fn1510(m, b+3376, b+240, -1202919206)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fc
	Fn2612(m, b+3376, b+224, 103776, 1296368)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = n3
c4:
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = n7
	aE = b + 3152
	goto ay
c3:
	fe = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fe
	ff = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ff
	Fn1510(m, b+3376, b+208, -1202919206)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fg
	Fn2612(m, b+3376, b+192, 103744, 1296440)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = n5
	goto c4
cV:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c1 = base.I32_wrap_i64(e7)
	if c1&-129 != 67 {
		goto c5
	}
	if c0&-129 == 67 {
		nO = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = nO
		nP = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = nP
		nQ = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(h))) = nQ
		nR = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = nR
		iG = Fn2594(m, h+16, h)
		a = m.M
		aj = iG
		goto q
	}
c5:
	if c1 != c0 {
		aj = 0
		goto q
	}
	o2 = *(*float64)(unsafe.Add(a, uint32(O)))
	o3 = *(*float64)(unsafe.Add(a, uint32(o)))
	aj = base.B2i32(base.I32_trunc_sat_f64_u(o2) == base.I32_trunc_sat_f64_u(o3))
	goto q
cY:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		c3 = 0
		goto c6
	}
	gg = float64(4.294967296e+09)
	bn = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), gg)), G)
	if base.F64_lt(bn, float64(0)) != 0 {
		goto c7
	}
	gh = bn
c8:
	c3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gh))
c6:
	c4 = c3
	goto cZ
c7:
	gh = base.F64_add(bn, gg)
	goto c8
c1:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		c6 = 0
		goto c9
	}
	gi = float64(4.294967296e+09)
	bo = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), gi)), H)
	if base.F64_lt(bo, float64(0)) != 0 {
		goto da
	}
	gj = bo
db:
	c6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gj))
c9:
	c7 = c6
	goto c2
da:
	gj = base.F64_add(bo, gi)
	goto db
al:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		c9 = 0
		goto dc
	}
	gk = float64(4.294967296e+09)
	bp = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), gk)), I)
	if base.F64_lt(bp, float64(0)) != 0 {
		goto dd
	}
	gl = bp
de:
	c9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gl))
dc:
	da = c9
	goto am
dd:
	gl = base.F64_add(bp, gk)
	goto de
ao:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		dc = 0
		goto df
	}
	gm = float64(4.294967296e+09)
	bq = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), gm)), J)
	if base.F64_lt(bq, float64(0)) != 0 {
		goto dg
	}
	gn = bq
dh:
	dc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gn))
df:
	dd = dc
	goto ap
dg:
	gn = base.F64_add(bq, gm)
	goto dh
aq:
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = or
	goto c
}
func Fn1651(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b int32
	_ = c
	c = 16998884
	b = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = l0
	return l0
}

package p51

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p50"
	"unsafe"
)

func Fn39(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bh, b, K, L, bi, bj, bk, k, bl, v, bm, bn, bo, bp, N, bq int32
	var p, l, w, br, d, O, bs, P, x, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, q, bR, Q, bS, y, R, S, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, T, U, b4, b5, V, z, A, n, W, b6, b7, X, b8 int32
	var Y, b9, Z, aa, ab, ca, e, cb, cc, cd, ac, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var ad, cz, ae, cA, cB, cC, cD, cE, cF, cG, cH, cI, af, ag, B, ah int32
	var ai, cJ, C, cK, cL int32
	var c, cM, cN, aj, cO, cP, j, ak, al, cQ, cR, am, an, cS, cT, cU int64
	var cV, ao, ap, aq, ar, as, cW, at, i, au, av, aw, ax, cX, cY, ay int64
	var az, cZ, c0, aA, aB, c1, c2, c3, c4, aC, aD, aE, aF, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	var dE, aG, aH, aI, aJ, aK, D, aL, aM, dF, dG, f, aN, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, aO, d4, d5, aP, r, d6, aQ, aR, aS, d7, d8, d9 int64
	var ea, aT, aU, eb, ec, s, ed, ee, ef, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, E, F, G, H, aV, aW, et, eu, ev, ew int64
	var ex, ey, aX, aY, ez, eA, eB, eC, t, aZ, eD, eE, eF, eG, I, J int64
	var eH, eI, a0, g, eJ, eK, eL, a1, a2, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, eX, eY, eZ, a3, a4, e0, e1, u, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, fc, a5 int64
	var a6, o, fd, fe, ff, a7, a8, h, fg, a9, fh, ba, bb, bc, bd, fi float64
	var fj, be, fk, bf, bg float64
	_, _, _, _, _, _ = bm, b3, b5, b6, ci, cl
	bh = m.G0
	b = bh - 4384
	m.G0 = b
	K = -1
	L = 0
z:
	if K == 1 {
		ab = L
		goto k
	}
	if 33030144 <= uint32(b+2240) {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bi-(b+2240)) < 131073 {
		goto l
	}
	Fn1437(m, b+2240)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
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
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cN
	Fn3826(m, b+2000, b+1328, 88000, 1299248)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aj
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = a6
	k = base.I32_wrap_i64(aj)
	if k != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto d
	}
A:
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cP
	Fn3826(m, b+1984, b+1312, 86328, 1299320)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = j
	o = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = o
	if j != 1 {
		goto B
	}
	if base.F64_eq(o, float64(26)) != 0 {
		goto c
	}
	if base.F64_eq(o, float64(27)) != 0 {
		goto c
	}
	if base.F64_ne(o, float64(5)) != 0 {
		goto f
	}
c:
	dU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dV
	Fn3826(m, b+2176, b+656, 146200, 1299392)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
g:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dX
	if k != 33 {
		goto C
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dZ
	Fn1906(m, b+1672, b+640)
	a = m.M
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d1
	b0 = Fn3806(m, b+624, 26696, 8)
	a = m.M
	bb = base.F64_convert_i32_s(b0)
D:
	if base.F64_eq(bb, float64(0)) != 0 {
		goto E
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d3
	Fn36(m, b+4288, l1, b+256)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(aO+-1) {
		goto F
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto m
	}
n:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a4
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = e1
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e3
	Fn2474(m, b+1592, b+224, b+208, b+192)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e5
	cF = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	if cF != 0 {
		goto G
	}
	Fn3714(m, 42, 85048)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cL == 0 {
		goto I
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fc
J:
	m.G0 = b + 4384
	return
d:
	goto H
a:
	cI = int32(m.ExcTag)
	fa = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cI == 0 {
		goto K
	}
	m.ExcPending = 1
L:
	return
E:
	if k&-129 != 67 {
		goto M
	}
	er = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = er
	es = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = es
	Fn3826(m, b+1544, b+368, 84560, 1302704)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	Fn3826(m, b+1528, b+352, 84576, 1302776)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = G
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aV
	aW = 4685209261465141248
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	et = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	Fn2474(m, b+1512, b+336, b+320, b+304)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ew
N:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eZ
	Fn1569(m, b+1352, b+288, 91560, b+272, 1302992, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto d
k:
	if ab != 0 {
		goto O
	}
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	e = ca + l1
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aP
	fi = *(*float64)(unsafe.Add(a, uint32(e)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = fi
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn2485(m, b+4320, b+128, b+112)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = fj
	if uint32(base.I32_wrap_i64(aQ)) < 3 {
		goto P
	}
	Fn3743(m, l1)
	a = m.M
P:
	be = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = be
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aS
	if aR != aS {
		goto Q
	}
	if base.F64_lt(be, float64(0)) != 0 {
		goto o
	}
h:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aU
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ec
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ee
	Fn2474(m, b+1656, b+64, b+48, b+32)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eg
	cf = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	if cf != 0 {
		goto R
	}
	Fn3714(m, 42, 85048)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
f:
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ak
	al = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = al
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ak
	bn = Fn3824(m, b+1296, b+1280)
	a = m.M
	if bn != 0 {
		goto S
	}
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = am
	an = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = an
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = am
	bo = Fn3824(m, b+1024, b+1008)
	a = m.M
	if bo == 0 {
		goto T
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cV
	Fn3826(m, b+1840, b+992, 146200, 1300976)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ap
	aq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ao
	N = Fn3824(m, b+976, b+960)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(N)
	if N == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(l1)
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
	p = bq + l1
	as = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = as
	fd = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = as
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cW
	l = b + 1808
	w = b + 944
	br = m.G0
	d = br - 48
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if O == 6 {
		goto U
	}
	if O != 33 {
		goto V
	}
	bs = 0
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	fe = *(*float64)(unsafe.Add(a, uint32(w)))
	x = P + base.I32_trunc_sat_f64_u(fe)
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if bt == bs {
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bu != 0 {
		goto X
	}
W:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = at
e:
	av = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(d))) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = av
	Fn1901(m, l, d)
	a = m.M
q:
	m.G0 = d + 48
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(ax+-1) {
		goto Y
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto i
	}
Z:
	Fn1521(m, b+2096, 2)
	a = m.M
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dy
	Fn3826(m, b+2080, b+912, 376, 1301264)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dC
	Fn1796(m, b+1792, b+896, b+880)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dE
	q = b + 864
	aG = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aH = aG + -1
	if 3 < uint64(aH) {
		goto r
	}
	switch base.I32_wrap_i64(aH) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto aa
	}
	aI = *(*int64)(unsafe.Add(a, uint32(q)))
	if 18444492273895866367 < uint64(aI) {
		goto ab
	}
	aJ = aI
ac:
	D = aJ
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = D
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aM
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aL
	Fn2523(m, b+2192, b+848, b+832, b+816, 1, b+1784)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aN
	fh = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = fh
	dH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aN
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	Fn35(m, b+1736, l1, b+800, b+784, b+768, b+752, b+736)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bV != 0 {
		goto ad
	}
	Fn3714(m, 42, 85048)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
B:
	v = base.I32_trunc_sat_f64_u(o)
	bm = base.B2i32(base.I32_wrap_i64(j) != 1)
	if base.I32_wrap_i64(j) != 1 {
		goto ae
	}
	if v == 26 {
		goto c
	}
ae:
	if base.I32_wrap_i64(j) != 1 {
		goto af
	}
	if v == 27 {
		goto c
	}
af:
	if base.I32_wrap_i64(j) != 1 {
		goto f
	}
	if v == 5 {
		goto c
	}
	goto f
p:
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dR
	Fn3826(m, b+1704, b+688, 146200, 1302416)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dT
	goto g
T:
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = du
	Fn3826(m, b+1688, b+672, 146200, 1302488)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dw
	goto g
i:
	Fn3714(m, 42, 86776)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
Y:
	if ax == 0 {
		goto i
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ds
	bM = Fn3700(m, b+928)
	a = m.M
	if bM != 0 {
		goto Z
	}
	goto i
S:
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cY
	Fn3826(m, b+1936, b+1264, 146200, 1299464)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ay
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c0
	Fn3826(m, b+1920, b+1248, 158616, 1300040)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aB
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c2
	Fn561(m, b+2160, l1, b+1232, b+1216)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c4
	Fn3826(m, b+1904, b+1200, 88000, 1300112)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aD
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aE
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aC
	bD = Fn3824(m, b+1184, b+1168)
	a = m.M
	if bD != 0 {
		goto ag
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c6
	Fn3826(m, b+2144, b+1152, 88000, 1300184)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c8
	Fn3826(m, b+2128, b+1136, 368, 1300256)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dc
	bG = Fn3824(m, b+1120, b+1104)
	a = m.M
	if bG != 0 {
		goto t
	}
ag:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dg
	Fn571(m, b+1872, l1, b+1088)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = di
	bI = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if bI != 0 {
		goto ah
	}
	Fn3714(m, 42, 85048)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
U:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	ff = *(*float64)(unsafe.Add(a, uint32(w)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+base.I32_trunc_sat_f64_u(ff))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(by)>>4) & 1)
	goto q
V:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto q
X:
	bv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(P+bv)))
	if i == 0 {
		au = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = au
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = au
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		Fn3695(m, d+32, i)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
t:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = do
	Fn3826(m, b+1856, b+1040, 88000, 1300904)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dq
	goto g
ah:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dm
	Fn1569(m, b+2112, b+1072, 88000, b+1056, 1300832, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto t
u:
	D = aG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(a9)) | -2251799813685248
	goto s
r:
	fg = *(*float64)(unsafe.Add(a, uint32(q)))
	a9 = fg
	goto u
aa:
	h = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_ge(h, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		a9 = h
		goto u
	}
ai:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aj:
	D = base.I64_extend_i32_u(S) | -2212217395085312
	goto s
ab:
	aJ = 9221120237041090560
	goto ac
v:
	bR = 0
	Q = Fn3694(m, bR, 4)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Q + bS
	aK = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(y))) = base.F64_lt(h, float64(0))
	if uint64(aK) < 4294967296 {
		goto ak
	}
	R = 2
al:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = R
	S = Q
	goto aj
ak:
	R = 1
	goto al
ad:
	dM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dP
	Fn1569(m, b+1720, b+720, 146200, b+704, 1302344, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto p
C:
	if k == 6 {
		goto am
	}
	ba = float64(0)
an:
	bb = ba
	goto D
am:
	ba = float64(1)
	goto an
m:
	b3 = 0
	T = *(*int32)(unsafe.Add(a, _consts[24]))
	U = T + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = U
	b4 = *(*int32)(unsafe.Add(a, _consts[25]))
	if T < b4 {
		Y = U
		goto w
	}
	b5 = 0
	V = *(*int32)(unsafe.Add(a, _consts[24]))
	z = *(*int32)(unsafe.Add(a, _consts[25]))
	if V <= z {
		W = z
		goto ao
	}
	A = z
ap:
	if A != 0 {
		goto aq
	}
	n = 8
ar:
	if n < V {
		A = n
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = n
	W = n
ao:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[26]))
	X = Fn1433(m, b7, W*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[26])) = X
	if X != 0 {
		goto as
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if aO == 0 {
		goto n
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d5
	b2 = Fn3700(m, b+240)
	a = m.M
	if b2 == 0 {
		goto n
	}
	goto m
w:
	b9 = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = b9 + Y*164 + -164
	aa = b + 1348
	if aa == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	ab = 0
	goto k
as:
	b8 = *(*int32)(unsafe.Add(a, _consts[24]))
	Y = b8
	goto w
aq:
	n = A << 1
	goto ar
at:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = cm + -1
	en = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = en
	eo = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eo
	Fn474(m, b+1608, l1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eq
	Fn3712(m, b+144)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = uint8(ac)
	fk = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))) = fk
	if uint32(ac) < 3 {
		goto h
	}
	Fn3743(m, l1)
	a = m.M
	goto h
Q:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ea
	cc = Fn3820(m, b+96, b+80)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 1 {
		goto h
	}
	goto o
R:
	eh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ek
	Fn1569(m, b+1624, b+16, 148112, b, 1302560, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = cj + -1
	el = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = em
	Fn474(m, b+1608, l1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto d
M:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ey
	Fn3826(m, b+2016, b+608, 84000, 1685600)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aX
	aY = 4681028368500523008
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aY
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	Fn2474(m, b+1480, b+592, b+576, b+560)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = t
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = t
	if 1 < uint64(t+-1) {
		goto au
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto j
	}
x:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eV
	if k != 0 {
		goto N
	}
	Fn3714(m, 42, 85048)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
j:
	eF = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eF
	eG = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eG
	Fn3826(m, b+1448, b+528, 84560, 1302848)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = J
	Fn3826(m, b+1432, b+512, 84576, 1302920)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eI
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[29]))
	ad = Fn3694(m, cx, 6)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = ad + cz
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cy + 211
	a0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(ad)
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a0
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	eK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eL
	Fn66(m, b+2064, b+496, l1, b+480, b+464, b+448)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a1
	a2 = 4685210635854675968
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a2
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eR
	Fn2479(m, b+1384, b+432, b+416, b+400, b+384)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eT
	goto x
au:
	if t == 0 {
		goto j
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eE
	cu = Fn3700(m, b+544)
	a = m.M
	if cu != 0 {
		goto x
	}
	goto j
G:
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e9
	Fn1569(m, b+1560, b+176, 148112, b+160, 1302632, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
K:
	af = int32(fa)
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(af+4)))
	B = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = b + 1348
	ai = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ai == 0 {
		goto y
	}
	if ah == 0 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if cJ == ah {
		goto av
	}
	C = 0
aw:
	if C != 0 {
		goto ax
	}
	Fn21(m, B, ag)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	K = C
	L = ag
	goto z
y:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	C = ai
	goto aw
I:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto J
}
func Fn368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bc, b, bd, be, r, c, s, V, bf, z, bg, bh, bi, bj, W, X int32
	var bk, Y, bl, Z, bm, bn, A, bo, bp, bq, br, B, bs, C, bt, bu int32
	var bv, t, aa, bw, bx, ab, by, ac, bz, bA, bB, bC, bD, bE, ad, ae int32
	var D, u, bF, bG, bH, n, v, af, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var ag, ah, E, w, bQ, bR, bS, o, x, ai, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, F, b4, b5, b6, b7, G, b8, H, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch int32
	var d, aj, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, k, I, cs, ct int64
	var cu, cv, cw, ak, cx, cy, cz, al, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, am, cO, cP, an, cQ, cR, cS, cT, cU, y int64
	var cV, cW, h, ao, cX, cY, cZ, c0, c1, c2, c3, c4, ap, c5, aq, ar int64
	var J, K, c6, c7, c8, c9, da, db, as, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq, at, au, dr, ds, dt, du, av, aw int64
	var dv, dw, dx, j, ax, dy, dz, dA, dB, dC, dD, dE, L, ay, dF, dG int64
	var dH, p, dI, dJ, dK, dL, dM, az, dN, dO, N, aA, dP, dQ, dR, q int64
	var dS, dT, dU, dV, dW, aB, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var aC, d7, d8, aD, aE, d9, ea, O, eb, e, aF, aG, ec, ed, f, aH int64
	var aI, ee, ef int64
	var i, P, aJ, aK, Q, aL, l, aM, aN, eg, aO, aP, aQ, aR, R, aS float64
	var aT, aU, aV, aW, S, aX, aY, T, aZ, eh, a0, ei, ej, a1, a2, a3 float64
	var ek, a4, el, em, a5, a6, a7, en, a8, a9, ba, U, bb, eo, g float64
	_ = bV
	bc = m.G0
	b = bc - 5680
	m.G0 = b
	if 33030144 <= uint32(b+1584) {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bd-(b+1584)) < 131073 {
		goto i
	}
	Fn1437(m, b+1584)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	c = r + l1
	P = *(*float64)(unsafe.Add(a, uint32(c)+3720))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3728)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = P
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aj != 1 {
		goto A
	}
	aK = float64(0)
	if s != 1 {
		g = aK
		goto b
	}
	if base.F64_ne(aJ, P) != 0 {
		g = aK
		goto b
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = i
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	Q = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = base.I64_extend_i32_u(z) & 255
	if 1 < uint32((z+-1)&255) {
		goto B
	}
	aL = float64(0)
	if base.F64_gt(Q, aL)|base.F64_lt(Q, aL) != 1 {
		goto e
	}
C:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cr
	Fn3826(m, b+1568, b+1072, 86328, 1539368)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	W = base.B2i32(k != 1)
	l = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	X = W | base.F64_ne(l, float64(3))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(X)
	if X != 1 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(W | base.F64_ne(l, float64(27)))
D:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = I
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cs
	if 1 < uint64(I+-1) {
		goto E
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto k
	}
f:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(an+-1) {
		goto F
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto l
	}
c:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dC
	Fn232(m, b+3632, l1, b+400)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = base.B2i32(k != 1)
	if k != 1 {
		goto m
	}
	if base.F64_ne(l, float64(13)) != 0 {
		goto m
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dE
	Fn3826(m, b+3632, b+384, 148144, 1542824)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = L
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ay
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l2))) = ay
	if base.I32_wrap_i64(L) != 7 {
		goto n
	}
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ei) != 0 {
		goto n
	}
	a1 = float64(0)
	p = 7
G:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = a1
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = p
	if 1 < uint64(p+-1) {
		goto H
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto o
	}
p:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f
	aH = 4686532523709169664
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	Fn1519(m, b+1280, b+320, b+304, b+288, b+272)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ef
	Fn3712(m, b+256)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	aF = 4686532523709169664
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	Fn1519(m, b+1200, b+176, b+160, b+144, b+128)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	Fn3712(m, b+112)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 5680
	return
A:
	V = base.I32_wrap_i64(aj)
	if V&-129 != 67 {
		goto I
	}
	if s&127 == 67 {
		goto J
	}
I:
	if V == s {
		goto K
	}
	g = float64(0)
	goto b
J:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cl
	bf = Fn3807(m, b+1120, b+1104)
	a = m.M
	if bf != 0 {
		goto j
	}
	g = float64(0)
	goto b
K:
	if base.I32_trunc_sat_f64_u(aJ) == base.I32_trunc_sat_f64_u(P) {
		goto j
	}
	g = float64(0)
	goto b
e:
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	Fn232(m, b+3632, l1, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3600)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(c)+3592)) = 4607182418800017408
	g = float64(0)
	goto b
B:
	if z&255 == 0 {
		goto e
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cn
	bg = Fn3700(m, b+1088)
	a = m.M
	if bg != 0 {
		goto C
	}
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	Y = base.B2i32(k == 1) & base.F64_eq(l, float64(5))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(Y)
	if Y != 1 {
		goto L
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cw
	Fn3826(m, b+3632, b+1040, 86568, 1539440)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = eg
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ak
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cx
	Z = Fn3806(m, b+1024, 119904, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 2
	if Z != 0 {
		goto M
	}
	aO = float64(1)
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = aO
	if Z != 0 {
		goto O
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cz
	bm = Fn3806(m, b+1008, 100680, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 2
	if bm != 0 {
		goto P
	}
	aP = float64(1)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = aP
O:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(al+-1) {
		goto R
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aR = float64(0)
	A = base.F64_gt(aQ, aR) | base.F64_lt(aQ, aR) ^ 1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 2
	R = base.F64_convert_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = R
	aS = float64(0)
	if base.F64_gt(R, aS)|base.F64_lt(R, aS) != 0 {
		goto S
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cD
	Fn3826(m, b+1504, b+976, 86568, 1540016)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cH
	Fn3826(m, b+1472, b+960, 158616, 1540088)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cL
	Fn652(m, b+1520, b+944, b+928)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
S:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cN
L:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(am+-1) {
		goto T
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aU = float64(0)
	B = base.F64_gt(aT, aU) | base.F64_lt(aT, aU) ^ 1
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(B)
	goto f
E:
	if I == 0 {
		goto f
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cu
	bk = Fn3700(m, b+1056)
	a = m.M
	if bk == 0 {
		goto f
	}
	goto k
M:
	aO = float64(0)
	goto N
P:
	aP = float64(0)
	goto Q
R:
	if base.B2i32(al == 0) != 0 {
		A = 1
		goto q
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cB
	bn = Fn3700(m, b+992)
	a = m.M
	A = base.B2i32(bn == 0)
	goto q
T:
	if base.B2i32(am == 0) != 0 {
		B = 1
		goto r
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cP
	br = Fn3700(m, b+912)
	a = m.M
	B = base.B2i32(br == 0)
	goto r
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = i
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3760)))
	S = *(*float64)(unsafe.Add(a, uint32(c)+3752))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = base.I64_extend_i32_u(C) & 255
	if 1 < uint32((C+-1)&255) {
		goto U
	}
	aX = float64(0)
	if base.F64_gt(S, aX)|base.F64_lt(S, aX) != 1 {
		goto c
	}
V:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	aY = *(*float64)(unsafe.Add(a, uint32(c)+3752))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aY
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[29]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3760)))
	T = aY
	aa = bu
	y = cU
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = y
	if 1 < uint64(y+-1) {
		goto X
	}
	aZ = float64(0)
	if base.F64_gt(T, aZ)|base.F64_lt(T, aZ) == 1 {
		goto s
	}
t:
	ag = 72
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[31]))))
	E = t * 12
	w = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[33])))
	if uint32(bQ) <= uint32(w) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[32]))) = w + ah
	bR = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(w)>>4)))) = uint8(ag)
	o = w
Z:
	x = r + o
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o + 16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dx
	Fn3788(m, o, ai, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(o)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ax
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dy
	Fn230(m, b+3632, l1, b+464, b+448, b+432, b+416)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
F:
	if an == 0 {
		goto c
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cR
	bs = Fn3700(m, b+896)
	a = m.M
	if bs == 0 {
		goto c
	}
	goto l
U:
	if C&255 == 0 {
		goto c
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cT
	bt = Fn3700(m, b+880)
	a = m.M
	if bt == 0 {
		goto c
	}
	goto V
s:
	if aa&1 != 0 {
		goto aa
	}
	bx = 0
	ab = Fn3694(m, bx, 6)
	a = m.M
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = ab + by
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bv + 440
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(ab)
aa:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ao
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	Fn1193(m, b+1456, b+848, l1, b+832, b+816, b+800, b+784)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c2
	Fn452(m, b+1424, l1, b+768)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c4
	Fn3826(m, b+3632, b+752, 149056, 1542176)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ap
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c5
	if base.I32_wrap_i64(ap) != 72 {
		goto ab
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bC = *(*int32)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(eh))+12))
	if bC == 0 {
		goto ac
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aq
	Fn3826(m, b+3632, b+672, 88560, 1542248)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c9
	Fn2474(m, b+1536, b+656, b+640, b+624)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
u:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dq
	Fn3826(m, b+3632, b+560, 86568, 1542320)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = at
	bM = Fn3806(m, b+544, 86256, 8)
	a = m.M
	if bM == 0 {
		goto ad
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ds
	Fn465(m, b+3632, l1, b+528)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
ae:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = a0
	T = a0
	aa = 1
	y = dv
	goto W
X:
	if y == 0 {
		goto t
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cW
	bw = Fn3700(m, b+864)
	a = m.M
	if bw == 0 {
		goto t
	}
	goto s
ab:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = di
	Fn3826(m, b+1408, b+736, 88560, 1698056)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = do
	Fn2474(m, b+3632, b+720, b+704, b+688)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto u
ac:
	ad = 72
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[31]))))
	D = t * 12
	u = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	bF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[33])))
	if uint32(bF) <= uint32(u) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32]))) = u + ae
	bG = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(u)>>4)))) = uint8(ad)
	n = u
ag:
	v = r + n
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n + 16
	af = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	da = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = db
	Fn3788(m, n, af, b+608)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(n)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = de
	Fn1784(m, b+3632, b+592, b+576)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dg
	goto u
af:
	bH = Fn3716(m, ae, ad)
	a = m.M
	n = bH
	goto ag
ad:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = du
	Fn3826(m, b+3632, b+512, 160648, 1542752)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	Fn462(m, b+3632, l1, b+496)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto ae
Y:
	bS = Fn3716(m, ah, ag)
	a = m.M
	o = bS
	goto Z
m:
	if k != 1 {
		goto v
	}
	if base.F64_ne(l, float64(31)) != 0 {
		goto v
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dO
	Fn3826(m, b+3632, b+240, 148144, 1542968)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = N
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aA
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l2))) = aA
	if base.I32_wrap_i64(N) != 7 {
		goto w
	}
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(el) != 0 {
		goto w
	}
	a5 = float64(0)
	q = 7
ah:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = a5
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = q
	if 1 < uint64(q+-1) {
		goto ai
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto x
	}
	goto g
n:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dG
	Fn3826(m, b+3632, b+368, 154488, 1542896)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	ej = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	a1 = ej
	p = dH
	goto G
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = i
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dM
	Fn465(m, b+3632, l1, b+336)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	az = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*uint8)(unsafe.Add(a, uint32(c)+3760)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(c)+3752)) = ek
	a4 = float64(1)
	if uint32(base.I32_wrap_i64(az)) < 3 {
		g = a4
		goto b
	}
	Fn3743(m, l1)
	a = m.M
	g = a4
	goto b
H:
	if p == 0 {
		goto p
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dK
	bY = Fn3700(m, b+352)
	a = m.M
	if bY == 0 {
		goto p
	}
	goto o
v:
	if k != 1 {
		goto y
	}
	if base.F64_ne(l, float64(27)) != 0 {
		goto y
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+3752))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3760)))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	Fn3826(m, b+3632, b+96, 86568, 1543112)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d0
	if 33030144 <= uint32(b+3632) {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b5-(b+3632)) < 131073 {
		goto z
	}
	Fn1437(m, b+3632)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
z:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d2
	b7 = Fn3806(m, b+80, 147920, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = i
	if b7 == 0 {
		goto aj
	}
	ba = *(*float64)(unsafe.Add(a, uint32(c)+3768))
	*(*float64)(unsafe.Add(a, uint32(l2))) = ba
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3776)))
	b8 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3776)) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(c)+3768)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(G)
	Fn3743(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+3760)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+3752)) = ba
	if uint32(G) < 3 {
		goto ak
	}
	Fn3743(m, l1)
	a = m.M
ak:
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d4
h:
	g = float64(1)
	goto b
w:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dQ
	Fn3826(m, b+3632, b+224, 154488, 1543040)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	em = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	a5 = em
	q = dR
	goto ah
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = i
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dW
	Fn465(m, b+3632, l1, b+192)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*uint8)(unsafe.Add(a, uint32(c)+3760)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+3752)) = en
	a8 = float64(1)
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		g = a8
		goto b
	}
	Fn3743(m, l1)
	a = m.M
	g = a8
	goto b
ai:
	if q == 0 {
		goto g
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dU
	b2 = Fn3700(m, b+208)
	a = m.M
	if b2 == 0 {
		goto g
	}
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = i
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3728)))
	U = *(*float64)(unsafe.Add(a, uint32(c)+3720))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = base.I64_extend_i32_u(H) & 255
	if 1 < uint32((H+-1)&255) {
		goto al
	}
	bb = float64(0)
	if base.F64_gt(U, bb)|base.F64_lt(U, bb) != 1 {
		goto d
	}
am:
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d8
	Fn3826(m, b+3632, b+48, 146200, 1543184)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn3826(m, b+1488, b+32, 160648, 1543256)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ea
	Fn462(m, b+3632, l1, b+16)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = O
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eb
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*uint8)(unsafe.Add(a, uint32(c)+3760)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+3752)) = eo
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto h
	}
an:
	Fn3743(m, l1)
	a = m.M
	goto h
aj:
	*(*uint8)(unsafe.Add(a, uint32(c)+3760)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+3752)) = a9
	if uint32(F&255) < 3 {
		goto ao
	}
	Fn3743(m, l1)
	a = m.M
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = base.I64_extend_i32_u(F) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = a9
	goto h
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 7
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aC
	ca = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3760)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(c)+3752)) = aC
	goto an
al:
	if H&255 == 0 {
		goto d
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d6
	b9 = Fn3700(m, b+64)
	a = m.M
	if b9 != 0 {
		goto am
	}
	goto d
	goto d
}
func Fn567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, aN, aO, aP, aQ, s, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, h, t, i, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, j, u, k, bf, bg, bh, bi, bj, bk, v, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var c, bQ, bR, bS, bT, w, bU, bV, bW, d, bX, bY, bZ, b0, b1, x int64
	var y, z, A, b2, b3, B, b4, b5, b6, b7, b8, b9, ca, cb, C, D int64
	var E, F, cc, cd, p, ce, cf, cg, ch, ci, G, H, I, J, l, cj int64
	var ck, cl, K, cm, cn, L, co, cp, N, O, cq, cr, P, Q, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, R, S, cE, cF, cG, cH int64
	var q, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, T, U, V, W int64
	var cT, cU, r, cV, cW, cX, cY, cZ, X, Y, Z, aa, n, c0, c1, c2 int64
	var ab, ac, c3, c4, c5, c6, c7, c8, ad, ae, c9, da, af, ag, db, dc int64
	var dd, de, df, dg, dh, di, dj, dk, ah, ai, dl, dm, aj, ak, dn, do int64
	var dp, dq, dr, ds, dt, du, e, al, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, o, am, dF, dG, dH, dI, dJ, dK, an, ao, ap, aq, dL, dM int64
	var ar, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, f, as, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, at, au, av, aw, d7, d8, ax, d9, ea int64
	var eb, ec, ed, ee, ef, eg, eh, ei, ay, g, ej, ek, el, em, en, eo int64
	var ep, eq, az int64
	var er, es, aA, aB, aC, aD, et, eu, aE, aF, aG, aH, ev, ew, ex, ey float64
	var aI, aJ, ez, aK, aL, eA float64
	_ = aS
	aM = m.G0
	b = aM - 3664
	m.G0 = b
	if 33030144 <= uint32(b+1616) {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aN-(b+1616)) < 131073 {
		goto f
	}
	Fn1437(m, b+1616)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bR
	Fn3826(m, b+1600, b+1120, 97048, 1335176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(l1)
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	s = aQ + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[35]))))
	er = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = w
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = w
	Fn2481(m, b+1312, b+1104, b+1088)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = d
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bX
	aS = base.B2i32(d == 0)
	if d == 0 {
		goto g
	}
	if d != 7 {
		goto C
	}
	es = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(es) == 0 {
		goto g
	}
C:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b1
	Fn3826(m, b+1536, b+1072, 84000, 1687472)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	x = 4685298871662804992
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = A
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b2
	Fn2474(m, b+1584, b+1056, b+1040, b+1024)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(B+-1) {
		goto D
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto h
	}
i:
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cb
	Fn3826(m, b+1504, b+976, 84000, 1687544)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = E
	F = 4685299696296525824
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = C
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cc
	Fn2474(m, b+1312, b+960, b+944, b+928)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = p
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ce
	if 1 < uint64(p+-1) {
		goto E
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = 0
	h = b + 1520
l:
	I = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = I
	J = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = I
F:
	l = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = l
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cl
	if l == 0 {
		goto m
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	t = base.I32_trunc_sat_f64_u(et)
	if l != 7 {
		goto G
	}
	if t == 0 {
		goto m
	}
G:
	i = base.I32_wrap_i64(l)
	if i != 2 {
		goto H
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = 0
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if a4 == 0 {
		goto J
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cx
	Fn1569(m, b+1312, b+800, 176336, b+784, 1335392, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cz
	if d == 0 {
		goto n
	}
	if d != 7 {
		goto K
	}
	eu = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(eu) == 0 {
		goto n
	}
K:
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cD
	Fn3826(m, b+1472, b+768, 84000, 1687616)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = R
	S = 4685300520930246656
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = S
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cG
	Fn2474(m, b+1312, b+752, b+736, b+720)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = q
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cI
	if 1 < uint64(q+-1) {
		goto L
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto o
	}
p:
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cS
	Fn3826(m, b+1312, b+672, 84000, 1687688)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = V
	W = 4685301345563967488
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cT
	Fn2474(m, b+1312, b+656, b+640, b+624)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = r
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cV
	if 1 < uint64(r+-1) {
		goto M
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = 0
	j = b + 1520
s:
	Z = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Z
N:
	n = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = n
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c2
	if n == 0 {
		goto t
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	u = base.I32_trunc_sat_f64_u(ev)
	if n != 7 {
		goto O
	}
	if u == 0 {
		goto t
	}
O:
	k = base.I32_wrap_i64(n)
	if k != 2 {
		goto P
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = 0
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if bi == 0 {
		goto R
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dg
	Fn1569(m, b+1312, b+496, 176384, b+480, 1335608, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dk
	Fn3826(m, b+1312, b+464, 121520, 1335680)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ah
	v = Fn3806(m, b+448, 176440, 12)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(v)
	if v == 0 {
		goto b
	}
	if d == 0 {
		goto S
	}
	if d != 7 {
		goto u
	}
	ew = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ew) != 0 {
		goto u
	}
S:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dm
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bl == 0 {
		goto T
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aj
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ak
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn1569(m, b+1520, b+48, 110616, b+32, 1335752, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if bn == 0 {
		goto U
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ds
	Fn1569(m, b+1312, b+16, 121520, b, 1335824, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
b:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	m.G0 = b + 3664
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = 0
	goto F
h:
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b7
	Fn3826(m, b+1312, b+992, 176336, 1335248)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b9
	h = b + 1536
	goto l
D:
	if B == 0 {
		goto i
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b5
	aV = Fn3700(m, b+1008)
	a = m.M
	if aV == 0 {
		goto i
	}
	goto h
j:
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ci
	Fn3826(m, b+1312, b+896, 176360, 1335320)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = G
	h = b + 1520
	goto l
E:
	if p == 0 {
		goto k
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cg
	aZ = Fn3700(m, b+912)
	a = m.M
	if aZ == 0 {
		goto k
	}
	goto j
H:
	if i < 6 {
		goto c
	}
	if base.B2i32(t == 0)&base.B2i32(i == 7) != 0 {
		goto c
	}
	if i|128 == 195 {
		goto c
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = K
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cn
	L = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	Fn1775(m, b+1552, b+880, b+864)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
V:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = O
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cr
	Fn1720(m, b+1312, b+848, b+832)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = P
	Fn2503(m, b+1312, b+816)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ct
	goto I
c:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cp
	goto V
J:
	Fn3714(m, 42, 85048)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = 0
	goto N
o:
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cM
	Fn3826(m, b+1312, b+688, 176384, 1335464)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cO
	j = b + 1536
	goto s
L:
	if q == 0 {
		goto p
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cK
	a8 = Fn3700(m, b+704)
	a = m.M
	if a8 == 0 {
		goto p
	}
	goto o
q:
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cZ
	Fn3826(m, b+1312, b+592, 176408, 1335536)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = X
	j = b + 1520
	goto s
M:
	if r == 0 {
		goto r
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cX
	bd = Fn3700(m, b+608)
	a = m.M
	if bd == 0 {
		goto r
	}
	goto q
P:
	if k < 6 {
		goto d
	}
	if base.B2i32(u == 0)&base.B2i32(k == 7) != 0 {
		goto d
	}
	if k|128 == 195 {
		goto d
	}
	ab = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ac
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	Fn1775(m, b+1312, b+576, b+560)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c6
W:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ae
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = da
	Fn1720(m, b+1312, b+544, b+528)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	Fn2503(m, b+1312, b+512)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dc
	goto Q
d:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c8
	goto W
X:
	Fn3714(m, 42, 85048)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	f = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f
	as = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dY
	if f == 0 {
		goto w
	}
	if base.I32_wrap_i64(f) == 2 {
		goto w
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ez) != 0) != 0 {
		goto Y
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = 0
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if bF == 0 {
		goto aa
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d4
	Fn1569(m, b+1312, b+224, 106936, b+208, 1336328, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d6
	Fn3826(m, b+1360, b+192, 84000, 1687832)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	at = 4682081700639932416
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d7
	Fn2474(m, b+1392, b+176, b+160, b+144)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(ax+-1) {
		goto ab
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto x
	}
y:
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eg
	Fn3826(m, b+1312, b+96, 176472, 1336472)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ei
ac:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ay
	g = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ay
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ek
	if g == 0 {
		goto z
	}
	if base.I32_wrap_i64(g) == 2 {
		goto z
	}
	eA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eA) != 0) != 0 {
		goto ad
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 0
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if bN == 0 {
		goto X
	}
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eq
	Fn1569(m, b+1328, b+80, 106888, b+64, 1336544, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
e:
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dU
	Fn3826(m, b+1312, b+240, 176456, 1336256)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dW
	goto v
af:
	Fn3714(m, 42, 85048)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn3714(m, 42, 85048)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn3714(m, 42, 85048)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn3714(m, 42, 85048)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn3714(m, 42, 85048)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = du
	Fn3826(m, b+1312, b+432, 121520, 1335896)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e
	al = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = al
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dw
	if e == 0 {
		goto A
	}
	if base.I32_wrap_i64(e) == 2 {
		goto A
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ex) != 0) != 0 {
		goto ah
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 0
ai:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if bq == 0 {
		goto ag
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dC
	Fn1569(m, b+1488, b+416, 121520, b+400, 1335968, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dE
	Fn3826(m, b+1312, b+384, 110616, 1336040)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = o
	am = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = am
	if o == 0 {
		goto B
	}
	if o != 7 {
		goto aj
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(ey) == 0 {
		goto B
	}
aj:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bt == 0 {
		goto af
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dI
	Fn1569(m, b+1456, b+368, 110616, b+352, 1336112, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
ah:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dy
	goto ai
B:
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dK
	Fn3826(m, b+1424, b+336, 84000, 1687760)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	an = 4682084999174815744
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dL
	Fn2474(m, b+1456, b+320, b+304, b+288)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(ar+-1) {
		goto ak
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		goto e
	}
al:
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dQ
	Fn3826(m, b+1312, b+256, 106936, 1336184)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dS
	goto v
ak:
	if ar == 0 {
		goto e
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dO
	bx = Fn3700(m, b+272)
	a = m.M
	if bx == 0 {
		goto e
	}
	goto al
Y:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d0
	goto Z
aa:
	Fn3714(m, 42, 85048)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ec
	Fn3826(m, b+1312, b+112, 106888, 1336400)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ee
	goto ac
ab:
	if ax == 0 {
		goto y
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ea
	bJ = Fn3700(m, b+128)
	a = m.M
	if bJ == 0 {
		goto y
	}
	goto x
ad:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = em
	goto ae
}
func Fn586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var be, a, bf, bg, B, d, bh, bi, bj, bk, bl, bm, l, U, bn, n int32
	var o, V, bo, p, bp, bq, br, bs, q, W, bt, r, X, bu, s, Y int32
	var bv, t, Z, bw, u, aa, bx, v, ab, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, k, bH, bI, bJ, C, ac, ad, g, ae, D, bK, bL, bM, af int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var ag, b3, b4, b5, b6, b7 int32
	var c, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ah, ci, cj, ck, cl int64
	var cm, ai, cn, co, cp, cq, aj, cr, cs, ct, w, ak, cu, cv, cw, cx int64
	var al, cy, cz, cA, cB, am, cC, cD, cE, cF, an, cG, cH, cI, cJ, cK int64
	var cL, cM, ao, cN, cO, cP, cQ, ap, cR, cS, cT, cU, aq, cV, cW, cX int64
	var cY, ar, cZ, c0, c1, c2, as, c3, c4, c5, c6, at, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, au, dh, di, dj, dk, dl, av, aw, ax, ay int64
	var dm, dn, do, dp, E, dq, dr, ds, dt, du, az, aA, dv, dw, aB, aC int64
	var h, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, aD, aE, dN, aF, dO, dP, dQ, F, dR, dS, dT, dU, dV, aG, i int64
	var dW, dX, dY, aH, dZ, d0, aI, G, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, aJ, aK, eb, ec, ed, ee, ef, eg, aL, eh, ei, ej, ek, el int64
	var aM, aN, aO, aP, H, em, en, eo, ep, eq, aQ int64
	var I, e, er, aR, aS, es, J, aT, K, aU, L, aV, aW, aX, et, N float64
	var aY, O, aZ, P, a0, Q, a1, R, a2, S, a3, eu, a4, a5, j, ev float64
	var a6, a7, a8, x, y, a9, z, ba, T, A, bb, ew, f, bc, bd float64
	be = m.G0
	a = be - 3472
	m.G0 = a
	if 33030144 <= uint32(a+1408) {
		goto t
	}
	bf = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bf-(a+1408)) < 131073 {
		goto t
	}
	Fn1437(m, a+1408)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	b8 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = b9
	B = *(*int32)(unsafe.Add(b, _consts[5]))
	d = B + l1
	I = base.F64_convert_i32_u(l1)
	e = float64(0)
u:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cb
	Fn3826(m, a+1360, a+1104, 160648, 1228616)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ch
	Fn3826(m, a+3456, a+1088, 148184, 1228688)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	er = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = er
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ah
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ck = *(*int64)(unsafe.Add(b, uint32(l2)))
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cj
	Fn2474(m, a+3456, a+1072, a+1056, a+1040)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if 1 < uint64(ai+-1) {
		goto G
	}
	aR = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto v
	}
	f = e
c:
	H = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = H
	em = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = em
	if 1 < uint64(H+-1) {
		goto H
	}
	bc = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		e = f
		goto u
	}
j:
	ep = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eq
	Fn763(m, a+3456, l1, a)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
I:
	aQ = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(b, uint32(l0))) = aQ
	m.G0 = a + 3472
	return
a:
	return
v:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cq
	Fn3826(m, a+3456, a+1008, 94944, 1228760)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aj
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cr
	if aj != 1 {
		f = e
		goto c
	}
	es = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	if base.F64_ne(es, float64(8)) != 0 {
		f = e
		goto c
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ct
	Fn3826(m, a+3456, a+992, 100296, 1228832)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = w
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = w
	J = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[37])))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = J
	aT = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	if w != 1 {
		goto J
	}
	n = base.B2i32(l == 1) & base.F64_eq(aT, J)
k:
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = 2
	K = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = K
	aU = float64(0)
	if base.F64_gt(K, aU)|base.F64_lt(K, aU) != 0 {
		goto K
	}
	L = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[39])))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = L
	aV = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	al = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if al != 1 {
		goto L
	}
	p = base.B2i32(o == 1) & base.F64_eq(aV, L)
l:
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_s(p)
K:
	am = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if 1 < uint64(am+-1) {
		goto M
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto w
	}
x:
	N = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[41])))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = N
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if ao != 1 {
		goto N
	}
	if q != 1 {
		goto d
	}
	if base.F64_ne(aY, N) != 0 {
		goto d
	}
b:
	f = base.F64_add(e, float64(1))
	goto c
G:
	if ai == 0 {
		f = e
		goto c
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = co
	bk = Fn3700(m, a+1024)
	b = m.M
	if bk == 0 {
		f = e
		goto c
	}
	goto v
J:
	U = base.I32_wrap_i64(w)
	if U&-129 != 67 {
		goto O
	}
	if l&127 == 67 {
		cu = *(*int64)(unsafe.Add(b, uint32(a)+1368))
		*(*int64)(unsafe.Add(b, uint32(a)+984)) = cu
		cv = *(*int64)(unsafe.Add(b, uint32(a)+1360))
		*(*int64)(unsafe.Add(b, uint32(a)+976)) = cv
		cw = *(*int64)(unsafe.Add(b, uint32(a)+3456))
		*(*int64)(unsafe.Add(b, uint32(a)+960)) = cw
		cx = *(*int64)(unsafe.Add(b, uint32(a)+3464))
		*(*int64)(unsafe.Add(b, uint32(a)+968)) = cx
		bn = Fn3807(m, a+976, a+960)
		b = m.M
		n = bn
		goto k
	}
O:
	if U != l {
		n = 0
		goto k
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(aT) == base.I32_trunc_sat_f64_u(J))
	goto k
L:
	V = base.I32_wrap_i64(al)
	if V&-129 != 67 {
		goto P
	}
	if o&127 == 67 {
		cy = *(*int64)(unsafe.Add(b, uint32(a)+1368))
		*(*int64)(unsafe.Add(b, uint32(a)+952)) = cy
		cz = *(*int64)(unsafe.Add(b, uint32(a)+1360))
		*(*int64)(unsafe.Add(b, uint32(a)+944)) = cz
		cA = *(*int64)(unsafe.Add(b, uint32(a)+3456))
		*(*int64)(unsafe.Add(b, uint32(a)+928)) = cA
		cB = *(*int64)(unsafe.Add(b, uint32(a)+3464))
		*(*int64)(unsafe.Add(b, uint32(a)+936)) = cB
		bo = Fn3807(m, a+944, a+928)
		b = m.M
		p = bo
		goto l
	}
P:
	if V != o {
		p = 0
		goto l
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(aV) == base.I32_trunc_sat_f64_u(L))
	goto l
w:
	if base.F64_ne(e, float64(0)) != 0 {
		goto Q
	}
	cE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cF
	Fn3826(m, a+3456, a+896, 148184, 1228904)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	et = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = et
	an = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = an
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	cI = *(*int64)(unsafe.Add(b, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cH
	Fn2474(m, a+3456, a+880, a+864, a+848)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cM
	Fn763(m, a+3456, l1, a+832)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto I
M:
	if am == 0 {
		goto x
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cD
	bp = Fn3700(m, a+912)
	b = m.M
	if bp == 0 {
		goto x
	}
	goto w
Q:
	f = base.F64_add(e, float64(-1))
	goto c
e:
	S = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[43])))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = base.I64_extend_i32_u(v)
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = S
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	at = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if at != 1 {
		goto R
	}
	if v != 1 {
		goto f
	}
	if base.F64_ne(a3, S) != 0 {
		goto f
	}
y:
	db = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dc
	Fn3826(m, a+1328, a+624, 155784, 1233224)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = de
	Fn3826(m, a+1312, a+608, 161056, 1233296)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dg
	Fn587(m, a+3456, l1, a+592)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	f = e
	goto c
d:
	O = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[45])))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = O
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if ap != 1 {
		goto S
	}
	if r != 1 {
		goto g
	}
	if base.F64_ne(aZ, O) != 0 {
		goto g
	}
	goto b
N:
	W = base.I32_wrap_i64(ao)
	if W&-129 != 67 {
		goto T
	}
	if q&127 == 67 {
		goto U
	}
T:
	if W != q {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aY) != base.I32_trunc_sat_f64_u(N) {
		goto d
	}
	goto b
U:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cQ
	bt = Fn3807(m, a+816, a+800)
	b = m.M
	if bt != 0 {
		goto b
	}
	goto d
g:
	P = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[47])))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = P
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if aq != 1 {
		goto V
	}
	if s != 1 {
		goto h
	}
	if base.F64_ne(a0, P) != 0 {
		goto h
	}
	goto b
S:
	X = base.I32_wrap_i64(ap)
	if X&-129 != 67 {
		goto W
	}
	if r&127 == 67 {
		goto X
	}
W:
	if X != r {
		goto g
	}
	if base.I32_trunc_sat_f64_u(aZ) != base.I32_trunc_sat_f64_u(O) {
		goto g
	}
	goto b
X:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cU
	bu = Fn3807(m, a+784, a+768)
	b = m.M
	if bu != 0 {
		goto b
	}
	goto g
h:
	Q = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[49])))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = base.I64_extend_i32_u(t)
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = Q
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if ar != 1 {
		goto Y
	}
	if t != 1 {
		goto i
	}
	if base.F64_ne(a1, Q) != 0 {
		goto i
	}
	goto b
V:
	Y = base.I32_wrap_i64(aq)
	if Y&-129 != 67 {
		goto Z
	}
	if s&127 == 67 {
		goto aa
	}
Z:
	if Y != s {
		goto h
	}
	if base.I32_trunc_sat_f64_u(a0) != base.I32_trunc_sat_f64_u(P) {
		goto h
	}
	goto b
aa:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cY
	bv = Fn3807(m, a+752, a+736)
	b = m.M
	if bv != 0 {
		goto b
	}
	goto h
i:
	R = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[51])))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = base.I64_extend_i32_u(u)
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = R
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	as = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if as != 1 {
		goto ab
	}
	if u != 1 {
		goto e
	}
	if base.F64_ne(a2, R) != 0 {
		goto e
	}
	goto b
Y:
	Z = base.I32_wrap_i64(ar)
	if Z&-129 != 67 {
		goto ac
	}
	if t&127 == 67 {
		goto ad
	}
ac:
	if Z != t {
		goto i
	}
	if base.I32_trunc_sat_f64_u(a1) != base.I32_trunc_sat_f64_u(Q) {
		goto i
	}
	goto b
ad:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c2
	bw = Fn3807(m, a+720, a+704)
	b = m.M
	if bw != 0 {
		goto b
	}
	goto i
ab:
	aa = base.I32_wrap_i64(as)
	if aa&-129 != 67 {
		goto ae
	}
	if u&127 == 67 {
		goto af
	}
ae:
	if aa != u {
		goto e
	}
	if base.I32_trunc_sat_f64_u(a2) == base.I32_trunc_sat_f64_u(R) {
		goto b
	}
	goto e
af:
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c6
	bx = Fn3807(m, a+688, a+672)
	b = m.M
	if bx == 0 {
		goto e
	}
	goto b
f:
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = 37
	eu = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = eu
	au = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = au
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = au
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dj
	bC = Fn3824(m, a+576, a+560)
	b = m.M
	if bC == 0 {
		goto ag
	}
	dk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dl
	Fn3826(m, a+3456, a+544, 155784, 1233368)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = av
	Fn3826(m, a+1296, a+528, 147920, 1233440)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ax
	Fn587(m, a+3456, l1, a+512)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dn
	Fn3826(m, a+3456, a+496, 149808, 1233512)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dp
	k = a + 1312
m:
	E = *(*int64)(unsafe.Add(b, uint32(k)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = E
	dq = *(*int64)(unsafe.Add(b, uint32(k)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dq
	if 1 < uint64(E+-1) {
		goto ah
	}
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto z
	}
	f = e
	goto c
R:
	ab = base.I32_wrap_i64(at)
	if ab&-129 != 67 {
		goto ai
	}
	if v&127 == 67 {
		goto aj
	}
ai:
	if ab != v {
		goto f
	}
	if base.I32_trunc_sat_f64_u(a3) == base.I32_trunc_sat_f64_u(S) {
		goto y
	}
	goto f
aj:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = da
	by = Fn3807(m, a+656, a+640)
	b = m.M
	if by == 0 {
		goto f
	}
	goto y
ag:
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 37
	ew = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = ew
	aL = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aL
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aL
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ej
	ag = Fn3824(m, a+96, a+80)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_s(ag)
	if ag == 0 {
		f = e
		goto c
	}
	ek = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = el
	Fn3826(m, a+3456, a+64, 155784, 1233872)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aM
	Fn3826(m, a+3456, a+48, 148888, 1233944)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aO
	Fn587(m, a+3456, l1, a+32)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	f = e
	goto c
z:
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = du
	Fn3826(m, a+3456, a+464, 160648, 1233584)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = az
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dw
	Fn3826(m, a+3456, a+448, 155192, 1233656)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aB
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1312)))
	j = *(*float64)(unsafe.Add(b, uint32(d)+1304))
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = base.I64_extend_i32_u(C) & 255
	ac = *(*int32)(unsafe.Add(b, uint32(a)+1288))
	if ac != 72 {
		goto ak
	}
	if C&255 != 1 {
		goto n
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto A
	}
	g = base.I32_trunc_sat_f64_u(j)
al:
	if 2147483646 < uint32(g) {
		goto B
	}
	if base.F64_ne(j, base.F64_convert_i32_u(g)) != 0 {
		goto B
	}
	ev = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	ae = base.I32_trunc_sat_f64_u(ev)
	D = B + ae
	bK = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(bK) <= uint32(g) {
		goto o
	}
	bL = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(bL) <= uint32(g) {
		goto o
	}
	bM = *(*int32)(unsafe.Add(b, uint32(D)+4))
	h = *(*int64)(unsafe.Add(b, uint32(B+bM+g<<3)))
	if h == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(h) {
		goto am
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = h
p:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aE
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dN
	if base.I32_wrap_i64(aE) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_convert_i32_u(ae)
	aF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aF
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dO
	Fn2167(m, a+1216, a+336, g)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
an:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dQ
q:
	F = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = F
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dR
	if 1 < uint64(F+-1) {
		goto ao
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) != 1 {
		goto r
	}
ap:
	x = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	i = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = x
	if uint64(i+-1) <= 1 {
		aH = i
		y = x
		goto C
	}
	if i == 0 {
		goto s
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dX
	bT = Fn3700(m, a+304)
	b = m.M
	if bT == 0 {
		goto s
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dY
	bU = Fn3700(m, a+288)
	b = m.M
	if bU != 0 {
		G = i
		T = x
		goto D
	}
aq:
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d4
	bX = Fn3806(m, a+224, 161112, 4)
	b = m.M
	if bX != 0 {
		goto ar
	}
	A = float64(0)
E:
	bb = float64(0)
	if base.F64_gt(A, bb)|base.F64_lt(A, bb) == 1 {
		k = a + 1264
		goto m
	}
as:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aJ
	Fn3826(m, a+1184, a+160, 148184, 1233800)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eg
	Fn2474(m, a+3456, a+144, a+128, a+112)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	k = a + 1264
	goto m
ah:
	if E == 0 {
		f = e
		goto c
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ds
	bH = Fn3700(m, a+480)
	b = m.M
	if bH == 0 {
		f = e
		goto c
	}
	goto z
o:
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = aD
	goto p
n:
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dK
	Fn2481(m, a+3456, a+400, a+384)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dM
	goto q
ak:
	if ac&-129 != 67 {
		goto n
	}
	if C&255 != 1 {
		goto n
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dE
	Fn1689(m, a+3456, a+432, a+416)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dG
	goto q
A:
	if base.F64_gt(j, float64(0)) != 0 {
		goto at
	}
	ad = 0
au:
	g = ad
	goto al
at:
	ad = -1
	goto au
B:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dA
	Fn2481(m, a+1232, a+368, a+352)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto q
am:
	if h&4398046511104 != 0 {
		af = a + 3456
		*(*int64)(unsafe.Add(b, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto p
D:
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = G
	if uint64(G+-1) <= 1 {
		A = T
		goto E
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d2
	bW = Fn3700(m, a+240)
	b = m.M
	if bW != 0 {
		k = a + 1264
		goto m
	}
	goto as
F:
	ba = float64(0)
	if base.F64_gt(z, ba)|base.F64_lt(z, ba) != 1 {
		goto aq
	}
	G = aI
	T = z
	goto D
s:
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d0
	bV = Fn3806(m, a+256, 161096, 5)
	b = m.M
	aI = 2
	z = base.F64_convert_i32_s(bV)
	goto F
C:
	a9 = float64(0)
	if base.F64_gt(y, a9)|base.F64_lt(y, a9) == 1 {
		aI = aH
		z = y
		goto F
	}
	goto s
r:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dV
	aG = 2
	bS = Fn3806(m, a+272, 161080, 6)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aG
	a8 = base.F64_convert_i32_s(bS)
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = a8
	aH = aG
	y = a8
	goto C
ao:
	if F == 0 {
		goto r
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dT
	bR = Fn3700(m, a+320)
	b = m.M
	if bR != 0 {
		goto ap
	}
	goto r
ar:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d6
	Fn3826(m, a+1200, a+208, 120608, 1233728)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d8
	Fn2490(m, a+1136, a+192)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ea
	b0 = Fn3806(m, a+176, 161120, 10)
	b = m.M
	A = base.F64_convert_i32_s(b0)
	goto E
H:
	if H == 0 {
		goto j
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eo
	b6 = Fn3700(m, a+16)
	b = m.M
	if b6 != 0 {
		e = f
		goto u
	}
	goto j
	goto j
}
func Fn1231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aW, b, aX, aY, f, g, s, aZ, C, a0, a1, a2, a3, a4, a5, a6 int32
	var D, E, F, a7, G, a8, a9, ba, bb, bc, t, bd, be, u, bf, bg int32
	var bh, bi, bj, v, bk, bl, w, bm, bn, bo, bp, bq, br, bs, n, bt int32
	var bu, bv, bw, bx, H, h, I, x, by, bz, bA, J, bB, bC, bD, bE int32
	var K, L, i, N, y, bF, bG, bH, O, bI, bJ, bK, bL, bM, bN int32
	var c, bO, bP, o, bQ, bR, P, bS, Q, R, S, T, bT, bU, bV, bW int64
	var U, bX, bY, bZ, V, b0, b1, b2, p, W, b3, b4, b5, b6, b7, b8 int64
	var X, Y, b9, ca, cb, Z, aa, cc, cd, ce, cf, cg, ch, ab, ac, ad int64
	var ae, ci, cj, ck, cl, af, cm, cn, ag, co, cp, ah, ai, cq, cr, aj int64
	var cs, ak, ct, cu, al, cv, cw, am, cx, cy, an, ao, ap, cz, cA, cB int64
	var cC, cD, cE, aq, ar, as, at, cF, cG, cH, cI, au, cJ, cK, av, cL int64
	var cM, aw, ax, cN, cO, ay, cP, az, cQ, cR, aA, cS, cT, aB, cU, cV int64
	var aC, aD, aE, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aF, c6, c7 int64
	var aG, c8, c9, da, db, dc, dd, de, aH, df, dg, dh, di, dj, dk, j int64
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var aI, aJ, dB, aK, dC, dD, dE, dF, dG, dH, dI, aL, k, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, aM, aN, dZ int64
	var aO, d0, d1, d2, q, d3, d4, d5, d6, d7, d8, aP, d9, ea int64
	var z, A, aQ, eb, ec, ed, ee, ef, eg, aR, eh, l, r, aS, aT, ei float64
	var ej, ek, el, em, d, en, eo, ep, eq, er, es, et, B, aU, aV, e float64
	_, _ = a7, bt
	aW = m.G0
	b = aW - 3792
	m.G0 = b
	if 33030144 <= uint32(b+1728) {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aX-(b+1728)) < 131073 {
		goto p
	}
	Fn1437(m, b+1728)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
p:
	c = 0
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
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	g = f + l1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[57]))))
	z = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = base.I64_extend_i32_u(s) & 255
	if 1 < uint32((s+-1)&255) {
		goto y
	}
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		e = A
		goto b
	}
q:
	aQ = base.F64_convert_i32_u(l1)
	eb = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = base.I32_trunc_sat_f64_u(eb)
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if o != 7 {
		goto r
	}
	if C != 0 {
		goto r
	}
	bQ = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	Fn3826(m, b+3776, b+80, 84560, 1406096)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = ec
	P = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	Fn3826(m, b+3776, b+64, 84576, 1406168)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = aQ
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Q
	ed = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ed
	R = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))))
	ee = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = ee
	S = 4685817016517394432
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = R
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	Fn2479(m, b+3776, b+48, b+32, b+16, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 3792
	return
a:
	return
y:
	if s&255 == 0 {
		goto q
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bP
	aZ = Fn3700(m, b+1136)
	a = m.M
	if aZ == 0 {
		goto q
	}
	e = float64(0)
	goto b
r:
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if U != 72 {
		goto z
	}
	ef = *(*float64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ef))))
	aR = base.F64_convert_i32_u(a3)
	V = 1
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = aR
	if o != 72 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+C)))
	l = base.F64_convert_i32_u(a5)
	p = 1
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = l
	r = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	W = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if W != 1 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 2
	D = base.B2i32(p != 1) | base.F64_ne(r, l)
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(D)
	if D != 0 {
		goto c
	}
d:
	d = float64(0)
	aF = o
E:
	if base.I32_wrap_i64(aF) != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	en = *(*float64)(unsafe.Add(a, uint32(l3)))
	bp = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(en))))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(bp)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = d
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = aG
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if c8 != aG {
		goto H
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.F64_lt(d, eo) != 0 {
		goto s
	}
	e = float64(1)
	goto b
z:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bY
	Fn2475(m, b+3776, b+1120)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	eg = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	aR = eg
	V = bZ
	goto A
B:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b1
	Fn2475(m, b+3776, b+1104)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	l = eh
	p = b2
	goto C
c:
	b7 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b7
	b8 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b8
	Fn3826(m, b+1680, b+1056, 84560, 1406240)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = X
	Fn3826(m, b+1648, b+1040, 84576, 1406312)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = aQ
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ca
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))))
	ei = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cb
	if o != 72 {
		goto I
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Z
	aa = 4680844200302870528
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aa
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Z
	Fn1670(m, b+1584, b+960, b+944)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
J:
	t = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if t < 6 {
		goto e
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ej) == 0) != 0 {
		goto e
	}
	if t|128 == 195 {
		goto e
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = af
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cn
	ag = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = af
	Fn1775(m, b+1568, b+928, b+912)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
K:
	ah = 4672649540141056000
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ai
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cr
	Fn1720(m, b+3776, b+896, b+880)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aj
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cs
	u = base.I32_wrap_i64(aj)
	if u < 6 {
		goto f
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.B2i32(u == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ek) == 0) != 0 {
		goto f
	}
	if u|128 == 195 {
		goto f
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ak
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cu
	al = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ak
	Fn1775(m, b+1536, b+864, b+848)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
L:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = am
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cy
	an = 4672651739164311552
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	Fn1720(m, b+1520, b+832, b+816)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if U != 72 {
		goto M
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ao
	ap = 4680844200302870528
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ap
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ao
	Fn1670(m, b+1504, b+736, b+720)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
N:
	v = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if v < 6 {
		goto g
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(el) == 0) != 0 {
		goto g
	}
	if v|128 == 195 {
		goto g
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = au
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cK
	av = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = au
	Fn1775(m, b+1488, b+704, b+688)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
O:
	aw = 4672649540141056000
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ax
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cO
	Fn1720(m, b+3776, b+672, b+656)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ay
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cP
	w = base.I32_wrap_i64(ay)
	if w < 6 {
		goto h
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(em) == 0) != 0 {
		goto h
	}
	if w|128 == 195 {
		goto h
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = az
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cR
	aA = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = az
	Fn1775(m, b+1456, b+640, b+624)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
P:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aB
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cV
	aC = 4672651739164311552
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	Fn1720(m, b+1440, b+608, b+592)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aD
	aE = 4685823063831347200
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aD
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c5
	Fn2517(m, b+3776, b+576, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto d
D:
	E = base.I32_wrap_i64(p)
	F = base.I32_wrap_i64(W)
	if F&-129 != 67 {
		goto Q
	}
	if E&-129 == 67 {
		goto R
	}
Q:
	if F == E {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = 4607182418800017408
	goto c
R:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b6
	G = Fn3807(m, b+1088, b+1072)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 2
	if G != 0 {
		goto T
	}
	aT = float64(1)
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = aT
	if G != 0 {
		goto d
	}
	goto c
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 2
	a7 = base.B2i32(base.I32_trunc_sat_f64_u(r) != base.I32_trunc_sat_f64_u(l))
	if base.I32_trunc_sat_f64_u(r) != base.I32_trunc_sat_f64_u(l) {
		goto V
	}
	aS = float64(0)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = aS
	if base.I32_trunc_sat_f64_u(r) != base.I32_trunc_sat_f64_u(l) {
		goto c
	}
	goto d
V:
	aS = float64(1)
	goto W
T:
	aT = float64(0)
	goto U
I:
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ch
	Fn3826(m, b+1552, b+1024, 48888, 1691432)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ad
	ae = 4680844200302870528
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ab
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ci
	Fn2474(m, b+3776, b+1008, b+992, b+976)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cl
	goto J
e:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cp
	goto K
f:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cw
	goto L
M:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cE
	Fn3826(m, b+1472, b+800, 48888, 1691504)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = as
	at = 4680844200302870528
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aq
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	Fn2474(m, b+3776, b+784, b+768, b+752)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cI
	goto N
g:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cM
	goto O
h:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cT
	goto P
F:
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c7
	Fn2475(m, b+1712, b+480)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto G
s:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bt = base.B2i32(n != 72)
	if n != 72 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
	ep = *(*float64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ep))))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(bu)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = d
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = aH
	df = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if df != aH {
		goto Z
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_lt(d, eq) != 0 {
		goto t
	}
	e = float64(1)
	goto b
H:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dc
	br = Fn3820(m, b+464, b+448)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == -1 {
		goto s
	}
	e = float64(1)
	goto b
X:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = de
	Fn2475(m, b+1696, b+432)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto Y
t:
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dk
	er = *(*float64)(unsafe.Add(a, uint32(g)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	if n != 72 {
		goto aa
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(d)
ab:
	if 2147483646 < uint32(h) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto v
	}
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = base.I32_trunc_sat_f64_u(es)
	x = f + I
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(by) <= uint32(h) {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bz) <= uint32(h) {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+bA+h<<3)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = j
j:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aJ
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dB
	if base.I32_wrap_i64(aJ) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(I)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dC
	Fn2167(m, b+3776, b+288, h)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dE
ad:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dG
k:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = d
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	K = base.I32_wrap_i64(aL)
	if K != 72 {
		goto ae
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto w
	}
	i = base.I32_trunc_sat_f64_u(d)
af:
	if 2147483646 < uint32(i) {
		goto x
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto x
	}
	et = *(*float64)(unsafe.Add(a, uint32(l3)))
	N = base.I32_trunc_sat_f64_u(et)
	y = f + N
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bF) <= uint32(i) {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bG) <= uint32(i) {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+bH+i<<3)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = k
m:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aN
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dZ
	if base.I32_wrap_i64(aN) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(N)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d0
	Fn2167(m, b+1600, b+176, i)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
ah:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d2
n:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = q
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d8
	Fn2479(m, b+1168, b+160, b+144, b+128, b+112)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(aP+-1) {
		goto ai
	}
	B = float64(0)
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.F64_gt(aU, B)|base.F64_lt(aU, B) == 1 {
		goto o
	}
	e = B
	goto b
Z:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dj
	bw = Fn3820(m, b+416, b+400)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == -1 {
		goto t
	}
	e = float64(1)
	goto b
i:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = aI
	goto j
aa:
	if n&-129 != 67 {
		goto aj
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ds
	Fn1689(m, b+3776, b+352, b+336)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = du
	goto k
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ak
	}
	H = 0
al:
	h = H
	goto ab
ak:
	H = -1
	goto al
v:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = do
	Fn2481(m, b+1664, b+320, b+304)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto k
ac:
	if j&4398046511104 != 0 {
		J = b + 3776
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
aj:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dy
	Fn2481(m, b+3776, b+384, b+368)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dA
	goto k
l:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = aM
	goto m
ae:
	if K&-129 != 67 {
		goto am
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dQ
	Fn1689(m, b+3776, b+240, b+224)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dS
	goto n
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto an
	}
	L = 0
ao:
	i = L
	goto af
an:
	L = -1
	goto ao
x:
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dM
	Fn2481(m, b+1616, b+208, b+192)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto n
ag:
	if k&4398046511104 != 0 {
		O = b + 3776
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
am:
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dW
	Fn2481(m, b+3776, b+272, b+256)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dY
	goto n
o:
	d = base.F64_add(d, float64(1))
	aF = aL & 4294967295
	goto E
ai:
	aV = float64(0)
	if aP == 0 {
		e = aV
		goto b
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	bN = Fn3700(m, b+96)
	a = m.M
	if bN == 0 {
		e = aV
		goto b
	}
	goto o
	goto o
}
func Fn1574(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, bq, k, q, A, e, B, br, bs, C, D, bt, bu, r, E int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, F, l, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, G, H, I, bT, bU, J int64
	var bV, bW, bX, K, L, N, bY, bZ, O, P, b0, b1, Q, R, b2, b3 int64
	var S, T, b4, b5, b6, b7, U, V, b8, b9, W, X, ca, cb, cc, cd int64
	var ce, cf, Y, Z, cg, ch, aa, ab, ac, ad, ci, cj, ae, af, ck, cl int64
	var ag, cm, cn, ah, ai, co, cp, aj, ak, cq, cr, al, cs, ct, am, an int64
	var cu, cv, ao, ap, aq, ar, cw, cx, cy, cz, as, at, cA, cB, s, cC int64
	var cD, cE, au, av, aw, cF, cG, cH, cI, cJ, ax, ay, cK, cL, t, cM int64
	var cN, cO, az, aA, aB, cP, cQ, cR, cS, cT, aC, aD, cU, cV, u, cW int64
	var cX, cY, aE, aF, aG, cZ, c0, c1, c2, c3, aH, c4, c5, aI, aJ, c6 int64
	var c7, aK, c8, c9, aL, aM, da, db, aN, aO, dc, dd, aP, aQ, aR, aS int64
	var aT, aU, de, df, dg, dh, aV, aW, di, dj, n, aX, dk, dl, aY, dm int64
	var dn, do, dp int64
	var dq, a, v, f, dr, ds, dt, aZ, du, dv, dw, a0, dx, dy, dz, o int32
	var dA, dB, a1, dC, dD, dE, dF, dG, dH, dI, dJ, dK, a2, a3, a4, dL int32
	var a5, a6, a7, a8, dM, a9, ba, bb, dN, bc, bd, be, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, w, d5, d6 int32
	var d7, x, d8, d9, ea, y, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, p, z, bf, ew, ex, ey, ez, eA, g, h, i, j, eB, eC float64
	var bg, bh, bi, bj, bk, bl, eD, eE, bm, bn, bo, bp float64
	c = 0
	dq = m.G0
	a = dq - 2080
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	v = *(*int32)(unsafe.Add(b, _consts[5]))
	eu = *(*float64)(unsafe.Add(b, uint32(l1)))
	f = v + base.I32_trunc_sat_f64_u(eu)
	dr = *(*int32)(unsafe.Add(b, uint32(f)))
	if uint32(dr) < 2 {
		goto c
	}
	ds = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if uint32(ds) < 2 {
		goto c
	}
	dt = *(*int32)(unsafe.Add(b, uint32(f)+4))
	d = *(*int64)(unsafe.Add(b, uint32(v+dt)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto w
	}
	z = base.F64_reinterpret_i64(d)
	q = 1
k:
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = z
	du = *(*int32)(unsafe.Add(b, uint32(f)))
	if du == 0 {
		goto x
	}
	dv = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if dv != 0 {
		goto y
	}
x:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = A
d:
	br = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = bs
	C = 4677286180675387392
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = D
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = D
	Fn1897(m, a+2064, a+1312, a+1296)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	r = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	E = r & 4294967295
	if E != 0 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(bf) != 0 {
		goto l
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = by
	Fn1789(m, l0, a+16, a)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
f:
	m.G0 = a + 2080
	return
z:
	Fn3714(m, 42, 63816)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn3714(m, 42, 63712)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn3714(m, 42, 63504)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn3714(m, 42, 63440)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn3714(m, 42, 63344)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1521(m, a+2000, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 7
	eA = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eA))
	L = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = N
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bZ
	Fn1888(m, a+2064, a+1152, a+1136)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto m
	}
	a4 = base.I32_trunc_sat_f64_s(g)
E:
	O = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = P
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = P
	Fn1888(m, a+1872, a+1120, a+1104)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto n
	}
	a7 = base.I32_trunc_sat_f64_s(h)
F:
	a8 = a7 | a4
	if a8 == 0 {
		goto G
	}
	Q = 4659149736375222272
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = R
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = R
	Fn1888(m, a+2064, a+1088, a+1072)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto o
	}
	bb = base.I32_trunc_sat_f64_s(i)
H:
	S = 4659114552003133440
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = T
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = T
	Fn1888(m, a+1872, a+1056, a+1040)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto p
	}
	be = base.I32_trunc_sat_f64_s(j)
I:
	if be|bb != 0 {
		goto D
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = b7
	U = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = V
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = V
	Fn1787(m, a+1984, a+1024, a+1008, -1892672149)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = W
	X = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = W
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cd
	Fn1790(m, a+2064, a+992, a+976, a+960, -1892672149)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = cf
	Y = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = Z
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ch
	Fn1787(m, a+2064, a+944, a+928, 1512546099)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ab
	ac = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ad
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aa
	Fn1790(m, a+2064, a+912, a+896, a+880, 1512546099)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ae = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = af
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cl
	Fn1787(m, a+1744, a+864, a+848, -1892672149)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(b, uint32(a)+1752))
	if dT != 0 {
		goto J
	}
	eB = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	if base.I32_trunc_sat_f64_u(eB) == 0 {
		goto K
	}
J:
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ag
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cn
	ah = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ag
	Fn1787(m, a+1712, a+832, a+816, -1892672149)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(b, uint32(a)+1720))
	if dV != 6 {
		goto C
	}
K:
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ai
	co = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cp
	aj = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ai
	Fn1787(m, a+1680, a+800, a+784, 1512546099)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(b, uint32(a)+1688))
	if dX != 0 {
		goto L
	}
	eC = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	if base.I32_trunc_sat_f64_u(eC) == 0 {
		goto h
	}
L:
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ak
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cr
	al = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ak
	Fn1787(m, a+1648, a+768, a+752, 1512546099)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(b, uint32(a)+1656))
	if dZ == 6 {
		goto h
	}
	Fn3714(m, 42, 63472)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn3714(m, 42, 63256)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn3714(m, 42, 63176)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3714(m, 42, 63096)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3714(m, 42, 26296)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if d&4398046511104 == 0 {
		goto O
	}
	aZ = a + 2064
	*(*int64)(unsafe.Add(b, uint32(aZ)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	ev = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	p = ev
	k = bq
P:
	if k == 0 {
		goto c
	}
	if k != 7 {
		z = p
		q = k
		goto k
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto c
	}
	z = p
	q = k
	goto k
O:
	p = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	k = int64(uint64(d)>>43) & 255
	goto P
y:
	dw = *(*int32)(unsafe.Add(b, uint32(f)+4))
	e = *(*int64)(unsafe.Add(b, uint32(v+dw)))
	if e == 0 {
		B = 0
		*(*int64)(unsafe.Add(b, uint32(a)+2072)) = B
		*(*int64)(unsafe.Add(b, uint32(a)+2064)) = B
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+2064)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		a0 = a + 2064
		*(*int64)(unsafe.Add(b, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
a:
	return
l:
	if E != 6 {
		goto Q
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = r
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bF
	Fn2479(m, a+2000, a+1280, a+1264, a+1248, a+1232)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bG
	F = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = F
	ew = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	o = base.I32_trunc_sat_f64_u(ew)
	l = F & 4294967295
	if l != 0 {
		goto q
	}
	if o != 0 {
		goto q
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bK
	Fn1789(m, a+2064, a+1184, a+1168)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bM
	if o != 0 {
		goto g
	}
R:
	dD = *(*int32)(unsafe.Add(b, uint32(a)+1976))
	if dD != 0 {
		goto r
	}
	ex = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	if base.I32_trunc_sat_f64_u(ex) != 0 {
		goto r
	}
	G = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(b, uint32(l0))) = G
	goto f
q:
	a1 = base.I32_wrap_i64(l)
	if a1&-129 == 67 {
		goto i
	}
	if a1 < 6 {
		goto i
	}
	if base.B2i32(l == 7)&base.B2i32(o == 0) != 0 {
		goto i
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bQ
	Fn1789(m, a+2064, a+1216, a+1200)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bS
	if l != 0 {
		goto g
	}
	if o != 0 {
		goto g
	}
	goto R
Q:
	Fn3714(m, 42, 63024)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	H = 4658921037956644864
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = I
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = I
	Fn1787(m, a+2064, a+64, a+48, 378559351)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = J
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bV
	if base.I32_wrap_i64(J) != 2 {
		goto S
	}
	ey = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	if base.I32_trunc_sat_f64_u(ey) == 0 {
		goto N
	}
S:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bX
	Fn1540(m, a+2064, a+32)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ez = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.F64_eq(ez, float64(0)) != 0 {
		goto M
	}
	K = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(b, uint32(l0))) = K
	goto f
m:
	if base.F64_lt(g, float64(0)) != 0 {
		goto T
	}
	a2 = 2147483647
U:
	if base.F64_ne(g, g) != 0 {
		goto V
	}
	a3 = a2
W:
	a4 = a3
	goto E
T:
	a2 = -2147483648
	goto U
V:
	a3 = 0
	goto W
n:
	if base.F64_lt(h, float64(0)) != 0 {
		goto X
	}
	a5 = 2147483647
Y:
	if base.F64_ne(h, h) != 0 {
		goto Z
	}
	a6 = a5
aa:
	a7 = a6
	goto F
X:
	a5 = -2147483648
	goto Y
Z:
	a6 = 0
	goto aa
h:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = cJ
	ax = 4659044183258955776
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ay
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ay
	Fn1787(m, a+2064, a+560, a+544, -2091850227)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = t
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cM
	if 1 < uint64(t+-1) {
		goto ab
	}
	bi = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	bj = float64(0)
	x = base.F64_gt(bi, bj) | base.F64_lt(bi, bj)
s:
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_s(x)
	az = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = az
	aA = 4659044183258955776
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aB
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = az
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cR
	Fn1790(m, a+2064, a+512, a+496, a+480, -2091850227)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = cT
	aC = 4658921037956644864
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aD
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cV
	Fn1787(m, a+2064, a+464, a+448, 378559351)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = u
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cW
	if 1 < uint64(u+-1) {
		goto ac
	}
	bk = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	bl = float64(0)
	y = base.F64_gt(bk, bl) | base.F64_lt(bk, bl)
t:
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_s(y)
	aE = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aE
	aF = 4658921037956644864
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aF
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aG
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aE
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c1
	Fn1790(m, a+2064, a+416, a+400, a+384, 378559351)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c3
	Fn1540(m, a+2064, a+368)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(b, uint32(a)+1976))
	if ed != 0 {
		goto u
	}
	eD = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	if base.I32_trunc_sat_f64_u(eD) != 0 {
		goto u
	}
	eE = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.F64_eq(eE, float64(0)) != 0 {
		goto B
	}
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aH
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c5
	aI = 4658921037956644864
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aH
	Fn1787(m, a+1488, a+112, a+96, 378559351)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if 1 < uint64(aJ+-1) {
		goto ad
	}
	bm = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		goto j
	}
b:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dp
	goto f
G:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ct
	am = 4659149736375222272
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = an
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = an
	Fn1787(m, a+2064, a+736, a+720, 344506837)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ap
	aq = 4659149736375222272
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ar
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ao
	Fn1790(m, a+2064, a+704, a+688, a+672, 344506837)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = cz
	as = 4659114552003133440
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = at
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cB
	Fn1787(m, a+2064, a+656, a+640, 1217607948)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = s
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cC
	if 1 < uint64(s+-1) {
		goto ae
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	bh = float64(0)
	w = base.F64_gt(bg, bh) | base.F64_lt(bg, bh)
v:
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_s(w)
	au = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = au
	av = 4659114552003133440
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aw
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = au
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cH
	Fn1790(m, a+2064, a+608, a+592, a+576, 1217607948)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto h
o:
	if base.F64_lt(i, float64(0)) != 0 {
		goto af
	}
	a9 = 2147483647
ag:
	if base.F64_ne(i, i) != 0 {
		goto ah
	}
	ba = a9
ai:
	bb = ba
	goto H
af:
	a9 = -2147483648
	goto ag
ah:
	ba = 0
	goto ai
p:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aj
	}
	bc = 2147483647
ak:
	if base.F64_ne(j, j) != 0 {
		goto al
	}
	bd = bc
am:
	be = bd
	goto I
aj:
	bc = -2147483648
	goto ak
al:
	bd = 0
	goto am
ae:
	if base.B2i32(s == 0) != 0 {
		w = 0
		goto v
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cE
	d4 = Fn3700(m, a+624)
	b = m.M
	w = d4
	goto v
ab:
	if base.B2i32(t == 0) != 0 {
		x = 0
		goto s
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cO
	d7 = Fn3700(m, a+528)
	b = m.M
	x = d7
	goto s
ac:
	if base.B2i32(u == 0) != 0 {
		y = 0
		goto t
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cY
	ea = Fn3700(m, a+432)
	b = m.M
	y = ea
	goto t
u:
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aK
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c9
	aL = 4658921037956644864
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aK
	Fn1787(m, a+1456, a+352, a+336, 378559351)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if 1 < uint64(aM+-1) {
		goto an
	}
	bo = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto e
	}
	goto b
j:
	Fn3714(m, 42, 63600)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if aJ == 0 {
		goto j
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c7
	ef = Fn3700(m, a+80)
	b = m.M
	if ef != 0 {
		goto b
	}
	goto j
e:
	aN = 4658921037956644864
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aN
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aO
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aO
	Fn1787(m, a+2064, a+304, a+288, 378559351)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aQ
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aR
	aS = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aP
	ek = Fn3824(m, a+272, a+256)
	b = m.M
	if ek == 0 {
		goto A
	}
	aT = 4659114552003133440
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aU
	de = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aU
	Fn1787(m, a+2064, a+240, a+224, 1217607948)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dh
	aV = 4659114552003133440
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aV
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aW
	di = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dj
	Fn1787(m, a+1376, a+208, a+192, 1217607948)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	n = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = n
	aX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = n
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dl
	en = Fn3824(m, a+176, a+160)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = n
	aY = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = n
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dn
	eo = Fn3824(m, a+144, a+128)
	b = m.M
	if en == 0 {
		goto b
	}
	if eo == 0 {
		goto b
	}
	if a8 == 0 {
		goto z
	}
	goto b
an:
	if aM == 0 {
		goto e
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = db
	ei = Fn3700(m, a+320)
	b = m.M
	if ei != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn1900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, aO, aP int64
	var do, dp, dq, dr, aQ, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, aR, dG, dH, aS, d, aT, dI, dJ, dK, dL, aU, aV, dM int64
	var dN, aW, dO, dP, aX, dQ, dR, dS, dT, dU, aY, dV, dW, dX, aZ, dY int64
	var dZ, d0, d1, d2, d3, d4, aa, d5, d6, r, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, a0, a1, a2, a3, el, em, en, eo int64
	var a4, a5, ep, eq, a6, er, es, a7, et, eu, ev, ew, ex, a8, ey, ez int64
	var ab, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, ac, eM, ad int64
	var eN, eO, eP, eQ, a9, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, e3, ba, e4, e5, e6, e7, e8, e9, fa, fb, fc, bb, fd, fe, ff int64
	var bc, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, ae, fs, ft int64
	var fu, fv int64
	var fw, b, i, fx, fy, bd, fz, fA, fB, be, bf, bg, fC, fD, fE, fF int32
	var bh, c, j, F, fG, af, s, bi, bj, bk, bl, G, bm, fH, fI, bn int32
	var bo, t, ag, fJ, bp, fK, bq, br, fL, bs, H, fM, ah, ai, I, bt int32
	var bu, fN, J, aj, K, fO, bv, u, bw, bx, fP, by, bz, fQ, bA, ak int32
	var fR, fS, bB, al, bC, bD, v, bE, fT, fU, am, an, ao, fV, bF, fW int32
	var k, fX, bG, fY, fZ, f0, L, ap, f1, f2, bH, bI, bJ, bK, bL, N int32
	var f3, aq, ar, f4, bM, bN, f5, O, bO, f6, bP, bQ, f7, bR, bS, as int32
	var bT, f8, f9, ga, bU, gb, bV, gc, gd, ge, bW, gf, gg, bX, gh, gi int32
	var l, bY, bZ, at, n, P, gj, au, w, b0, Q, b1, gk, gl, b2, b3 int32
	var x, av, gm, b4, gn, b5, b6, gp, b7, R, gq, aw, ax, S, b8, b9 int32
	var gr, T, ay, U, gs, ca, y, cb, cc, gt, cd, ce, gu, cf, az, gv int32
	var gw, cg, aA, ch, ci, z, cj, gx, gy, aB, aC, aD, gz, ck, gA, o int32
	var gB, cl, gC, gD, gE, aE, V, gF, gG, cm, cn, co, cp, cq, W, gH int32
	var aF, aG, gI, cr, cs, gJ, X, ct, gK, cu, cv, gL, cw, cx, aH, cy int32
	var gM, gN, gO, cz, gP, cA, gQ, gR, cB, cC, Y, gS, cD, aI, cE, gT int32
	var A, cF, cG, cH, gU, gV, cI, cJ, gW, gX, aJ, B, gY, cK, aK, cL int32
	var gZ, cM, cN, cO, g0, g1, cP, cQ, g2, cR, g3, g4, g5, g6, g7, g8 int32
	var g9, C, g, cS, cT, ha, cU, cV, cW, hb, cX, cY, hc, cZ, c0, hd int32
	var he, hf, c1, hg, hh, aL, hi, hj, hk, aM, hl, hm, c2, hn, ho, hp int32
	var hq, e, hr, c3, f, hs, D, p, ht, hu, hv, c4, c5, hw, c6, aN float64
	var hx, E, q, hy, c7, hz, hA, hB, hC, c8, c9, hD, Z, hE, da float64
	h = 0
	fw = m.G0
	b = fw - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 33 {
		goto O
	}
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di
	Fn1780(m, b+944, b+48, b+32, b+16, b)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dk
b:
	m.G0 = b + 960
	return
O:
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dm
	if i != 9 {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, _consts[5]))
	hq = *(*float64)(unsafe.Add(a, uint32(l1)))
	bd = fy + base.I32_trunc_sat_f64_u(hq)
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+20)))
	if fz != 0 {
		goto e
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn&4294967167 != 67 {
		goto e
	}
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aO
	aP = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aP
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aO
	fA = Fn3807(m, b+832, b+816)
	a = m.M
	if fA == 0 {
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fB != 1 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(e, base.F64_trunc(e)) != 0 {
		goto e
	}
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(e, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto P
	}
	if base.F64_lt(base.F64_div(float64(1), e), float64(0)) != 0 {
		goto e
	}
P:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto m
	}
	bg = base.I32_trunc_sat_f64_s(e)
Q:
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bg
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dr
	goto b
a:
	return
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(aQ) == 7 {
		aS = aQ
		goto n
	}
	if 11 < uint32(i+-80) {
		goto R
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dx
	Fn1808(m, l0, b+752, b+736, b+720)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto b
m:
	if base.F64_lt(e, float64(0)) != 0 {
		goto S
	}
	be = 2147483647
T:
	if base.F64_ne(e, e) != 0 {
		goto U
	}
	bf = be
V:
	bg = bf
	goto Q
S:
	be = -2147483648
	goto T
U:
	bf = 0
	goto V
n:
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	bh = base.I32_trunc_sat_f64_u(c3)
	if bh == 0 {
		goto W
	}
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	j = c + bh
	F = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if F != 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = c3
	fG = *(*int32)(unsafe.Add(a, uint32(j)))
	af = fG * 20
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = af + s
	if base.I32_wrap_i64(d) != 5 {
		goto Y
	}
	if af < 1 {
		goto d
	}
	bj = base.I32_trunc_sat_f64_u(f)
	bk = 2147483647
	if uint32(bj) < uint32(bk) {
		goto Z
	}
	bl = bk
aa:
	G = s
ab:
	bm = c + G
	fH = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if fH != bl {
		goto ac
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bm+18))))
	if fI&255 == 5 {
		k = G
		goto h
	}
ac:
	bn = G + 20
	if bn < bi {
		G = bn
		goto ab
	}
d:
	if i != 7 {
		goto ad
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aX
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dQ
	bT = base.I32_wrap_i64(aX)
	if bT == 7 {
		goto o
	}
	if bT != 33 {
		goto ae
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dS
	Fn1779(m, b+928, b+512)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
p:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dX
af:
	r = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d7
	if r == 0 {
		goto g
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if r != 7 {
		goto ag
	}
	if base.I32_trunc_sat_f64_u(c5) == 0 {
		goto g
	}
ag:
	bX = base.I32_wrap_i64(r)
	if bX == 7 {
		a0 = r
		c6 = c5
		goto q
	}
	if bX != 33 {
		goto ah
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ef
	Fn1780(m, b+944, b+480, b+464, b+448, b+432)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eh
	goto b
R:
	if i != 36 {
		goto r
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dB
	Fn1826(m, b+848, b+800, b+784)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if fE != 0 {
		goto ai
	}
	hr = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(hr) == 0 {
		goto r
	}
ai:
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dD
	goto b
r:
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dF
	Fn1777(m, b+896, b+768)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(aR) == 7 {
		aS = aR
		goto n
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dH
	goto b
s:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fr
	hE = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = base.I32_trunc_sat_f64_u(hE)
	cS = c + g
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	da = *(*float64)(unsafe.Add(a, uint32(l3)))
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+6)))
	if ha != 0 {
		goto aj
	}
	cU = c + cT + C*20
	*(*uint8)(unsafe.Add(a, uint32(cU)+17)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(cU)+8)) = da
ak:
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto f
	}
	if g == 0 {
		goto f
	}
	hb = 0
	cX = *(*int32)(unsafe.Add(a, _consts[61]))
	if cX == hb {
		goto f
	}
	cY = int32(uint32(g) >> 4)
	if uint32(g) < uint32(cX) {
		goto al
	}
	hc = *(*int32)(unsafe.Add(a, _consts[62]))
	cZ = int32(uint32(g) >> 5)
	c0 = hc + cZ&134217472 + cZ&224
	fs = *(*int64)(unsafe.Add(a, uint32(c0)))
	ft = *(*int64)(unsafe.Add(a, uint32(c0)+16))
	if fs&(int64(1)<<(uint(base.I64_extend_i32_u(cY))%64))&(ft^-1) == 0 {
		goto am
	}
al:
	hd = *(*int32)(unsafe.Add(a, _consts[63]))
	he = 1
	*(*uint8)(unsafe.Add(a, uint32(hd+int32(uint32(g)>>9)))) = uint8(he)
am:
	hf = *(*int32)(unsafe.Add(a, _consts[34]))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(hf+cY))))
	if c1 == 7 {
		goto f
	}
	if c1 == 246 {
		goto f
	}
	hg = 7
	hh = *(*int32)(unsafe.Add(a, _consts[64]))
	aL = int32(uint32(g) >> 13)
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(hh+aL))))
	switch hi + -1 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
f:
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fv
	goto b
g:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bb
	fd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fd
	cR = base.I32_wrap_i64(bb)
	if cR == 7 {
		goto t
	}
	if cR != 33 {
		goto ap
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ff
	Fn1827(m, b+944, b+128)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(bc+-1) {
		goto aq
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	c9 = float64(0)
	Z = base.F64_convert_i32_u(base.F64_gt(c8, c9) | base.F64_lt(c8, c9) ^ 1)
k:
	if base.F64_eq(Z, float64(0)) != 0 {
		goto u
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fl
	goto b
v:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e1
	gY = *(*int32)(unsafe.Add(a, _consts[65]))
	hB = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cK = c + base.I32_trunc_sat_f64_u(hB)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(cK)+6)))
	if aK != 0 {
		goto ar
	}
	cL = cK + 12
as:
	gZ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if aK != 0 {
		goto at
	}
	cM = 20
au:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c+gZ+B*cM+16))))
	if cN&1 == 0 {
		goto av
	}
	hC = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cO = c + base.I32_trunc_sat_f64_u(hC)
	g0 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+6)))
	if g1 != 0 {
		goto aw
	}
	cP = B*20 + 8
ax:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+cP+g0)+4))
	if cQ != 0 {
		goto ay
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e3
	goto b
l:
	B = aJ + -1
	goto v
W:
	Fn3714(m, 42, 6376)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eO
	gS = *(*int32)(unsafe.Add(a, _consts[65]))
	hz = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cD = c + base.I32_trunc_sat_f64_u(hz)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(cD)+6)))
	if aI != 0 {
		goto az
	}
	cE = cD + 12
aA:
	gT = *(*int32)(unsafe.Add(a, uint32(cE)))
	A = Y + -1
	if aI != 0 {
		goto aB
	}
	cF = 20
aC:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c+gT+A*cF+16))))
	if cG&1 == 0 {
		goto aD
	}
	hA = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cH = c + base.I32_trunc_sat_f64_u(hA)
	gU = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(cH)+6)))
	if gV != 0 {
		goto aE
	}
	cI = A*20 + 8
aF:
	cJ = *(*int32)(unsafe.Add(a, uint32(c+cI+gU)+4))
	if cJ != 0 {
		goto aG
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eQ
	goto b
aH:
	Y = ap + 1
	goto j
w:
	if as != 0 {
		Y = as
		goto j
	}
	goto d
x:
	if base.F64_lt(p, float64(0)) != 0 {
		goto aI
	}
	bR = 2147483647
aJ:
	if base.F64_ne(p, p) != 0 {
		goto aK
	}
	bS = bR
aL:
	as = bS
	goto w
X:
	if base.I32_wrap_i64(d) != 5 {
		goto aM
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bG == 0 {
		goto d
	}
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[65]))
	f0 = *(*int32)(unsafe.Add(a, uint32(c+fZ+F*24)+8))
	L = f0 + c + 17
	ap = fY
aN:
	f1 = *(*int32)(unsafe.Add(a, uint32(L+-5)))
	if f1 != base.I32_trunc_sat_f64_u(f) {
		goto aO
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if f2&255 == 5 {
		goto aH
	}
aO:
	bH = ap + 1
	if bG != bH {
		L = L + 12
		ap = bH
		goto aN
	}
	goto d
h:
	if k == 0 {
		goto d
	}
	fX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-fX), float64(20)), float64(1))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto x
	}
	as = base.I32_trunc_sat_f64_s(p)
	goto w
Y:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bo&8 != 0 {
		goto aP
	}
	if af < 1 {
		goto d
	}
	t = s
aQ:
	ag = c + t
	fJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if fJ != l4 {
		goto aR
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if bp == base.I32_trunc_sat_f64_u(f) {
		k = t
		goto h
	}
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(ag+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aT
	dI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dJ
	fK = Fn3807(m, b+624, b+608)
	a = m.M
	if fK != 0 {
		k = t
		goto h
	}
aR:
	bq = t + 20
	if bq < bi {
		t = bq
		goto aQ
	}
	goto d
Z:
	bl = bj
	goto aa
aP:
	if bo&32 == 0 {
		goto aS
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dL
	br = b + 944
	fL = 0
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	hs = *(*float64)(unsafe.Add(a, uint32(b+672)))
	H = bs + base.I32_trunc_sat_f64_u(hs)
	fM = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ah = bs + fM
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+19)))
	I = ai & 31
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	bu = int32(1) << (uint(ai) % 32)
	if bu < 16 {
		J = fL
		goto y
	}
	if 15 < uint32(I) {
		goto aT
	}
	D = base.F64_convert_i32_u(int32(5) << (uint(I) % 32))
aU:
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto z
	}
	J = base.I32_trunc_sat_f64_s(D)
y:
	aj = int32(int64(ah) + int64(int32(20)<<(uint(ai)%32)))
	if J == 0 {
		goto aV
	}
	base.MemoryFill(m, aj, int32(0), J)
aV:
	if bt < 1 {
		goto aW
	}
	K = 0
aX:
	fO = *(*int32)(unsafe.Add(a, uint32(ah+K*20)))
	bv = fO
aY:
	u = bv & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if bu < 32769 {
		goto aZ
	}
	bw = 2
	bx = aj + int32(uint32(u)>>(uint(bw)%32))*20 + u<<(uint(bw)%32)&12
	fP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if fP != 0 {
		goto A
	}
	by = K + 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	ak = by
a0:
	if ak != bt {
		K = ak
		goto aX
	}
aW:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(br))) = aU
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = aU
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	fS = fR & 223
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(fS)
aS:
	bB = c + s
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+19)))
	bC = int32(int64(bB) + int64(int32(20)<<(uint(al)%32)))
	bD = l4
a1:
	v = bD & int32(int64(int32(2)<<(uint(al)%32))+int64(int32(-1)))
	if int32(1)<<(uint(al)%32) < 32769 {
		goto a2
	}
	bE = 2
	fT = *(*int32)(unsafe.Add(a, uint32(bC+int32(uint32(v)>>(uint(bE)%32))*20+v<<(uint(bE)%32)&12)))
	am = fT
a3:
	if am == 0 {
		goto d
	}
	an = s + -20 + am*20
	ao = c + an
	fV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if fV != l4 {
		goto a4
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bF == base.I32_trunc_sat_f64_u(f) {
		k = an
		goto h
	}
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(bF)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aV
	dM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dN
	fW = Fn3807(m, b+656, b+640)
	a = m.M
	if fW != 0 {
		k = an
		goto h
	}
a4:
	bD = v + 1
	goto a1
z:
	fN = Fn3703(m, D)
	a = m.M
	J = fN
	goto y
aT:
	D = base.F64_convert_i32_s(int32(10) << (uint(I) % 32))
	goto aU
a5:
	bA = K + 1
	*(*uint16)(unsafe.Add(a, uint32(bz))) = uint16(bA)
	ak = bA
	goto a0
A:
	bv = u + 1
	goto aY
aZ:
	bz = aj + u>>3*20 + u<<1&14
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if fQ == 0 {
		goto a5
	}
	goto A
a2:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(bC+v>>3*20+v<<1&14))))
	am = fU
	goto a3
aM:
	if F == 1 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, _consts[65]))
	bJ = F * 24
	bK = bI + bJ
	bL = c + bK
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bL)+6)))
	if 11 < uint32(N) {
		goto a6
	}
	if N == 0 {
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	aq = c + f3 + 8
	ar = 0
a7:
	f4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if f4 == l4 {
		goto a8
	}
	bM = ar + 1
	if N != bM {
		aq = aq + 12
		ar = bM
		goto a7
	}
	goto d
B:
	f6 = *(*int32)(unsafe.Add(a, uint32(c+bO+bJ)+8))
	bP = c + f6 + O*12
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ == base.I32_trunc_sat_f64_u(f) {
		Y = O
		goto j
	}
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(bP+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(bQ)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aW
	dO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dP
	f7 = Fn3807(m, b+704, b+688)
	a = m.M
	if f7 == 0 {
		goto d
	}
	Y = O
	goto j
a8:
	O = ar + 1
	bO = bI
	goto B
a6:
	bN = Fn2060(m, bK, N, l4)
	a = m.M
	if bN == 0 {
		goto d
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[65]))
	O = bN
	bO = f5
	goto B
aI:
	bR = -2147483648
	goto aJ
aK:
	bS = 0
	goto aL
ad:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aZ
	dY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dY
	bV = base.I32_wrap_i64(aZ)
	if bV == 7 {
		goto C
	}
	if bV != 33 {
		goto a9
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d0
	Fn1779(m, b+928, b+544)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	hu = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aa = d1
	c4 = hu
ba:
	if base.I32_wrap_i64(aa) == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = c4
bb:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d6
	goto af
o:
	ht = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bU = c + base.I32_trunc_sat_f64_u(ht)
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(bU)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dV
	gb = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_s(gb)
	goto p
ae:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dU
	Fn1777(m, b+944, b+496)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if ga == 7 {
		goto o
	}
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aY
	goto p
D:
	Fn1890(m, b+944, i)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto bb
C:
	hv = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bW = c + base.I32_trunc_sat_f64_u(hv)
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+5)))
	gf = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	aa = d4
	c4 = base.F64_convert_i32_s(gf)
	goto ba
a9:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d3
	Fn1777(m, b+944, b+528)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if ge != 7 {
		goto D
	}
	goto C
q:
	l = base.I32_trunc_sat_f64_u(f)
	bY = 2147483647
	if uint32(l) < uint32(bY) {
		goto bc
	}
	bZ = bY
bd:
	a1 = d & 4294967295
	a2 = a0
	aN = c6
be:
	at = base.I32_trunc_sat_f64_u(aN)
	if at == 0 {
		goto c
	}
	n = c + at
	P = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if P != 0 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aN
	gj = *(*int32)(unsafe.Add(a, uint32(n)))
	au = gj * 20
	w = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b0 = au + w
	if a1 != 5 {
		goto bg
	}
	if au < 1 {
		goto c
	}
	Q = w
bh:
	b1 = c + Q
	gk = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	if gk != bZ {
		goto bi
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(b1+18))))
	if gl&255 == 5 {
		o = Q
		goto i
	}
bi:
	b2 = Q + 20
	if b2 < b0 {
		Q = b2
		goto bh
	}
c:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a7
	et = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = et
	cy = base.I32_wrap_i64(a7)
	if cy == 7 {
		goto E
	}
	if cy != 33 {
		goto bj
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ev
	Fn1779(m, b+928, b+240)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
F:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ez
	ab = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ab
	cA = base.I32_wrap_i64(ab)
	if cA == 7 {
		ad = ab
		goto G
	}
	if cA != 33 {
		goto bk
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eH
	Fn1780(m, b+944, b+208, b+192, b+176, b+160)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eJ
	goto b
ah:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ej
	Fn1777(m, b+880, b+416)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+888))
	hw = *(*float64)(unsafe.Add(a, uint32(b)+880))
	a0 = ek
	c6 = hw
	goto q
bc:
	bZ = l
	goto bd
H:
	if aH != 0 {
		aJ = aH
		goto l
	}
	goto c
I:
	if base.F64_lt(q, float64(0)) != 0 {
		goto bl
	}
	cw = 2147483647
bm:
	if base.F64_ne(q, q) != 0 {
		goto bn
	}
	cx = cw
bo:
	aH = cx
	goto H
bf:
	if a1 != 5 {
		goto bp
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if cl == 0 {
		goto c
	}
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[65]))
	gE = *(*int32)(unsafe.Add(a, uint32(c+gD+P*24)+8))
	aE = gC
	V = c + 17 + gE
bq:
	gF = *(*int32)(unsafe.Add(a, uint32(V+-5)))
	if gF != l {
		goto br
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if gG&255 == 5 {
		B = aE
		goto v
	}
br:
	cm = aE + 1
	if cl != cm {
		aE = cm
		V = V + 12
		goto bq
	}
	goto c
i:
	if o == 0 {
		goto c
	}
	gB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(o-gB), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto I
	}
	aH = base.I32_trunc_sat_f64_s(q)
	goto H
bg:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if b3&8 != 0 {
		goto bs
	}
	if au < 1 {
		goto c
	}
	x = w
bt:
	av = c + x
	gm = *(*int32)(unsafe.Add(a, uint32(av)))
	if gm != l4 {
		goto bu
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if b4 == l {
		o = x
		goto i
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(av+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(b4)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a3
	el = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = em
	gn = Fn3807(m, b+320, b+304)
	a = m.M
	if gn != 0 {
		o = x
		goto i
	}
bu:
	b5 = x + 20
	if b5 < b0 {
		x = b5
		goto bt
	}
	goto c
bs:
	if b3&32 == 0 {
		goto bv
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eo
	b6 = b + 944
	gp = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	hx = *(*float64)(unsafe.Add(a, uint32(b+368)))
	R = b7 + base.I32_trunc_sat_f64_u(hx)
	gq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	aw = b7 + gq
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+19)))
	S = ax & 31
	b8 = *(*int32)(unsafe.Add(a, uint32(R)))
	b9 = int32(1) << (uint(ax) % 32)
	if b9 < 16 {
		T = gp
		goto J
	}
	if 15 < uint32(S) {
		goto bw
	}
	E = base.F64_convert_i32_u(int32(5) << (uint(S) % 32))
bx:
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto K
	}
	T = base.I32_trunc_sat_f64_s(E)
J:
	ay = int32(int64(aw) + int64(int32(20)<<(uint(ax)%32)))
	if T == 0 {
		goto by
	}
	base.MemoryFill(m, ay, int32(0), T)
by:
	if b8 < 1 {
		goto bz
	}
	U = 0
bA:
	gs = *(*int32)(unsafe.Add(a, uint32(aw+U*20)))
	ca = gs
bB:
	y = ca & int32(int64(int32(2)<<(uint(S)%32))+int64(int32(-1)))
	if b9 < 32769 {
		goto bC
	}
	cb = 2
	cc = ay + int32(uint32(y)>>(uint(cb)%32))*20 + y<<(uint(cb)%32)&12
	gt = *(*int32)(unsafe.Add(a, uint32(cc)))
	if gt != 0 {
		goto L
	}
	cd = U + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	az = cd
bD:
	if az != b8 {
		U = az
		goto bA
	}
bz:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b6))) = a4
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = a4
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	gw = gv & 223
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(gw)
bv:
	cg = c + w
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+19)))
	ch = int32(int64(cg) + int64(int32(20)<<(uint(aA)%32)))
	ci = l4
bE:
	z = ci & int32(int64(int32(2)<<(uint(aA)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aA)%32) < 32769 {
		goto bF
	}
	cj = 2
	gx = *(*int32)(unsafe.Add(a, uint32(ch+int32(uint32(z)>>(uint(cj)%32))*20+z<<(uint(cj)%32)&12)))
	aB = gx
bG:
	if aB == 0 {
		goto c
	}
	aC = w + -20 + aB*20
	aD = c + aC
	gz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if gz != l4 {
		goto bH
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if ck == l {
		o = aC
		goto i
	}
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(ck)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a5
	ep = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eq
	gA = Fn3807(m, b+352, b+336)
	a = m.M
	if gA != 0 {
		o = aC
		goto i
	}
bH:
	ci = z + 1
	goto bE
K:
	gr = Fn3703(m, E)
	a = m.M
	T = gr
	goto J
bw:
	E = base.F64_convert_i32_s(int32(10) << (uint(S) % 32))
	goto bx
bI:
	cf = U + 1
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(cf)
	az = cf
	goto bD
L:
	ca = y + 1
	goto bB
bC:
	ce = ay + y>>3*20 + y<<1&14
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if gu == 0 {
		goto bI
	}
	goto L
bF:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(ch+z>>3*20+z<<1&14))))
	aB = gy
	goto bG
bp:
	if P == 1 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, _consts[65]))
	co = P * 24
	cp = cn + co
	cq = c + cp
	W = int32(*(*uint16)(unsafe.Add(a, uint32(cq)+6)))
	if 11 < uint32(W) {
		goto bJ
	}
	if W == 0 {
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	aF = 0
	aG = c + gH + 8
bK:
	gI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if gI == l4 {
		goto bL
	}
	cr = aF + 1
	if W != cr {
		aF = cr
		aG = aG + 12
		goto bK
	}
	goto c
M:
	gK = *(*int32)(unsafe.Add(a, uint32(c+ct+co)+8))
	cu = c + gK + X*12
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv == l {
		aJ = X
		goto l
	}
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(cu+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(cv)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a6
	er = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = es
	gL = Fn3807(m, b+400, b+384)
	a = m.M
	if gL == 0 {
		goto c
	}
	aJ = X
	goto l
bL:
	X = aF + 1
	ct = cn
	goto M
bJ:
	cs = Fn2060(m, cp, W, l4)
	a = m.M
	if cs == 0 {
		goto c
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[65]))
	X = cs
	ct = gJ
	goto M
bl:
	cw = -2147483648
	goto bm
bn:
	cx = 0
	goto bo
E:
	hy = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cz = c + base.I32_trunc_sat_f64_u(hy)
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(cz)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ey
	gP = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_s(gP)
	goto F
bj:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ex
	Fn1777(m, b+944, b+224)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if gO == 7 {
		goto E
	}
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a8
	goto F
G:
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	cB = base.I32_trunc_sat_f64_u(c7)
	if cB == at {
		goto g
	}
	cC = 0
	if base.B2i32(ad == 7)&base.B2i32(cB == cC) == cC {
		a2 = ad
		aN = c7
		goto be
	}
	goto g
bk:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eL
	Fn1777(m, b+944, b+144)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ac
	eM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eM
	if ac == 0 {
		goto g
	}
	ad = ac
	goto G
aD:
	if cG&8 != 0 {
		C = A
		goto s
	}
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eZ
	goto b
az:
	cE = c + gS + aI*24 + 8
	goto aA
aB:
	cF = 12
	goto aC
aE:
	cI = A<<3 + A&-8 + 8
	goto aF
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(cJ)
	a9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	eR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eV
	Fn2474(m, b+944, b+592, b+576, b+560)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eX
	goto b
av:
	if cN&8 != 0 {
		goto g
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fc
	goto b
ar:
	cL = c + gY + aK*24 + 8
	goto as
at:
	cM = 12
	goto au
aw:
	cP = B<<3 + B&-8 + 8
	goto ax
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(cQ)
	ba = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e8
	Fn2474(m, b+944, b+288, b+272, b+256)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fa
	goto b
u:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fp
	g8 = Fn1542(m, b+80, b+64, l4, 14)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	C = g8
	goto s
t:
	hD = *(*float64)(unsafe.Add(a, uint32(b)+928))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hD))+4)))
	Z = base.F64_convert_i32_u(g7 & 1)
	goto k
ap:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fj
	Fn1777(m, b+928, b+96)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if g6 != 7 {
		goto u
	}
	goto t
aq:
	if base.B2i32(bc == 0) != 0 {
		Z = base.F64_convert_i32_u(int32(1))
		goto k
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fh
	g4 = Fn3700(m, b+112)
	a = m.M
	Z = base.F64_convert_i32_u(base.B2i32(g4 == 0))
	goto k
aj:
	cV = c + cT
	cW = C << 3
	*(*float64)(unsafe.Add(a, uint32(cV+cW+C&-8+8))) = da
	*(*uint8)(unsafe.Add(a, uint32(cV+C+cW&-64))) = uint8(ae)
	goto ak
N:
	hp = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(hp+int32(uint32(g)>>4)))) = uint8(hg)
	goto f
ao:
	if g&8191 != 0 {
		goto f
	}
	goto N
an:
	hj = 0
	hk = *(*int32)(unsafe.Add(a, _consts[66]))
	aM = hk + aL*12
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+2)))
	if hl&8 == hj {
		c2 = aL
		goto bM
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	c2 = hm
bM:
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	ho = base.I32_rem_u_s(g-c2<<13, hn)
	if ho == 0 {
		goto N
	}
	goto f
	goto f
}
func Fn2261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bp, b, bq, br, bs, bt, ag, ah, N, C, bu, bv, bw, bx, x, by int32
	var ai, D, aj, bz, e, y, ak, d, g, bA, z, bB, bC, bD, bE, al int32
	var k, bF, bG, bH, am, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, an, l, bW, bX, bY, ao, bZ, b0, b1, b2, ap, aq, O int32
	var E, b3, b4, b5, b6, A, b7, ar, F, as, b8, b9, ca, cb, at, n int32
	var cc, cd, ce, au, cf, cg, ch, ci, cj, ck, cl, av, o, cm, cn, co int32
	var aw, cp, cq, cr, cs, ct, cu, cv, cw, cx, ax, cy, ay, p, cz, cA int32
	var cB, az, cC, cD, aA, aB, P, cE, cF, cG, aC, cH, cI, cJ, aD, cK int32
	var Q, cL, aE, aF, R, G, cM, cN, cO, cP, w, aG, cQ, H, cR, cS int32
	var cT, cU, cV, cW int32
	var f, aH, aI, cX, cY, aJ, aK, cZ, c0, c1, c2, c3, S, c4, c5, c6 int64
	var c7, c8, q, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, aL, aM, dp, aN, dq, dr, ds, dt, du, T, dv, dw, dx int64
	var dy, U, dz, dA, dB, dC, dD, r, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, aO, aP, dW, aQ, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, s, ed int64
	var V, aR, ee, ef, W, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int64
	var er, es, et, eu, ev, ew, ex, aS, ey, ez, t, eA, X, aT, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, Y, eP, aU, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, aV, u, eY, Z, aW, eZ, e0, I, e1 int64
	var e2, e3, e4, aX, e5, aY, v, e6, aa, aZ, e7, a0, a1, e8, e9, a2 int64
	var a3, fa, fb, fc, J, fd, fe, ff, fg, fh, fi, a4, a5, fj, fk, fl int64
	var fm, fn, a6, fo, fp, fq, fr, fs, ft, fu, fv int64
	var a7, fw, K, h, fx, ab, fy, fz, a8, a9, ba, i, fA, ac, fB, bb float64
	var c, fC, fD, bc, fE, ad, fF, bd, be, fG, bf, fH, ae, fI, bg, bh float64
	var j, B, bi, fJ, bj, fK, af, fL, fM, bk, fN, L, bl, bm, bn, bo float64
	var fO float64
	_, _, _, _ = bA, bP, bQ, bR
	bp = m.G0
	b = bp - 5504
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bq-(b+1360)) < 131073 {
		goto q
	}
	Fn1437(m, b+1360)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
q:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aH
	aI = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aI
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aI
	Fn2480(m, b+1328, b+1024, b+1008)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aJ
	aK = 4690121054784323584
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aJ
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c0
	Fn2250(m, b+1344, b+992, b+976)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[31]))))
	N = ag * 12
	C = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	bu = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	if uint32(bu) <= uint32(C) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32]))) = C + ah
	bv = *(*int32)(unsafe.Add(a, _consts[34]))
	bw = 72
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(C)>>4)))) = uint8(bw)
	x = C
R:
	by = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	D = ai + x
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 4
	aj = x + 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	base.MemoryFill(m, ai+aj, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	a7 = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(l0))) = a7
	bz = 0
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	y = x + e
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	ak = base.I32_trunc_sat_f64_u(fw)
	d = e + ak
	K = base.F64_convert_i32_u(ak)
	g = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	bA = base.B2i32(g != 72)
	z = g & -129
	h = float64(0)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = h
	if g != 72 {
		goto T
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = base.F64_convert_i32_u(bB)
	S = 1
U:
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = ab
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if c4 != 1 {
		goto r
	}
	if S != 1 {
		goto r
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_lt(fy, ab) == 0 {
		goto b
	}
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = h
	if g != 72 {
		goto W
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto s
	}
	k = base.I32_trunc_sat_f64_u(h)
X:
	if 2147483646 < uint32(k) {
		goto t
	}
	if base.F64_ne(h, base.F64_convert_i32_u(k)) != 0 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bF) <= uint32(k) {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bG) <= uint32(k) {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+bH+k<<3)))
	if q == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(q) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = q
j:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aM
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dp
	if base.I32_wrap_i64(aM) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = K
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aN
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dq
	Fn2167(m, b+1280, b+816, k)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
Z:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ds
k:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bM != 72 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bN = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fz))))
	a8 = base.F64_convert_i32_u(bN)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = a8
	ba = a8
ab:
	if base.F64_eq(ba, float64(2)) != 0 {
		goto b
	}
u:
	h = base.F64_add(h, float64(1))
	goto S
a:
	return
Q:
	bx = Fn3716(m, ah, 72)
	a = m.M
	x = bx
	goto R
ac:
	bP = base.B2i32(g != 72)
	bQ = base.B2i32(33030144 <= uint32(b+3456))
	bR = base.B2i32(z != 67)
	i = h
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = i
	if g != 72 {
		goto ad
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = base.F64_convert_i32_u(bS)
	U = 1
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = ac
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if dz != 1 {
		goto w
	}
	if U != 1 {
		goto w
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_lt(fB, ac) != 0 {
		goto x
	}
af:
	m.G0 = b + 5504
	return
T:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c2
	Fn2475(m, b+3456, b+960)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	fx = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	ab = fx
	S = c3
	goto U
b:
	goto ac
r:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c8
	bD = Fn3820(m, b+944, b+928)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != -1 {
		goto b
	}
	goto V
i:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aL
	goto j
W:
	if z != 67 {
		goto ag
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dg
	Fn1689(m, b+3456, b+880, b+864)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = di
	goto k
s:
	if base.F64_gt(h, float64(0)) != 0 {
		goto ah
	}
	al = 0
ai:
	k = al
	goto X
ah:
	al = -1
	goto ai
t:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dc
	Fn2481(m, b+1296, b+848, b+832)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto k
Y:
	if q&4398046511104 != 0 {
		am = b + 3456
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto j
ag:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dm
	Fn2481(m, b+3456, b+912, b+896)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = do
	goto k
aj:
	if base.I32_wrap_i64(T) != 1 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(a9) == 2 {
		goto b
	}
	goto u
aa:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = du
	Fn2475(m, b+3456, b+800)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = T
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dv
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if T != 1 {
		goto aj
	}
	ba = a9
	goto ab
ad:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dx
	Fn2475(m, b+3456, b+784)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	fA = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	ac = fA
	U = dy
	goto ae
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = i
	if g != 72 {
		goto ak
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto y
	}
	l = base.I32_trunc_sat_f64_u(i)
al:
	if 2147483646 < uint32(l) {
		goto z
	}
	if base.F64_ne(i, base.F64_convert_i32_u(l)) != 0 {
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bW) <= uint32(l) {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bX) <= uint32(l) {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+bY+l<<3)))
	if r == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(r) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = r
m:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aP
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dW
	if base.I32_wrap_i64(aP) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = K
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dX
	Fn2167(m, b+3456, b+640, l)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dZ
an:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d1
n:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d3
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[31]))))
	O = ap * 12
	E = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32])))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[33])))
	if uint32(b3) <= uint32(E) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32]))) = E + aq
	b4 = *(*int32)(unsafe.Add(a, _consts[34]))
	b5 = 72
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(E)>>4)))) = uint8(b5)
	A = E
ap:
	b7 = 0
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	F = ar + A
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	as = A + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	base.MemoryFill(m, ar+as, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+A))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(A)
	bb = i
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	c = base.F64_add(bb, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = c
	if g != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(b8)
as:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if d8 != 1 {
		goto at
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_lt(c, fC) == 0 {
		goto c
	}
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = c
	if g != 72 {
		goto av
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto A
	}
	n = base.I32_trunc_sat_f64_u(c)
aw:
	if 2147483646 < uint32(n) {
		goto B
	}
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cc) <= uint32(n) {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(cd) <= uint32(n) {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+ce+n<<3)))
	if s == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(s) {
		goto ax
	}
	ad = base.F64_reinterpret_i64(s)
	W = 1
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = ad
o:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if cj != 72 {
		goto ay
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	ck = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fF))))
	be = base.F64_convert_i32_u(ck)
az:
	if base.F64_eq(be, float64(2)) != 0 {
		goto c
	}
D:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = c
	if g != 72 {
		goto aA
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto E
	}
	o = base.I32_trunc_sat_f64_u(c)
aB:
	if 2147483646 < uint32(o) {
		goto F
	}
	if base.F64_ne(c, base.F64_convert_i32_u(o)) != 0 {
		goto F
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cm) <= uint32(o) {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(cn) <= uint32(o) {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+co+o<<3)))
	if t == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(t) {
		goto aC
	}
	ae = base.F64_reinterpret_i64(t)
	Y = 1
G:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = ae
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1256)))
	if 33030144 <= uint32(b+3456) {
		goto H
	}
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ct-(b+3456)) < 131073 {
		goto H
	}
	Fn1437(m, b+3456)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
H:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aU
	if eP != 72 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 1
	cv = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fI))))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(cv)
aE:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eX
	Fn2476(m, b+3424, b+320, b+304, b+288)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bb = c
	goto aq
w:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dD
	bU = Fn3820(m, b+768, b+752)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != -1 {
		goto af
	}
	goto x
l:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aO
	goto m
ak:
	if z != 67 {
		goto aF
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dN
	Fn1689(m, b+3456, b+704, b+688)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dP
	goto n
y:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aG
	}
	an = 0
aH:
	l = an
	goto al
aG:
	an = -1
	goto aH
z:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dH
	Fn2481(m, b+3456, b+672, b+656)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dJ
	goto n
am:
	if r&4398046511104 != 0 {
		ao = b + 3456
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto m
aF:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dT
	Fn2481(m, b+3456, b+736, b+720)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dV
	goto n
ao:
	b6 = Fn3716(m, aq, 72)
	a = m.M
	A = b6
	goto ap
aI:
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bh = float64(0)
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	ax = base.I32_wrap_i64(aV)
	j = bh
	B = bh
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	bi = base.F64_convert_i32_u(cy)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bi
	if base.F64_lt(j, bi) == 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = j
	if base.F64_gt(j, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto I
	}
	p = base.I32_trunc_sat_f64_u(j)
aL:
	if 2147483646 < uint32(p) {
		goto J
	}
	if base.F64_ne(j, base.F64_convert_i32_u(p)) != 0 {
		goto J
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(cz) <= uint32(p) {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(cA) <= uint32(p) {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	u = *(*int64)(unsafe.Add(a, uint32(e+cB+p<<3)))
	if u == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(u) {
		goto aM
	}
	I = 1
	af = base.F64_reinterpret_i64(u)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = af
	aY = I
aN:
	aA = base.I32_wrap_i64(aY)
	if aA != 72 {
		goto aO
	}
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aB = base.I32_trunc_sat_f64_u(fL)
	P = e + aB
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if cE == 0 {
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if cF == 0 {
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	v = *(*int64)(unsafe.Add(a, uint32(e+cG)))
	if v == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(v) {
		goto aP
	}
	bl = base.F64_reinterpret_i64(v)
aQ:
	Q = base.B2i32(aV != 1) | base.F64_ne(bl, bg)
L:
	if Q != 0 {
		goto aR
	}
	bm = float64(1)
aS:
	bn = bm
aT:
	j = base.F64_add(j, float64(1))
	B = bn
	goto aJ
ar:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d5
	Fn2475(m, b+3456, b+624)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d7
	goto as
c:
	goto aI
at:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ec
	ca = Fn3820(m, b+608, b+592)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != -1 {
		goto c
	}
	goto au
av:
	if z != 67 {
		goto aU
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = en
	Fn1689(m, b+3456, b+544, b+528)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ep
	goto o
A:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aV
	}
	at = 0
aW:
	n = at
	goto aw
aV:
	at = -1
	goto aW
B:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ej
	Fn2481(m, b+1232, b+512, b+496)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto o
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = K
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ee
	Fn2167(m, b+3456, b+480, n)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	fE = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	ad = fE
	W = ef
	goto C
ax:
	if s&4398046511104 == 0 {
		goto aX
	}
	au = b + 3456
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	fD = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	bc = fD
	V = ed
aY:
	if base.I32_wrap_i64(V) != 0 {
		ad = bc
		W = V
		goto C
	}
	goto d
aX:
	bc = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	V = int64(uint64(s)>>43) & 255
	goto aY
aU:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = et
	Fn2481(m, b+3456, b+576, b+560)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ev
	goto o
aZ:
	if base.I32_wrap_i64(aS) != 1 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(bd) == 2 {
		goto c
	}
	goto D
ay:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ex
	Fn2475(m, b+3456, b+464)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if aS != 1 {
		goto aZ
	}
	be = bd
	goto az
h:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	fH = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	ae = fH
	Y = eO
	goto G
aA:
	if z != 67 {
		goto a0
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eJ
	Fn1689(m, b+3456, b+416, b+400)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto h
E:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a1
	}
	av = 0
a2:
	o = av
	goto aB
a1:
	av = -1
	goto a2
F:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eF
	Fn2481(m, b+3456, b+384, b+368)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto h
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = K
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eB
	Fn2167(m, b+3456, b+352, o)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto h
aC:
	if t&4398046511104 == 0 {
		goto a3
	}
	aw = b + 3456
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	fG = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	bf = fG
	X = eA
a4:
	if base.I32_wrap_i64(X) != 0 {
		ae = bf
		Y = X
		goto G
	}
	goto e
a3:
	bf = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	X = int64(uint64(t)>>43) & 255
	goto a4
a0:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eN
	Fn2481(m, b+3456, b+448, b+432)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto h
aD:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eR
	Fn2475(m, b+3440, b+336)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto aE
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = j
	bo = float64(0)
	if base.F64_gt(B, bo)|base.F64_lt(B, bo) != 0 {
		i = c
		goto v
	}
	cL = 2
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[31]))))
	R = aE * 12
	G = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32])))
	cM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[33])))
	if uint32(cM) <= uint32(G) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32]))) = G + aF
	cN = *(*int32)(unsafe.Add(a, _consts[34]))
	cO = 72
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(G)>>4)))) = uint8(cO)
	w = G
a6:
	aG = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	H = cQ + w
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = aG
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fi
	Fn3788(m, w, 0, b+272)
	a = m.M
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a4
	a5 = 4690121054784323584
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fk
	Fn2279(m, b+1056, b+256, b+240)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fm
	Fn3791(m, w, 1, b+224)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(w)
	fO = *(*float64)(unsafe.Add(a, uint32(l0)))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if 33030144 <= uint32(b+3456) {
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cS-(b+3456)) < 131073 {
		goto M
	}
	Fn1437(m, b+3456)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
M:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = a6
	if fn != 72 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 1
	cU = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fO))))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(cU)
N:
	fq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fv
	Fn2476(m, b+3424, b+192, b+176, b+160)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	i = c
	goto v
I:
	if base.F64_gt(j, float64(0)) != 0 {
		goto a8
	}
	ay = 0
a9:
	p = ay
	goto aL
a8:
	ay = -1
	goto a9
J:
	e1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e4
	Fn2481(m, b+3456, b+144, b+128)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aX
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e5
	aY = aX
	goto aN
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = a7
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eZ
	Fn2167(m, b+3456, b+112, p)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	fK = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	I = e0
	af = fK
	goto K
aM:
	if u&4398046511104 == 0 {
		goto ba
	}
	az = b + 3456
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	Z = eY
	bj = fJ
bb:
	if base.I32_wrap_i64(Z) != 0 {
		I = Z
		af = bj
		goto K
	}
	goto f
ba:
	Z = int64(uint64(u)>>43) & 255
	bj = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto bb
bc:
	aD = base.I32_wrap_i64(J)
	if aD&-129 != 67 {
		goto O
	}
	if ax&-129 != 67 {
		goto O
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fg
	cK = Fn3807(m, b+16, b)
	a = m.M
	Q = base.B2i32(cK == 0)
	goto L
P:
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = J
	if J != 1 {
		goto bc
	}
	bl = L
	goto aQ
p:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	fN = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	J = fc
	L = fN
	goto P
aO:
	if aA&-129 != 67 {
		goto bd
	}
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a0
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a1
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	Fn1689(m, b+3456, b+64, b+48)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto p
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(aB)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e7
	Fn2167(m, b+3456, b+32, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto p
aP:
	if v&4398046511104 == 0 {
		goto be
	}
	aC = b + 3456
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	fM = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	aa = e6
	bk = fM
bf:
	if base.I32_wrap_i64(aa) != 0 {
		J = aa
		L = bk
		goto P
	}
	goto g
be:
	aa = int64(uint64(v)>>43) & 255
	bk = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto bf
bd:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a2
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a3
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	Fn2481(m, b+3456, b+96, b+80)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto p
O:
	if aD != ax {
		bn = B
		goto aT
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(L) != base.I32_trunc_sat_f64_u(bg))
	goto L
aR:
	bm = B
	goto aS
a5:
	cP = Fn3716(m, aF, 72)
	a = m.M
	w = cP
	goto a6
a7:
	fo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fp
	Fn2475(m, b+3440, b+208)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto N
	goto N
}
func Fn2328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var aQ, a, aR, aS, aT, aU, aV, aW, E, aX, l, d, F, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, G, e, a8, H, a9, ba, bb, bc, I int32
	var J, K, z, o, bd, be, bf, n, p, L, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, N, bD, bE, bF, bG, bH, bI, bJ, bK, A, B, C, bL int32
	var c, O, P, Q, bM, bN, bO, bP, q, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, f, R, b6, b7, b8, b9, ca int64
	var cb, cc, i, S, T, U, V, cd, ce, cf, cg, ch, ci, cj, j, W int64
	var X, Y, Z, ck, cl, cm, cn, co, aa, ab, r, cp, cq, cr, cs, ct int64
	var cu, ac, ad, cv, cw, cx, cy, cz, ae, s, af, g, cA, cB, cC, cD int64
	var h, ag, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, ah, ai, t int64
	var aj, u, cP, cQ, cR, ak, al, cS, cT, cU, cV, cW, cX, am, an, ao int64
	var ap, aq, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, de, df, dg, ar, as, v, dh, di, at, au, dj, dk, dl, dm int64
	var dn, do, dp, dq, av, dr, ds, dt, aw, ax, du, dv, dw, dx, dy, dz int64
	var dA, dB, ay, az, aA, dC, dD, dE, dF, dG, dH, dI, aB, aC, dJ, dK int64
	var dL, dM, aD, aE, w, aF, x, dN, dO, dP, aG, aH, aI, D, dQ, dR int64
	var dS, aJ, y, aK, k, aL, dT, dU, aM, aN, dV, dW, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, eh, ei, ej, ek, el, aO, aP, em float64
	aQ = m.G0
	a = aQ - 6272
	m.G0 = a
	if 33030144 <= uint32(a+2112) {
		goto b
	}
	aR = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aR-(a+2112)) < 131073 {
		goto b
	}
	Fn1437(m, a+2112)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	O = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	if O != c {
		goto c
	}
	ef = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ef) != 0 {
		goto c
	}
	P = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = Q
	bM = *(*int64)(unsafe.Add(b, _consts[68]))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bM
	bN = *(*int64)(unsafe.Add(b, _consts[69]))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	bP = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bO
	Fn1787(m, a+2048, a+1456, a+1440, 132808088)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = q
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bT
	Fn2474(m, a+2080, a+1424, a+1408, a+1392)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = bZ
	Fn2258(m, a+2032, a+1376)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = b1
	Fn2283(m, a+4224, a+1360)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(l5))) = b3
	E = 9
	Fn1521(m, a+4224, E)
	b = m.M
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = b5
	aX = 0
	l = *(*int32)(unsafe.Add(b, _consts[5]))
	eg = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	d = l + base.I32_trunc_sat_f64_u(eg)
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = -4394735869718445117
	*(*uint8)(unsafe.Add(b, uint32(d)+88)) = uint8(aX)
	f = 0
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+56)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+64)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+96)) = f
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(E)
	F = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[72])))
	if F != 0 {
		goto i
	}
	aY = Fn3794(m, 457568)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_u(aY)
	R = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = R
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = b8
	Fn2030(m, a+4224, a+1344, 1702520, a+1328)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = cc
	a0 = Fn3794(m, 457656)
	b = m.M
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = i
	S = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = S
	T = 4691601547191123968
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = T
	U = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = i
	V = 4691601134874263552
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = V
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_u(a0)
	cd = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	ce = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = S
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = i
	Fn2251(m, a+2000, a+1312, a+1296, a+1280, a+1264, a+1248)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cj
	Fn1569(m, a+4224, a+1232, 457392, a+1216, 1702592, 1)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if 33030144 <= uint32(a+4224) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(a3-(a+4224)) < 131073 {
		goto d
	}
	Fn1437(m, a+4224)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
d:
	a5 = Fn3794(m, 457744)
	b = m.M
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = j
	W = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = W
	X = 4691606632432402432
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = X
	Y = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = j
	Z = 4691607319627169792
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = Z
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = base.F64_convert_i32_u(a5)
	ck = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	cl = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = W
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = j
	Fn2251(m, a+1824, a+1200, a+1184, a+1168, a+1152, a+1136)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = co
	aa = 4690653905606934528
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ab
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = r
	cp = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = r
	Fn2287(m, a+2064, a+1120, a+1104, a+1088)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	G = 4
	Fn1521(m, a+4224, G)
	b = m.M
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cs
	eh = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	e = l + base.I32_trunc_sat_f64_u(eh)
	ei = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	*(*float64)(unsafe.Add(b, uint32(e)+24)) = ei
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(ct)
	ej = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	*(*float64)(unsafe.Add(b, uint32(e)+32)) = ej
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(e)+40)) = ac
	a8 = 0
	*(*uint16)(unsafe.Add(b, uint32(e)+18)) = uint16(a8)
	*(*uint8)(unsafe.Add(b, uint32(e)+17)) = uint8(cu)
	*(*int64)(unsafe.Add(b, uint32(e)+48)) = ac
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(G)
	H = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[81])))
	if H != 0 {
		goto k
	}
	a9 = Fn3794(m, 457776)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(a9)
	ad = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ad
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cx
	Fn2030(m, a+4224, a+1072, 1702664, a+1056)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
l:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cz
	ae = 4690660502676701184
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ae
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = s
	af = 4690648820365656064
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = s
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = g
	cA = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	cB = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = g
	Fn2251(m, a+1968, a+1040, a+1024, a+1008, a+992, a+976)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(b, uint32(a)+1976))
	if bc != 0 {
		goto m
	}
	ek = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	if base.I32_trunc_sat_f64_u(ek) == 0 {
		goto n
	}
m:
	I = int32(*(*uint8)(unsafe.Add(b, _consts[30])))
	J = 72
	K = int32(*(*uint16)(unsafe.Add(b, uint32(I<<1)+uint32(_consts[31]))))
	z = I * 12
	o = *(*int32)(unsafe.Add(b, uint32(z)+uint32(_consts[32])))
	bd = *(*int32)(unsafe.Add(b, uint32(z)+uint32(_consts[33])))
	if uint32(bd) <= uint32(o) {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(z)+uint32(_consts[32]))) = o + K
	be = *(*int32)(unsafe.Add(b, _consts[34]))
	*(*uint8)(unsafe.Add(b, uint32(be+int32(uint32(o)>>4)))) = uint8(J)
	n = o
p:
	p = l + n
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = n + 16
	L = 0
	*(*int32)(unsafe.Add(b, uint32(p))) = L
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cD
	Fn3788(m, n, L, a+960)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(p))) = 1
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(n)
	ag = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = h
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ag
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cG
	Fn1667(m, a+4224, a+944, a+928, a+912, a+896)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = cI
n:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cM
	Fn1569(m, a+4224, a+880, 402120, a+864, 1702736, 1)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cO
	bi = Fn3794(m, 457824)
	b = m.M
	ah = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ah
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_u(bi)
	ai = 4690659265726119936
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ai
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = t
	aj = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = t
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = u
	cP = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ah
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = u
	Fn2251(m, a+4224, a+848, a+832, a+816, a+800, a+784)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = al
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ak
	Fn1569(m, a+4224, a+768, 402112, a+752, 1702808, 1)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = cX
	bl = Fn3794(m, 457952)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_u(bl)
	am = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = an
	ao = 4692279670987554816
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ao
	ap = 4690147992819204096
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = am
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ao
	Fn2262(m, a+1952, a+736, a+720, a+704, a+688, a+672)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c6
	Fn3826(m, a+2064, a+656, 401648, 1718800)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = da
	Fn1569(m, a+4224, a+640, 401648, a+624, 1703024, 1)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dc
	dd = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dd
	de = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dg
	Fn3826(m, a+4224, a+608, 457376, 1718872)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = as
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = as
	Fn2474(m, a+4224, a+592, a+576, a+560)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = at
	Fn3826(m, a+1936, a+544, 370984, 1718944)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dm
	Fn1569(m, a+4224, a+528, 457376, a+512, 1703096, 1)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dq
	Fn3826(m, a+4224, a+496, 402088, 1719016)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = av
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dr
	if base.I32_wrap_i64(av) != 7 {
		goto e
	}
	el = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.I32_trunc_sat_f64_u(el) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = 4663679724281659392
q:
	du = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dx
	Fn1569(m, a+4224, a+464, 402232, a+448, 1703168, 1)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dB
	Fn3826(m, a+4224, a+432, 402120, 1719160)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ay
	bx = Fn3806(m, a+416, 560, 4)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_s(bx)
	aA = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aA
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dE
	Fn1569(m, a+4224, a+400, 402616, a+384, 1703240, 1)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dI
	Fn3826(m, a+4224, a+368, 402112, 1719232)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aC
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aB
	Fn1569(m, a+4224, a+352, 402544, a+336, 1703312, 1)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dM
	bB = Fn3794(m, 458184)
	b = m.M
	aD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aD
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(bB)
	aE = 4691604021092286464
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aE
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = w
	aF = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = w
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = x
	dN = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aD
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = x
	Fn2251(m, a+4224, a+320, a+304, a+288, a+272, a+256)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	N = base.I32_wrap_i64(aG) | base.I32_trunc_sat_f64_u(aO)
	if N != 0 {
		goto r
	}
	aP = float64(371072)
s:
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = aP
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aI
	if N != 0 {
		goto t
	}
	D = 195
u:
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = D
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dQ
	Fn1569(m, a+4224, a+240, 457536, a+224, 1703384, 1)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dS
	aJ = 4691601822069030912
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aJ
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = y
	aK = 4690648820365656064
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = y
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = k
	aL = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = k
	dT = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aL
	Fn2251(m, a+4224, a+208, a+192, a+176, a+160, a+144)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aN
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aM
	Fn1569(m, a+4224, a+128, 457408, a+112, 1703456, 1)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4691615978281238528
	if 33030144 <= uint32(a+4224) {
		goto f
	}
	bG = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bG-(a+4224)) < 131073 {
		goto f
	}
	Fn1437(m, a+4224)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
f:
	bI = *(*int32)(unsafe.Add(b, uint32(a)+2024))
	if bI == 0 {
		goto v
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d0
	Fn1569(m, a+4208, a+96, 401632, a+80, 1712744, 1)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d1
	d2 = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d6
	Fn2236(m, a+4208, a+64, a+48, a+32)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if O == 0 {
		goto w
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ea
	A = a + 16
	B = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if B < 6 {
		goto g
	}
	if B&2147483519 == 67 {
		goto g
	}
	em = *(*float64)(unsafe.Add(b, uint32(A)))
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(em) != 0) != 0 {
		C = A
		goto x
	}
g:
	C = a
x:
	eb = *(*int64)(unsafe.Add(b, uint32(C)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(C)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ec
y:
	m.G0 = a + 6272
	return
a:
	return
c:
	bU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = bV
	goto h
i:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(F)
	goto j
k:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(H)
	goto l
o:
	bf = Fn3716(m, K, J)
	b = m.M
	n = bf
	goto p
e:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dt
	Fn3826(m, a+4224, a+480, 402088, 1719088)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aw
	goto q
r:
	aP = aO
	goto s
t:
	D = aG
	goto u
v:
	Fn3714(m, 42, 363744)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ee
	goto y
}
func Fn2371(m *base.Module) {
	a := m.M
	var cn, b, q, r, o, j, co, cp, cq, cr, k, cs, s, ct, t, cu int32
	var cv, cw, cx, u, c, v, cy, w, cz, cA, x, y, cB, z, A, B int32
	var cC, C, D, E, cD, F, p, h, cE, cF, cG, cH, cI, G, H, cJ int32
	var I, cK, J, K, cL, L, cM, N, O, cN, P, cO, Q, R, cP, S int32
	var cQ, T, U, cR, V, cS, W, X, cT, Y, cU, Z, aa, cV, ab, cW int32
	var ac, ad, cX, ae, cY, af, ag, cZ, ah, c0, ai, aj, c1, ak, c2, al int32
	var am, c3, an, c4, ao, ap, c5, aq, c6, ar, as, c7, at, c8, au, av int32
	var c9, aw, da, ax, ay, db, az, dc, aA, aB, dd, aC, de, aD, aE, df int32
	var aF, dg, aG, aH, dh, aI, di, aJ, aK, dj, aL, dk, dl, dm, aM, aN int32
	var dn, aO, do, dp, aP, aQ, dq, aR, aS, aT, dr, aU, aV, l, ds, dt int32
	var du, dv, dw, dx, dy, aW, aX, i, dz, dA, dB, dC int32
	var aY, aZ, d, dD, dE, a0, a1, e, dF, dG, a2, a3, f, dH, dI, a4 int64
	var dJ, dK, dL, a5, a6, a7, a8, a9, dM, dN, dO, ba, bb, bc, dP, dQ int64
	var dR, bd, be, bf, dS, dT, dU, bg, bh, bi, dV, dW, dX, bj, bk, bl int64
	var dY, dZ, d0, bm, bn, bo, d1, d2, d3, bp, bq, br, d4, d5, d6, bs int64
	var bt, bu, d7, d8, d9, bv, bw, bx, ea, eb, ec, by, bz, bA, ed, ee int64
	var ef, bB, bC, bD, eg, eh, ei, bE, bF, bG, ej, ek, el, bH, bI, bJ int64
	var em, en, eo, bK, bL, bM, ep, eq, er, bN, bO, bP, es, et, eu, bQ int64
	var bR, bS, ev, ew, ex, bT, bU, bV, ey, ez, eA, bW, bX, bY, eB, eC int64
	var eD, bZ, b0, b1, eE, eF, eG, b2, b3, b4, eH, eI, eJ, eK, eL, eM int64
	var eN, b5, b6, b7, b8, b9, ca, cb, eO, eP, eQ, eR, eS, cc, eT, eU int64
	var eV, eW, eX, eY, eZ, cd, ce, e0, e1, e2, e3, e4, e5, e6, e7, cf int64
	var cg, e8, e9, fa, n, ch, ci, fb, fc, fd, fe, ff, fg, g, cj, ck int64
	var fh, fi int64
	var cl, fj, cm, fk, fl float64
	_, _, _ = dp, dx, dy
	cn = m.G0
	b = cn - 2512
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[31]))))
	o = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	co = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	if uint32(co) <= uint32(j) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32]))) = j + r
	cp = *(*int32)(unsafe.Add(a, _consts[34]))
	cq = 37
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(j)>>4)))) = uint8(cq)
	k = j
c:
	cs = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cs+k))) = 0
	s = 0
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	t = ct + k + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(s)
	cu = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cu+k)+4)) = 1
	aY = 4690521002138927104
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aZ
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	Fn2337(m, b+2496, b+1472, b+1456, b+1440)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, _consts[87])) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, _consts[88])) = dE
	a0 = 4690523338601136128
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e
	Fn2337(m, b+2496, b+1424, b+1408, b+1392)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, _consts[89])) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, _consts[90])) = dG
	a2 = 4690526912013926400
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a3
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f
	Fn2337(m, b+2496, b+1376, b+1360, b+1344)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, _consts[91])) = dH
	u = 0
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, _consts[92])) = dI
	c = *(*int32)(unsafe.Add(a, _consts[93]))
	v = Fn3694(m, u, 6)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[5]))
	w = v + cy
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w))) = c + 75
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(v)
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a4
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dJ
	Fn2338(m, b+2480, b+1328)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, _consts[94])) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, _consts[95])) = dL
	a5 = 4692272111845113856
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = a5
	a6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a6
	a7 = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a8
	Fn1787(m, b+2480, b+1312, b+1296, 132808088)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	x = 0
	y = Fn3694(m, x, 6)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, _consts[5]))
	z = y + cB
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z))) = c + 77
	A = 0
	B = Fn3694(m, A, 6)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, _consts[5]))
	C = B + cC
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C))) = c + 78
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 6
	cl = base.F64_convert_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = cl
	D = 0
	E = Fn3694(m, D, 6)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
	F = E + cD
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F))) = c + 79
	Fn1521(m, b+2448, 22)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	fj = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	h = p + base.I32_trunc_sat_f64_u(fj)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = cl
	cE = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cE)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = base.F64_convert_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(E)
	cF = 1542
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(cF)
	cG = 3
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cG)
	cH = Fn3794(m, 402992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(cH)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a9
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dO
	Fn2030(m, b+2256, b+1280, 1718648, b+1264)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	G = 0
	H = Fn3694(m, G, 6)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, _consts[5]))
	I = H + cJ
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I))) = c + 80
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(H)
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ba
	bb = 4690667649502281728
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bb
	bc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bc
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dR
	Fn1885(m, b+2256, b+1248, b+1232, b+1216)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	J = 0
	K = Fn3694(m, J, 6)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, _consts[5]))
	L = K + cL
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L))) = c + 81
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(K)
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bd
	be = 4690653630729027584
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = be
	bf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bf
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dU
	Fn1885(m, b+2256, b+1200, b+1184, b+1168)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	N = 0
	O = Fn3694(m, N, 6)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, _consts[5]))
	P = O + cN
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P))) = c + 82
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(O)
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bg
	bh = 4690659265726119936
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bh
	bi = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bi
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dX
	Fn1885(m, b+2256, b+1152, b+1136, b+1120)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Q = 0
	R = Fn3694(m, Q, 6)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, _consts[5]))
	S = R + cP
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S))) = c + 83
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(R)
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bj
	bk = 4690653905606934528
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bk
	bl = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bl
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d0
	Fn1885(m, b+2256, b+1104, b+1088, b+1072)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	T = 0
	U = Fn3694(m, T, 6)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, _consts[5]))
	V = U + cR
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V))) = c + 84
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(U)
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bm
	bn = 4690654180484841472
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bn
	bo = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bo
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d3
	Fn1885(m, b+2256, b+1056, b+1040, b+1024)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	W = 0
	X = Fn3694(m, W, 6)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = X + cT
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Y))) = c + 85
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(X)
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bp
	bq = 4690657616458678272
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bq
	br = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = br
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d6
	Fn1885(m, b+2256, b+1008, b+992, b+976)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Z = 0
	aa = Fn3694(m, Z, 6)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = aa + cV
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab))) = c + 86
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(aa)
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bs
	bt = 4690660502676701184
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bt
	bu = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bu
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d9
	Fn1885(m, b+2256, b+960, b+944, b+928)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ac = 0
	ad = Fn3694(m, ac, 6)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = ad + cX
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae))) = c + 87
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(ad)
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bv
	bw = 4690660777554608128
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bw
	bx = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bx
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ec
	Fn1885(m, b+2256, b+912, b+896, b+880)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	af = 0
	ag = Fn3694(m, af, 6)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = ag + cZ
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah))) = c + 88
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(ag)
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = by
	bz = 4690650194755190784
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bz
	bA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bA
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ef
	Fn1885(m, b+2256, b+864, b+848, b+832)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ai = 0
	aj = Fn3694(m, ai, 6)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = aj + c1
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak))) = c + 89
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(aj)
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bB
	bC = 4690118855761068032
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bC
	bD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bD
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ei
	Fn1885(m, b+2256, b+816, b+800, b+784)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	al = 0
	am = Fn3694(m, al, 6)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, _consts[5]))
	an = am + c3
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an))) = c + 90
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(am)
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bE
	bF = 4690117481371533312
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bF
	bG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bG
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = el
	Fn1885(m, b+2256, b+768, b+752, b+736)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	ao = 0
	ap = Fn3694(m, ao, 6)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = ap + c5
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq))) = c + 91
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(ap)
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bH
	bI = 4690121192223277056
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bI
	bJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bJ
	em = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eo
	Fn1885(m, b+2256, b+720, b+704, b+688)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ar = 0
	as = Fn3694(m, ar, 6)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	at = as + c7
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at))) = c + 92
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(as)
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bK
	bL = 4690667924380188672
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bL
	bM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bM
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = er
	Fn1886(m, b+2256, b+672, b+656, b+640)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	au = 0
	av = Fn3694(m, au, 6)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = av + c9
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(aw))) = c + 93
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(av)
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bN
	bO = 4690668199258095616
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bO
	bP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bP
	es = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eu
	Fn1886(m, b+2256, b+624, b+608, b+592)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ax = 0
	ay = Fn3694(m, ax, 6)
	a = m.M
	db = *(*int32)(unsafe.Add(a, _consts[5]))
	az = ay + db
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az))) = c + 94
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(ay)
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bQ
	bR = 4690668611574956032
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bR
	bS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bS
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ex
	Fn1886(m, b+2256, b+576, b+560, b+544)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aA = 0
	aB = Fn3694(m, aA, 6)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, _consts[5]))
	aC = aB + dd
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC))) = c + 95
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(aB)
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bT
	bU = 4690669023891816448
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bU
	bV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bV
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eA
	Fn1886(m, b+2256, b+528, b+512, b+496)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aD = 0
	aE = Fn3694(m, aD, 6)
	a = m.M
	df = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = aE + df
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF))) = c + 96
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(aE)
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bW
	bX = 4690669573647630336
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bX
	bY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bY
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eD
	Fn1886(m, b+2256, b+480, b+464, b+448)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aG = 0
	aH = Fn3694(m, aG, 6)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = aH + dh
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI))) = c + 97
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(aH)
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bZ
	b0 = 4690669848525537280
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b0
	b1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b1
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eG
	Fn1886(m, b+2256, b+432, b+416, b+400)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	aJ = 0
	aK = Fn3694(m, aJ, 6)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = aK + dj
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL))) = c + 98
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(aK)
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b2
	b3 = 4690671085476118528
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b3
	b4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eJ
	Fn1886(m, b+2256, b+384, b+368, b+352)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eN
	Fn2341(m, b+2256, b+336, b+320)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	b5 = 4692272111845113856
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = b5
	b6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b6
	b7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b7
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b8
	b9 = 4690676720473210880
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b9
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	Fn2343(m, b+2256, b+304, b+288, b+272)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aM = 0
	aN = Fn3694(m, aM, 6)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = aN + dn
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO))) = c + 100
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(aN)
	cb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cb
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eO
	Fn2338(m, b+2256, b+256)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = 8
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, _consts[96])) = eP
	aP = 0
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, _consts[97])) = eQ
	eR = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = eR
	eS = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eS
	aQ = Fn3694(m, aP, 6)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = aQ + dq
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR))) = c + 103
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 6
	cm = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = cm
	aS = 0
	aT = Fn3694(m, aS, 6)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, _consts[5]))
	aU = aT + dr
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU))) = c + 104
	aV = 2
	Fn1521(m, b+2464, aV)
	a = m.M
	fk = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	l = p + base.I32_trunc_sat_f64_u(fk)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = cm
	ds = 1542
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ds)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aV)
	dt = Fn3794(m, 416536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(dt)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eV
	Fn2030(m, b+2256, b+240, 1718648, b+224)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eZ
	Fn2341(m, b+2256, b+208, b+192)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	cd = 4690900196211556352
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ce
	e0 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e0
	e1 = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e1
	Fn2342(m, b+2256, b+176, b+160)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = 0
	e2 = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = e2
	dy = 8
	e3 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = e3
	e4 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e4
	e5 = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = e5
	aW = b + 2256
	aX = 4
	Fn1521(m, aW, aX)
	a = m.M
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e7
	fl = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	i = p + base.I32_trunc_sat_f64_u(fl)
	cf = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cf
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4692272111845113856
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = cf
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 33686022
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aX)
	dz = Fn3794(m, 416592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(dz)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fa
	Fn2030(m, aW, b+144, 1718648, b+128)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = n
	ch = 4690900333650509824
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ch
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fg
	Fn3653(m, b+2256, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = g
	cj = 4690901433162137600
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(b))) = cj
	Fn2107(m, b+2256, b+32, b+16, b)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, _consts[102])) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, _consts[103])) = fi
	m.G0 = b + 2512
	return
b:
	cr = Fn3716(m, r, 37)
	a = m.M
	k = cr
	goto c
a:
	return
}
func Fn2497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, u, aj, ak, al, am, an, ao, ap, aq, v, w, ar int32
	var as, at, au, av, aw, ax, x, y, ay, az, aA, aB, aC, aD, aE, aF int32
	var z, A, aG, aH, aI, aJ, aK, aL, aM, B, C, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, D, E, aX, aY, aZ, a0, a1, a2, a3, F, G int32
	var a4, a5, a6, a7, a8, a9, H, ba, bb, bc, bd, I, J, be, bf, bg int32
	var bh, bi, bj, bk, K, L, bl, bm, bn, l, bo, bp, bq, n, br, bs int32
	var bt, o, bu, bv, bw, p, bx, by, bz, q, bA, bB, bC, r, bD, bE int32
	var bF, s, bG, bH, bI, t, bJ, bK, N, bL, bM, bN, bO, bP, bQ int32
	var c, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, O, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, d, cb, cc, cd, ce, cf, cg, ch, ci, P int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, e, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, Q, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var f, cN, cO, cP, cQ, cR, cS, cT, cU, R, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, g, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, dj, dk, S, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var h, dv, dw, dx, dy, dz, dA, dB, dC, T, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, i, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, j, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, k, ep, eq, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int64
	var eY int64
	var U, V, eZ, W, X, e0, Y, Z, e1, aa, ab, e2, ac, ad, e3, ae float64
	var af, e4, e5, e6, e7, e8 float64
	_, _, _, _, _, _, _, _ = bp, bs, bv, by, bB, bE, bH, bK
	ag = m.G0
	b = ag - 3952
	m.G0 = b
	if 33030144 <= uint32(b+1856) {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+1856)) < 131073 {
		goto i
	}
	Fn1437(m, b+1856)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch u + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2, 3, 6, 7, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 67, 68, 69, 70:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	case 11:
		goto E
	case 27:
		goto F
	case 29:
		goto G
	case 30:
		goto H
	case 31:
		goto I
	case 33:
		goto J
	case 34:
		goto K
	case 39:
		goto L
	case 66:
		goto M
	case 71:
		goto N
	default:
	}
	if u == 195 {
		goto O
	}
y:
	eh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ei
	Fn3826(m, b+1792, b+128, 2904, 1725568)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	if bi == 6 {
		goto P
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	Fn2473(m, b+1744, b+112, b+96, b+80)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
j:
	et = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
b:
	m.G0 = b + 3952
	return
a:
	return
k:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eY
	goto b
c:
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eW
	Fn1792(m, b+1840, b+208)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto k
l:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eU
	goto b
d:
	eR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eS
	Fn1766(m, b+1840, b+400)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto l
m:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eQ
	goto b
e:
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eO
	Fn2084(m, b+1808, b+608)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto m
n:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eM
	goto b
f:
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eK
	Fn2141(m, b+1840, b+800)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto n
o:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eI
	goto b
g:
	eF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eG
	Fn1949(m, b+1840, b+1056)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto o
p:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eE
	goto b
h:
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eC
	Fn1877(m, b+1840, b+1264, b+1248)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto p
O:
	ev = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ew
	N = b + 1648
	ex = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ey
	goto b
Q:
	bI = m.G0
	t = bI - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(t))) = 33561850
	bJ = *(*int32)(unsafe.Add(a, _consts[104]))
	bK = Fn3688(m, bJ, 33561868, t)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bF = m.G0
	s = bF - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(s))) = 33561850
	bG = *(*int32)(unsafe.Add(a, _consts[104]))
	bH = Fn3688(m, bG, 33561868, s)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bC = m.G0
	r = bC - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(r))) = 33561850
	bD = *(*int32)(unsafe.Add(a, _consts[104]))
	bE = Fn3688(m, bD, 33561868, r)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bz = m.G0
	q = bz - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(q))) = 33561850
	bA = *(*int32)(unsafe.Add(a, _consts[104]))
	bB = Fn3688(m, bA, 33561868, q)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bw = m.G0
	p = bw - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(p))) = 33561850
	bx = *(*int32)(unsafe.Add(a, _consts[104]))
	by = Fn3688(m, bx, 33561868, p)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bt = m.G0
	o = bt - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(o))) = 33561850
	bu = *(*int32)(unsafe.Add(a, _consts[104]))
	bv = Fn3688(m, bu, 33561868, o)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bq = m.G0
	n = bq - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(n))) = 33561850
	br = *(*int32)(unsafe.Add(a, _consts[104]))
	bs = Fn3688(m, br, 33561868, n)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bn = m.G0
	l = bn - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(l))) = 33561850
	bo = *(*int32)(unsafe.Add(a, _consts[104]))
	bp = Fn3688(m, bo, 33561868, l)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a9 = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	e6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(e6))+12))
	if ba == a9 {
		goto Y
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d0
	Fn3826(m, b+1824, b+1632, 2904, 1723048)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if bc == 6 {
		goto Z
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d6
	Fn2473(m, b+1744, b+1616, b+1600, b+1584)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
aa:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ec
ab:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eg
	goto b
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a7 != 36 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 67
	e5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e5))
ad:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dY
	goto b
L:
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dU
	Fn1536(m, l0, b+1456)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
K:
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dC
	Fn1937(m, b+1664, b+1440)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(T+-1) {
		goto ae
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto q
	}
	goto h
J:
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dk
	Fn1937(m, b+1680, b+1232)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(S+-1) {
		goto af
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto r
	}
	goto g
I:
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = di
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4676925540861476864
	goto b
H:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dg
	Fn2019(m, l0, b+1024)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
G:
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = de
	Fn2089(m, l0, b+1008)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
F:
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dc
	Fn2237(m, l0, b+992)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
E:
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cU
	Fn1937(m, b+1696, b+976)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(R+-1) {
		goto ag
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto s
	}
	goto f
D:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cC
	Fn1937(m, b+1712, b+784)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(Q+-1) {
		goto ah
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto t
	}
	goto e
C:
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cA
	Fn1679(m, l0, b+592)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
B:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ci
	Fn1937(m, b+1728, b+576)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(P+-1) {
		goto ai
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto u
	}
	goto d
A:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b0
	Fn1937(m, b+1760, b+384)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(O+-1) {
		goto aj
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto v
	}
	goto c
z:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	Fn1767(m, l0, b+192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
x:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bW
	Fn1949(m, l0, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
w:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	Fn1877(m, l0, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
v:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b4
	Fn3826(m, b+1824, b+352, 2904, 1722688)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if ao == 6 {
		goto ak
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ca
	Fn2473(m, b+1744, b+336, b+320, b+304)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
al:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cg
	goto k
aj:
	if O == 0 {
		goto c
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b2
	am = Fn3700(m, b+368)
	a = m.M
	if am == 0 {
		goto c
	}
	goto v
ak:
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	v = base.I32_trunc_sat_f64_u(eZ)
	w = *(*int32)(unsafe.Add(a, uint32(aq+v)))
	if 2656 <= uint32(w) {
		goto X
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = d
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	ar = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[105])))
	m.T0[ar].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(v)|4294967296, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto al
u:
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cm
	Fn3826(m, b+1824, b+544, 2904, 1722760)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if av == 6 {
		goto am
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cs
	Fn2473(m, b+1744, b+528, b+512, b+496)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
an:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cy
	goto l
ai:
	if P == 0 {
		goto d
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ck
	at = Fn3700(m, b+560)
	a = m.M
	if at == 0 {
		goto d
	}
	goto u
am:
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	x = base.I32_trunc_sat_f64_u(e0)
	y = *(*int32)(unsafe.Add(a, uint32(ax+x)))
	if 2656 <= uint32(y) {
		goto W
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = e
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	ay = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[105])))
	m.T0[ay].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(x)|4294967296, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto an
t:
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cG
	Fn3826(m, b+1776, b+752, 2904, 1725496)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if aD == 6 {
		goto ao
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cM
	Fn2473(m, b+1744, b+736, b+720, b+704)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
ap:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cS
	goto m
ah:
	if Q == 0 {
		goto e
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cE
	aB = Fn3700(m, b+768)
	a = m.M
	if aB == 0 {
		goto e
	}
	goto t
ao:
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	z = base.I32_trunc_sat_f64_u(e1)
	A = *(*int32)(unsafe.Add(a, uint32(aF+z)))
	if 2656 <= uint32(A) {
		goto V
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = f
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	aG = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[105])))
	m.T0[aG].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(z)|4294967296, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto ap
s:
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cY
	Fn3826(m, b+1824, b+944, 2904, 1722832)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if aK == 6 {
		goto aq
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c4
	Fn2473(m, b+1744, b+928, b+912, b+896)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
ar:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = da
	goto n
ag:
	if R == 0 {
		goto f
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cW
	aI = Fn3700(m, b+960)
	a = m.M
	if aI == 0 {
		goto f
	}
	goto s
aq:
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	B = base.I32_trunc_sat_f64_u(e2)
	C = *(*int32)(unsafe.Add(a, uint32(aM+B)))
	if 2656 <= uint32(C) {
		goto U
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = g
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	aN = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[105])))
	m.T0[aN].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(B)|4294967296, b+880, b+864, b+848, b+832, b+816)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto ar
r:
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = do
	Fn3826(m, b+1824, b+1200, 2904, 1722904)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if aU == 6 {
		goto as
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = du
	Fn2473(m, b+1744, b+1184, b+1168, b+1152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
at:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dA
	goto o
af:
	if S == 0 {
		goto g
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dm
	aS = Fn3700(m, b+1216)
	a = m.M
	if aS == 0 {
		goto g
	}
	goto r
as:
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	D = base.I32_trunc_sat_f64_u(e3)
	E = *(*int32)(unsafe.Add(a, uint32(aW+D)))
	if 2656 <= uint32(E) {
		goto T
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = h
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	aX = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[105])))
	m.T0[aX].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(D)|4294967296, b+1136, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto at
q:
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dG
	Fn3826(m, b+1824, b+1408, 2904, 1722976)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if a1 == 6 {
		goto au
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dM
	Fn2473(m, b+1744, b+1392, b+1376, b+1360)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
av:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dS
	goto p
ae:
	if T == 0 {
		goto h
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dE
	aZ = Fn3700(m, b+1424)
	a = m.M
	if aZ == 0 {
		goto h
	}
	goto q
au:
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	F = base.I32_trunc_sat_f64_u(e4)
	G = *(*int32)(unsafe.Add(a, uint32(a3+F)))
	if 2656 <= uint32(G) {
		goto S
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = i
	dN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i
	a4 = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[105])))
	m.T0[a4].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(F)|4294967296, b+1344, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto av
ac:
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dW
	Fn2087(m, b+3936, b+1472)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto ad
Y:
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ee
	Fn1946(m, b+1840, b+1488)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto ab
Z:
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	I = base.I32_trunc_sat_f64_u(e7)
	J = *(*int32)(unsafe.Add(a, uint32(H+I)))
	if 2656 <= uint32(J) {
		goto R
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = j
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j
	be = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[105])))
	m.T0[be].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(I)|4294967296, b+1568, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto aa
P:
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	K = base.I32_trunc_sat_f64_u(e8)
	L = *(*int32)(unsafe.Add(a, uint32(bk+K)))
	if 2656 <= uint32(L) {
		goto Q
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = k
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	bl = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[105])))
	m.T0[bl].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(K)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn2526(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d, e int32
	_ = e
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 33561601
	*(*int32)(unsafe.Add(a, uint32(b))) = 33561850
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = Fn3688(m, d, 33561868, b)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}

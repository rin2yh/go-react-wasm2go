package p51

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p50"
	"unsafe"
)

func Fn79(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn1427(m, b+2240)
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
	Fn3806(m, b+2000, b+1328, 88000, 1304720)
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
	Fn3806(m, b+1984, b+1312, 86328, 1304792)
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
	Fn3806(m, b+2176, b+656, 147208, 1304864)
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
	Fn1896(m, b+1672, b+640)
	a = m.M
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d1
	b0 = Fn3786(m, b+624, 26696, 8)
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
	Fn76(m, b+4288, l1, b+256)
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
	Fn2464(m, b+1592, b+224, b+208, b+192)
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
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+1544, b+368, 84560, 1308176)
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
	Fn3806(m, b+1528, b+352, 84576, 1308248)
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
	aW = 4685243621203509248
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	et = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	Fn2464(m, b+1512, b+336, b+320, b+304)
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
	Fn1559(m, b+1352, b+288, 91560, b+272, 1308464, 1)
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
	Fn2475(m, b+4320, b+128, b+112)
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
	Fn3723(m, l1)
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
	Fn2464(m, b+1656, b+64, b+48, b+32)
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
	Fn3694(m, 42, 85048)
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
	bn = Fn3804(m, b+1296, b+1280)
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
	bo = Fn3804(m, b+1024, b+1008)
	a = m.M
	if bo == 0 {
		goto T
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cV
	Fn3806(m, b+1840, b+992, 147208, 1306448)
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
	N = Fn3804(m, b+976, b+960)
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
	Fn1891(m, l, d)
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
	Fn1511(m, b+2096, 2)
	a = m.M
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dy
	Fn3806(m, b+2080, b+912, 376, 1306736)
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
	Fn1786(m, b+1792, b+896, b+880)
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
	Fn2513(m, b+2192, b+848, b+832, b+816, 1, b+1784)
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
	Fn75(m, b+1736, l1, b+800, b+784, b+768, b+752, b+736)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bV != 0 {
		goto ad
	}
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+1704, b+688, 147208, 1307888)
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
	Fn3806(m, b+1688, b+672, 147208, 1307960)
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
	Fn3694(m, 42, 86776)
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
	bM = Fn3680(m, b+928)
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
	Fn3806(m, b+1936, b+1264, 147208, 1304936)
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
	Fn3806(m, b+1920, b+1248, 159616, 1305512)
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
	Fn582(m, b+2160, l1, b+1232, b+1216)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c4
	Fn3806(m, b+1904, b+1200, 88000, 1305584)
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
	bD = Fn3804(m, b+1184, b+1168)
	a = m.M
	if bD != 0 {
		goto ag
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c6
	Fn3806(m, b+2144, b+1152, 88000, 1305656)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c8
	Fn3806(m, b+2128, b+1136, 368, 1305728)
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
	bG = Fn3804(m, b+1120, b+1104)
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
	Fn592(m, b+1872, l1, b+1088)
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
	Fn3694(m, 42, 85048)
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
		Fn3675(m, d+32, i)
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
	Fn3806(m, b+1856, b+1040, 88000, 1306376)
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
	Fn1559(m, b+2112, b+1072, 88000, b+1056, 1306304, 1)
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
	Q = Fn3674(m, bR, 4)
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
	Fn1559(m, b+1720, b+720, 147208, b+704, 1307816, 1)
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
	X = Fn1423(m, b7, W*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[26])) = X
	if X != 0 {
		goto as
	}
	Fn2089(m)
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
	b2 = Fn3680(m, b+240)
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
	Fn495(m, b+1608, l1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eq
	Fn3692(m, b+144)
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
	Fn3723(m, l1)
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
	cc = Fn3800(m, b+96, b+80)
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
	Fn1559(m, b+1624, b+16, 149120, b, 1308032, 1)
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
	Fn495(m, b+1608, l1)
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
	Fn3806(m, b+2016, b+608, 84000, 1684808)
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
	Fn2464(m, b+1480, b+592, b+576, b+560)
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
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+1448, b+528, 84560, 1308320)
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
	Fn3806(m, b+1432, b+512, 84576, 1308392)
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
	ad = Fn3674(m, cx, 6)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = ad + cz
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cy + 233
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
	Fn36(m, b+2064, b+496, l1, b+480, b+464, b+448)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a1
	a2 = 4685244995593043968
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
	Fn2469(m, b+1384, b+432, b+416, b+400, b+384)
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
	cu = Fn3680(m, b+544)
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
	Fn1559(m, b+1560, b+176, 149120, b+160, 1308104, 1)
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
func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, B, g, h, C, i, j, k, D, l, n, E int32
	var F, G, H int32
	var o, I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, p, q, r int64
	var s, d, t, e, u, ac, c, v, f, w, ad float64
	x = m.G0
	b = x - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+208)) < 131073 {
		goto b
	}
	Fn1427(m, b+208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn3806(m, b+192, b+112, 148856, 1506824)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	g = B + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = s
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(h) & 255
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if K == 1 {
		i = b + 192
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn1523(m, b+144, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = b + 144
d:
	d = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	if h&255 == 1 {
		c = s
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Fn1523(m, b+128, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = ac
g:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
i:
	if n&k == 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	Fn3806(m, b+160, b+64, 146088, 1506896)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l2))) = T
j:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F != 7 {
		goto k
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		goto c
	}
k:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn333(m, b+144, l1, b+48, b+32, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn3806(m, b+144, b, 149136, 1506968)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		p = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
		q = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l2))) = q
		goto j
	}
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		j = 0
		goto l
	}
	t = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), t)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto m
	}
	u = e
n:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
l:
	k = j
	goto f
m:
	u = base.F64_add(e, t)
	goto n
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		l = 0
		goto o
	}
	v = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), v)), c)
	if base.F64_lt(f, float64(0)) != 0 {
		goto p
	}
	w = f
q:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
o:
	n = l
	goto i
p:
	w = base.F64_add(f, v)
	goto q
c:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2256
	return
}
func Fn333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a7, b, a8, a9, ba, s, h, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, t, G, bl, H, I, J, bm, K, L, N, bn, bo, bp, bq, br int32
	var bs, bt, O, P, Q, bu, bv, bw, bx, by, bz, R, S, bA, T, U int32
	var V, bB, W, X, Y, bC, bD, Z, aa, ab, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, i, u, bM, bN, bO, bP, bQ, bR, bS, d, ac, bT, ad, ae int32
	var af, bU, ag, ah, bV, bW, bX, bY, bZ, ai, b0, b1, b2, b3, b4, j int32
	var aj, b5, b6, b7, b8 int32
	var c, b9, ca, ak, al, cb, cc, am, an, cd, ce, ao, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, ap, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, aq, dg, dh, di int64
	var dj, dk, dl, dm, dn, ar, as, do, dp, dq, dr, at, au, ds, dt, du int64
	var dv, av, aw, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, v, dX int64
	var dY, dZ, d0, d1, w, ax, ay, az, d2, d3, aA, aB, aC, d4, aD, k int64
	var aE, aF, aG, aH, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, aI int64
	var eg, eh, ei, ej, ek, el, aJ, em, en, eo, ep, eq, er, aK int64
	var r, aL, l, aM, x, aN, es, e, aO, y, aP, et, eu, n, aQ, z float64
	var aR, ev, aS, o, aT, A, aU, ew, f, aV, B, aW, p, aX, C, aY float64
	var ex, aZ, a0, a1, q, a2, D, a3, ey, g, a4, E, a5, ez, a6, eA float64
	var eB, eC, F, eD, eE float64
	_, _ = bb, bc
	a7 = m.G0
	b = a7 - 3712
	m.G0 = b
	if 33030144 <= uint32(b+1664) {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a8-(b+1664)) < 131073 {
		goto f
	}
	Fn1427(m, b+1664)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
f:
	c = 0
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
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ca
	Fn3806(m, b+1648, b+1248, 86328, 1506752)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if ak != 1 {
		goto k
	}
	if base.F64_eq(r, float64(26)) != 0 {
		goto g
	}
	if base.F64_eq(r, float64(5)) != 0 {
		goto h
	}
	if base.F64_eq(r, float64(3)) != 0 {
		goto d
	}
	if base.F64_ne(r, float64(4)) != 0 {
		goto e
	}
d:
	aI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aI
	F = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = F
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	j = b4 + l1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aI
	eD = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = F
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eh
	Fn3806(m, b+1616, b+544, 147208, 1513664)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ej
	Fn3806(m, b+1600, b+528, 96992, 1513736)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = el
	Fn335(m, b+1584, b+512)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = eE
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[32]))) = uint8(aJ)
	if uint32(base.I32_wrap_i64(aJ)) < 3 {
		goto l
	}
	Fn3723(m, l1)
	a = m.M
l:
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = er
	Fn332(m, b+1424, l1, b+496, b+480, b+464)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = F
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[32]))) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = eD
	if uint32(aj&255) < 3 {
		goto b
	}
	Fn3723(m, l1)
	a = m.M
b:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 3712
	return
a:
	return
m:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bP != 9 {
		goto n
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dL
	Fn1996(m, b+1632, b+912)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
o:
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	d = bS + l1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(ac) & 255
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if dO == 1 {
		ad = b + 1632
		goto p
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dQ
	Fn1523(m, b+1424, b+896)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ad = b + 1424
p:
	q = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
r:
	if ac&255 == 1 {
		g = a1
		goto s
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dS
	Fn1523(m, b+1408, b+880)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	g = ey
s:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
u:
	if ah&af == 0 {
		goto c
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dU
	Fn3806(m, b+1584, b+864, 159616, 1514096)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dW
	Fn3806(m, b+1568, b+848, 368, 1514168)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = v
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dX
	if v == 0 {
		goto c
	}
	if v != 7 {
		goto v
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.I32_trunc_sat_f64_u(ez) == 0 {
		goto c
	}
v:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dZ
	bX = Fn3786(m, b+832, 162216, 4)
	a = m.M
	if bX != 0 {
		goto c
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d1
	Fn3806(m, b+1424, b+816, 147208, 1514240)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = w
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ax
	if base.I32_wrap_i64(w) == 0 {
		goto w
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ay
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = az
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = az
	Fn1559(m, b+1424, b+800, 177320, b+784, 1514312, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	a6 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	eA = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eA
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aA
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aB
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aC
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d4
	ai = Fn3804(m, b+768, b+752)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_s(ai)
	if ai == 0 {
		goto i
	}
	aD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aD
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = k
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = k
	aF = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	Fn1512(m, b+1552, b+736, b+720, b+704)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))) = eB
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = uint8(aG)
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto i
	}
	Fn3723(m, l1)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = a6
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	eC = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aH
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d9
	Fn2484(m, b+1424, b+688, b+672, b+656)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
c:
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ef
	Fn332(m, b+1424, l1, b+640, b+624, b+608)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
x:
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dn
	Fn3806(m, b+1632, b+1200, 149152, 1513808)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ar
	do = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dp
	bG = Fn3804(m, b+1184, b+1168)
	a = m.M
	if bG == 0 {
		goto b
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dr
	Fn3806(m, b+1600, b+1152, 147936, 1513880)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = at
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dt
	bI = Fn3804(m, b+1136, b+1120)
	a = m.M
	if bI != 0 {
		goto j
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dv
	Fn3806(m, b+1584, b+1104, 149152, 1513952)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = av
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dx
	bK = Fn3804(m, b+1088, b+1072)
	a = m.M
	if bK != 0 {
		goto j
	}
	aZ = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = aZ
	bL = *(*int32)(unsafe.Add(a, _consts[5]))
	i = bL + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = 4715268809856909312
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = uint8(bM)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = base.I64_extend_i32_u(u)
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dD
	Fn332(m, b+1424, l1, b+1008, b+992, b+976)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aZ
	*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = a0
	if uint32(u) < 3 {
		goto b
	}
	Fn3723(m, l1)
	a = m.M
	goto b
h:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c4
	Fn332(m, b+1424, l1, b+448, b+432, b+416)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bw != 9 {
		goto y
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c6
	Fn1996(m, b+1632, b+384)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
z:
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	R = bz + l1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[31]))))
	aS = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(S) & 255
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if c9 == 1 {
		T = b + 1632
		goto A
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = db
	Fn1523(m, b+1424, b+368)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	T = b + 1424
A:
	o = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
C:
	if S&255 == 1 {
		f = aS
		goto D
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dd
	Fn1523(m, b+1408, b+352)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	f = ew
D:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	Y = X & V
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(Y)
	if Y == 0 {
		goto b
	}
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = df
	Fn3806(m, b+1568, b+336, 147208, 1513592)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aq == 1 {
		Z = l3
		goto G
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dh
	Fn1523(m, b+1424, b+320)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Z = b + 1424
G:
	p = *(*float64)(unsafe.Add(a, uint32(Z)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
I:
	if aq != 1 {
		goto b
	}
	ex = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(ex, base.F64_convert_i32_u(ab&335544128)) != 0 {
		goto b
	}
	di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dl
	Fn1299(m, b+1424, l1, b+304, b+288)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
g:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cq
	Fn332(m, b+1424, l1, b+272, b+256, b+240)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh != 9 {
		goto J
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cs
	Fn1996(m, b+1632, b+208)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
K:
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	t = bk + l1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[31]))))
	aL = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(G) & 255
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if cv == 1 {
		H = b + 1632
		goto L
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cx
	Fn1523(m, b+1424, b+192)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	H = b + 1424
L:
	l = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
N:
	if G&255 == 1 {
		e = aL
		goto O
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cz
	Fn1523(m, b+1408, b+176)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	e = es
O:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	N = L & J
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(N)
	if N == 0 {
		goto b
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	Fn3806(m, b+1568, b+160, 149152, 1507112)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if bo != 7 {
		goto R
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(et) == 0 {
		goto S
	}
R:
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cD
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cE
	eu = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = eu
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	Fn3806(m, b+1520, b+144, 149152, 1512440)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cI
	Fn3806(m, b+1504, b+128, 159616, 1512512)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	Fn334(m, b+1424, l1, b+112, b+96, b+80, b+64)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
e:
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = al
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cc
	am = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = al
	bd = Fn3804(m, b+1232, b+1216)
	a = m.M
	if bd != 0 {
		goto x
	}
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = an
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ce
	ao = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = an
	be = Fn3804(m, b+960, b+944)
	a = m.M
	if be != 0 {
		goto m
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ck
	Fn332(m, b+1424, l1, b+592, b+576, b+560)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
k:
	s = base.I32_trunc_sat_f64_u(r)
	h = base.I32_wrap_i64(ak)
	bb = base.B2i32(h != 1)
	if h != 1 {
		goto T
	}
	if s == 26 {
		goto g
	}
T:
	if h != 1 {
		goto U
	}
	if s == 5 {
		goto h
	}
U:
	bc = base.B2i32(h != 1)
	if h != 1 {
		goto V
	}
	if s == 3 {
		goto d
	}
V:
	if h != 1 {
		goto e
	}
	if s == 4 {
		goto d
	}
	goto e
J:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cu
	Fn3806(m, b+1632, b+224, 48512, 1507040)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto K
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		I = 0
		goto W
	}
	aM = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aM)), l)
	if base.F64_lt(x, float64(0)) != 0 {
		goto X
	}
	aN = x
Y:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
W:
	J = I
	goto N
X:
	aN = base.F64_add(x, aM)
	goto Y
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		K = 0
		goto Z
	}
	aO = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aO)), e)
	if base.F64_lt(y, float64(0)) != 0 {
		goto aa
	}
	aP = y
ab:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
Z:
	L = K
	goto Q
aa:
	aP = base.F64_add(y, aO)
	goto ab
S:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cS
	Fn3806(m, b+1552, b+48, 147208, 1512584)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ap == 1 {
		O = l3
		goto ac
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	Fn1523(m, b+1424, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	O = b + 1424
ac:
	n = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto ad
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
ae:
	if ap != 1 {
		goto b
	}
	ev = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(ev, base.F64_convert_i32_u(Q&335544128)) != 0 {
		goto b
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cY
	Fn1299(m, b+1424, l1, b+16, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
ad:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		P = 0
		goto af
	}
	aQ = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aQ)), n)
	if base.F64_lt(z, float64(0)) != 0 {
		goto ag
	}
	aR = z
ah:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
af:
	Q = P
	goto ae
ag:
	aR = base.F64_add(z, aQ)
	goto ah
y:
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c8
	Fn3806(m, b+1632, b+400, 48512, 1513520)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto z
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		U = 0
		goto ai
	}
	aT = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aT)), o)
	if base.F64_lt(A, float64(0)) != 0 {
		goto aj
	}
	aU = A
ak:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
ai:
	V = U
	goto C
aj:
	aU = base.F64_add(A, aT)
	goto ak
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		W = 0
		goto al
	}
	aV = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aV)), f)
	if base.F64_lt(B, float64(0)) != 0 {
		goto am
	}
	aW = B
an:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
al:
	X = W
	goto F
am:
	aW = base.F64_add(B, aV)
	goto an
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aa = 0
		goto ao
	}
	aX = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), aX)), p)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ap
	}
	aY = C
aq:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
ao:
	ab = aa
	goto I
ap:
	aY = base.F64_add(C, aX)
	goto aq
j:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dJ
	Fn332(m, b+1584, l1, b+1056, b+1040, b+1024)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
n:
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dN
	Fn3806(m, b+1632, b+928, 48512, 1514024)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto o
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		ae = 0
		goto ar
	}
	a2 = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), a2)), q)
	if base.F64_lt(D, float64(0)) != 0 {
		goto as
	}
	a3 = D
at:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
ar:
	af = ae
	goto r
as:
	a3 = base.F64_add(D, a2)
	goto at
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		ag = 0
		goto au
	}
	a4 = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), a4)), g)
	if base.F64_lt(E, float64(0)) != 0 {
		goto av
	}
	a5 = E
aw:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
au:
	ah = ag
	goto u
av:
	a5 = base.F64_add(E, a4)
	goto aw
w:
	Fn3694(m, 42, 85048)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bE, b, bF, bG, d, E, F, t, o, bH, bI, bJ, bK, f, bL, p int32
	var G, H, bM, I, bN, J, K, bO, e, bP, L, bQ, bR, N, O, u int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, P, Q, R, S, l, b2 int32
	var T, b3, b4, b5, b6, b7, b8, U, q, V, b9, W, X, ca, Y, Z int32
	var cb, cc, aa, ab, h, cd, ac, ce, cf, cg, ch, ad, ci, cj, ck, cl int32
	var cm, cn, co, cp, ae, cq, cr, cs, ct, cu, v, af, cv, ag, cw, cx int32
	var cy, cz, ah, cA, ai, cB, cC, cD, aj, cE, ak, cF, cG, cH, al, am int32
	var cI, an, ao, ap, cJ, aq, ar, cK, cL, as, g, cM, cN, at, cO, cP int32
	var cQ, cR, cS int32
	var c, au, av, cT, aw, ax, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var ay, c4, c5, c6, c7, c8, c9, da, db, dc, dd, w, de, df, dg, dh int64
	var di, dj, dk, dl, dm, az, dn, do, dp, dq, aA, dr, ds, dt, du, x int64
	var aB, aC, aD, aE, dv, dw, dx, dy, dz, dA, dB, dC, y, dD, dE, dF int64
	var aF, aG, dG, dH, dI, dJ, aH, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, aI, dU, dV, dW, dX, r, dY, dZ, d0, d1, d2, aJ, d3, d4, d5 int64
	var aK, d6, d7, d8, d9, ea, eb, ec, ed, aL, aM, aN, aO, ee, ef, z int64
	var eg, aP, aQ, aR, eh, ei, ej, aS, aT, ek, el, em, en, s, aU, aV int64
	var aW, eo, ep, eq, er, es, et, eu, aX, aY, aZ, a0, a1, ev, ew, ex int64
	var ey, ez, eA, eB, a2, a3, a4, a5, a6, eC, eD, eE, eF, eG, a7, a8 int64
	var eH, eI, a9, eJ, eK, eL, eM, eN, ba, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, bb, e5, e6, e7, bc, bd int64
	var e8, e9, fa, fb, fc, fd, be int64
	var fe, ff, bf, bg, bh, bi, bj, bk, bl, bm, bn, fg, fh, bo, bp, bq float64
	var br, bs, fi, i, bt, A, bu, fj, j, bv, B, bw, fk, fl, fm, fn float64
	var fo, bx, by, fp, fq, bz, n, bA, C, bB, fr, k, bC, D, bD, fs float64
	var ft, fu float64
	bE = m.G0
	b = bE - 5792
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bF-(b+1648)) < 131073 {
		goto f
	}
	Fn1427(m, b+1648)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[37]))))
	t = E * 12
	o = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39])))
	if uint32(bH) <= uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38]))) = o + F
	bI = *(*int32)(unsafe.Add(a, _consts[40]))
	bJ = 37
	*(*uint8)(unsafe.Add(a, uint32(bI+int32(uint32(o)>>4)))) = uint8(bJ)
	f = o
o:
	bL = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bL+f))) = l1
	p = f + 32
	G = 0
p:
	H = 0
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	I = bM + p
	*(*uint8)(unsafe.Add(a, uint32(I+-16))) = uint8(H)
	au = 0
	*(*int64)(unsafe.Add(a, uint32(I+-24))) = au
	bN = *(*int32)(unsafe.Add(a, _consts[5]))
	J = bN + p
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(J+-8))) = au
	K = G + 2
	if 2 != K {
		p = p + 32
		G = K
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bO+f)+4)) = 2
	e = d + f
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	L = d + bP
	av = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[41]))))
	fe = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = av
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cT
	Fn3806(m, b+1600, b+1216, 85760, 1448504)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ax
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aw
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c1
	Fn3633(m, b+3744, b+1200, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(N)
	O = d + N
	ff = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = ff
	u = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = base.I64_extend_i32_u(u) & 255
	if 1 < uint32((u+-1)&255) {
		goto q
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto g
	}
b:
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cR == 0 {
		goto r
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fd
s:
	m.G0 = b + 5792
	return
a:
	return
n:
	bK = Fn3696(m, F, 37)
	a = m.M
	f = bK
	goto o
t:
	Fn3694(m, 42, 85048)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ay+-1) {
		goto u
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto h
	}
	goto b
q:
	if u&255 == 0 {
		goto b
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c3
	bS = Fn3680(m, b+1120)
	a = m.M
	if bS == 0 {
		goto b
	}
	goto g
h:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c7
	Fn328(m, b+1632, bU, b+1088)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c9
	Fn3806(m, b+1616, b+1072, 198760, 1448576)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = db
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dd
	Fn336(m, b+1536, bX, b+1056)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = w
	de = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = de
	if 1 < uint64(w+-1) {
		goto v
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l5)))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		goto c
	}
i:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l5))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dm
	Fn2481(m, b+1520, b+1024, b+1008)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(az+-1) {
		goto w
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto d
	}
	goto b
u:
	if ay == 0 {
		goto b
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c5
	bT = Fn3680(m, b+1104)
	a = m.M
	if bT == 0 {
		goto b
	}
	goto h
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = 4663679724281659392
	goto i
v:
	if w == 0 {
		goto c
	}
	df = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dg
	bZ = Fn3680(m, b+1040)
	a = m.M
	if bZ != 0 {
		goto i
	}
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(P)
	Q = d + P
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[45]))))
	bn = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = base.I64_extend_i32_u(R) & 255
	S = 2
	Fn1511(m, b+3744, S)
	a = m.M
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dq
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	l = d + base.I32_trunc_sat_f64_u(fg)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(R)
	b2 = 7
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = bn
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if T != 0 {
		goto x
	}
	b3 = Fn3774(m, 198920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(b3)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aA
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dt
	Fn2020(m, b+3744, b+976, 1077200, b+960)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
y:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	x = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = du
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = x
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto z
	}
	Fn3723(m, f)
	a = m.M
z:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aB
	Fn3806(m, b+3744, b+944, 170760, 1448648)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aD
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dw
	Fn337(m, b+1584, b+928)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dC
	Fn2464(m, b+3744, b+912, b+896, b+880)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = y
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dD
	if 1 < uint64(y+-1) {
		goto A
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto j
	}
k:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = d + cc
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dN
	fk = *(*float64)(unsafe.Add(a, uint32(aa)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fk
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dR
	ab = 3
	Fn1511(m, b+1440, ab)
	a = m.M
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	h = d + base.I32_trunc_sat_f64_u(fl)
	cd = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cd)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4684810413622165504
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fm
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dS)
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = fn
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(dT)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if ac != 0 {
		goto B
	}
	ce = Fn3774(m, 198952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(ce)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aI
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dW
	Fn2020(m, b+3744, b+784, 1077344, b+768)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
C:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dX
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = r
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d2
	Fn2469(m, l4, b+752, b+736, b+720, b+704)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = d + ch
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[49]))))
	fo = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aJ
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d5
	Fn2481(m, l6, b+688, b+672)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aK+-1) {
		goto D
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l6)))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto l
	}
e:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ed
	Fn3806(m, b+1488, b+608, 91008, 1448720)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aM
	aN = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ef
	Fn2464(m, b+3744, b+592, b+576, b+560)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = z
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eg
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = fp
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto E
	}
	Fn3723(m, f)
	a = m.M
E:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 33030144 <= uint32(b+3744) {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(co-(b+3744)) < 131073 {
		goto m
	}
	Fn1427(m, b+3744)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
m:
	ae = d + cn
	fq = *(*float64)(unsafe.Add(a, uint32(ae)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = fq
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aP
	aQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aQ
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = aR
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ej
	Fn2466(m, b+3696, b+544, b+528, b+512)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aS = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aT
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	em = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = en
	Fn55(m, b+3744, cr, b+496, b+480, b+464)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	cu = 0
	v = *(*int32)(unsafe.Add(a, _consts[29]))
	af = Fn3674(m, cu, 6)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = af + cv
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ag))) = v + 1367
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(af)
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = s
	aU = 4679805711570436096
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = s
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aV
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eo
	Fn1862(m, b+1472, b+448, b+432, b+416)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if ct == 0 {
		goto t
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = es
	Fn1559(m, b+1456, b+400, 171208, b+384, 1448936, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eu
	Fn3806(m, b+3744, b+368, 135304, 1449008)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aX
	cz = 0
	ah = Fn3674(m, cz, 6)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = ah + cA
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ai))) = v + 1368
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(ah)
	aZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aZ
	a0 = 4685000079377956864
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ez
	Fn2469(m, b+3744, b+352, b+336, b+320, b+304)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eB
	Fn3806(m, b+3744, b+288, 135304, 1449152)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a2
	cD = 0
	aj = Fn3674(m, cD, 6)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = aj + cE
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak))) = v + 1369
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(aj)
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a4
	a5 = 4680548431674998784
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eG
	Fn2469(m, b+3744, b+272, b+256, b+240, b+224)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a7 = 4685121025657012224
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a8
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	Fn1777(m, b+3744, b+208, b+192, 775144822)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a9
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eJ
	al = d + cG
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[51]))))
	bz = *(*float64)(unsafe.Add(a, uint32(al)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = base.I64_extend_i32_u(am) & 255
	if a9 == 1 {
		an = b + 1488
		goto F
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eL
	Fn1523(m, b+3744, b+176)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	an = b + 3744
F:
	n = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
H:
	if am&255 == 1 {
		k = bz
		goto I
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eN
	Fn1523(m, b+3728, b+160)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	k = fr
I:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_s(ar | ap)
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ba
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eQ
	Fn1559(m, b+3712, b+144, 171160, b+128, 1077416, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	eU = *(*int64)(unsafe.Add(a, uint32(l5)))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eT
	Fn346(m, b+3744, b+112, b+96, b+80)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
L:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e0
	as = 4
	Fn1511(m, b+3744, as)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e2
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	g = d + base.I32_trunc_sat_f64_u(fs)
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = ft
	cM = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cM)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4684810413622165504
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4607182418800017408
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(e3)
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cN)
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = fu
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(e4)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if at != 0 {
		goto M
	}
	cO = Fn3774(m, 198992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(cO)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e7
	Fn2020(m, b+3744, b+64, 1077488, b+48)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
N:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bd
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fb
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn2484(m, b+3744, b+32, b+16, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
w:
	if az == 0 {
		goto d
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = do
	b1 = Fn3680(m, b+992)
	a = m.M
	if b1 != 0 {
		goto b
	}
	goto d
x:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(T)
	goto y
j:
	aF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aF
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = base.F64_convert_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = bq
	q = d + U
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aG
	br = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = br
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[51]))))
	bs = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = base.I64_extend_i32_u(V) & 255
	if aG == 1 {
		i = br
		goto O
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dH
	Fn1523(m, b+3744, b+848)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	i = fi
O:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
Q:
	if V&255 == 1 {
		j = bs
		goto R
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dJ
	Fn1523(m, b+3728, b+832)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	j = fj
R:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
T:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_s(Z | X)
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aH
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aH
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dM
	Fn1559(m, b+3744, b+816, 171160, b+800, 1077272, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto L
A:
	if y == 0 {
		goto k
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dF
	b8 = Fn3680(m, b+864)
	a = m.M
	if b8 == 0 {
		goto k
	}
	goto j
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		W = 0
		goto U
	}
	bt = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bt)), i)
	if base.F64_lt(A, float64(0)) != 0 {
		goto V
	}
	bu = A
W:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bu))
U:
	X = W
	goto Q
V:
	bu = base.F64_add(A, bt)
	goto W
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		Y = 0
		goto X
	}
	bv = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bv)), j)
	if base.F64_lt(B, float64(0)) != 0 {
		goto Y
	}
	bw = B
Z:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bw))
X:
	Z = Y
	goto T
Y:
	bw = base.F64_add(B, bv)
	goto Z
B:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ac)
	goto C
l:
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eb
	Fn339(m, b+3744, b+640, b+624)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto e
D:
	if aK == 0 {
		goto e
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d7
	cj = Fn3680(m, b+656)
	a = m.M
	if cj == 0 {
		goto e
	}
	goto l
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ao = 0
		goto aa
	}
	bA = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bA)), n)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ab
	}
	bB = C
ac:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bB))
aa:
	ap = ao
	goto H
ab:
	bB = base.F64_add(C, bA)
	goto ac
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aq = 0
		goto ad
	}
	bC = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bC)), k)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ae
	}
	bD = D
af:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bD))
ad:
	ar = aq
	goto K
ae:
	bD = base.F64_add(D, bC)
	goto af
M:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(at)
	goto N
r:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto s
}
func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1427(m, b+1616)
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
	Fn3806(m, b+1600, b+1120, 99032, 1340648)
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
	w = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[56]))))
	er = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = w
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = w
	Fn2471(m, b+1312, b+1104, b+1088)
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
	Fn3806(m, b+1536, b+1072, 84000, 1686680)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	x = 4685333231401172992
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
	Fn2464(m, b+1584, b+1056, b+1040, b+1024)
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
	Fn3806(m, b+1504, b+976, 84000, 1686752)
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
	F = 4685334056034893824
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = C
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cc
	Fn2464(m, b+1312, b+960, b+944, b+928)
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
	Fn1559(m, b+1312, b+800, 177336, b+784, 1340864, 1)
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
	Fn3806(m, b+1472, b+768, 84000, 1686824)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = R
	S = 4685334880668614656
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
	Fn2464(m, b+1312, b+752, b+736, b+720)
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
	Fn3806(m, b+1312, b+672, 84000, 1686896)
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
	W = 4685335705302335488
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cT
	Fn2464(m, b+1312, b+656, b+640, b+624)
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
	Fn1559(m, b+1312, b+496, 177384, b+480, 1341080, 1)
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
	Fn3806(m, b+1312, b+464, 122544, 1341152)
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
	v = Fn3786(m, b+448, 177440, 12)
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
	Fn1559(m, b+1520, b+48, 111640, b+32, 1341224, 1)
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
	Fn1559(m, b+1312, b+16, 122544, b, 1341296, 1)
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
	Fn3806(m, b+1312, b+992, 177336, 1340720)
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
	aV = Fn3680(m, b+1008)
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
	Fn3806(m, b+1312, b+896, 177360, 1340792)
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
	aZ = Fn3680(m, b+912)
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
	Fn1765(m, b+1552, b+880, b+864)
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
	Fn1710(m, b+1312, b+848, b+832)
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
	Fn2493(m, b+1312, b+816)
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
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+1312, b+688, 177384, 1340936)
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
	a8 = Fn3680(m, b+704)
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
	Fn3806(m, b+1312, b+592, 177408, 1341008)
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
	bd = Fn3680(m, b+608)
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
	Fn1765(m, b+1312, b+576, b+560)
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
	Fn1710(m, b+1312, b+544, b+528)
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
	Fn2493(m, b+1312, b+512)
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
	Fn3694(m, 42, 85048)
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
	Fn1559(m, b+1312, b+224, 107960, b+208, 1341800, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d6
	Fn3806(m, b+1360, b+192, 84000, 1687040)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	at = 4682152069384110080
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
	Fn2464(m, b+1392, b+176, b+160, b+144)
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
	Fn3806(m, b+1312, b+96, 177472, 1341944)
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
	Fn1559(m, b+1328, b+80, 107912, b+64, 1342016, 1)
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
	Fn3806(m, b+1312, b+240, 177456, 1341728)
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
	Fn3694(m, 42, 85048)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn3694(m, 42, 85048)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn3694(m, 42, 85048)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn3694(m, 42, 85048)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+1312, b+432, 122544, 1341368)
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
	Fn1559(m, b+1488, b+416, 122544, b+400, 1341440, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dE
	Fn3806(m, b+1312, b+384, 111640, 1341512)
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
	Fn1559(m, b+1456, b+368, 111640, b+352, 1341584, 1)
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
	Fn3806(m, b+1424, b+336, 84000, 1686968)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	an = 4682155367918993408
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
	Fn2464(m, b+1456, b+320, b+304, b+288)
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
	Fn3806(m, b+1312, b+256, 107960, 1341656)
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
	bx = Fn3680(m, b+272)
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
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+1312, b+112, 107912, 1341872)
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
	bJ = Fn3680(m, b+128)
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
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1427(m, b+1584)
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
	Fn3806(m, b+1568, b+1072, 86328, 1538144)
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
	Fn238(m, b+3632, l1, b+400)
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
	Fn3806(m, b+3632, b+384, 149152, 1541600)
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
	aH = 4686529225174286336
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
	Fn1509(m, b+1280, b+320, b+304, b+288, b+272)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ef
	Fn3692(m, b+256)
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
	aF = 4686529225174286336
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
	Fn1509(m, b+1200, b+176, b+160, b+144, b+128)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	Fn3692(m, b+112)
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
	bf = Fn3787(m, b+1120, b+1104)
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
	Fn238(m, b+3632, l1, b)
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
	bg = Fn3680(m, b+1088)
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
	Fn3806(m, b+3632, b+1040, 86568, 1538216)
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
	Z = Fn3786(m, b+1024, 120928, 4)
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
	bm = Fn3786(m, b+1008, 101704, 6)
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
	Fn3806(m, b+1504, b+976, 86568, 1538792)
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
	Fn3806(m, b+1472, b+960, 159616, 1538864)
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
	Fn920(m, b+1520, b+944, b+928)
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
	bk = Fn3680(m, b+1056)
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
	bn = Fn3680(m, b+992)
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
	br = Fn3680(m, b+912)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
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
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[37]))))
	E = t * 12
	w = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	if uint32(bQ) <= uint32(w) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38]))) = w + ah
	bR = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn3768(m, o, ai, b+480)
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
	Fn236(m, b+3632, l1, b+464, b+448, b+432, b+416)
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
	bs = Fn3680(m, b+896)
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
	bt = Fn3680(m, b+880)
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
	ab = Fn3674(m, bx, 6)
	a = m.M
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = ab + by
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bv + 462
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
	Fn885(m, b+1456, b+848, l1, b+832, b+816, b+800, b+784)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c2
	Fn473(m, b+1424, l1, b+768)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c4
	Fn3806(m, b+3632, b+752, 150064, 1540952)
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
	Fn3806(m, b+3632, b+672, 88560, 1541024)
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
	Fn2464(m, b+1536, b+656, b+640, b+624)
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
	Fn3806(m, b+3632, b+560, 86568, 1541096)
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
	bM = Fn3786(m, b+544, 86256, 8)
	a = m.M
	if bM == 0 {
		goto ad
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ds
	Fn486(m, b+3632, l1, b+528)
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
	bw = Fn3680(m, b+864)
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
	Fn3806(m, b+1408, b+736, 88560, 1696760)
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
	Fn2464(m, b+3632, b+720, b+704, b+688)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto u
ac:
	ad = 72
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[37]))))
	D = t * 12
	u = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	bF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	if uint32(bF) <= uint32(u) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38]))) = u + ae
	bG = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn3768(m, n, af, b+608)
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
	Fn1774(m, b+3632, b+592, b+576)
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
	bH = Fn3696(m, ae, ad)
	a = m.M
	n = bH
	goto ag
ad:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = du
	Fn3806(m, b+3632, b+512, 161648, 1541528)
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
	Fn483(m, b+3632, l1, b+496)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto ae
Y:
	bS = Fn3696(m, ah, ag)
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
	Fn3806(m, b+3632, b+240, 149152, 1541744)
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
	Fn3806(m, b+3632, b+368, 155488, 1541672)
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
	Fn486(m, b+3632, l1, b+336)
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
	Fn3723(m, l1)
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
	bY = Fn3680(m, b+352)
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
	Fn3806(m, b+3632, b+96, 86568, 1541888)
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
	Fn1427(m, b+3632)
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
	b7 = Fn3786(m, b+80, 148928, 4)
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
	Fn3723(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+3760)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+3752)) = ba
	if uint32(G) < 3 {
		goto ak
	}
	Fn3723(m, l1)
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
	Fn3806(m, b+3632, b+224, 155488, 1541816)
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
	Fn486(m, b+3632, l1, b+192)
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
	Fn3723(m, l1)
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
	b2 = Fn3680(m, b+208)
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
	Fn3806(m, b+3632, b+48, 147208, 1541960)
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
	Fn3806(m, b+1488, b+32, 161648, 1542032)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ea
	Fn483(m, b+3632, l1, b+16)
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
	Fn3723(m, l1)
	a = m.M
	goto h
aj:
	*(*uint8)(unsafe.Add(a, uint32(c)+3760)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+3752)) = a9
	if uint32(F&255) < 3 {
		goto ao
	}
	Fn3723(m, l1)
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
	b9 = Fn3680(m, b+64)
	a = m.M
	if b9 != 0 {
		goto am
	}
	goto d
	goto d
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1427(m, b+1728)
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))))
	z = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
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
	Fn3806(m, b+3776, b+80, 84560, 1411568)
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
	Fn3806(m, b+3776, b+64, 84576, 1411640)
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
	R = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[61]))))
	ee = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = ee
	S = 4685851376255762432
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
	Fn2469(m, b+3776, b+48, b+32, b+16, b)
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
	aZ = Fn3680(m, b+1136)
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
	Fn2465(m, b+3776, b+1120)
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
	Fn2465(m, b+3776, b+1104)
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
	Fn3806(m, b+1680, b+1056, 84560, 1411712)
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
	Fn3806(m, b+1648, b+1040, 84576, 1411784)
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
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[61]))))
	ei = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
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
	Fn1660(m, b+1584, b+960, b+944)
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
	Fn1765(m, b+1568, b+928, b+912)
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
	Fn1710(m, b+3776, b+896, b+880)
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
	Fn1765(m, b+1536, b+864, b+848)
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
	Fn1710(m, b+1520, b+832, b+816)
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
	Fn1660(m, b+1504, b+736, b+720)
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
	Fn1765(m, b+1488, b+704, b+688)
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
	Fn1710(m, b+3776, b+672, b+656)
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
	Fn1765(m, b+1456, b+640, b+624)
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
	Fn1710(m, b+1440, b+608, b+592)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aD
	aE = 4685857423569715200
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
	Fn2507(m, b+3776, b+576, b+560, b+544, b+528, b+512, b+496)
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
	G = Fn3787(m, b+1088, b+1072)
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
	Fn3806(m, b+1552, b+1024, 48888, 1690640)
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
	Fn2464(m, b+3776, b+1008, b+992, b+976)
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
	Fn3806(m, b+1472, b+800, 48888, 1690712)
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
	Fn2464(m, b+3776, b+784, b+768, b+752)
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
	Fn2465(m, b+1712, b+480)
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
	br = Fn3800(m, b+464, b+448)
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
	Fn2465(m, b+1696, b+432)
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
	Fn2157(m, b+3776, b+288, h)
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
	Fn2157(m, b+1600, b+176, i)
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
	Fn2469(m, b+1168, b+160, b+144, b+128, b+112)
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
	bw = Fn3800(m, b+416, b+400)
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
	Fn1679(m, b+3776, b+352, b+336)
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
	Fn2471(m, b+1664, b+320, b+304)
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
	Fn2471(m, b+3776, b+384, b+368)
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
	Fn1679(m, b+3776, b+240, b+224)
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
	Fn2471(m, b+1616, b+208, b+192)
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
	Fn2471(m, b+3776, b+272, b+256)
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
	bN = Fn3680(m, b+96)
	a = m.M
	if bN == 0 {
		e = aV
		goto b
	}
	goto o
	goto o
}
func Fn1608(m *base.Module) int32 {
	a := m.M
	var aD, aE, b, T, c, U, e, d, V, aF, i, aG, k, aH, aI, W int32
	var X, A, aJ, Y, l, aK, aL, aM, Z, aN, aO, aP, aa, aQ, j, n int32
	var B, C, D, ab, ac, aR, aS, E, f, o, F, G, H, ad, ae, aT int32
	var aU, I, aV, J, af, ag, p, aW, aX, aY, ah, aZ, q, ai, a0, aj int32
	var a1, a2, ak, a3, a4, al, r, K, a5, a6, s, am, a7, L, a8, an int32
	var a9, ba, ao, ap, N, bb, aq, t, bc, bd, be, ar, bf, as, u, bg int32
	var bh, bi, at, bj, bk, au, g, v, O, P, Q, av, aw, bl, bm, R int32
	var ax, ay, S int32
	var w, x, bn, az, bo, aA, bp, bq, br, bs, bt int64
	var bu, bv, aB, bw, y, bx, by, bz, aC, h, bA, bB, bC, bD, z float64
	_, _, _, _, _, _, _ = aG, aM, aY, a0, a8, be, bi
	aD = 0
	aE = m.G0
	b = aE - 192
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = T + 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	bu = *(*float64)(unsafe.Add(a, _consts[64]))
	c = base.I32_trunc_sat_f64_u(bu)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(T)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	bn = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	U = b + 176
	Fn3779(m, U, c, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn3779(m, U, c, b+64)
	a = m.M
	e = Fn1607(m, 9, aD)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	aF = *(*int32)(unsafe.Add(a, _consts[66]))
	if aF <= V {
		goto c
	}
	i = V
n:
	aG = 0
	bv = *(*float64)(unsafe.Add(a, _consts[67]))
	k = d + base.I32_trunc_sat_f64_u(bv)
	aB = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(aB, float64(0)) != 0 {
		goto o
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(k+i<<1)+4)))
	W = aH
p:
	X = W & 65535
	if X == 41 {
		goto d
	}
	if X == 124 {
		goto d
	}
	A = Fn1753(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, _consts[69]))
	Y = base.I32_trunc_sat_f64_u(bw)
	l = d + e*24 + Y
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aK != -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
r:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	aM = 0
	Z = *(*int32)(unsafe.Add(a, _consts[65]))
	aN = *(*int32)(unsafe.Add(a, _consts[66]))
	if Z < aN {
		i = Z
		goto n
	}
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(d+c)))
	y = base.F64_add(base.F64_convert_i32_u(aQ), float64(-2))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto e
	}
	j = base.I32_trunc_sat_f64_u(y)
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	B = n + c
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) <= uint32(j) {
		E = n
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(D) <= uint32(j) {
		E = n
		goto f
	}
	if uint32(C) < uint32(D) {
		goto s
	}
	ab = D
t:
	ac = (ab - j) << 3
	if ac == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	base.MemoryFill(m, n+aR+j<<3, int32(0), ac)
u:
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	E = aS
f:
	*(*int32)(unsafe.Add(a, uint32(E+c))) = j
	S = e
g:
	m.G0 = b + 192
	return S
v:
	aV = 0
	J = Fn1607(m, 8, aV)
	a = m.M
	af = d + J*24
	bx = *(*float64)(unsafe.Add(a, _consts[69]))
	ag = base.I32_trunc_sat_f64_u(bx)
	p = af + ag
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aW != -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
x:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e
	aY = 0
	ah = *(*int32)(unsafe.Add(a, _consts[65]))
	aZ = *(*int32)(unsafe.Add(a, _consts[66]))
	if aZ <= ah {
		goto h
	}
	q = ah
	ai = 0
y:
	a0 = 0
	by = *(*float64)(unsafe.Add(a, _consts[67]))
	aj = d + base.I32_trunc_sat_f64_u(by)
	bz = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto z
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(aj+q<<1)+4)))
	ak = a1
A:
	if ak != 124 {
		goto h
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = q + 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(d+c)))
	aC = float64(-1)
	h = base.F64_add(base.F64_convert_i32_u(a4), aC)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	if base.F64_gt(h, aC) == a3 {
		goto i
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto i
	}
	r = base.I32_trunc_sat_f64_u(h)
B:
	K = ai + 1
	if 2147483646 < uint32(r) {
		goto j
	}
	if base.F64_ne(h, base.F64_convert_i32_u(r)) != 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(K)
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	bo = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn3771(m, c, r, b)
	a = m.M
C:
	a6 = 0
	s = Fn1607(m, 9, a6)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[65]))
	a7 = *(*int32)(unsafe.Add(a, _consts[66]))
	if a7 <= am {
		goto b
	}
	L = am
D:
	a8 = 0
	bA = *(*float64)(unsafe.Add(a, _consts[67]))
	an = d + base.I32_trunc_sat_f64_u(bA)
	bB = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(bB, float64(0)) != 0 {
		goto E
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(an+L<<1)+4)))
	ao = a9
F:
	ap = ao & 65535
	if ap == 41 {
		goto b
	}
	if ap == 124 {
		goto b
	}
	N = Fn1753(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, _consts[69]))
	aq = base.I32_trunc_sat_f64_u(bC)
	t = d + s*24 + aq
	bc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bc != -1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = N
H:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = N
	be = 0
	ar = *(*int32)(unsafe.Add(a, _consts[65]))
	bf = *(*int32)(unsafe.Add(a, _consts[66]))
	if ar < bf {
		L = ar
		goto D
	}
b:
	bD = *(*float64)(unsafe.Add(a, _consts[69]))
	as = base.I32_trunc_sat_f64_u(bD)
	u = af + as
	bg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bg != -1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
J:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	bi = 0
	at = *(*int32)(unsafe.Add(a, _consts[65]))
	bj = *(*int32)(unsafe.Add(a, _consts[66]))
	if at < bj {
		q = at
		ai = K
		goto y
	}
h:
	bk = *(*int32)(unsafe.Add(a, uint32(d+c)))
	z = base.F64_add(base.F64_convert_i32_u(bk), float64(-2))
	if base.F64_gt(z, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto k
	}
	g = base.I32_trunc_sat_f64_u(z)
K:
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	O = v + c
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(P) <= uint32(g) {
		R = v
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(Q) <= uint32(g) {
		R = v
		goto l
	}
	if uint32(P) < uint32(Q) {
		goto L
	}
	av = Q
M:
	aw = (av - g) << 3
	if aw == 0 {
		goto N
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	base.MemoryFill(m, v+bl+g<<3, int32(0), aw)
N:
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	R = bm
l:
	*(*int32)(unsafe.Add(a, uint32(R+c))) = g
	ax = Fn1739(m, J)
	a = m.M
	if ax == -1 {
		goto O
	}
	ay = ax
P:
	S = ay
	goto g
Q:
	if base.F64_eq(aB, float64(0)) != 0 {
		goto R
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(k+i<<1)+4)))
	aa = aO
S:
	if aa == 124 {
		goto v
	}
	goto c
o:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k+i)+4)))
	W = aI
	goto p
d:
	goto Q
a:
	return 0
q:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(d+aL*24+Y)+16)) = A
	goto r
R:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k+i)+4)))
	aa = aP
	goto S
e:
	if base.F64_gt(y, float64(0)) != 0 {
		goto T
	}
	f = 0
U:
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	F = o + c
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(G) <= uint32(f) {
		I = o
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(H) <= uint32(f) {
		I = o
		goto m
	}
	if uint32(G) < uint32(H) {
		goto V
	}
	ad = H
W:
	ae = (ad - f) << 3
	if ae == 0 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	base.MemoryFill(m, o+aT+f<<3, int32(0), ae)
X:
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	I = aU
m:
	*(*int32)(unsafe.Add(a, uint32(I+c))) = f
	S = e
	goto g
s:
	ab = C
	goto t
T:
	f = -1
	goto U
V:
	ad = G
	goto W
w:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(d+aX*24+ag)+16)) = e
	goto x
z:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+q)+4)))
	ak = a2
	goto A
i:
	if base.F64_gt(h, float64(0)) != 0 {
		goto Y
	}
	al = 0
Z:
	r = al
	goto B
Y:
	al = -1
	goto Z
j:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(K)
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	bp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	bt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	Fn1764(m, b+176, b+48, b+32, b+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto C
E:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(an+L)+4)))
	ao = ba
	goto F
G:
	bd = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(d+bd*24+aq)+16)) = N
	goto H
I:
	bh = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(d+bh*24+as)+16)) = s
	goto J
k:
	if base.F64_gt(z, float64(0)) != 0 {
		goto aa
	}
	au = 0
ab:
	g = au
	goto K
aa:
	au = -1
	goto ab
L:
	av = P
	goto M
O:
	ay = J
	goto P
}
func Fn1753(m *base.Module) int32 {
	a := m.M
	var ef, eg, b, l, c, g, eh, ei, ej, ek, el, em, T, ax, bg, en int32
	var bh, eo, U, ep, eq, er, es, et, eu, V, bi, bj, ev, ew, ex, ey int32
	var ez, eA, W, eB, eC, bk, eD, eE, bl, eF, bm, f, n, eG, bn, eH int32
	var eI, ay, X, az, eJ, bo, Y, eK, eL, eM, B, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, bp, bq, eV, eW, Z, eX, eY, eZ, e0, e1, e2, e3, br int32
	var aa, bs, aA, aB, e4, bt, ab, e5, e6, e7, C, e8, e9, fa, fb, fc int32
	var fd, fe, ff, bu, bv, fg, fh, aC, fi, fj, bw, bx, aD, fk, by, ac int32
	var fl, fm, fn, u, fo, fp, fq, fr, fs, ft, fu, fv, bz, bA, fw, fx int32
	var ad, bB, i, D, E, fy, fz, ae, o, p, fA, fB, bC, bD, bE, bF int32
	var af, j, bG, bH, bI, bJ, bK, aE, fC, ag, fD, fE, bL, bM, fF, aF int32
	var fG, bN, ah, fH, F, fI, fJ, fK, fL, fM, fN, fO, fP, bO, bP, fQ int32
	var fR, fS, aG, fT, fU, fV, bQ, bR, fW, fX, fY, bS, fZ, f0, f1, f2 int32
	var f3, f4, aH, f5, f6, f7, f8, f9, ga, gb, d, bT, bU, aI, gc, bV int32
	var q, gd, bW, ai, aJ, v, ge, gf, gg, gh, gi, gj, gk, G, bX, aK int32
	var gl, gm, bY, bZ, gn, gp, H, gq, b0, b1, b2, gr, b3, b4, b5, aL int32
	var gs, b6, r, gt, b7, aj, aM, w, gu, gv, gw, gx, gy, gz, gA, I int32
	var b8, aN, gB, gC, b9, ca, gD, gE, gF, cb, cc, cd, gG, ce, cf, cg int32
	var aO, gH, ch, s, gI, ci, ak, aP, x, gJ, gK, gL, gM, gN, gO, gP int32
	var J, cj, aQ, gQ, gR, ck, cl, gS, gT, gU, cm, cn, co, gV, gW, cp int32
	var gX, aR, aS, cq, y, aT, cr, gY, cs, K, ct, cu, cv, cw, cx, cy int32
	var cz, gZ, cA, cB, aU, cC, cD, cE, cF, cG, aV, g0, al, am, cH, an int32
	var z, cI, aW, aX, cJ, cK, cL, g1, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var L, cU, aY, aZ, g2, g3, ao, a0, g4, cV, ap, a1, a2, cW, cX, cY int32
	var g5, g6, cZ, c0, c1, c2, c3, g7, g8, c4, aq, c5, c6, a3, ar, a4 int32
	var g9, ha, hb, c7, c8, c9, da, hc, hd, db, dc, a5, dd, de, df, he int32
	var dg, dh, hf, hg, hh, hi, di, hj, hk, hl, hm, hn, ho, k, a6, hp int32
	var hq, a7, a8, hr, hs, ht, hu, hv, hw, a9, dj, h, N, hx, hy, ba int32
	var hz, hA, hB, as, at, hC, dk, dl, dm, dn, hD, hE, bb, hF, do, dp int32
	var hG, hH, hI, dq, dr, ds, hJ, dt, du, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, t, hV, au, hW, dv, dw, dx, bc, hX, dy, av, hY int32
	var hZ, h0, O, h1, h2, dz, h3, h4, dA, h5, h6, e, h7 int32
	var dB, h8, h9, dC, dD, ia, ib, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5 int64
	var ic, id, ie, ig, ih, ii, aw, d6, d7, bd, ij, ik, il, im, in, io float64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, A, be, d8, d9, P, iz float64
	var iA, iB, iC, iD, Q, ea, iE, R, eb, iF, S, ec, iG, iH, iI, iJ float64
	var bf, ed, ee, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW float64
	var iX, iY, iZ, i0, i1 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ef, eh, ek, ep, es, eC, eE, eG, eM, eP, eS, eY, e1, e7, fa, fd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fh, fn, fq, ft, fC, fE, fH, fK, fN, fU, fV, gb, gn, gp, gr, gD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gE, gG, gS, gT, gV, gX, g0, g5, g7, g9, hc, hj, hm, hr, hu, hx
	_, _, _ = hB, h0, h2
	ef = 0
	dB = 0
	eg = m.G0
	b = eg - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dB
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	c = *(*int32)(unsafe.Add(a, _consts[65]))
	g = *(*int32)(unsafe.Add(a, _consts[66]))
	if g <= c {
		T = -1
		goto j
	}
	ic = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(ic, float64(0)) != 0 {
		goto Q
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[5]))
	id = *(*float64)(unsafe.Add(a, _consts[67]))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(ei+base.I32_trunc_sat_f64_u(id)+c<<1)+4)))
	T = ej
j:
	ax = l & 144
	bg = l << 2 & 16
	switch T + -36 {
	case 0:
		goto R
	default:
	case 4:
		goto S
	case 6, 7, 27:
		goto T
	case 10:
		goto U
	case 55:
		goto V
	case 56:
		goto W
	case 58:
		goto X
	case 87:
		goto Y
	}
	if ax == 0 {
		goto k
	}
	if T&-33 == 93 {
		goto Z
	}
k:
	di = *(*int32)(unsafe.Add(a, _consts[66]))
	if di <= c {
		k = -1
		goto l
	}
	iO = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(iO, float64(0)) != 0 {
		goto aa
	}
	hj = 0
	hk = *(*int32)(unsafe.Add(a, _consts[5]))
	iP = *(*float64)(unsafe.Add(a, _consts[67]))
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(hk+base.I32_trunc_sat_f64_u(iP)+c<<1)+4)))
	k = hl
l:
	a6 = 1
	*(*int32)(unsafe.Add(a, _consts[71])) = a6
	if k&-1024 != 55296 {
		h = k
		N = a6
		goto d
	}
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[70]))
	if hq&144 == hp {
		h = k
		N = a6
		goto d
	}
	a7 = 1
	a8 = c + a7
	if di <= a8 {
		h = k
		N = a7
		goto d
	}
	iR = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(iR, float64(0)) != 0 {
		goto ab
	}
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[5]))
	iS = *(*float64)(unsafe.Add(a, _consts[67]))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(hs+base.I32_trunc_sat_f64_u(iS)+a8<<1)+4)))
	a9 = ht
ac:
	if a9&64512 != 56320 {
		h = k
		N = a7
		goto d
	}
	dj = 2
	*(*int32)(unsafe.Add(a, _consts[71])) = dj
	h = k<<10 + a9 + -56613888
	N = dj
d:
	hx = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = N + c
	hy = m.G0
	ba = hy - 16
	m.G0 = ba
	hz = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if hz&2 != 0 {
		goto ad
	}
	hA = *(*int32)(unsafe.Add(a, _consts[5]))
	ds = hA
ae:
	hJ = 0
	dt = Fn1607(m, 1, hJ)
	a = m.M
	iX = *(*float64)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(ds+dt*24+base.I32_trunc_sat_f64_u(iX))+4)) = h
	du = dt
af:
	m.G0 = ba + 16
	hK = Fn1751(m, du)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	e = hK
b:
	m.G0 = b + 464
	return e
Q:
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[5]))
	ie = *(*float64)(unsafe.Add(a, _consts[67]))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el+base.I32_trunc_sat_f64_u(ie)+c)+4)))
	T = em
	goto j
m:
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d4
	d5 = 4676438457210372096
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d4
	Fn1718(m, O, b+144)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hW = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = W
	dv = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = dv + 1
	dw = Fn1607(m, 6, hW)
	a = m.M
	dx = au + dw*24
	iY = *(*float64)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(dx+base.I32_trunc_sat_f64_u(iY))+4)) = dv
	bc = Fn1608(m)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	iZ = *(*float64)(unsafe.Add(a, _consts[69]))
	dy = base.I32_trunc_sat_f64_u(iZ)
	av = dx + dy
	hY = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if hY != -1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bc
ah:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = bc
	h0 = 0
	O = *(*int32)(unsafe.Add(a, _consts[65]))
	h1 = *(*int32)(unsafe.Add(a, _consts[66]))
	if h1 <= O {
		goto m
	}
	h2 = 0
	i0 = *(*float64)(unsafe.Add(a, _consts[67]))
	dz = au + base.I32_trunc_sat_f64_u(i0)
	i1 = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(i1, float64(0)) != 0 {
		goto ai
	}
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(dz+O<<1)+4)))
	dA = h3
aj:
	if dA != 41 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = O + 1
	h5 = Fn1751(m, dw)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	e = h5
	goto b
c:
	d2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d2
	d3 = 4676448352815022080
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	Fn1718(m, t, b+16)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	d0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d0
	d1 = 4676493432791760896
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d1
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d0
	Fn1718(m, c, b)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dY
	dZ = 4676487935233622016
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dY
	Fn1718(m, c, b+224)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dW
	dX = 4676493432791760896
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dW
	Fn1718(m, c, b+208)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dU
	dV = 4676438457210372096
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dU
	Fn1718(m, ah, b+32)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dS
	dT = 4676459347931299840
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	Fn1718(m, aE, b+48)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dQ
	dR = 4676452750861533184
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dQ
	Fn1718(m, j, b+64)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dO
	dP = 4676438457210372096
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	Fn1718(m, u, b+96)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dM
	dN = 4676438457210372096
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dM
	Fn1718(m, aA, b+128)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dK
	dL = 4676438457210372096
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	Fn1718(m, X, b+80)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if ax != 0 {
		goto al
	}
	Fn1752(m, b+448)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(iN, float64(0)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = c
	goto k
T:
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dI
	dJ = 4676487935233622016
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dI
	Fn1718(m, c, b+192)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	f7 = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = c + 1
	if l&8 == f7 {
		goto ao
	}
	f8 = Fn1607(m, 3, 0)
	a = m.M
	f9 = Fn1751(m, f8)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	e = f9
	goto b
V:
	fS = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = c + 1
	if l&128 == fS {
		goto ap
	}
	aG = Fn1748(m)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dD
	fU = 0
	ia = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ia
	fV = 8
	ib = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dC
	iD = *(*float64)(unsafe.Add(a, _consts[73]))
	dE = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	bQ = Fn3801(m, b+176, b+160)
	a = m.M
	if bQ != 2 {
		bS = bQ
		goto aq
	}
	if dE == 2 {
		goto s
	}
	if dE&4294967167 != 67 {
		goto s
	}
	bR = base.I32_trunc_sat_f64_u(iD)
	if bR == 0 {
		aH = aG
		goto f
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[5]))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+bR)))
	bS = base.B2i32(fY == fW)
aq:
	if bS != 0 {
		aH = aG
		goto f
	}
s:
	fZ = Fn1618(m, aG)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = Fn1751(m, fZ)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	e = f1
	goto b
S:
	W = c + 1
	if W < g {
		goto ar
	}
	eB = *(*int32)(unsafe.Add(a, _consts[5]))
	au = eB
	goto n
W:
	U = c + 1
	if g <= U {
		V = -1
		goto t
	}
	ig = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(ig, float64(0)) != 0 {
		goto as
	}
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[5]))
	ih = *(*float64)(unsafe.Add(a, _consts[67]))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(eq+base.I32_trunc_sat_f64_u(ih)+U<<1)+4)))
	V = er
t:
	bi = l << 3 & 16
	if V == 66 {
		goto at
	}
	if V != 98 {
		goto au
	}
	bj = 2
	*(*int32)(unsafe.Add(a, _consts[65])) = c + bj
	ev = Fn1607(m, 4, bi|bj)
	a = m.M
	e = ev
	goto b
R:
	bh = 1
	*(*int32)(unsafe.Add(a, _consts[65])) = c + bh
	eo = Fn1607(m, 4, bg|bh)
	a = m.M
	e = eo
	goto b
X:
	*(*int32)(unsafe.Add(a, _consts[65])) = c + 1
	en = Fn1607(m, 4, bg)
	a = m.M
	e = en
	goto b
as:
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[5]))
	ii = *(*float64)(unsafe.Add(a, _consts[67]))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et+base.I32_trunc_sat_f64_u(ii)+U)+4)))
	V = eu
	goto t
au:
	*(*int32)(unsafe.Add(a, _consts[65])) = U
	ex = Fn1742(m)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = Fn1751(m, ex)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	e = ez
	goto b
at:
	*(*int32)(unsafe.Add(a, _consts[65])) = c + 2
	ew = Fn1607(m, 4, bi|3)
	a = m.M
	e = ew
	goto b
a:
	return 0
ar:
	aw = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(aw, float64(0)) != 0 {
		goto av
	}
	eC = 0
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	d6 = *(*float64)(unsafe.Add(a, _consts[67]))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(d6)+W<<1)+4)))
	bm = eD
	f = bk
	bd = d6
aw:
	if bm != 63 {
		au = f
		goto n
	}
	n = c + 2
	eG = base.B2i32(g <= n)
	if g <= n {
		goto ax
	}
	bn = f + base.I32_trunc_sat_f64_u(bd)
	if base.F64_eq(aw, float64(0)) != 0 {
		goto ay
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(bn+n<<1)+4)))
	ay = eH
az:
	switch ay + -33 {
	case 0, 28:
		goto aA
	default:
	case 27:
		goto aB
	}
ax:
	if g <= n {
		t = c
		goto c
	}
	ad = f + base.I32_trunc_sat_f64_u(bd)
	bB = 0
	i = n
	D = bB
	E = bB
	A = float64(0)
aC:
	if base.F64_ne(aw, float64(0)) != 0 {
		goto aD
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ad+i)+4)))
	ae = fy
aE:
	o = 8
	switch ae + -105 {
	case 0:
		bE = i
		d8 = A
		goto u
	case 1, 2, 3, 5, 6, 7, 8, 9:
		goto aF
	case 4:
		bF = i
		d9 = A
		goto v
	case 10:
		af = i
		j = o
		P = A
		goto e
	default:
	}
	if ae == 58 {
		goto aG
	}
aF:
	if base.F64_ne(A, float64(0)) != 0 {
		t = o
		goto c
	}
	if ae != 45 {
		t = o
		goto c
	}
	p = i + 1
	if g <= p {
		t = o
		goto c
	}
	if base.F64_eq(aw, float64(0)) != 0 {
		goto aH
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(ad+p<<1)+4)))
	bC = fA
aI:
	be = float64(1)
	bD = bC & 65535
	switch bD + -105 {
	case 0:
		bE = p
		d8 = be
		goto u
	case 1, 2, 3, 5, 6, 7, 8, 9:
		t = o
		goto c
	case 4:
		bF = p
		d9 = be
		goto v
	case 10:
		af = p
		j = o
		P = be
		goto e
	default:
	}
	if bD == 58 {
		goto aJ
	}
	t = o
	goto c
av:
	eE = 0
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	d7 = *(*float64)(unsafe.Add(a, _consts[67]))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bl+base.I32_trunc_sat_f64_u(d7)+W)+4)))
	bm = eF
	f = bl
	bd = d7
	goto aw
ay:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bn+n)+4)))
	ay = eI
	goto az
aB:
	Z = c + 3
	if g <= Z {
		goto w
	}
	eX = *(*int32)(unsafe.Add(a, _consts[66]))
	if eX <= Z {
		br = -1
		goto x
	}
	in = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(in, float64(0)) != 0 {
		goto aK
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[5]))
	io = *(*float64)(unsafe.Add(a, _consts[67]))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ+base.I32_trunc_sat_f64_u(io)+Z<<1)+4)))
	aa = e0
aL:
	if aa == 61 {
		goto aM
	}
	if aa != 33 {
		goto w
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[65])) = c + 4
	if aa == 33 {
		goto aN
	}
	bs = 2
aO:
	aA = Fn1607(m, 7, bs)
	a = m.M
	aB = Fn1608(m)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	iq = *(*float64)(unsafe.Add(a, _consts[69]))
	bt = base.I32_trunc_sat_f64_u(iq)
	ab = f + aA*24 + bt
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if e5 != -1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aB
aQ:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = aB
	e7 = 0
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	e8 = *(*int32)(unsafe.Add(a, _consts[66]))
	if e8 <= C {
		goto q
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[66]))
	if e9 <= C {
		bu = -1
		goto y
	}
	ir = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(ir, float64(0)) != 0 {
		goto aR
	}
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[5]))
	is = *(*float64)(unsafe.Add(a, _consts[67]))
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(fb+base.I32_trunc_sat_f64_u(is)+C<<1)+4)))
	bv = fc
aS:
	if bv != 41 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = C + 1
	e = aA
	goto b
aA:
	*(*int32)(unsafe.Add(a, _consts[65])) = c + 3
	X = Fn1607(m, 7, base.B2i32(ay == 33))
	a = m.M
	az = Fn1608(m)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ij = *(*float64)(unsafe.Add(a, _consts[69]))
	bo = base.I32_trunc_sat_f64_u(ij)
	Y = f + X*24 + bo
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if eK != -1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = az
aU:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = az
	eM = 0
	B = *(*int32)(unsafe.Add(a, _consts[65]))
	eN = *(*int32)(unsafe.Add(a, _consts[66]))
	if eN <= B {
		goto r
	}
	eO = *(*int32)(unsafe.Add(a, _consts[66]))
	if eO <= B {
		bp = -1
		goto z
	}
	ik = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(ik, float64(0)) != 0 {
		goto aV
	}
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[5]))
	il = *(*float64)(unsafe.Add(a, _consts[67]))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(eQ+base.I32_trunc_sat_f64_u(il)+B<<1)+4)))
	bq = eR
aW:
	if bq != 41 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = B + 1
	if ax != 0 {
		e = X
		goto b
	}
	eV = Fn1751(m, X)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	e = eV
	goto b
aT:
	eL = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(f+eL*24+bo)+16)) = az
	goto aU
z:
	bq = bp
	goto aW
aV:
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[5]))
	im = *(*float64)(unsafe.Add(a, _consts[67]))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT+base.I32_trunc_sat_f64_u(im)+B)+4)))
	bp = eU
	goto z
w:
	*(*int32)(unsafe.Add(a, _consts[65])) = n
	Fn1743(m, b+432)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = 0
	aC = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = aC + 1
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h9
	Fn1717(m, b+448, b+112, aC)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = 0
	bw = Fn1607(m, 6, fj)
	a = m.M
	bx = f + bw*24
	iu = *(*float64)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_trunc_sat_f64_u(iu))+4)) = aC
	aD = Fn1608(m)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	iv = *(*float64)(unsafe.Add(a, _consts[69]))
	by = base.I32_trunc_sat_f64_u(iv)
	ac = bx + by
	fl = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if fl != -1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
aY:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = aD
	fn = 0
	u = *(*int32)(unsafe.Add(a, _consts[65]))
	fo = *(*int32)(unsafe.Add(a, _consts[66]))
	if fo <= u {
		goto p
	}
	fp = *(*int32)(unsafe.Add(a, _consts[66]))
	if fp <= u {
		bz = -1
		goto A
	}
	iw = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(iw, float64(0)) != 0 {
		goto aZ
	}
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[5]))
	ix = *(*float64)(unsafe.Add(a, _consts[67]))
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(fr+base.I32_trunc_sat_f64_u(ix)+u<<1)+4)))
	bA = fs
a0:
	if bA != 41 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = u + 1
	fw = Fn1751(m, bw)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	e = fw
	goto b
x:
	aa = br
	goto aL
aK:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[5]))
	ip = *(*float64)(unsafe.Add(a, _consts[67]))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+base.I32_trunc_sat_f64_u(ip)+Z)+4)))
	br = e3
	goto x
aN:
	bs = 3
	goto aO
aP:
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	*(*int32)(unsafe.Add(a, uint32(f+e6*24+bt)+16)) = aB
	goto aQ
y:
	bv = bu
	goto aS
aR:
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[5]))
	it = *(*float64)(unsafe.Add(a, _consts[67]))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+base.I32_trunc_sat_f64_u(it)+C)+4)))
	bu = ff
	goto y
aX:
	fm = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	*(*int32)(unsafe.Add(a, uint32(f+fm*24+by)+16)) = aD
	goto aY
A:
	bA = bz
	goto a0
aZ:
	ft = 0
	fu = *(*int32)(unsafe.Add(a, _consts[5]))
	iy = *(*float64)(unsafe.Add(a, _consts[67]))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu+base.I32_trunc_sat_f64_u(iy)+u)+4)))
	bz = fv
	goto A
B:
	if aE != 0 {
		goto C
	}
	if E != 0 {
		goto C
	}
	if D == 0 {
		goto am
	}
C:
	fC = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = bK + 1
	*(*int32)(unsafe.Add(a, _consts[70])) = (l | E) & (D ^ -1)
	ag = Fn1608(m)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = l
	iz = *(*float64)(unsafe.Add(a, _consts[69]))
	bL = base.I32_trunc_sat_f64_u(iz)
	bM = f + ag*24 + bL
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if fF != 9 {
		ah = ag
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if aF == -1 {
		ah = ag
		goto D
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f+aF*24+bL)+16))
	if fG == -1 {
		goto a1
	}
	bN = ag
a2:
	ah = bN
D:
	fH = 0
	F = *(*int32)(unsafe.Add(a, _consts[65]))
	fI = *(*int32)(unsafe.Add(a, _consts[66]))
	if fI <= F {
		goto o
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[66]))
	if fJ <= F {
		bO = -1
		goto E
	}
	iA = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(iA, float64(0)) != 0 {
		goto a3
	}
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[5]))
	iB = *(*float64)(unsafe.Add(a, _consts[67]))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(fL+base.I32_trunc_sat_f64_u(iB)+F<<1)+4)))
	bP = fM
a4:
	if bP != 41 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = F + 1
	fQ = Fn1751(m, ah)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	e = fQ
	goto b
aJ:
	bK = p
	aE = 0
	goto B
aG:
	bK = i
	aE = base.F64_eq(A, float64(0))
	goto B
aD:
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(ad+i<<1)+4)))
	ae = fz
	goto aE
e:
	if j&(D|E) != 0 {
		goto an
	}
	bG = base.F64_ne(P, float64(0))
	if bG != 0 {
		goto a5
	}
	bH = 0
a6:
	if bG != 0 {
		goto a7
	}
	bI = j
a8:
	bJ = af + 1
	if bJ < g {
		i = bJ
		D = bH | D
		E = bI | E
		A = P
		goto aC
	}
	t = j
	goto c
v:
	af = bF
	j = 4
	P = d9
	goto e
u:
	af = bE
	j = 2
	P = d8
	goto e
aH:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ad+p)+4)))
	bC = fB
	goto aI
a5:
	bH = j
	goto a6
a7:
	bI = 0
	goto a8
a1:
	bN = aF
	goto a2
E:
	bP = bO
	goto a4
a3:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[5]))
	iC = *(*float64)(unsafe.Add(a, _consts[67]))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+base.I32_trunc_sat_f64_u(iC)+F)+4)))
	bO = fP
	goto E
f:
	f5 = Fn1751(m, aH)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	e = f5
	goto b
ap:
	f3 = Fn1744(m)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	aH = f3
	goto f
ao:
	gb = 0
	d = *(*int32)(unsafe.Add(a, _consts[75]))
	bT = b + 448
	bU = (d + 1) << 3
	aI = *(*int32)(unsafe.Add(a, _consts[76]))
	if bU <= aI {
		goto a9
	}
	if aI != 0 {
		goto ba
	}
	Q = float64(4096)
bb:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto F
	}
	bV = base.I32_trunc_sat_f64_s(Q)
bc:
	q = bV
bd:
	if q < bU {
		q = q << 1
		goto bd
	}
	if uint32(q) < 8193 {
		goto be
	}
	gd = Fn3696(m, q, 0)
	a = m.M
	G = gd
g:
	bX = 2147483647
	if uint32(G) < uint32(bX) {
		goto bf
	}
	aK = bX
bg:
	ea = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(ea, float64(0)) != 0 {
		goto G
	}
	gl = 0
	gm = *(*int32)(unsafe.Add(a, _consts[75]))
	bY = gm << 3
	if bY == gl {
		goto G
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, bZ+aK, bZ+base.I32_trunc_sat_f64_u(ea), bY)
G:
	*(*int64)(unsafe.Add(a, _consts[78])) = 195
	gn = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(aK)
	*(*int32)(unsafe.Add(a, _consts[76])) = q
a9:
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = dF
	*(*int64)(unsafe.Add(a, uint32(bT))) = dF
	gp = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	gq = *(*int32)(unsafe.Add(a, _consts[75]))
	iE = *(*float64)(unsafe.Add(a, _consts[77]))
	b0 = gq<<3 + base.I32_trunc_sat_f64_u(iE)
	b1 = 2147483647
	if uint32(b0) < uint32(b1) {
		goto bh
	}
	b2 = b1
bi:
	*(*int64)(unsafe.Add(a, uint32(H+b2))) = 42949672970
	gr = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = b3 + 1
	b4 = b + 448
	b5 = (b3 + 2) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[76]))
	if b5 <= aL {
		goto bj
	}
	if aL != 0 {
		goto bk
	}
	R = float64(4096)
bl:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto H
	}
	b6 = base.I32_trunc_sat_f64_s(R)
bm:
	r = b6
bn:
	if r < b5 {
		r = r << 1
		goto bn
	}
	if uint32(r) < 8193 {
		goto bo
	}
	gt = Fn3696(m, r, 0)
	a = m.M
	I = gt
h:
	b8 = 2147483647
	if uint32(I) < uint32(b8) {
		goto bp
	}
	aN = b8
bq:
	eb = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(eb, float64(0)) != 0 {
		goto I
	}
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[75]))
	b9 = gC << 3
	if b9 == gB {
		goto I
	}
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, ca+aN, ca+base.I32_trunc_sat_f64_u(eb), b9)
I:
	*(*int64)(unsafe.Add(a, _consts[78])) = 195
	gD = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, _consts[76])) = r
bj:
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(b4))) = dG
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[75]))
	iF = *(*float64)(unsafe.Add(a, _consts[77]))
	cb = gF<<3 + base.I32_trunc_sat_f64_u(iF)
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto br
	}
	cd = cc
bs:
	*(*int64)(unsafe.Add(a, uint32(H+cd))) = 55834574861
	gG = 0
	ce = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = ce + 1
	cf = b + 448
	cg = (ce + 2) << 3
	aO = *(*int32)(unsafe.Add(a, _consts[76]))
	if cg <= aO {
		goto bt
	}
	if aO != 0 {
		goto bu
	}
	S = float64(4096)
bv:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto J
	}
	ch = base.I32_trunc_sat_f64_s(S)
bw:
	s = ch
bx:
	if s < cg {
		s = s << 1
		goto bx
	}
	if uint32(s) < 8193 {
		goto by
	}
	gI = Fn3696(m, s, 0)
	a = m.M
	J = gI
i:
	cj = 2147483647
	if uint32(J) < uint32(cj) {
		goto bz
	}
	aQ = cj
bA:
	ec = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto K
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[75]))
	ck = gR << 3
	if ck == gQ {
		goto K
	}
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, cl+aQ, cl+base.I32_trunc_sat_f64_u(ec), ck)
K:
	*(*int64)(unsafe.Add(a, _consts[78])) = 195
	gS = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(aQ)
	*(*int32)(unsafe.Add(a, _consts[76])) = s
bt:
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(cf)+8)) = dH
	*(*int64)(unsafe.Add(a, uint32(cf))) = dH
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[75]))
	iG = *(*float64)(unsafe.Add(a, _consts[77]))
	cm = gU<<3 + base.I32_trunc_sat_f64_u(iG)
	cn = 2147483647
	if uint32(cm) < uint32(cn) {
		goto bB
	}
	co = cn
bC:
	*(*int64)(unsafe.Add(a, uint32(H+co))) = 35360465756200
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = gW + 1
	cp = 3 + d
	gX = 0
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	iH = *(*float64)(unsafe.Add(a, _consts[77]))
	aS = base.I32_trunc_sat_f64_u(iH)
	cq = aR + aS
	y = d + 1
bD:
	aT = y << 3
	cr = cq + aT
	gY = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if y <= d {
		aU = aT
		goto L
	}
	K = aT
	ct = y + -1
bE:
	cu = cq + K
	cv = *(*int32)(unsafe.Add(a, uint32(cu+-8)))
	if cv <= cs {
		aU = K
		goto L
	}
	cw = aS + K
	cx = 2147483647
	if uint32(cw) < uint32(cx) {
		goto bF
	}
	cy = cx
bG:
	cz = aR + cy
	gZ = *(*int32)(unsafe.Add(a, uint32(cu+-4)))
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = gZ
	*(*int32)(unsafe.Add(a, uint32(cz))) = cv
	cA = K + -8
	cB = ct + -1
	if d <= cB {
		K = cA
		ct = cB
		goto bE
	}
	aU = cA
L:
	cC = aU + aS
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto bH
	}
	cE = cD
bI:
	cF = aR + cE
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = gY
	*(*int32)(unsafe.Add(a, uint32(cF))) = cs
	cG = y + 1
	if cG < y {
		goto bJ
	}
	aV = cG
bK:
	if aV < cp {
		y = aV
		goto bD
	}
	g0 = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	iI = *(*float64)(unsafe.Add(a, _consts[77]))
	am = base.I32_trunc_sat_f64_u(iI)
	cH = al + am
	an = al + (am + d<<3)
	z = d
	cI = d
bL:
	aW = z << 3
	aX = *(*int32)(unsafe.Add(a, uint32(an+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if z <= d {
		goto M
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cH+aW+-4)))
	if cK+1 < cJ {
		goto M
	}
	if aX <= cK {
		L = z
		goto N
	}
	cL = aW + -8
	g1 = *(*int32)(unsafe.Add(a, uint32(cH+cL)))
	cM = cL + am
	cN = 2147483647
	if uint32(cM) < uint32(cN) {
		goto bM
	}
	cO = cN
bN:
	cP = al + cO
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cP))) = g1
	L = z
N:
	cU = cI + 1
	if cU < cp {
		an = an + 8
		z = L
		cI = cU
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = L
	aY = L - d
	aZ = 1114111
	g2 = 0
	g3 = m.G0
	ao = g3 - 16
	m.G0 = ao
	a0 = *(*int32)(unsafe.Add(a, _consts[75]))
	if aY < 1 {
		ar = g2
		a4 = a0
		goto O
	}
	g4 = 0
	cV = *(*int32)(unsafe.Add(a, _consts[5]))
	iJ = *(*float64)(unsafe.Add(a, _consts[77]))
	ap = cV + d<<3
	a1 = d + 1
	a2 = g4
	cW = a0
	bf = iJ
bO:
	cX = base.I32_trunc_sat_f64_u(bf)
	cY = *(*int32)(unsafe.Add(a, uint32(ap+cX)))
	if cY <= a2 {
		aq = cW
		ee = bf
		c5 = cX
		goto bP
	}
	Fn1609(m, ao, 1)
	a = m.M
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[75]))
	ed = *(*float64)(unsafe.Add(a, _consts[77]))
	cZ = base.I32_trunc_sat_f64_u(ed)
	c0 = g6<<3 + cZ
	c1 = 2147483647
	if uint32(c0) < uint32(c1) {
		goto bQ
	}
	c2 = c1
bR:
	c3 = cV + c2
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = a2
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[75]))
	c4 = g8 + 1
	*(*int32)(unsafe.Add(a, _consts[75])) = c4
	aq = c4
	ee = ed
	c5 = cZ
bP:
	c6 = *(*int32)(unsafe.Add(a, uint32(ap+c5+4)))
	a3 = c6 + 1
	if aZ <= c6 {
		ar = a3
		a4 = aq
		goto O
	}
	if a1 < aY+d {
		ap = ap + 8
		a1 = a1 + 1
		a2 = a3
		cW = aq
		bf = ee
		goto bO
	}
	ar = a3
	a4 = aq
O:
	if aZ < ar {
		dc = a4
		goto bS
	}
	Fn1609(m, ao, 1)
	a = m.M
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[5]))
	hb = *(*int32)(unsafe.Add(a, _consts[75]))
	iK = *(*float64)(unsafe.Add(a, _consts[77]))
	c7 = hb<<3 + base.I32_trunc_sat_f64_u(iK)
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto bT
	}
	c9 = c8
bU:
	da = ha + c9
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(da))) = ar
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[75]))
	db = hd + 1
	*(*int32)(unsafe.Add(a, _consts[75])) = db
	dc = db
bS:
	m.G0 = ao + 16
	a5 = dc - a0
	dd = a5 << 3
	if dd == 0 {
		goto bV
	}
	iL = *(*float64)(unsafe.Add(a, _consts[77]))
	de = H + base.I32_trunc_sat_f64_u(iL)
	df = 3
	base.MemoryCopy(m, de+d<<(uint(df)%32), de+(aY+d)<<(uint(df)%32), dd)
bV:
	he = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = a5 + d
	dg = Fn1607(m, 2, he)
	a = m.M
	iM = *(*float64)(unsafe.Add(a, _consts[69]))
	dh = H + dg*24 + base.I32_trunc_sat_f64_u(iM)
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = d
	hf = Fn1751(m, dg)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	e = hf
	goto b
F:
	gc = Fn3683(m, Q)
	a = m.M
	bV = gc
	goto bc
ba:
	Q = base.F64_convert_i32_s(aI)
	goto bb
be:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[79]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[37]))))
	aJ = bW * 12
	v = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[38])))
	ge = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[39])))
	if uint32(ge) <= uint32(v) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[38]))) = v + ai
	gf = 0
	gg = *(*int32)(unsafe.Add(a, _consts[40]))
	gh = 254
	*(*uint8)(unsafe.Add(a, uint32(gg+int32(uint32(v)>>4)))) = uint8(gh)
	if ai == gf {
		G = v
		goto g
	}
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, gj+v, gi, ai)
	G = v
	goto g
bW:
	gk = Fn3696(m, ai, 0)
	a = m.M
	G = gk
	goto g
bf:
	aK = G
	goto bg
bh:
	b2 = b0
	goto bi
H:
	gs = Fn3683(m, R)
	a = m.M
	b6 = gs
	goto bm
bk:
	R = base.F64_convert_i32_s(aL)
	goto bl
bo:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[79]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[37]))))
	aM = b7 * 12
	w = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[38])))
	gu = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[39])))
	if uint32(gu) <= uint32(w) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[38]))) = w + aj
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[40]))
	gx = 254
	*(*uint8)(unsafe.Add(a, uint32(gw+int32(uint32(w)>>4)))) = uint8(gx)
	if aj == gv {
		I = w
		goto h
	}
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, gz+w, gy, aj)
	I = w
	goto h
bX:
	gA = Fn3696(m, aj, 0)
	a = m.M
	I = gA
	goto h
bp:
	aN = I
	goto bq
br:
	cd = cb
	goto bs
J:
	gH = Fn3683(m, S)
	a = m.M
	ch = gH
	goto bw
bu:
	S = base.F64_convert_i32_s(aO)
	goto bv
by:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[79]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[37]))))
	aP = ci * 12
	x = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[38])))
	gJ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[39])))
	if uint32(gJ) <= uint32(x) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[38]))) = x + ak
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[40]))
	gM = 254
	*(*uint8)(unsafe.Add(a, uint32(gL+int32(uint32(x)>>4)))) = uint8(gM)
	if ak == gK {
		J = x
		goto i
	}
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, gO+x, gN, ak)
	J = x
	goto i
bY:
	gP = Fn3696(m, ak, 0)
	a = m.M
	J = gP
	goto i
bz:
	aQ = J
	goto bA
bB:
	co = cm
	goto bC
bF:
	cy = cw
	goto bG
bH:
	cE = cC
	goto bI
bJ:
	aV = 2147483647
	goto bK
M:
	cQ = aW + am
	cR = 2147483647
	if uint32(cQ) < uint32(cR) {
		goto bZ
	}
	cS = cR
b0:
	cT = al + cS
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cT))) = cJ
	L = z + 1
	goto N
bM:
	cO = cM
	goto bN
bZ:
	cS = cQ
	goto b0
bQ:
	c2 = c0
	goto bR
bT:
	c9 = c7
	goto bU
aa:
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[5]))
	iQ = *(*float64)(unsafe.Add(a, _consts[67]))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn+base.I32_trunc_sat_f64_u(iQ)+c)+4)))
	k = ho
	goto l
ab:
	hu = 0
	hv = *(*int32)(unsafe.Add(a, _consts[5]))
	iT = *(*float64)(unsafe.Add(a, _consts[67]))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv+base.I32_trunc_sat_f64_u(iT)+a8)+4)))
	a9 = hw
	goto ac
ad:
	hB = 0
	as = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn1609(m, ba, 1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	hC = *(*int32)(unsafe.Add(a, _consts[75]))
	iU = *(*float64)(unsafe.Add(a, _consts[77]))
	dk = hC<<3 + base.I32_trunc_sat_f64_u(iU)
	dl = 2147483647
	if uint32(dk) < uint32(dl) {
		goto b1
	}
	dm = dl
b2:
	dn = at + dm
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(dn))) = h
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[75]))
	bb = 1
	*(*int32)(unsafe.Add(a, _consts[75])) = hE + bb
	hF = *(*int32)(unsafe.Add(a, _consts[70]))
	do = Fn1722(m, as, bb, base.B2i32(hF&144 == hD))
	a = m.M
	if bb < do {
		goto P
	}
	iV = *(*float64)(unsafe.Add(a, _consts[77]))
	dp = at + base.I32_trunc_sat_f64_u(iV) + as<<3
	hG = *(*int32)(unsafe.Add(a, uint32(dp)))
	if hG != h {
		goto P
	}
	hH = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if hH == h {
		goto b3
	}
P:
	hI = 0
	dq = Fn1607(m, 2, hI)
	a = m.M
	iW = *(*float64)(unsafe.Add(a, _consts[69]))
	dr = at + dq*24 + base.I32_trunc_sat_f64_u(iW)
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = as
	du = dq
	goto af
b1:
	dm = dk
	goto b2
b3:
	*(*int32)(unsafe.Add(a, _consts[75])) = as
	ds = at
	goto ae
ag:
	hZ = *(*int32)(unsafe.Add(a, uint32(av)+20))
	*(*int32)(unsafe.Add(a, uint32(au+hZ*24+dy)+16)) = bc
	goto ah
ai:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(dz+O)+4)))
	dA = h4
	goto aj
}
func Fn1890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn1770(m, b+944, b+48, b+32, b+16, b)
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
	fA = Fn3787(m, b+832, b+816)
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
	Fn1798(m, l0, b+752, b+736, b+720)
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
	Fn1769(m, b+928, b+512)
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
	Fn1770(m, b+944, b+480, b+464, b+448, b+432)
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
	Fn1816(m, b+848, b+800, b+784)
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
	Fn1767(m, b+896, b+768)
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
	cX = *(*int32)(unsafe.Add(a, _consts[80]))
	if cX == hb {
		goto f
	}
	cY = int32(uint32(g) >> 4)
	if uint32(g) < uint32(cX) {
		goto al
	}
	hc = *(*int32)(unsafe.Add(a, _consts[81]))
	cZ = int32(uint32(g) >> 5)
	c0 = hc + cZ&134217472 + cZ&224
	fs = *(*int64)(unsafe.Add(a, uint32(c0)))
	ft = *(*int64)(unsafe.Add(a, uint32(c0)+16))
	if fs&(int64(1)<<(uint(base.I64_extend_i32_u(cY))%64))&(ft^-1) == 0 {
		goto am
	}
al:
	hd = *(*int32)(unsafe.Add(a, _consts[82]))
	he = 1
	*(*uint8)(unsafe.Add(a, uint32(hd+int32(uint32(g)>>9)))) = uint8(he)
am:
	hf = *(*int32)(unsafe.Add(a, _consts[40]))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(hf+cY))))
	if c1 == 7 {
		goto f
	}
	if c1 == 246 {
		goto f
	}
	hg = 7
	hh = *(*int32)(unsafe.Add(a, _consts[83]))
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
	Fn1817(m, b+944, b+128)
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
	gY = *(*int32)(unsafe.Add(a, _consts[84]))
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
	Fn3694(m, 42, 6376)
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
	gS = *(*int32)(unsafe.Add(a, _consts[84]))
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
	fZ = *(*int32)(unsafe.Add(a, _consts[84]))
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
	fK = Fn3787(m, b+624, b+608)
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
	fW = Fn3787(m, b+656, b+640)
	a = m.M
	if fW != 0 {
		k = an
		goto h
	}
a4:
	bD = v + 1
	goto a1
z:
	fN = Fn3683(m, D)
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
	bI = *(*int32)(unsafe.Add(a, _consts[84]))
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
	f7 = Fn3787(m, b+704, b+688)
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
	bN = Fn2050(m, bK, N, l4)
	a = m.M
	if bN == 0 {
		goto d
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[84]))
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
	Fn1769(m, b+928, b+544)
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
	Fn1767(m, b+944, b+496)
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
	Fn1880(m, b+944, i)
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
	Fn1767(m, b+944, b+528)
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
	Fn1769(m, b+928, b+240)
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
	Fn1770(m, b+944, b+208, b+192, b+176, b+160)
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
	Fn1767(m, b+880, b+416)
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
	gD = *(*int32)(unsafe.Add(a, _consts[84]))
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
	gn = Fn3787(m, b+320, b+304)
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
	gA = Fn3787(m, b+352, b+336)
	a = m.M
	if gA != 0 {
		o = aC
		goto i
	}
bH:
	ci = z + 1
	goto bE
K:
	gr = Fn3683(m, E)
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
	cn = *(*int32)(unsafe.Add(a, _consts[84]))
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
	gL = Fn3787(m, b+400, b+384)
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
	cs = Fn2050(m, cp, W, l4)
	a = m.M
	if cs == 0 {
		goto c
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[84]))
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
	Fn1767(m, b+944, b+224)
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
	Fn1767(m, b+944, b+144)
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
	Fn2464(m, b+944, b+592, b+576, b+560)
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
	Fn2464(m, b+944, b+288, b+272, b+256)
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
	g8 = Fn1532(m, b+80, b+64, l4, 14)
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
	Fn1767(m, b+928, b+96)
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
	g4 = Fn3680(m, b+112)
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
	hp = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*uint8)(unsafe.Add(a, uint32(hp+int32(uint32(g)>>4)))) = uint8(hg)
	goto f
ao:
	if g&8191 != 0 {
		goto f
	}
	goto N
an:
	hj = 0
	hk = *(*int32)(unsafe.Add(a, _consts[85]))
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
func Fn2251(m *base.Module, l0 int32, l1 int32) {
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
	Fn1427(m, b+1360)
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
	Fn2470(m, b+1328, b+1024, b+1008)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aJ
	aK = 4690118031127347200
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aJ
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c0
	Fn2240(m, b+1344, b+992, b+976)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[37]))))
	N = ag * 12
	C = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[38])))
	bu = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	if uint32(bu) <= uint32(C) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[38]))) = C + ah
	bv = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn2157(m, b+1280, b+816, k)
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
	bx = Fn3696(m, ah, 72)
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
	Fn2465(m, b+3456, b+960)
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
	bD = Fn3800(m, b+944, b+928)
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
	Fn1679(m, b+3456, b+880, b+864)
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
	Fn2471(m, b+1296, b+848, b+832)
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
	Fn2471(m, b+3456, b+912, b+896)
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
	Fn2465(m, b+3456, b+800)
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
	Fn2465(m, b+3456, b+784)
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
	Fn2157(m, b+3456, b+640, l)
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
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[37]))))
	O = ap * 12
	E = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	if uint32(b3) <= uint32(E) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[38]))) = E + aq
	b4 = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn1427(m, b+3456)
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
	Fn2466(m, b+3424, b+320, b+304, b+288)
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
	bU = Fn3800(m, b+768, b+752)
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
	Fn1679(m, b+3456, b+704, b+688)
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
	Fn2471(m, b+3456, b+672, b+656)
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
	Fn2471(m, b+3456, b+736, b+720)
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
	b6 = Fn3696(m, aq, 72)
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
	Fn2465(m, b+3456, b+624)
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
	ca = Fn3800(m, b+608, b+592)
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
	Fn1679(m, b+3456, b+544, b+528)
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
	Fn2471(m, b+1232, b+512, b+496)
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
	Fn2157(m, b+3456, b+480, n)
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
	Fn2471(m, b+3456, b+576, b+560)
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
	Fn2465(m, b+3456, b+464)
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
	Fn1679(m, b+3456, b+416, b+400)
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
	Fn2471(m, b+3456, b+384, b+368)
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
	Fn2157(m, b+3456, b+352, o)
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
	Fn2471(m, b+3456, b+448, b+432)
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
	Fn2465(m, b+3440, b+336)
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
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[37]))))
	R = aE * 12
	G = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	cM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	if uint32(cM) <= uint32(G) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38]))) = G + aF
	cN = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn3768(m, w, 0, b+272)
	a = m.M
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a4
	a5 = 4690118031127347200
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fk
	Fn2269(m, b+1056, b+256, b+240)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fm
	Fn3771(m, w, 1, b+224)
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
	Fn1427(m, b+3456)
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
	Fn2466(m, b+3424, b+192, b+176, b+160)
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
	Fn2471(m, b+3456, b+144, b+128)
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
	Fn2157(m, b+3456, b+112, p)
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
	cK = Fn3787(m, b+16, b)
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
	Fn1679(m, b+3456, b+64, b+48)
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
	Fn2157(m, b+3456, b+32, 0)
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
	Fn2471(m, b+3456, b+96, b+80)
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
	cP = Fn3696(m, aF, 72)
	a = m.M
	w = cP
	goto a6
a7:
	fo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fp
	Fn2465(m, b+3440, b+208)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto N
	goto N
}
func Fn2318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn1427(m, a+2112)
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
	bM = *(*int64)(unsafe.Add(b, _consts[87]))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bM
	bN = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	bP = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bO
	Fn1777(m, a+2048, a+1456, a+1440, 132808088)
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
	Fn2464(m, a+2080, a+1424, a+1408, a+1392)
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
	Fn2248(m, a+2032, a+1376)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = b1
	Fn2273(m, a+4224, a+1360)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(l5))) = b3
	E = 9
	Fn1511(m, a+4224, E)
	b = m.M
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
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
	F = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[91])))
	if F != 0 {
		goto i
	}
	aY = Fn3774(m, 457392)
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
	Fn2020(m, a+4224, a+1344, 1701224, a+1328)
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
	a0 = Fn3774(m, 457480)
	b = m.M
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = i
	S = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = S
	T = 4691598523534147584
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = T
	U = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = i
	V = 4691598111217287168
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
	Fn2241(m, a+2000, a+1312, a+1296, a+1280, a+1264, a+1248)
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
	Fn1559(m, a+4224, a+1232, 457216, a+1216, 1701296, 1)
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
	Fn1427(m, a+4224)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
d:
	a5 = Fn3774(m, 457568)
	b = m.M
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = j
	W = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = W
	X = 4691603608775426048
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = X
	Y = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = j
	Z = 4691604295970193408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = Z
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = base.F64_convert_i32_u(a5)
	ck = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	cl = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = W
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = j
	Fn2241(m, a+1824, a+1200, a+1184, a+1168, a+1152, a+1136)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = co
	aa = 4690650881949958144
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
	Fn2277(m, a+2064, a+1120, a+1104, a+1088)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	G = 4
	Fn1511(m, a+4224, G)
	b = m.M
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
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
	H = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[100])))
	if H != 0 {
		goto k
	}
	a9 = Fn3774(m, 457600)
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
	Fn2020(m, a+4224, a+1072, 1701368, a+1056)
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
	ae = 4690657479019724800
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ae
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = s
	af = 4690645796708679680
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
	Fn2241(m, a+1968, a+1040, a+1024, a+1008, a+992, a+976)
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
	I = int32(*(*uint8)(unsafe.Add(b, _consts[58])))
	J = 72
	K = int32(*(*uint16)(unsafe.Add(b, uint32(I<<1)+uint32(_consts[37]))))
	z = I * 12
	o = *(*int32)(unsafe.Add(b, uint32(z)+uint32(_consts[38])))
	bd = *(*int32)(unsafe.Add(b, uint32(z)+uint32(_consts[39])))
	if uint32(bd) <= uint32(o) {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(z)+uint32(_consts[38]))) = o + K
	be = *(*int32)(unsafe.Add(b, _consts[40]))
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
	Fn3768(m, n, L, a+960)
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
	Fn1657(m, a+4224, a+944, a+928, a+912, a+896)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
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
	Fn1559(m, a+4224, a+880, 401944, a+864, 1701440, 1)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cO
	bi = Fn3774(m, 457648)
	b = m.M
	ah = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ah
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_u(bi)
	ai = 4690656242069143552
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
	Fn2241(m, a+4224, a+848, a+832, a+816, a+800, a+784)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = al
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ak
	Fn1559(m, a+4224, a+768, 401936, a+752, 1701512, 1)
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
	bl = Fn3774(m, 457776)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_u(bl)
	am = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = an
	ao = 4692276647330578432
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ao
	ap = 4690144969162227712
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
	Fn2252(m, a+1952, a+736, a+720, a+704, a+688, a+672)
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
	Fn3806(m, a+2064, a+656, 401472, 1717504)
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
	Fn1559(m, a+4224, a+640, 401472, a+624, 1701728, 1)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dc
	dd = *(*int64)(unsafe.Add(b, _consts[101]))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dd
	de = *(*int64)(unsafe.Add(b, _consts[102]))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dg
	Fn3806(m, a+4224, a+608, 457200, 1717576)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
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
	Fn2464(m, a+4224, a+592, a+576, a+560)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = at
	Fn3806(m, a+1936, a+544, 370808, 1717648)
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
	Fn1559(m, a+4224, a+528, 457200, a+512, 1701800, 1)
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
	Fn3806(m, a+4224, a+496, 401912, 1717720)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = av
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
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
	Fn1559(m, a+4224, a+464, 402056, a+448, 1701872, 1)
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
	Fn3806(m, a+4224, a+432, 401944, 1717864)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ay
	bx = Fn3786(m, a+416, 560, 4)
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
	Fn1559(m, a+4224, a+400, 402440, a+384, 1701944, 1)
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
	Fn3806(m, a+4224, a+368, 401936, 1717936)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aC
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aB
	Fn1559(m, a+4224, a+352, 402368, a+336, 1702016, 1)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dM
	bB = Fn3774(m, 458008)
	b = m.M
	aD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aD
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(bB)
	aE = 4691600997435310080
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
	Fn2241(m, a+4224, a+320, a+304, a+288, a+272, a+256)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	N = base.I32_wrap_i64(aG) | base.I32_trunc_sat_f64_u(aO)
	if N != 0 {
		goto r
	}
	aP = float64(370896)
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
	Fn1559(m, a+4224, a+240, 457360, a+224, 1702088, 1)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dS
	aJ = 4691598798412054528
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aJ
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = y
	aK = 4690645796708679680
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
	Fn2241(m, a+4224, a+208, a+192, a+176, a+160, a+144)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aN
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aM
	Fn1559(m, a+4224, a+128, 457232, a+112, 1702160, 1)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = 4691612954624262144
	if 33030144 <= uint32(a+4224) {
		goto f
	}
	bG = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bG-(a+4224)) < 131073 {
		goto f
	}
	Fn1427(m, a+4224)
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
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d0
	Fn1559(m, a+4208, a+96, 401456, a+80, 1711448, 1)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, _consts[103]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d1
	d2 = *(*int64)(unsafe.Add(b, _consts[104]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d6
	Fn2226(m, a+4208, a+64, a+48, a+32)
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
	bf = Fn3696(m, K, J)
	b = m.M
	n = bf
	goto p
e:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dt
	Fn3806(m, a+4224, a+480, 401912, 1717792)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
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
	Fn3694(m, 42, 363568)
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
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1427(m, b+1856)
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
	Fn3806(m, b+1792, b+128, 2904, 1724272)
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
	Fn2463(m, b+1744, b+112, b+96, b+80)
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
	Fn1782(m, b+1840, b+208)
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
	Fn1756(m, b+1840, b+400)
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
	Fn2074(m, b+1808, b+608)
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
	Fn2131(m, b+1840, b+800)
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
	Fn1939(m, b+1840, b+1056)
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
	Fn1867(m, b+1840, b+1264, b+1248)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[105]))
	bK = Fn3668(m, bJ, 33561868, t)
	a = m.M
	Fn2089(m)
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
	bG = *(*int32)(unsafe.Add(a, _consts[105]))
	bH = Fn3668(m, bG, 33561868, s)
	a = m.M
	Fn2089(m)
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
	bD = *(*int32)(unsafe.Add(a, _consts[105]))
	bE = Fn3668(m, bD, 33561868, r)
	a = m.M
	Fn2089(m)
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
	bA = *(*int32)(unsafe.Add(a, _consts[105]))
	bB = Fn3668(m, bA, 33561868, q)
	a = m.M
	Fn2089(m)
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
	bx = *(*int32)(unsafe.Add(a, _consts[105]))
	by = Fn3668(m, bx, 33561868, p)
	a = m.M
	Fn2089(m)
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
	bu = *(*int32)(unsafe.Add(a, _consts[105]))
	bv = Fn3668(m, bu, 33561868, o)
	a = m.M
	Fn2089(m)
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
	br = *(*int32)(unsafe.Add(a, _consts[105]))
	bs = Fn3668(m, br, 33561868, n)
	a = m.M
	Fn2089(m)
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
	bo = *(*int32)(unsafe.Add(a, _consts[105]))
	bp = Fn3668(m, bo, 33561868, l)
	a = m.M
	Fn2089(m)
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
	Fn3806(m, b+1824, b+1632, 2904, 1721752)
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
	Fn2463(m, b+1744, b+1616, b+1600, b+1584)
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
	Fn1526(m, l0, b+1456)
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
	Fn1927(m, b+1664, b+1440)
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
	Fn1927(m, b+1680, b+1232)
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
	Fn2009(m, l0, b+1024)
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
	Fn2079(m, l0, b+1008)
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
	Fn2227(m, l0, b+992)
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
	Fn1927(m, b+1696, b+976)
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
	Fn1927(m, b+1712, b+784)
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
	Fn1669(m, l0, b+592)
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
	Fn1927(m, b+1728, b+576)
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
	Fn1927(m, b+1760, b+384)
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
	Fn1757(m, l0, b+192)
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
	Fn1939(m, l0, b+176)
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
	Fn1867(m, l0, b+160, b+144)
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
	Fn3806(m, b+1824, b+352, 2904, 1721392)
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
	Fn2463(m, b+1744, b+336, b+320, b+304)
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
	am = Fn3680(m, b+368)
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
	if 2646 <= uint32(w) {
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
	ar = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[106])))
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
	Fn3806(m, b+1824, b+544, 2904, 1721464)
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
	Fn2463(m, b+1744, b+528, b+512, b+496)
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
	at = Fn3680(m, b+560)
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
	if 2646 <= uint32(y) {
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
	ay = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[106])))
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
	Fn3806(m, b+1776, b+752, 2904, 1724200)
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
	Fn2463(m, b+1744, b+736, b+720, b+704)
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
	aB = Fn3680(m, b+768)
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
	if 2646 <= uint32(A) {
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
	aG = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[106])))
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
	Fn3806(m, b+1824, b+944, 2904, 1721536)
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
	Fn2463(m, b+1744, b+928, b+912, b+896)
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
	aI = Fn3680(m, b+960)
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
	if 2646 <= uint32(C) {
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
	aN = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[106])))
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
	Fn3806(m, b+1824, b+1200, 2904, 1721608)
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
	Fn2463(m, b+1744, b+1184, b+1168, b+1152)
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
	aS = Fn3680(m, b+1216)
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
	if 2646 <= uint32(E) {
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
	aX = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[106])))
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
	Fn3806(m, b+1824, b+1408, 2904, 1721680)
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
	Fn2463(m, b+1744, b+1392, b+1376, b+1360)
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
	aZ = Fn3680(m, b+1424)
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
	if 2646 <= uint32(G) {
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
	a4 = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[106])))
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
	Fn2077(m, b+3936, b+1472)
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
	Fn1936(m, b+1840, b+1488)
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
	if 2646 <= uint32(J) {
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
	be = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[106])))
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
	if 2646 <= uint32(L) {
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
	bl = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[106])))
	m.T0[bl].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(K)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3679(m *base.Module, l0 int32) {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, _consts[107]))
	if a != 0 {
		m.T0[a].(func(*base.Module, int32))(m, l0)
		b = m.M
		c = m.ExcPending
		if c != 0 {
			return
		}
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}

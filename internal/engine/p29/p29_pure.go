package p29

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p28"
	"math"
	"unsafe"
)

func Fn108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var t, u, v, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, w, a3, x, y, k, h int32
	var a4, a5, a6, a7, i, a8, a9, j, z, A, B, C, e, ba, D, bb int32
	var bc, d, bd, g, l, E, n, be, bf, bg, o, p, q, bh, bi, F int32
	var G, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP int32
	var c, bQ, bR, H, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, I, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, J, K, cV, cW, L, N, cX, cY, cZ, c0 int64
	var O, P, c1, c2, c3, Q, c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew, r, R, ex, ey, ez, eA, S, T, eB, eC, U, V, eD, eE, eF int64
	var eG, W, X, eH, Y, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int64
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int64
	var fD, f, Z, s, aa, fE, fF, fG, fH float64
	ab = m.G0
	b = ab - 3504
	m.G0 = b
	if 33030144 <= uint32(b+1456) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+1456)) < 131073 {
		goto b
	}
	Fn936(m, b+1456)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bR
	Fn2647(m, b+1440, b+1168, 87848, 1113200)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	switch base.I32_wrap_i64(H) {
	case 0:
		goto d
	default:
	case 7:
		goto e
	}
f:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cI
	Fn1564(m, b+1248, b+832, 87928, b+816, 1115792, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cO
	Fn2647(m, b+1392, b+800, 68472, 1115864)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	if ay == 0 {
		goto g
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	Fn1564(m, b+1248, b+784, 68472, b+768, 1115936, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cU
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cW
	Fn1564(m, b+1360, b+752, 32888, b+736, 1116008, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = N
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cY
	Fn1564(m, b+1248, b+720, 88032, b+704, 1116080, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c0
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = O
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c2
	Fn1564(m, b+1328, b+688, 87816, b+672, 1116152, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	Q = c3
h:
	c4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c5
	if base.I32_wrap_i64(Q) != 9 {
		goto i
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c7
	Fn1132(m, b+1248, b+640)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c9
j:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if de == 1 {
		t = b + 1424
		goto k
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dg
	Fn1034(m, b+1248, b+624)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	t = b + 1248
k:
	f = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(v & 1206910976)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if aG == 0 {
		goto n
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dk
	Fn1564(m, b+1248, b+608, 32888, b+592, 1116296, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dq
	Fn2647(m, b+1248, b+576, 88048, 1116368)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ds
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if aJ == 0 {
		goto o
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dw
	Fn1564(m, b+1408, b+560, 88048, b+544, 1116440, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dA
	Fn2647(m, b+1248, b+528, 88064, 1116512)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dC
	aM = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if aM == 0 {
		goto p
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dG
	Fn1564(m, b+1248, b+512, 88064, b+496, 1116584, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dM
	Fn2647(m, b+1248, b+480, 87864, 1116656)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dO
	aP = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if aP == 0 {
		goto q
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dS
	Fn1564(m, b+1248, b+464, 87864, b+448, 1116728, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dY
	Fn2647(m, b+1248, b+432, 88000, 1116800)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if aS == 0 {
		goto r
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d4
	Fn1564(m, b+1248, b+416, 88000, b+400, 1116872, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ea
	Fn2647(m, b+1248, b+384, 87960, 1116944)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ec
	aV = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if aV == 0 {
		goto s
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eg
	Fn1564(m, b+1248, b+368, 87960, b+352, 1117016, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = em
	Fn2647(m, b+1248, b+336, 87984, 1117088)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eo
	aY = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if aY == 0 {
		goto t
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = es
	Fn1564(m, b+1248, b+320, 87984, b+304, 1117160, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ew
	Fn2647(m, b+1248, b+288, 87944, 1117232)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l3))) = R
	ex = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ey
	if base.I32_wrap_i64(r) != 7 {
		goto c
	}
	fE = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(fE) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 0
u:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bk == 0 {
		goto v
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eQ
	Fn1564(m, b+1248, b+208, 87944, b+192, 1117448, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eW
	Fn2647(m, b+1248, b+176, 87832, 1117520)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eY
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bn == 0 {
		goto w
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e2
	Fn1564(m, b+1248, b+160, 87832, b+144, 1117592, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e8
	Fn2647(m, b+1248, b+128, 30944, 1117664)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fa
	bq = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bq == 0 {
		goto x
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fe
	Fn1564(m, b+1248, b+112, 30944, b+96, 1117736, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fk
	Fn2647(m, b+1248, b+80, 68464, 1117808)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fm
	bt = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bt == 0 {
		goto y
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fq
	Fn1564(m, b+1248, b+64, 68464, b+48, 1117880, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fw
	Fn2647(m, b+1248, b+32, 87912, 1117952)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fy
	bw = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bw == 0 {
		goto z
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fC
	Fn1564(m, b+1248, b+16, 87912, b, 1118024, 1)
	a = m.M
	bx = m.ExcPending
	if bx == 0 {
		m.G0 = b + 3504
		return
	}
a:
	return
z:
	Fn2536(m, 42, 67584)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2536(m, 42, 67584)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2536(m, 42, 67584)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2536(m, 42, 67584)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2536(m, 42, 67584)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2536(m, 42, 67584)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2536(m, 42, 67584)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2536(m, 42, 67584)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2536(m, 42, 67584)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2536(m, 42, 67584)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2536(m, 42, 67584)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2536(m, 42, 67584)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2536(m, 42, 67584)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2536(m, 42, 67584)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2536(m, 42, 67584)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2536(m, 42, 67584)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2536(m, 42, 67584)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2536(m, 42, 67584)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2536(m, 42, 67584)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fD = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(fD) != 0 {
		goto f
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bU
	Fn2647(m, b+1424, b+1152, 87808, 1115000)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b0
	Fn2647(m, b+1376, b+1136, 68320, 1115072)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b4
	Fn2647(m, b+1344, b+1120, 88024, 1115144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b7
	Fn808(m, l0, l1, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cg
	Fn2647(m, b+1312, b+1040, 87896, 1115216)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if ak == 0 {
		goto E
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ck
	Fn1564(m, b+1248, b+1024, 87896, b+1008, 1115288, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cm
	Fn2647(m, b+1296, b+992, 68472, 1115360)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto D
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cq
	Fn1564(m, b+1248, b+976, 68472, b+960, 1115432, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cs
	Fn2647(m, b+1280, b+944, 87880, 1115504)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto C
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cw
	Fn1564(m, b+1248, b+928, 87880, b+912, 1115576, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as == 0 {
		goto B
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cA
	Fn1564(m, b+1248, b+896, 87848, b+880, 1115648, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	I = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if I == 0 {
		goto A
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cE
	Fn1564(m, b+1264, b+864, 87848, b+848, 1115720, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Q = I
	goto h
i:
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = db
	Fn2647(m, b+1248, b+656, 32888, 1116224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dd
	goto j
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		u = 0
		goto F
	}
	Z = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Z)), f)
	if base.F64_lt(s, float64(0)) != 0 {
		goto G
	}
	aa = s
H:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
F:
	v = u
	goto m
G:
	aa = base.F64_add(s, Z)
	goto H
c:
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eA
	Fn2647(m, b+1248, b+272, 88064, 1117304)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = S
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eC
	Fn2647(m, b+1248, b+256, 88080, 1117376)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = U
	w = b + 1248
	a3 = 2
	x = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[2]))))
	k = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	if uint32(a4) <= uint32(h) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3]))) = h + y
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	a6 = 7
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(h)>>4)))) = uint8(a6)
	i = h
J:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(i)
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	j = a9 + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(a3)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(a8)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	z = i + 16
	A = 2147483647
	if uint32(z) < uint32(A) {
		goto K
	}
	B = A
L:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eE
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	e = C + base.I32_trunc_sat_f64_u(fF)
	fG = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = fG
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(eF)
	fH = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = fH
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(eG)
	ba = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ba)
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	if D != 0 {
		goto M
	}
	bb = 0
	bc = m.G0
	d = bc - 32
	m.G0 = d
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	g = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[8])))
	l = Fn2607(m, g, g)
	a = m.M
	E = g << 3
	if E == bb {
		goto N
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	be = *(*int32)(unsafe.Add(a, uint32(n+l)+4))
	base.MemoryCopy(m, n+be, n+88112, E)
N:
	if g < 1 {
		goto O
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	o = 88112
	p = bf
	q = bg
P:
	W = *(*int64)(unsafe.Add(a, uint32(q+o)))
	if W&-8796093022208 != -1618481116086272 {
		F = q
		goto Q
	}
	bh = Fn2616(m, base.I32_wrap_i64(W))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(bh)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	eH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eH
	Fn2613(m, l, p, d)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	F = bi
Q:
	G = p + 1
	if g != G {
		o = o + 8
		p = G
		q = F
		goto P
	}
O:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(l)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eK
	Fn1489(m, b+1248, b+240, 1058264, b+224)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
R:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eM
	goto u
I:
	a7 = Fn2538(m, y, 7)
	a = m.M
	i = a7
	goto J
K:
	B = z
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(D)
	goto R
}
func Fn135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b9, b, ca, cb, cc, d, cd, ce, cf, ae, cg, af, ag, D, x, ch int32
	var ci, cj, ck, y, cl, cm, z, ah, ai, aj, ak, g, cn, al, co, cp int32
	var e, cq, t, E, am, F, cr, cs, ct, G, H, I, cu, cv, an, ao int32
	var cw, cx, cy, cz, cA, J, cB, cC, cD, ap, aq, ar, cE, cF, cG, as int32
	var at, au, cH, av, aw, ax, cI, cJ, cK, cL, cM, cN, ay, az, aA, cO int32
	var aB, aC, aD, cP, cQ, aE, aF, aG, cR, cS, aH, aI, aJ, cT, aK, aL int32
	var cU, cV, cW, aM, aN, aO, aP, cX, aQ, aR, K, A, cY, cZ, c0, c1 int32
	var B, c2, c3, C, aS, aT, aU, aV, u, c4, c5, aW, c6, c7, f, c8 int32
	var v, L, aX, N, c9, da, db, O, P, Q, dc, dd, aY, aZ, de, df int32
	var dg, dh, di, dj, dk, a0, a1, a2, dl, a3, a4, a5, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ int32
	var c, dK, dL, dM, dN, w, a6, a7, dO, dP, a8, a9, dQ, dR, dS, ba int64
	var R, dT, dU, dV, dW, dX, S, bb, bc, dY, bd, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, be, bf, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, bg, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var ex, ey, ez, eA, eB, eC, eD, eE, bh, bi, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, eR, eS, bj, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, bk, e1, e2, e3, e4, bl, bm, e5, e6, e7, e8, e9, fa, fb, fc int64
	var fd, fe, ff, fg, bn, fh, fi, fj, fk, bo, bp, bq, fl, br, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, bs, bt, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, bu, bv, f1, f2, f3, f4, f5 int64
	var f6, bw, bx, f7, f8, by, bz, bA, bB, f9, ga, gb, gc, bC, gd, ge int64
	var gf, gg, gh, gi, gj, gk, bD, gl, gm, gn, gp, gq, gr, gs, gt, gu int64
	var gv, gw, gx, gy, gz, gA, gB, bE, bF int64
	var gC, bG, gD, bH, bI, gE, h, bJ, T, bK, gF, i, bL, U, bM, j float64
	var bN, V, bO, gG, k, bP, W, bQ, l, bR, X, bS, n, bT, Y, bU float64
	var o, bV, Z, bW, p, bX, aa, bY, q, bZ, ab, b0, gH, b1, gI, gJ float64
	var r, b2, ac, b3, s, b4, ad, b5, gK, b6, b7, b8 float64
	b9 = m.G0
	b = b9 - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ca-(b+1392)) < 131073 {
		goto e
	}
	Fn936(m, b+1392)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dL
	Fn2647(m, b+1360, b+1088, 69512, 1422080)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dN
	gC = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = base.I32_trunc_sat_f64_u(gC)
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if w != 7 {
		goto f
	}
	if d != 0 {
		goto f
	}
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a6
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a6
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	if d != 0 {
		goto n
	}
	bG = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = bG
	if d != 0 {
		goto g
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dR
	Fn2647(m, b+1216, b+1056, 87880, 1422224)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dS
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	gD = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(ba) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(gD) == 0))
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = R
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dT
	if 1 < uint64(R+-1) {
		goto p
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto h
	}
b:
	d6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d7
	Fn2647(m, b+1216, b+960, 88024, 1422368)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = be
	cA = Fn2628(m, b+944, 92752, 6)
	a = m.M
	if cA == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J != 9 {
		goto r
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d9
	Fn1132(m, b+1216, b+912)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eb
s:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if eg == 1 {
		ap = b + 1328
		goto t
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ei
	Fn1034(m, b+1216, b+896)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ap = b + 1216
t:
	h = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
v:
	if ar&128 == 0 {
		goto w
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if cE != 7 {
		goto x
	}
	gF = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.I32_trunc_sat_f64_u(gF) == 0 {
		goto y
	}
x:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ek
	Fn2647(m, b+1216, b+880, 110008, 1422512)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bg
	el = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = el
	if bg == 1 {
		as = b + 1296
		goto z
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = en
	Fn1034(m, b+1216, b+864)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	as = b + 1216
z:
	i = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
B:
	eo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if eo == 1 {
		av = l4
		goto C
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eq
	Fn1034(m, b+1184, b+848)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	av = b + 1184
C:
	j = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_s(ax | au)
F:
	et = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eu
	if w != 7 {
		goto G
	}
	if d == 0 {
		goto H
	}
G:
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ey
	Fn2647(m, b+1216, b+832, 87864, 1422584)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eA
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if cJ == 0 {
		goto I
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eE
	Fn1564(m, b+1216, b+816, 87864, b+800, 1422656, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bi
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(l5))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = 0
J:
	cL = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if cL != 7 {
		goto K
	}
	gG = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(gG) == 0 {
		goto L
	}
K:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eI
	Fn2647(m, b+1216, b+784, 88064, 1422728)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if eL == 1 {
		ay = b + 1312
		goto M
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eN
	Fn1034(m, b+1216, b+768)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ay = b + 1216
M:
	k = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
O:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if eO == 1 {
		aB = b + 1296
		goto P
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eQ
	Fn1034(m, b+1184, b+752)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aB = b + 1184
P:
	l = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
R:
	eR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eS
	Fn2647(m, b+1216, b+736, 88048, 1422800)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bj
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eT
	if bj == 1 {
		aE = b + 1280
		goto S
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eV
	Fn1034(m, b+1216, b+720)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aE = b + 1216
S:
	n = *(*float64)(unsafe.Add(a, uint32(aE)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_s(aD | aA | aG)
	eW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eX
	Fn2647(m, b+1264, b+704, 87832, 1422872)
	a = m.M
	cR = m.ExcPending
	if cR == 0 {
		eY = *(*int64)(unsafe.Add(a, uint32(b)+1272))
		*(*int64)(unsafe.Add(a, uint32(l5)+8)) = eY
		eZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
		*(*int64)(unsafe.Add(a, uint32(l5))) = eZ
		goto J
	}
a:
	return
f:
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dP
	Fn2647(m, b+1328, b+1072, 87960, 1422152)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a8
	if w == 7 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 0
	goto g
n:
	bG = float64(0)
	goto o
c:
	m.G0 = b + 3440
	return
d:
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gz
	Fn131(m, b+1216, l1, b+64, b+48, b+32, b+16)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gB
	Fn2647(m, b+1216, b, 87864, 1424096)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bF
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto c
i:
	if base.I32_wrap_i64(bD) != 7 {
		goto V
	}
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		goto W
	}
V:
	gl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gp
	Fn119(m, b+1264, l1, b+416, b+400)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
j:
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gr
	Fn123(m, b+1216, l1, b+384)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto d
k:
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gc
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1352)))
	if bC != 7 {
		goto X
	}
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		goto Y
	}
X:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ge
	Fn2647(m, b+1232, b+464, 99576, 1423664)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gg
Z:
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gk
	Fn112(m, b+1280, l1, b+448, b+432)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bD = bC
	b8 = b7
	goto i
aa:
	Fn2536(m, 42, 67584)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn2536(m, 42, 67584)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn2536(m, 42, 67584)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn2536(m, 42, 67584)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2536(m, 42, 67584)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn2536(m, 42, 67584)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dX
	ae = b + 1296
	cg = 4
	af = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[2]))))
	D = af * 12
	x = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	if uint32(ch) <= uint32(x) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3]))) = x + ag
	ci = *(*int32)(unsafe.Add(a, _consts[5]))
	cj = 7
	*(*uint8)(unsafe.Add(a, uint32(ci+int32(uint32(x)>>4)))) = uint8(cj)
	y = x
ag:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(y)
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
	z = cm + y
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(cg)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 65536
	ah = y + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto ah
	}
	aj = ai
ai:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	gE = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	g = ak + base.I32_trunc_sat_f64_u(gE)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 117901057
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = S
	cn = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cn)
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10])))
	if al != 0 {
		goto aj
	}
	co = 0
	cp = m.G0
	e = cp - 32
	m.G0 = e
	cq = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[11])))
	E = Fn2607(m, t, t)
	a = m.M
	am = t << 3
	if am == co {
		goto ak
	}
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	cr = *(*int32)(unsafe.Add(a, uint32(F+E)+4))
	base.MemoryCopy(m, F+cr, F+110552, am)
ak:
	if t < 1 {
		goto al
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[6]))
	G = 110552
	H = cs
	I = ct
am:
	bb = *(*int64)(unsafe.Add(a, uint32(I+G)))
	if bb&-8796093022208 != -1618481116086272 {
		an = I
		goto an
	}
	cu = Fn2616(m, base.I32_wrap_i64(bb))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(cu)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bc
	dY = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = dY
	Fn2613(m, E, H, e)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	an = cv
an:
	ao = H + 1
	if t != ao {
		G = G + 8
		H = ao
		I = an
		goto am
	}
al:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(E)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bd
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d1
	Fn1489(m, b+1216, b+1024, 1072592, b+1008)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
ao:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if cx == 0 {
		goto ae
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d5
	Fn1564(m, b+1280, b+992, 87880, b+976, 1422296, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
p:
	if R == 0 {
		goto b
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dV
	cf = Fn2522(m, b+1040)
	a = m.M
	if cf == 0 {
		goto b
	}
	goto h
af:
	ck = Fn2538(m, ag, 7)
	a = m.M
	y = ck
	goto ag
ah:
	aj = ah
	goto ai
aj:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(al)
	goto ao
q:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if dn != 7 {
		goto ap
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.I32_trunc_sat_f64_u(gK) == 0 {
		goto aq
	}
ap:
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f0
	Fn2647(m, b+1216, b+208, 99576, 1423952)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bv
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	Fn112(m, b+1216, l1, b+192, b+176)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f6
	Fn119(m, b+1216, l1, b+160, b+144)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn124(m, b+1216, l1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ds == 0 {
		goto aa
	}
	bw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bw
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bx
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f7
	Fn1564(m, b+1216, b+128, 87960, b+112, 1424024, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = by
	goto d
r:
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ed
	Fn2647(m, b+1216, b+928, 32888, 1422440)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ef
	goto s
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aq = 0
		goto ar
	}
	bJ = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bJ)), h)
	if base.F64_lt(T, float64(0)) != 0 {
		goto as
	}
	bK = T
at:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bK))
ar:
	ar = aq
	goto v
as:
	bK = base.F64_add(T, bJ)
	goto at
w:
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bn == 1 {
		aM = l4
		goto au
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fi
	Fn1034(m, b+1216, b+544)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aM = b + 1216
au:
	q = *(*float64)(unsafe.Add(a, uint32(aM)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aw:
	if aO&536870912 == 0 {
		goto ax
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fk
	aP = b + 1312
	cX = 2
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[2]))))
	K = aQ * 12
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	cY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	if uint32(cY) <= uint32(A) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))) = A + aR
	cZ = *(*int32)(unsafe.Add(a, _consts[5]))
	c0 = 7
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(A)>>4)))) = uint8(c0)
	B = A
az:
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_convert_i32_u(B)
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[6]))
	C = c3 + B
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(cX)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(c2)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 65536
	aS = B + 16
	aT = 2147483647
	if uint32(aS) < uint32(aT) {
		goto aA
	}
	aU = aT
aB:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	gH = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	u = aV + base.I32_trunc_sat_f64_u(gH)
	c4 = 1793
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(c4)
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = bo
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bo
	c5 = 2
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(c5)
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[12])))
	if aW != 0 {
		goto aC
	}
	c6 = 0
	c7 = m.G0
	f = c7 - 32
	m.G0 = f
	c8 = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[13])))
	L = Fn2607(m, v, v)
	a = m.M
	aX = v << 3
	if aX == c6 {
		goto aD
	}
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	c9 = *(*int32)(unsafe.Add(a, uint32(N+L)+4))
	base.MemoryCopy(m, N+c9, N+110664, aX)
aD:
	if v < 1 {
		goto aE
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[6]))
	O = 110664
	P = da
	Q = db
aF:
	bp = *(*int64)(unsafe.Add(a, uint32(Q+O)))
	if bp&-8796093022208 != -1618481116086272 {
		aY = Q
		goto aG
	}
	dc = Fn2616(m, base.I32_wrap_i64(bp))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(dc)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bq
	fl = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = fl
	Fn2613(m, L, P, f)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = dd
aG:
	aZ = P + 1
	if v != aZ {
		O = O + 8
		P = aZ
		Q = aY
		goto aF
	}
aE:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(L)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = br
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fo
	Fn1489(m, b+1216, b+528, 1072808, b+512)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
aH:
	df = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if df == 0 {
		goto ac
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fs
	Fn1564(m, b+1216, b+496, 87960, b+480, 1423592, 1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fu
	if w == 7 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = 4607182418800017408
	goto k
y:
	er = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = es
	goto F
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		at = 0
		goto aJ
	}
	bL = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bL)), i)
	if base.F64_lt(U, float64(0)) != 0 {
		goto aK
	}
	bM = U
aL:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bM))
aJ:
	au = at
	goto B
aK:
	bM = base.F64_add(U, bL)
	goto aL
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aw = 0
		goto aM
	}
	bN = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bN)), j)
	if base.F64_lt(V, float64(0)) != 0 {
		goto aN
	}
	bO = V
aO:
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bO))
aM:
	ax = aw
	goto E
aN:
	bO = base.F64_add(V, bN)
	goto aO
l:
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fg
	Fn136(m, l0, l1, b+624, b+608, b+592, b+576, b+560)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	if J == 0 {
		goto ad
	}
	bl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bl
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bm
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bl
	Fn1564(m, b+1312, b+656, 87864, b+640, 1422944, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto l
L:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e0
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bk
	if bk == 1 {
		aH = b + 1312
		goto aP
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e2
	Fn1034(m, b+1216, b+688)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aH = b + 1216
aP:
	o = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aQ
	}
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aR:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e4
	Fn1034(m, b+1184, b+672)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aS
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aT:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_s(aJ & (aL ^ -1))
	goto l
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		az = 0
		goto aU
	}
	bP = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bP)), k)
	if base.F64_lt(W, float64(0)) != 0 {
		goto aV
	}
	bQ = W
aW:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bQ))
aU:
	aA = az
	goto O
aV:
	bQ = base.F64_add(W, bP)
	goto aW
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aC = 0
		goto aX
	}
	bR = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bR)), l)
	if base.F64_lt(X, float64(0)) != 0 {
		goto aY
	}
	bS = X
aZ:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bS))
aX:
	aD = aC
	goto R
aY:
	bS = base.F64_add(X, bR)
	goto aZ
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aF = 0
		goto a0
	}
	bT = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bT)), n)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto a1
	}
	bU = Y
a2:
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bU))
a0:
	aG = aF
	goto U
a1:
	bU = base.F64_add(Y, bT)
	goto a2
aQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aI = 0
		goto a3
	}
	bV = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bV)), o)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto a4
	}
	bW = Z
a5:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
a3:
	aJ = aI
	goto aR
a4:
	bW = base.F64_add(Z, bV)
	goto a5
aS:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aK = 0
		goto a6
	}
	bX = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bX)), p)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto a7
	}
	bY = aa
a8:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bY))
a6:
	aL = aK
	goto aT
a7:
	bY = base.F64_add(aa, bX)
	goto a8
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aN = 0
		goto a9
	}
	bZ = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bZ)), q)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto ba
	}
	b0 = ab
bb:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b0))
a9:
	aO = aN
	goto aw
ba:
	b0 = base.F64_add(ab, bZ)
	goto bb
ax:
	if J == 0 {
		goto ab
	}
	bs = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bs
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bt
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	Fn1564(m, b+1216, b+368, 88064, b+352, 1423808, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fD
	di = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if di != 7 {
		goto bc
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.I32_trunc_sat_f64_u(gJ) == 0 {
		goto bd
	}
bc:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fF
	Fn2647(m, b+1264, b+336, 110008, 1423880)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if fG == 1 {
		a0 = b + 1264
		goto be
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fI
	Fn1034(m, b+1216, b+320)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a0 = b + 1216
be:
	r = *(*float64)(unsafe.Add(a, uint32(a0)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bf
	}
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bg:
	if bn == 1 {
		a3 = l4
		goto bh
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fK
	Fn1034(m, b+1184, b+304)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	a3 = b + 1184
bh:
	s = *(*float64)(unsafe.Add(a, uint32(a3)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bi
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_s(a5 | a2)
bk:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fP
	fT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fW
	Fn136(m, l0, l1, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto c
ay:
	c1 = Fn2538(m, aR, 7)
	a = m.M
	B = c1
	goto az
aA:
	aU = aS
	goto aB
aC:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(aW)
	goto aH
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	if d != 0 {
		goto bl
	}
	b1 = float64(0)
bm:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = b1
	if d != 0 {
		goto k
	}
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1352)))
	gI = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bD = fv
	b8 = gI
	goto i
bl:
	b1 = float64(1)
	goto bm
bd:
	fL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fM
	goto bk
bf:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		a1 = 0
		goto bn
	}
	b2 = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), b2)), r)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bo
	}
	b3 = ac
bp:
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b3))
bn:
	a2 = a1
	goto bg
bo:
	b3 = base.F64_add(ac, b2)
	goto bp
bi:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		a4 = 0
		goto bq
	}
	b4 = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), b4)), s)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto br
	}
	b5 = ad
bs:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b5))
bq:
	a5 = a4
	goto bj
br:
	b5 = base.F64_add(ad, b4)
	goto bs
aq:
	if w == 7 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = 4607182418800017408
bu:
	bA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bA
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bB
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	Fn112(m, b+1312, l1, b+96, b+80)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
bv:
	Fn120(m, b+1216, l1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn124(m, b+1328, l1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto d
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	if d != 0 {
		goto bw
	}
	b6 = float64(0)
bx:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = b6
	if d == 0 {
		goto bv
	}
	goto bu
bw:
	b6 = float64(1)
	goto bx
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	goto Z
W:
	Fn120(m, b+1264, l1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn936(m, b+208)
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
	Fn2647(m, b+192, b+112, 88032, 1320128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	g = B + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = s
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))))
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
	Fn1034(m, b+144, b+96)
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
	Fn1034(m, b+128, b+80)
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
	Fn2647(m, b+160, b+64, 87864, 1320200)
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
	Fn174(m, b+144, l1, b+48, b+32, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn2647(m, b+144, b, 87832, 1320272)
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
func Fn174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bY, b, bZ, b0, b1, L, o, b2, b3, D, p, b4, d, ah, ai, b5 int32
	var N, E, q, b6, e, aj, ak, b7, O, b8, b9, ca, cb, cc, cd, P int32
	var al, ce, am, an, ao, cf, ap, aq, ar, cg, ch, ci, cj, ck, cl, cm int32
	var as, at, au, cn, co, cp, cq, cr, cs, av, aw, ct, ax, ay, az, cu int32
	var aA, aB, aC, cv, cw, aD, aE, aF, cx, cy, F, r, cz, f, aG, aH int32
	var cA, Q, cB, G, s, cC, g, aI, aJ, cD, R, cE, H, t, cF, h int32
	var aK, aL, cG, S, cH, u, T, cI, cJ, cK, aM, cL, aN, aO, cM, cN int32
	var cO, cP, cQ, cR, cS, i, aP, cT, aQ, aR, aS, cU, aT, aU, cV, cW int32
	var cX, cY, cZ, I, v, c0, j, aV, aW, c1, J, c2, c3, aX, c4, aY int32
	var aZ, c5, c6, c7, c8, c9, da, w, a0, db, dc, dd, de, a1, df, a2 int32
	var a3, dg, dh, di, dj, a4, dk, a5, a6, dl, dm int32
	var c, dn, do, a7, U, dp, dq, a8, a9, dr, ds, dt, du, dv, V, dw int64
	var dx, ba, bb, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int64
	var bc, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew, ex, ey, ez, eA, eB, eC, eD, bd, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, be, bf, eM, eN, bg, eO, eP, eQ, eR, eS, eT, eU, bh, bi, eV int64
	var eW, bj, eX, eY, eZ, e0, e1, e2, e3, bk, bl, e4, e5, bm, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, W, fC int64
	var fD, fE, fF, fG, X, bn, bo, bp, fH, fI, bq, br, bs, fJ, bt, fK int64
	var fL, fM, fN, fO, bu, x, bv, bw, bx, fP, fQ, by, fR, fS, fT, fU int64
	var fV, fW, fX, fY, fZ, f0, f1, bz, f2, f3, f4, f5, f6, f7, bA, f8 int64
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, bB int64
	var K, gi, gj, gk, gl, gm, gn, gp, gq, bC, y, bD, Y, bE, gr, k float64
	var bF, Z, bG, gs, gt, z, bH, aa, bI, gu, bJ, A, bK, ab, bL, gv float64
	var l, bM, ac, bN, B, bO, ad, bP, gw, gx, gy, gz, gA, gB, gC, gD float64
	var gE, gF, gG, gH, gI, bQ, bR, bS, C, bT, ae, bU, gJ, n, bV, af float64
	var bW, gK, bX, gL, gM, gN, gO, gP, gQ, gR, ag, gS, gT float64
	_, _ = b2, b3
	bY = m.G0
	b = bY - 3712
	m.G0 = b
	if 33030144 <= uint32(b+1664) {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bZ-(b+1664)) < 131073 {
		goto n
	}
	Fn936(m, b+1664)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
n:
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
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = do
	Fn2647(m, b+1648, b+1248, 87808, 1320056)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if a7 != 1 {
		goto s
	}
	if base.F64_eq(K, float64(26)) != 0 {
		goto o
	}
	if base.F64_eq(K, float64(5)) != 0 {
		goto p
	}
	if base.F64_eq(K, float64(3)) != 0 {
		goto e
	}
	if base.F64_ne(K, float64(4)) != 0 {
		goto f
	}
e:
	bz = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bz
	ag = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ag
	da = *(*int32)(unsafe.Add(a, _consts[6]))
	w = da + l1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bz
	gS = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ag
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f3
	Fn2647(m, b+1616, b+544, 87880, 1326968)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f5
	Fn2647(m, b+1600, b+528, 72712, 1327040)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f7
	Fn177(m, b+1584, b+512)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gT = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[17]))) = gT
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))) = uint8(bA)
	if uint32(base.I32_wrap_i64(bA)) < 3 {
		goto g
	}
	de = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a1 == de {
		goto g
	}
	if uint32(l1) < uint32(a1) {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, _consts[19]))
	a2 = int32(uint32(l1) >> 5)
	a3 = df + a2&134217472 + a2&224
	f8 = *(*int64)(unsafe.Add(a, uint32(a3)))
	f9 = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if f8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(f9^-1) == 0 {
		goto g
	}
t:
	dg = *(*int32)(unsafe.Add(a, _consts[20]))
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(l1)>>9)))) = uint8(dh)
g:
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gf
	Fn173(m, b+1424, l1, b+496, b+480, b+464)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ag
	*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))) = uint8(a0)
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[17]))) = gS
	if uint32(a0&255) < 3 {
		goto b
	}
	dj = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a4 == dj {
		goto b
	}
	if uint32(l1) < uint32(a4) {
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, _consts[19]))
	a5 = int32(uint32(l1) >> 5)
	a6 = dk + a5&134217472 + a5&224
	gg = *(*int64)(unsafe.Add(a, uint32(a6)))
	gh = *(*int64)(unsafe.Add(a, uint32(a6)+16))
	if gg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gh^-1) == 0 {
		goto b
	}
u:
	dl = *(*int32)(unsafe.Add(a, _consts[20]))
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(dl+int32(uint32(l1)>>9)))) = uint8(dm)
b:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	m.G0 = b + 3712
	return
a:
	return
v:
	cP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cP != 9 {
		goto w
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fq
	Fn1132(m, b+1632, b+912)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
x:
	cS = *(*int32)(unsafe.Add(a, _consts[6]))
	i = cS + l1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))))
	bS = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(aP) & 255
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if ft == 1 {
		aQ = b + 1632
		goto y
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fv
	Fn1034(m, b+1424, b+896)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aQ = b + 1424
y:
	C = *(*float64)(unsafe.Add(a, uint32(aQ)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
A:
	if aP&255 == 1 {
		n = bS
		goto B
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fx
	Fn1034(m, b+1408, b+880)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	n = gJ
B:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
D:
	if aU&aS == 0 {
		goto c
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fz
	Fn2647(m, b+1584, b+864, 88000, 1327400)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fB
	Fn2647(m, b+1568, b+848, 320, 1327472)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = W
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fC
	if W == 0 {
		goto c
	}
	if W != 7 {
		goto E
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.I32_trunc_sat_f64_u(gK) == 0 {
		goto c
	}
E:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fE
	cX = Fn2628(m, b+832, 98544, 4)
	a = m.M
	if cX != 0 {
		goto c
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fG
	Fn2647(m, b+1424, b+816, 87880, 1327544)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = X
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bn
	if base.I32_wrap_i64(X) == 0 {
		goto F
	}
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bo
	bp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bp
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bp
	Fn1564(m, b+1424, b+800, 88320, b+784, 1327616, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bX = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	gL = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = gL
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bq
	br = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = br
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bs
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fJ
	I = b + 768
	v = b + 752
	c0 = m.G0
	j = c0 - 32
	m.G0 = j
	bt = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if bt != 1 {
		goto G
	}
	fK = *(*int64)(unsafe.Add(a, uint32(v)+8))
	gM = *(*float64)(unsafe.Add(a, uint32(I)))
	gN = *(*float64)(unsafe.Add(a, uint32(v)))
	J = base.B2i32(fK == 1) & base.F64_eq(gM, gN)
h:
	m.G0 = j + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_s(J)
	if J == 0 {
		goto d
	}
	bu = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bu
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = x
	bv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = x
	bw = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	Fn1019(m, b+1552, b+736, b+720, b+704)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(i)+3736)) = gQ
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(i)+3744)) = uint8(bx)
	if uint32(base.I32_wrap_i64(bx)) < 3 {
		goto d
	}
	c3 = 0
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	if aX == c3 {
		goto d
	}
	if uint32(l1) < uint32(aX) {
		goto H
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[19]))
	aY = int32(uint32(l1) >> 5)
	aZ = c4 + aY&134217472 + aY&224
	fP = *(*int64)(unsafe.Add(a, uint32(aZ)))
	fQ = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	if fP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fQ^-1) == 0 {
		goto d
	}
H:
	c5 = *(*int32)(unsafe.Add(a, _consts[20]))
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(l1)>>9)))) = uint8(c6)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = bX
	by = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	gR = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = by
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fV
	Fn1720(m, b+1424, b+688, b+672, b+656)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
c:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f1
	Fn173(m, b+1424, l1, b+640, b+624, b+608)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
I:
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eL
	Fn2647(m, b+1632, b+1200, 87960, 1327112)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	be = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = be
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = be
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eN
	F = b + 1184
	r = b + 1168
	cz = m.G0
	f = cz - 32
	m.G0 = f
	bg = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if bg != 1 {
		goto J
	}
	eO = *(*int64)(unsafe.Add(a, uint32(r)+8))
	gx = *(*float64)(unsafe.Add(a, uint32(F)))
	gy = *(*float64)(unsafe.Add(a, uint32(r)))
	Q = base.B2i32(eO == 1) & base.F64_eq(gx, gy)
i:
	m.G0 = f + 32
	if Q == 0 {
		goto b
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eU
	Fn2647(m, b+1600, b+1152, 87848, 1327184)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bh = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bh
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bh
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eW
	G = b + 1136
	s = b + 1120
	cC = m.G0
	g = cC - 32
	m.G0 = g
	bj = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if bj != 1 {
		goto K
	}
	eX = *(*int64)(unsafe.Add(a, uint32(s)+8))
	gB = *(*float64)(unsafe.Add(a, uint32(G)))
	gC = *(*float64)(unsafe.Add(a, uint32(s)))
	R = base.B2i32(eX == 1) & base.F64_eq(gB, gC)
j:
	m.G0 = g + 32
	if R != 0 {
		goto q
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e3
	Fn2647(m, b+1584, b+1104, 87960, 1327256)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bk
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bk
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e5
	H = b + 1088
	t = b + 1072
	cF = m.G0
	h = cF - 32
	m.G0 = h
	bm = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if bm != 1 {
		goto L
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	gF = *(*float64)(unsafe.Add(a, uint32(H)))
	gG = *(*float64)(unsafe.Add(a, uint32(t)))
	S = base.B2i32(e6 == 1) & base.F64_eq(gF, gG)
k:
	m.G0 = h + 32
	if S != 0 {
		goto q
	}
	bQ = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = bQ
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	u = cH + l1
	bR = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = 4715268809856909312
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[15]))))
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[15]))) = uint8(cI)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = base.I64_extend_i32_u(T)
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fg
	Fn173(m, b+1424, l1, b+1008, b+992, b+976)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = bQ
	*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[15]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = bR
	if uint32(T) < 3 {
		goto b
	}
	cK = 0
	aM = *(*int32)(unsafe.Add(a, _consts[18]))
	if aM == cK {
		goto r
	}
	if uint32(l1) < uint32(aM) {
		goto M
	}
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	aN = int32(uint32(l1) >> 5)
	aO = cL + aN&134217472 + aN&224
	fh = *(*int64)(unsafe.Add(a, uint32(aO)))
	fi = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	if fh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fi^-1) == 0 {
		goto r
	}
M:
	cM = *(*int32)(unsafe.Add(a, _consts[20]))
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(cM+int32(uint32(l1)>>9)))) = uint8(cN)
r:
	goto b
p:
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = es
	Fn173(m, b+1424, l1, b+448, b+432, b+416)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cp != 9 {
		goto N
	}
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eu
	Fn1132(m, b+1632, b+384)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
O:
	cs = *(*int32)(unsafe.Add(a, _consts[6]))
	av = cs + l1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[15]))))
	bJ = *(*float64)(unsafe.Add(a, uint32(av)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(aw) & 255
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if ex == 1 {
		ax = b + 1632
		goto P
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ez
	Fn1034(m, b+1424, b+368)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ax = b + 1424
P:
	A = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
R:
	if aw&255 == 1 {
		l = bJ
		goto S
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eB
	Fn1034(m, b+1408, b+352)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	l = gv
S:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	aC = aB & az
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(aC)
	if aC == 0 {
		goto b
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eD
	Fn2647(m, b+1568, b+336, 87880, 1326896)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bd == 1 {
		aD = l3
		goto V
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eF
	Fn1034(m, b+1424, b+320)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aD = b + 1424
V:
	B = *(*float64)(unsafe.Add(a, uint32(aD)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
X:
	if bd != 1 {
		goto b
	}
	gw = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(gw, base.F64_convert_i32_u(aF&335544128)) != 0 {
		goto b
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eJ
	Fn176(m, b+1424, l1, b+304, b+288)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
o:
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dO
	Fn173(m, b+1424, l1, b+272, b+256, b+240)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ca != 9 {
		goto Y
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dQ
	Fn1132(m, b+1632, b+208)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
Z:
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	P = cd + l1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[15]))))
	bC = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(al) & 255
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if dT == 1 {
		am = b + 1632
		goto aa
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dV
	Fn1034(m, b+1424, b+192)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	am = b + 1424
aa:
	y = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
ac:
	if al&255 == 1 {
		k = bC
		goto ad
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dX
	Fn1034(m, b+1408, b+176)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	k = gr
ad:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	ar = aq & ao
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(ar)
	if ar == 0 {
		goto b
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dZ
	Fn2647(m, b+1568, b+160, 87960, 1320416)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if ch != 7 {
		goto ag
	}
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(gs) == 0 {
		goto ah
	}
ag:
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d1
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d2
	gt = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = gt
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d4
	Fn2647(m, b+1520, b+144, 87960, 1325744)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d6
	Fn2647(m, b+1504, b+128, 88000, 1325816)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ee
	Fn175(m, b+1424, l1, b+112, b+96, b+80, b+64)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
f:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = U
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dq
	a8 = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = U
	D = b + 1232
	p = b + 1216
	b4 = m.G0
	d = b4 - 32
	m.G0 = d
	a9 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if a9 != U {
		goto ai
	}
	dr = *(*int64)(unsafe.Add(a, uint32(p)+8))
	gi = *(*float64)(unsafe.Add(a, uint32(D)))
	gj = *(*float64)(unsafe.Add(a, uint32(p)))
	N = base.B2i32(dr == 1) & base.F64_eq(gi, gj)
l:
	m.G0 = d + 32
	if N != 0 {
		goto I
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = V
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dx
	ba = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = V
	E = b + 960
	q = b + 944
	b6 = m.G0
	e = b6 - 32
	m.G0 = e
	bb = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if bb != V {
		goto aj
	}
	dy = *(*int64)(unsafe.Add(a, uint32(q)+8))
	gm = *(*float64)(unsafe.Add(a, uint32(E)))
	gn = *(*float64)(unsafe.Add(a, uint32(q)))
	O = base.B2i32(dy == 1) & base.F64_eq(gm, gn)
m:
	m.G0 = e + 32
	if O != 0 {
		goto v
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dI
	Fn173(m, b+1424, l1, b+592, b+576, b+560)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
s:
	L = base.I32_trunc_sat_f64_u(K)
	o = base.I32_wrap_i64(a7)
	b2 = base.B2i32(o != 1)
	if o != 1 {
		goto ak
	}
	if L == 26 {
		goto o
	}
ak:
	if o != 1 {
		goto al
	}
	if L == 5 {
		goto p
	}
al:
	b3 = base.B2i32(o != 1)
	if o != 1 {
		goto am
	}
	if L == 3 {
		goto e
	}
am:
	if o != 1 {
		goto f
	}
	if L == 4 {
		goto e
	}
	goto f
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ai = base.I32_wrap_i64(a9)
	if ai&-129 != 67 {
		goto an
	}
	if ah&-129 == 67 {
		ds = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = dt
		du = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(d))) = du
		dv = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = dv
		b5 = Fn2629(m, d+16, d)
		a = m.M
		N = b5
		goto l
	}
an:
	if ai != ah {
		N = 0
		goto l
	}
	gk = *(*float64)(unsafe.Add(a, uint32(D)))
	gl = *(*float64)(unsafe.Add(a, uint32(p)))
	N = base.B2i32(base.I32_trunc_sat_f64_u(gk) == base.I32_trunc_sat_f64_u(gl))
	goto l
aj:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = base.I32_wrap_i64(bb)
	if ak&-129 != 67 {
		goto ao
	}
	if aj&-129 == 67 {
		dz = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = dz
		dA = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = dA
		dB = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(e))) = dB
		dC = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = dC
		b7 = Fn2629(m, e+16, e)
		a = m.M
		O = b7
		goto m
	}
ao:
	if ak != aj {
		O = 0
		goto m
	}
	gp = *(*float64)(unsafe.Add(a, uint32(E)))
	gq = *(*float64)(unsafe.Add(a, uint32(q)))
	O = base.B2i32(base.I32_trunc_sat_f64_u(gp) == base.I32_trunc_sat_f64_u(gq))
	goto m
Y:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dS
	Fn2647(m, b+1632, b+224, 32888, 1320344)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto Z
ab:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		an = 0
		goto ap
	}
	bD = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), bD)), y)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto aq
	}
	bE = Y
ar:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bE))
ap:
	ao = an
	goto ac
aq:
	bE = base.F64_add(Y, bD)
	goto ar
ae:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ap = 0
		goto as
	}
	bF = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bF)), k)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto at
	}
	bG = Z
au:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bG))
as:
	aq = ap
	goto af
at:
	bG = base.F64_add(Z, bF)
	goto au
ah:
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eg
	Fn2647(m, b+1552, b+48, 87880, 1325888)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bc == 1 {
		as = l3
		goto av
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ei
	Fn1034(m, b+1424, b+32)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	as = b + 1424
av:
	z = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
ax:
	if bc != 1 {
		goto b
	}
	gu = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(gu, base.F64_convert_i32_u(au&335544128)) != 0 {
		goto b
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b))) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = em
	Fn176(m, b+1424, l1, b+16, b)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		at = 0
		goto ay
	}
	bH = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), bH)), z)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto az
	}
	bI = aa
aA:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bI))
ay:
	au = at
	goto ax
az:
	bI = base.F64_add(aa, bH)
	goto aA
N:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ew
	Fn2647(m, b+1632, b+400, 32888, 1326824)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto O
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		ay = 0
		goto aB
	}
	bK = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), bK)), A)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto aC
	}
	bL = ab
aD:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bL))
aB:
	az = ay
	goto R
aC:
	bL = base.F64_add(ab, bK)
	goto aD
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aA = 0
		goto aE
	}
	bM = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bM)), l)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto aF
	}
	bN = ac
aG:
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
aE:
	aB = aA
	goto U
aF:
	bN = base.F64_add(ac, bM)
	goto aG
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		aE = 0
		goto aH
	}
	bO = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), bO)), B)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto aI
	}
	bP = ad
aJ:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bP))
aH:
	aF = aE
	goto X
aI:
	bP = base.F64_add(ad, bO)
	goto aJ
J:
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = base.I32_wrap_i64(bg)
	if aH&-129 != 67 {
		goto aK
	}
	if aG&-129 == 67 {
		eP = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = eP
		eQ = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = eQ
		eR = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(f))) = eR
		eS = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = eS
		cA = Fn2629(m, f+16, f)
		a = m.M
		Q = cA
		goto i
	}
aK:
	if aH != aG {
		Q = 0
		goto i
	}
	gz = *(*float64)(unsafe.Add(a, uint32(F)))
	gA = *(*float64)(unsafe.Add(a, uint32(r)))
	Q = base.B2i32(base.I32_trunc_sat_f64_u(gz) == base.I32_trunc_sat_f64_u(gA))
	goto i
q:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fo
	Fn173(m, b+1584, l1, b+1056, b+1040, b+1024)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
K:
	aI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aJ = base.I32_wrap_i64(bj)
	if aJ&-129 != 67 {
		goto aL
	}
	if aI&-129 == 67 {
		eY = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = eY
		eZ = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = eZ
		e0 = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(g))) = e0
		e1 = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = e1
		cD = Fn2629(m, g+16, g)
		a = m.M
		R = cD
		goto j
	}
aL:
	if aJ != aI {
		R = 0
		goto j
	}
	gD = *(*float64)(unsafe.Add(a, uint32(G)))
	gE = *(*float64)(unsafe.Add(a, uint32(s)))
	R = base.B2i32(base.I32_trunc_sat_f64_u(gD) == base.I32_trunc_sat_f64_u(gE))
	goto j
L:
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aL = base.I32_wrap_i64(bm)
	if aL&-129 != 67 {
		goto aM
	}
	if aK&-129 == 67 {
		e7 = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = e7
		e8 = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = e8
		e9 = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(h))) = e9
		fa = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = fa
		cG = Fn2629(m, h+16, h)
		a = m.M
		S = cG
		goto k
	}
aM:
	if aL != aK {
		S = 0
		goto k
	}
	gH = *(*float64)(unsafe.Add(a, uint32(H)))
	gI = *(*float64)(unsafe.Add(a, uint32(t)))
	S = base.B2i32(base.I32_trunc_sat_f64_u(gH) == base.I32_trunc_sat_f64_u(gI))
	goto k
w:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fs
	Fn2647(m, b+1632, b+928, 32888, 1327328)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto x
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		aR = 0
		goto aN
	}
	bT = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), bT)), C)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto aO
	}
	bU = ae
aP:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bU))
aN:
	aS = aR
	goto A
aO:
	bU = base.F64_add(ae, bT)
	goto aP
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aT = 0
		goto aQ
	}
	bV = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bV)), n)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aR
	}
	bW = af
aS:
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
aQ:
	aU = aT
	goto D
aR:
	bW = base.F64_add(af, bV)
	goto aS
F:
	Fn2536(m, 42, 67584)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aW = base.I32_wrap_i64(bt)
	if aW&-129 != 67 {
		goto aT
	}
	if aV&-129 == 67 {
		fL = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = fL
		fM = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = fM
		fN = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(j))) = fN
		fO = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = fO
		c1 = Fn2629(m, j+16, j)
		a = m.M
		J = c1
		goto h
	}
aT:
	if aW != aV {
		J = 0
		goto h
	}
	gO = *(*float64)(unsafe.Add(a, uint32(I)))
	gP = *(*float64)(unsafe.Add(a, uint32(v)))
	J = base.B2i32(base.I32_trunc_sat_f64_u(gO) == base.I32_trunc_sat_f64_u(gP))
	goto h
}
func Fn320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cw, b, cx, cy, f, ab, ac, P, w, cz, cA, cB, cC, e, cD, ad int32
	var cE, ae, cF, c, cG, af, cH, ag, ah, cI, cJ, cK, cL, cM, cN, cO int32
	var ai, aj, ak, Q, x, cP, cQ, cR, r, y, al, cS, am, cT, R, an int32
	var ao, cU, cV, ap, cW, cX, cY, s, aq, cZ, ar, as, at, au, c0, c1 int32
	var av, aw, c2, c3, ax, c4, ay, az, c5, c6, c7, c8, c9, da, db, dc int32
	var t, p, dd, l, aA, aB, de, z, df, dg, dh, aC, aD, di, dj, aE int32
	var aF, dk, aG, aH, dl, dm, dn, do, dp, aI, aJ, dq, aK, dr, aL, ds int32
	var aM, dt, du, dv, dw, dx, dy, q, S, aN, dz, aO, dA, aP, aQ, dB int32
	var dC, aR, aS, dD, dE, aT, aU, aV, T, A, dF, dG, dH, u, B, aW int32
	var dI, aX, dJ, U, aY, aZ, dK, dL, a0, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, V, a1, a2, a3, W, C, dW, dX, dY, v, D, a4, dZ int32
	var a5, d0, X, a6, a7, d1, d2, a8, d3, d4, d5 int32
	var d, a9, d6, d7, d8, d9, ea, eb, ec, ed, Y, ee, ef, eg, eh, ba int64
	var bb, bc, ei, ej, ek, el, em, en, bd, be, bf, bg, bh, E, bi, bj int64
	var eo, ep, eq, er, es, et, eu, ev, ew, bk, bl, bm, ex, ey, ez, bn int64
	var bo, eA, eB, eC, eD, bp, bq, F, eE, eF, eG, eH, br, bs, Z, aa int64
	var bt, G, eI, eJ, eK, eL, eM, eN, eO, eP, bu, eQ, bv, eR, eS, eT int64
	var eU, eV, eW, bw, bx, H, eX, eY, by, eZ, e0, e1, e2, e3, bz, bA int64
	var bB, e4, e5, e6, e7, e8, bC, e9, bD, I, fa, fb, fc, fd, bE, bF int64
	var J, fe, ff, fg, fh, fi, fj, bG, fk, fl, bH, fm, bI, fn, fo, fp int64
	var fq, bJ, bK, bL, fr, fs, K, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, bM, fK, bN, bO, fL, fM, fN, fO int64
	var bP, fP, bQ, fQ, fR, fS, bR, bS, bT, bU, bV, bW, bX, L, bY, n int64
	var bZ, b0, b1, fT, b2, b3, g, fU, fV, b4, fW, fX, fY, b5, fZ, b6 int64
	var b7, f0, f1, f2, f3, b8, b9, ca, cb, cc, cd, ce, N, cf, o, cg int64
	var ch, ci, f4, cj, ck, h, f5, f6 int64
	var f7, cl, f8, f9, ga, i, gb, O, cm, gc, cn, co, cp, cq, cr, gd float64
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, cs, ct, cu, gn, gp, gq, gr float64
	var cv, gs, gt, j, gu, gv, k float64
	cw = m.G0
	b = cw - 4000
	m.G0 = b
	if 33030144 <= uint32(b+1936) {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cx-(b+1936)) < 131073 {
		goto l
	}
	Fn936(m, b+1936)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[2]))))
	P = ab * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	cz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(cz) <= uint32(w) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = w + ac
	cA = *(*int32)(unsafe.Add(a, _consts[5]))
	cB = 37
	*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(w)>>4)))) = uint8(cB)
	e = w
z:
	cD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(cD+e))) = l1
	ad = 0
	cE = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = cE + e + ad
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+16)) = uint8(ad)
	cF = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(cF+e)+4)) = 1
	c = f + e
	f7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = f7
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a9)
	if uint32(base.I32_wrap_i64(a9)) < 3 {
		goto d
	}
	cG = 0
	af = *(*int32)(unsafe.Add(a, _consts[18]))
	if af == cG {
		goto d
	}
	if uint32(e) < uint32(af) {
		goto A
	}
	cH = *(*int32)(unsafe.Add(a, _consts[19]))
	ag = int32(uint32(e) >> 5)
	ah = cH + ag&134217472 + ag&224
	d6 = *(*int64)(unsafe.Add(a, uint32(ah)))
	d7 = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if d6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(d7^-1) == 0 {
		goto d
	}
A:
	cI = *(*int32)(unsafe.Add(a, _consts[20]))
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(e)>>9)))) = uint8(cJ)
d:
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eb
	Fn1716(m, b+3984, b+1328, b+1312)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ed
	cl = *(*float64)(unsafe.Add(a, uint32(l4)))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if Y != 0 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(cl) != 0 {
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cL != 72 {
		goto B
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(f8))+12))
	if cM == 0 {
		goto C
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eh
	Fn2647(m, b+1872, b+1072, 68536, 1127744)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bb
	f9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = f9
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bc
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ei
	Fn1715(m, b+1904, b+1056, b+1040, b+1024)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
b:
	gd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = gd
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bu
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eQ
	Fn2647(m, b+3984, b+960, 68560, 1127816)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = ge
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bv
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eR
	c8 = Fn2628(m, b+944, 68576, 9)
	a = m.M
	if c8 != 0 {
		goto D
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eT
	c9 = Fn2628(m, b+912, 68592, 8)
	a = m.M
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eU
	gf = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gf
	if c9 == 0 {
		goto E
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eW
	Fn2647(m, b+3984, b+896, 68608, 1127960)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bx
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bw
	Fn321(m, b+3984, db, b+880)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eY
	t = b + 864
	p = b + 848
	dd = m.G0
	l = dd - 32
	m.G0 = l
	by = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if by != 1 {
		goto F
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(p)+8))
	gg = *(*float64)(unsafe.Add(a, uint32(t)))
	gh = *(*float64)(unsafe.Add(a, uint32(p)))
	z = base.B2i32(eZ == 1) & base.F64_eq(gg, gh)
e:
	m.G0 = l + 32
	if z == 0 {
		goto G
	}
	gk = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = gk
	bz = 4679451119070478336
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bA
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bA
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e4
	Fn1123(m, b+3984, b+832, b+816)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	if base.F64_eq(gl, float64(0)) != 0 {
		goto H
	}
G:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e6
	Fn2534(m, b+640)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
y:
	cC = Fn2538(m, ac, 37)
	a = m.M
	e = cC
	goto z
m:
	O = *(*float64)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bn = base.I64_extend_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = O
	cm = *(*float64)(unsafe.Add(a, uint32(l4)))
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bo != 1 {
		goto I
	}
	if s != 1 {
		goto c
	}
	if base.F64_ne(cm, O) != 0 {
		goto c
	}
	goto b
B:
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ew
	Fn2647(m, b+1840, b+1136, 68536, 1468520)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bl
	gb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = gb
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bk
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bm
	Fn1715(m, b+3984, b+1120, b+1104, b+1088)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto b
C:
	el = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = el
	ga = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = ga
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aj = 72
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[2]))))
	Q = ai * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	cP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if uint32(cP) <= uint32(x) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3]))) = x + ak
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(x)>>4)))) = uint8(aj)
	r = x
K:
	y = f + r
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	em = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = en
	al = b + 1008
	i = *(*float64)(unsafe.Add(a, uint32(al)))
	bd = *(*int64)(unsafe.Add(a, uint32(al)+8))
	be = bd + -1
	if 3 < uint64(be) {
		goto f
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto L
	}
	bf = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bf) {
		goto M
	}
	bg = bf
N:
	E = bg
n:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = cV + r
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	if E == 0 {
		goto O
	}
	bi = E
P:
	*(*int64)(unsafe.Add(a, uint32(ap+cU)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(r)
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eo
	Fn1169(m, b+3984, b+992, b+976)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = es
	goto b
J:
	cR = Fn2538(m, ak, aj)
	a = m.M
	r = cR
	goto K
f:
	E = bd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
L:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
Q:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	ao = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
R:
	E = base.I64_extend_i32_u(ao) | -2212217395085312
	goto n
M:
	bg = 9221120237041090560
	goto N
o:
	cS = 0
	am = Fn2516(m, cS, 4)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, _consts[6]))
	R = am + cT
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(R))) = base.F64_lt(i, float64(0))
	if uint64(bh) < 4294967296 {
		goto S
	}
	an = 2
T:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = an
	ao = am
	goto R
S:
	an = 1
	goto T
O:
	bi = -2243003720663040
	goto P
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = cn
	if as&255 != 32 {
		goto U
	}
	bq = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bq
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	co = base.F64_convert_i32_u(at)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = co
	au = f + at
	F = int64(*(*uint8)(unsafe.Add(a, uint32(au)+1984)))
	cp = *(*float64)(unsafe.Add(a, uint32(au)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = co
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bq
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eH
	Fn1454(m, b+1888, b+1184, b+1168, b+1152)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
V:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cl
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto b
	}
	c3 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	if ax == c3 {
		goto q
	}
	if uint32(e) < uint32(ax) {
		goto W
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[19]))
	ay = int32(uint32(e) >> 5)
	az = c4 + ay&134217472 + ay&224
	eO = *(*int64)(unsafe.Add(a, uint32(az)))
	eP = *(*int64)(unsafe.Add(a, uint32(az)+16))
	if eO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(eP^-1) == 0 {
		goto q
	}
W:
	c5 = *(*int32)(unsafe.Add(a, _consts[20]))
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(e)>>9)))) = uint8(c6)
q:
	goto b
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	gc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	as = ar
	bp = base.I64_extend_i32_u(ar) & 255
	cn = gc
	goto p
I:
	aq = base.I32_wrap_i64(bo)
	if aq&-129 != 67 {
		goto X
	}
	if s&127 == 67 {
		goto Y
	}
X:
	if aq != s {
		as = s
		bp = bn
		cn = O
		goto p
	}
	if base.I32_trunc_sat_f64_u(cm) != base.I32_trunc_sat_f64_u(O) {
		goto c
	}
	goto b
Y:
	eA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eD
	cZ = Fn2629(m, b+1296, b+1280)
	a = m.M
	if cZ != 0 {
		goto b
	}
	goto c
U:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = br
	Fn2647(m, b+3984, b+1264, 31320, 1468592)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Z
	bt = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bt
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = base.F64_convert_i32_u(av)
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = cq
	aw = f + av
	G = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+1984)))
	cr = *(*float64)(unsafe.Add(a, uint32(aw)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = G
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = G
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eL
	Fn1722(m, b+3984, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eN
	goto V
r:
	a1 = 72
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[2]))))
	W = a2 * 12
	C = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	dW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	if uint32(dW) <= uint32(C) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3]))) = C + a3
	dX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(C)>>4)))) = uint8(a1)
	v = C
aa:
	D = f + v
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	b8 = 4647187049865019392
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b8
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b8
	a4 = b + 560
	k = *(*float64)(unsafe.Add(a, uint32(a4)))
	ca = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	cb = ca + -1
	if 3 < uint64(cb) {
		goto g
	}
	switch base.I32_wrap_i64(cb) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ab
	}
	cc = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cc) {
		goto ac
	}
	cd = cc
ad:
	N = cd
s:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[6]))
	a8 = d2 + v
	*(*int32)(unsafe.Add(a, uint32(a8))) = 1
	if N == 0 {
		goto ae
	}
	cf = N
af:
	*(*int64)(unsafe.Add(a, uint32(a8+d1)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = o
	cg = 4647187049865019392
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cg
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(v)
	ci = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ci
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f4
	Fn830(m, b+3984, b+544, b+528, b+512, b+496)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ck
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	Fn1017(m, b+1424, b+480, b+464, b+448, b+432)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f6
	Fn2534(m, b+416)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f2 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f3
	m.G0 = b + 4000
	return
ag:
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	gv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fZ
	Fn2647(m, b+3984, b+48, 68608, 1128824)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = b7
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	Fn321(m, b+3984, dT, b+32)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f1
	Fn2534(m, b+16)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	gu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fW
	Fn2647(m, b+3984, b+80, 4392, 1128752)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fY
	V = b + 1856
	goto t
u:
	Fn2536(m, 42, 68400)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn2536(m, 42, 67584)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aT = 72
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[2]))))
	T = aU * 12
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	dF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	if uint32(dF) <= uint32(A) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3]))) = A + aV
	dG = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(A)>>4)))) = uint8(aT)
	u = A
ak:
	B = f + u
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	bR = 4648488871632306176
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bR
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bR
	aW = b + 800
	j = *(*float64)(unsafe.Add(a, uint32(aW)))
	bT = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	bU = bT + -1
	if 3 < uint64(bU) {
		goto h
	}
	switch base.I32_wrap_i64(bU) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto al
	}
	bV = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bV) {
		goto am
	}
	bW = bV
an:
	L = bW
v:
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[6]))
	a0 = dL + u
	*(*int32)(unsafe.Add(a, uint32(a0))) = 1
	if L == 0 {
		goto ao
	}
	bY = L
ap:
	*(*int64)(unsafe.Add(a, uint32(a0+dK)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = n
	bZ = 4648488871632306176
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bZ
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(u)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b1
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fT
	Fn830(m, b+3984, b+784, b+768, b+752, b+736)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = b3
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	Fn1017(m, b+1568, b+720, b+704, b+688, b+672)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fV
	Fn2534(m, b+656)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	gt = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bQ
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fQ
	Fn2647(m, b+3984, b+928, 4392, 1127888)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fS
	V = b + 1888
	goto t
E:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e8
	Fn2647(m, b+3984, b+624, 68560, 1128032)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bC
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e9
	if bC&4294967167 != 67 {
		goto aq
	}
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bD
	gm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = gm
	if bD != 32 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(aC)
	aD = f + aC
	I = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+1984)))
	cs = *(*float64)(unsafe.Add(a, uint32(aD)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fd
	Fn1454(m, b+1856, b+160, b+144, b+128)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
i:
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	gr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fK
	Fn2647(m, b+3984, b+112, 68560, 1128680)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	dx = Fn2628(m, b+96, 68576, 9)
	a = m.M
	if dx != 0 {
		goto ah
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fM
	dy = Fn2628(m, b+64, 68592, 8)
	a = m.M
	if dy != 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(q)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = cv
	aN = f + q
	*(*float64)(unsafe.Add(a, uint32(aN)+2424)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = base.I64_extend_i32_u(S)
	*(*uint8)(unsafe.Add(a, uint32(aN)+2432)) = uint8(S)
	if uint32(S) < 3 {
		goto j
	}
	dz = 0
	aO = *(*int32)(unsafe.Add(a, _consts[18]))
	if aO == dz {
		goto j
	}
	if uint32(q) < uint32(aO) {
		goto as
	}
	dA = *(*int32)(unsafe.Add(a, _consts[19]))
	aP = int32(uint32(q) >> 5)
	aQ = dA + aP&134217472 + aP&224
	fN = *(*int64)(unsafe.Add(a, uint32(aQ)))
	fO = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	if fN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(fO^-1) == 0 {
		goto j
	}
as:
	dB = *(*int32)(unsafe.Add(a, _consts[20]))
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(dB+int32(uint32(q)>>9)))) = uint8(dC)
j:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(aR)
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	aS = f + aR
	gs = *(*float64)(unsafe.Add(a, uint32(aS)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = gs
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+2448)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b))) = fP
	Fn2534(m, b)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aB = base.I32_wrap_i64(by)
	if aB&-129 != 67 {
		goto at
	}
	if aA&-129 == 67 {
		e0 = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = e0
		e1 = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = e1
		e2 = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(l))) = e2
		e3 = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = e3
		de = Fn2629(m, l+16, l)
		a = m.M
		z = de
		goto e
	}
at:
	if aB != aA {
		z = 0
		goto e
	}
	gi = *(*float64)(unsafe.Add(a, uint32(t)))
	gj = *(*float64)(unsafe.Add(a, uint32(p)))
	z = base.B2i32(base.I32_trunc_sat_f64_u(gi) == base.I32_trunc_sat_f64_u(gj))
	goto e
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(aG)
	aH = f + aG
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+2400)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bG
	cu = *(*float64)(unsafe.Add(a, uint32(aH)+2392))
	*(*float64)(unsafe.Add(a, uint32(l2))) = cu
	if bG != 7 {
		goto au
	}
	if base.I32_trunc_sat_f64_u(cu) == 0 {
		goto k
	}
au:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fl
	Fn2647(m, b+3984, b+608, 88464, 1128104)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bH
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = 4636737291354636288
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bI
	if bH != bI {
		goto av
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_gt(gn, float64(100)) == 0 {
		goto k
	}
	goto r
ar:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	Fn2647(m, b+1824, b+240, 31320, 1468664)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 37
	aF = f + aE
	ct = *(*float64)(unsafe.Add(a, uint32(aF)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = ct
	J = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = J
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fj
	Fn1722(m, b+1856, b+224, b+208, b+192, b+176)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto i
k:
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bJ
	gp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l2))) = gp
	if bJ == 0 {
		goto ai
	}
	bK = 4679452218582106112
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bL
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bL
	Fn1564(m, b+3984, b+400, 68560, b+384, 1128176, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = K
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ft
	if K == 0 {
		goto u
	}
	if K != 7 {
		goto aw
	}
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.I32_trunc_sat_f64_u(gq) == 0 {
		goto u
	}
aw:
	dp = 0
	aI = *(*int32)(unsafe.Add(a, _consts[23]))
	aJ = Fn2516(m, dp, 6)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = aJ + dq
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aK))) = aI + 340
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(aJ)
	dr = 0
	aL = Fn2516(m, dr, 6)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = aL + ds
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aM))) = aI + 341
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(aL)
	if base.I32_wrap_i64(K) != 32 {
		goto ax
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fz
	Fn1454(m, b+1824, b+288, b+272, b+256)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto i
av:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fq
	dm = Fn2641(m, b+592, b+576)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == -1 {
		goto r
	}
	goto k
ax:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fB
	Fn2647(m, b+1776, b+368, 31320, 1468736)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fE
	Fn1722(m, b+1824, b+352, b+336, b+320, b+304)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto i
aj:
	dH = Fn2538(m, aV, aT)
	a = m.M
	u = dH
	goto ak
h:
	L = bT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto v
al:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto h
	}
ay:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	aZ = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
az:
	L = base.I64_extend_i32_u(aZ) | -2212217395085312
	goto v
am:
	bW = 9221120237041090560
	goto an
w:
	dI = 0
	aX = Fn2516(m, dI, 4)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, _consts[6]))
	U = aX + dJ
	bX = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(j, float64(0))
	if uint64(bX) < 4294967296 {
		goto aA
	}
	aY = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aY
	aZ = aX
	goto az
aA:
	aY = 1
	goto aB
ao:
	bY = -2243003720663040
	goto ap
Z:
	dY = Fn2538(m, a3, a1)
	a = m.M
	v = dY
	goto aa
g:
	N = ca<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto s
ab:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
aC:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	a7 = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
aD:
	N = base.I64_extend_i32_u(a7) | -2212217395085312
	goto s
ac:
	cd = 9221120237041090560
	goto ad
x:
	dZ = 0
	a5 = Fn2516(m, dZ, 4)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, _consts[6]))
	X = a5 + d0
	ce = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(k, float64(0))
	if uint64(ce) < 4294967296 {
		goto aE
	}
	a6 = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a6
	a7 = a5
	goto aD
aE:
	a6 = 1
	goto aF
ae:
	cf = -2243003720663040
	goto af
}
func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bL, b, bM, bN, bO, bP, p, as, at, bQ, s, bR, bS, c, au, L int32
	var bT, bU, bV, av, bW, bX, t, f, N, aw, D, ax, bY, ay, O, az int32
	var E, aA, bZ, aB, aC, aD, z, u, b0, g, aE, aF, b1, F, b2, b3 int32
	var b4, b5, b6, b7, aG, b8, b9, P, Q, R, aH, aI, ca, cb, cc, cd int32
	var ce, A, v, cf, h, aJ, aK, cg, G, ch, ci, S, T, U, cj, aL int32
	var w, ck, cl, d, aM, V, cm, cn, co, aN, cp, cq, cr, cs, ct, cu int32
	var cv, aO, cw, cx, W, X, Y, cy, aP, aQ, B, x, cz, i, aR, aS int32
	var cA, H, cB, cC, cD, cE, cF, cG, aT, cH, cI, Z, aa, ab, cJ, cK int32
	var cL, ac, ad, ae, cM, C, y, cN, j, aU, aV, cO, I, cP, cQ, af int32
	var ag, ah, cR, aW, aX, cS, cT, cU, ai, aj, ak, cV, cW, cX, cY, cZ int32
	var al, am, an int32
	var e, c0, c1, c2, c3, c4, c5, aY, c6, c7, c8, c9, aZ, q, a0, a1 int64
	var da, db, dc, dd, de, df, dg, J, a2, a3, dh, di, dj, dk, a4, dl int64
	var dm, dn, do, a5, a6, dp, dq, dr, a7, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, k, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, a8, a9, K, dT, dU, dV, ba, dW, dX, dY, dZ int64
	var bb, d0, d1, bc, bd, d2, d3, be, d4, d5, d6, d7, d8, bf, bg, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, bh, er, es, et, bi, r, bj, bk, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, l, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, eW, bl, bm, bn, bo, eX, bp, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, n, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, bq, br, ft int64
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, bs, fD, fE, fF, fG, fH, fI int64
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int64
	var fZ, bt, bu, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, bv, bw, gp, gq, gr int64
	var gs, bx, by, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK int64
	var gL, gM, gN, ao, gO, o, bz, ap, bA, bB, aq, bC, bD, gP, gQ, gR float64
	var gS, gT, gU, gV, bE, bF, bG, bH, gW, gX, gY, gZ, g0, g1, g2, bI float64
	var ar, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, bJ, bK float64
	var hg, hh, hi, hj float64
	bL = m.G0
	b = bL - 4048
	m.G0 = b
	if 33030144 <= uint32(b+1984) {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bM-(b+1984)) < 131073 {
		goto t
	}
	Fn936(m, b+1984)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
t:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e
	bO = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bO != 7 {
		goto G
	}
	gL = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(gL) == 0 {
		goto H
	}
G:
	c0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c1
	Fn2647(m, b+1936, b+1504, 68320, 1124864)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c3
I:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c5
	aY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	p = base.I32_wrap_i64(aY)
	as = p & -129
	if as != 67 {
		goto J
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c7
	at = 0
	bQ = Fn2628(m, b+1456, at, at)
	a = m.M
	if bQ != 0 {
		goto f
	}
K:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cV != 7 {
		goto L
	}
	hh = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(hh) == 0 {
		goto M
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 0
N:
	cZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cZ == 0 {
		goto O
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gG
	al = b + 16
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if am < 6 {
		goto u
	}
	if am&2147483519 == 67 {
		goto u
	}
	hj = *(*float64)(unsafe.Add(a, uint32(al)))
	if base.B2i32(am != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hj) != 0) != 0 {
		an = al
		goto P
	}
u:
	an = b
P:
	gH = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gI
b:
	m.G0 = b + 4048
	return
a:
	return
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 0
	goto I
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = ao
	if base.F64_eq(ao, float64(0)) != 0 {
		goto g
	}
	if aY&4294967295 != 7 {
		goto Q
	}
	gO = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(gO) == 0 {
		goto g
	}
Q:
	df = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dg
	Fn2647(m, b+4032, b+1440, 68264, 1125296)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = J
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = a2
	o = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = o
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	f = t + l2
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	bz = base.F64_convert_i32_u(N)
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bz
	a3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = J
	aw = t + N
	ap = *(*float64)(unsafe.Add(a, uint32(aw)+2520))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2528)))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = base.I64_extend_i32_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = ap
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if J != 1 {
		goto R
	}
	if D != 1 {
		goto h
	}
	if base.F64_eq(bA, ap) != 0 {
		goto i
	}
h:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	O = ay
	bB = base.F64_convert_i32_u(ay)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	az = t + O
	aq = *(*float64)(unsafe.Add(a, uint32(az)+248))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(az)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = base.I64_extend_i32_u(E)
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = aq
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if a4 != 1 {
		goto T
	}
	if E != 1 {
		goto j
	}
	if base.F64_eq(bC, aq) != 0 {
		goto k
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = aB
	bD = base.F64_convert_i32_u(aB)
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = bD
	a5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a5
	aD = t + aC
	gP = *(*float64)(unsafe.Add(a, uint32(aD)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gP
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a6
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a6
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dr
	z = b + 1072
	u = b + 1056
	b0 = m.G0
	g = b0 - 32
	m.G0 = g
	a7 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if a7 != 1 {
		goto V
	}
	ds = *(*int64)(unsafe.Add(a, uint32(u)+8))
	gQ = *(*float64)(unsafe.Add(a, uint32(z)))
	gR = *(*float64)(unsafe.Add(a, uint32(u)))
	F = base.B2i32(ds == 1) & base.F64_eq(gQ, gR)
l:
	m.G0 = g + 32
	if F == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = o
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	dx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dy
	Fn113(m, b+4032, b2, b+1040)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(l7))) = dA
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[23]))
	b6 = Fn2516(m, b4, 6)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = b6 + b7
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aG))) = b5 + 360
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = k
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dK
	Fn405(m, b+1904, b+1024, l2, b+1008, b+992, b+976, b+960, b+944, b+928)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b9 == 0 {
		goto X
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dO
	P = b + 912
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if Q < 6 {
		goto w
	}
	if Q&2147483519 == 67 {
		goto w
	}
	gU = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.B2i32(Q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gU) != 0) != 0 {
		R = P
		goto Y
	}
w:
	R = b + 896
Y:
	dP = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dQ
	goto b
Z:
	c8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c9
	s = b + 1760
	bR = 0
	bS = m.G0
	c = bS - 48
	m.G0 = c
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	gM = *(*float64)(unsafe.Add(a, uint32(b+1488)))
	L = au + base.I32_trunc_sat_f64_u(gM)
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if bT == bR {
		goto aa
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bU != 0 {
		goto ab
	}
aa:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aZ
d:
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a1
	da = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = da
	av = base.I32_wrap_i64(a1)
	if av == 33 {
		goto ac
	}
	if av != 6 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665131079630323712
x:
	m.G0 = c + 48
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = de
	bW = Fn2628(m, b+1472, 7664, 6)
	a = m.M
	ao = base.F64_convert_i32_s(bW)
	goto v
f:
	ao = base.F64_convert_i32_u(base.B2i32(2 < uint32(p&-5)) & base.B2i32(as != 67))
	goto v
J:
	switch p + -1 {
	case 0, 3:
		goto K
	case 1, 2:
		goto f
	default:
	}
	if p == 33 {
		goto Z
	}
	goto f
ab:
	bV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	q = *(*int64)(unsafe.Add(a, uint32(au+bV)))
	if q == 0 {
		a0 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = a0
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a0
		goto d
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto d
	}
	if q&4398046511104 != 0 {
		Fn2517(m, c+32, q)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto d
ad:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665148671816368128
	goto x
ac:
	db = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dc
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	gN = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gN))
	goto x
i:
	fY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fZ
	Fn2647(m, b+1920, b+1392, 68320, 1125368)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if bu != 1 {
		goto ae
	}
	if bt != 1 {
		goto c
	}
	if base.F64_ne(bJ, bK) != 0 {
		goto c
	}
y:
	f4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gb
	Fn116(m, b+1904, l2, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
af:
	cU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cU == 0 {
		goto ag
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gf
	ai = b + 1280
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj < 6 {
		goto z
	}
	if aj&2147483519 == 67 {
		goto z
	}
	hg = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(aj != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hg) != 0) != 0 {
		ak = ai
		goto ah
	}
z:
	ak = b + 1264
ah:
	gg = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gh
	goto b
k:
	fx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fy
	Fn2647(m, b+1920, b+1216, 68320, 1126736)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fC
	C = b + 1200
	y = b + 1184
	cN = m.G0
	j = cN - 32
	m.G0 = j
	bs = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if bs != 1 {
		goto ai
	}
	fD = *(*int64)(unsafe.Add(a, uint32(y)+8))
	hb = *(*float64)(unsafe.Add(a, uint32(C)))
	hc = *(*float64)(unsafe.Add(a, uint32(y)))
	I = base.B2i32(fD == 1) & base.F64_eq(hb, hc)
m:
	m.G0 = j + 32
	if I == 0 {
		goto aj
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fP
	Fn117(m, b+1904, l2, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cQ == 0 {
		goto al
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fT
	af = b + 1104
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ag < 6 {
		goto A
	}
	if ag&2147483519 == 67 {
		goto A
	}
	hf = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.B2i32(ag != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hf) != 0) != 0 {
		ah = af
		goto am
	}
A:
	ah = b + 1088
am:
	fU = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fV
	goto b
g:
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cL == 0 {
		goto an
	}
	bq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bq
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	ft = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fu
	ac = b + 176
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ad < 6 {
		goto B
	}
	if ad&2147483519 == 67 {
		goto B
	}
	ha = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(ad != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ha) != 0) != 0 {
		ae = ac
		goto ao
	}
B:
	ae = b + 160
ao:
	fv = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fw
	goto b
R:
	ax = base.I32_wrap_i64(J)
	if ax&-129 != 67 {
		goto ap
	}
	if D&127 == 67 {
		goto aq
	}
ap:
	if ax != D {
		O = N
		bB = bz
		goto S
	}
	if base.I32_trunc_sat_f64_u(bA) != base.I32_trunc_sat_f64_u(ap) {
		goto h
	}
	goto i
aq:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dk
	bY = Fn2629(m, b+1424, b+1408)
	a = m.M
	if bY != 0 {
		goto i
	}
	goto h
T:
	aA = base.I32_wrap_i64(a4)
	if aA&-129 != 67 {
		goto ar
	}
	if E&127 == 67 {
		goto as
	}
ar:
	if aA != E {
		aC = O
		bD = bB
		goto U
	}
	if base.I32_trunc_sat_f64_u(bC) != base.I32_trunc_sat_f64_u(aq) {
		goto j
	}
	goto k
as:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = do
	bZ = Fn2629(m, b+1248, b+1232)
	a = m.M
	if bZ != 0 {
		goto k
	}
	goto j
W:
	a8 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a8
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aH)
	aI = t + aH
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(aI)+944)))
	gV = *(*float64)(unsafe.Add(a, uint32(aI)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gV
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dV
	Fn1715(m, b+1696, b+880, b+864, b+848)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(ba+-1) {
		goto at
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto n
	}
o:
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bc
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bc
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d3
	A = b + 784
	v = b + 768
	cf = m.G0
	h = cf - 32
	m.G0 = h
	be = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if be != 1 {
		goto au
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	gW = *(*float64)(unsafe.Add(a, uint32(A)))
	gX = *(*float64)(unsafe.Add(a, uint32(v)))
	G = base.B2i32(d4 == 1) & base.F64_eq(gW, gX)
p:
	m.G0 = h + 32
	if G != 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 0
aw:
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ci == 0 {
		goto ax
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ek
	S = b + 672
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if T < 6 {
		goto C
	}
	if T&2147483519 == 67 {
		goto C
	}
	g0 = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.B2i32(T != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g0) != 0) != 0 {
		U = S
		goto ay
	}
C:
	U = b + 656
ay:
	el = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = em
	goto b
V:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aF = base.I32_wrap_i64(a7)
	if aF&-129 != 67 {
		goto az
	}
	if aE&-129 == 67 {
		dt = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = dt
		du = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = du
		dv = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(g))) = dv
		dw = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = dw
		b1 = Fn2629(m, g+16, g)
		a = m.M
		F = b1
		goto l
	}
az:
	if aF != aE {
		F = 0
		goto l
	}
	gS = *(*float64)(unsafe.Add(a, uint32(z)))
	gT = *(*float64)(unsafe.Add(a, uint32(u)))
	F = base.B2i32(base.I32_trunc_sat_f64_u(gS) == base.I32_trunc_sat_f64_u(gT))
	goto l
X:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dS
	goto b
q:
	ep = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eq
	Fn2647(m, b+4032, b+640, 31320, 1127672)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bh
	er = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = er
	aL = base.I32_wrap_i64(bh)
	if aL != 33 {
		goto aA
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = et
	w = b + 1616
	ck = 0
	cl = m.G0
	d = cl - 48
	m.G0 = d
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	g1 = *(*float64)(unsafe.Add(a, uint32(b+624)))
	V = aM + base.I32_trunc_sat_f64_u(g1)
	cm = *(*int32)(unsafe.Add(a, uint32(V)))
	if cm == ck {
		goto aB
	}
	cn = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if cn != 0 {
		goto aC
	}
aB:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bi
e:
	bk = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bk
	eu = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eu
	aN = base.I32_wrap_i64(bk)
	if aN == 33 {
		goto aD
	}
	if aN != 6 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665131079630323712
D:
	m.G0 = d + 48
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ey
	cp = Fn2628(m, b+608, 7648, 8)
	a = m.M
	ar = base.F64_convert_i32_s(cp)
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = ar
	if base.F64_eq(ar, float64(0)) != 0 {
		goto aG
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eA
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	eB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eC
	Fn322(m, b+1856, cq, b+336)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[23]))
	cu = Fn2516(m, cs, 6)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = cu + cv
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aO))) = ct + 360
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eM
	Fn405(m, b+1840, b+320, l2, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cx == 0 {
		goto aH
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eQ
	W = b + 208
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X < 6 {
		goto E
	}
	if X&2147483519 == 67 {
		goto E
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(W)))
	if base.B2i32(X != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g3) != 0) != 0 {
		Y = W
		goto aI
	}
E:
	Y = b + 192
aI:
	eR = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eS
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = o
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	dY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dZ
	Fn569(m, b+1664, cc, b+816)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(bb+-1) {
		goto aJ
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto o
	}
	goto q
at:
	if ba == 0 {
		goto n
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dX
	cb = Fn2522(m, b+832)
	a = m.M
	if cb != 0 {
		goto o
	}
	goto n
aJ:
	if bb == 0 {
		goto q
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d1
	ce = Fn2522(m, b+800)
	a = m.M
	if ce == 0 {
		goto q
	}
	goto o
av:
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bf
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bg
	d9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	Fn403(m, b+1888, l2, b+752, b+736, b+720, b+704, b+688)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto aw
au:
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aK = base.I32_wrap_i64(be)
	if aK&-129 != 67 {
		goto aK
	}
	if aJ&-129 == 67 {
		d5 = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = d5
		d6 = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = d6
		d7 = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(h))) = d7
		d8 = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = d8
		cg = Fn2629(m, h+16, h)
		a = m.M
		G = cg
		goto p
	}
aK:
	if aK != aJ {
		G = 0
		goto p
	}
	gY = *(*float64)(unsafe.Add(a, uint32(A)))
	gZ = *(*float64)(unsafe.Add(a, uint32(v)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(gY) == base.I32_trunc_sat_f64_u(gZ))
	goto p
ax:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eo
	goto b
aA:
	if aL == 6 {
		goto aL
	}
	bI = float64(0)
aM:
	ar = bI
	goto aF
aC:
	co = *(*int32)(unsafe.Add(a, uint32(V)+4))
	r = *(*int64)(unsafe.Add(a, uint32(aM+co)))
	if r == 0 {
		bj = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bj
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bj
		goto e
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
		goto e
	}
	if r&4398046511104 != 0 {
		Fn2517(m, d+32, r)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto e
aE:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665148671816368128
	goto D
aD:
	ev = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ew
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	g2 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(g2))
	goto D
aL:
	bI = float64(1)
	goto aM
aG:
	eV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eW
	Fn2647(m, b+4032, b+592, 68264, 1128896)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = o
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(aP)
	bn = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bn
	aQ = t + aP
	g4 = *(*float64)(unsafe.Add(a, uint32(aQ)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = g4
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bo
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eX
	B = b + 576
	x = b + 560
	cz = m.G0
	i = cz - 32
	m.G0 = i
	bp = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if bp != 1 {
		goto aN
	}
	eY = *(*int64)(unsafe.Add(a, uint32(x)+8))
	g5 = *(*float64)(unsafe.Add(a, uint32(B)))
	g6 = *(*float64)(unsafe.Add(a, uint32(x)))
	H = base.B2i32(eY == 1) & base.F64_eq(g5, g6)
r:
	m.G0 = i + 32
	if H == 0 {
		goto aO
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	e3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e6
	Fn400(m, b+1840, cB, b+544, b+528)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[23]))
	cF = Fn2516(m, cD, 6)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, _consts[6]))
	aT = cF + cG
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aT))) = cE + 360
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fg
	Fn405(m, b+1808, b+512, l2, b+496, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cI == 0 {
		goto aP
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fk
	Z = b + 400
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aa < 6 {
		goto F
	}
	if aa&2147483519 == 67 {
		goto F
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(Z)))
	if base.B2i32(aa != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g9) != 0) != 0 {
		ab = Z
		goto aQ
	}
F:
	ab = b + 384
aQ:
	fl = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	goto b
aH:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eU
	goto b
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = o
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	fp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fs
	Fn323(m, b+4032, cJ, b+368, b+352)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto g
aN:
	aR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aS = base.I32_wrap_i64(bp)
	if aS&-129 != 67 {
		goto aR
	}
	if aR&-129 == 67 {
		eZ = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = eZ
		e0 = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = e0
		e1 = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(i))) = e1
		e2 = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = e2
		cA = Fn2629(m, i+16, i)
		a = m.M
		H = cA
		goto r
	}
aR:
	if aS != aR {
		H = 0
		goto r
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(B)))
	g8 = *(*float64)(unsafe.Add(a, uint32(x)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(g7) == base.I32_trunc_sat_f64_u(g8))
	goto r
aP:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	goto b
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 0
	goto ak
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aV = base.I32_wrap_i64(bs)
	if aV&-129 != 67 {
		goto aS
	}
	if aU&-129 == 67 {
		fE = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = fE
		fF = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = fF
		fG = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(j))) = fG
		fH = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = fH
		cO = Fn2629(m, j+16, j)
		a = m.M
		I = cO
		goto m
	}
aS:
	if aV != aU {
		I = 0
		goto m
	}
	hd = *(*float64)(unsafe.Add(a, uint32(C)))
	he = *(*float64)(unsafe.Add(a, uint32(y)))
	I = base.B2i32(base.I32_trunc_sat_f64_u(hd) == base.I32_trunc_sat_f64_u(he))
	goto m
al:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fX
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 0
	goto af
ae:
	aW = base.I32_wrap_i64(bt)
	aX = base.I32_wrap_i64(bu)
	if aX&-129 != 67 {
		goto aT
	}
	if aW&-129 == 67 {
		goto aU
	}
aT:
	if aX != aW {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bJ) == base.I32_trunc_sat_f64_u(bK) {
		goto y
	}
	goto c
aU:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f3
	cS = Fn2629(m, b+1376, b+1360)
	a = m.M
	if cS == 0 {
		goto c
	}
	goto y
ag:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gj
	goto b
M:
	gk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gn
	if uint32(p) < 6 {
		goto s
	}
	hi = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hi) == 0) != 0 {
		goto s
	}
	if p|128 == 195 {
		goto s
	}
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bv
	bw = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bw
	gp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bv
	Fn1160(m, b+1904, b+144, b+128)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
aV:
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bx
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gu
	Fn1201(m, b+1888, b+112, b+96)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gC
	Fn402(m, b+1952, l2, b+80, b+64, b+48, b+32)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto N
s:
	gr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gs
	goto aV
O:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gK
	goto b
}
func Fn452(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var bb, a, bc, bd, i, c, W, C, be, bf, D, X, j, Y, E, bg int32
	var bh, bi, Z, bj, bk, bl, bm, F, bn, aa, s, bo, bp, G, ab, k int32
	var ac, H, bq, br, bs, ad, bt, bu, bv, bw, I, bx, ae, t, by, bz int32
	var J, af, l, ag, K, bA, bB, bC, ah, bD, bE, bF, bG, L, bH, ai int32
	var u, bI, bJ, N, aj, n, ak, O, bK, bL, bM, al, bN, bO, bP, bQ int32
	var P, bR, am, v, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5 int32
	var e, b6, b7, b8, b9, o, ca, Q, an, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, R, ao, ap, aq, ar, cp, cq, cr, cs int64
	var as, at, ct, cu, cv, cw, p, cx, S, au, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, w, av, aw, ax, ay, cM, cN, cO int64
	var cP, az, aA, cQ, cR, cS, cT, q, cU, T, aB, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, x, aC, aD, aE, aF, c9, da int64
	var db, dc, aG, aH, dd, de, df, dg, r, dh, U, aI, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, y, aJ, aK, aL, aM, dw int64
	var dx, dy, dz, aN, aO, dA, dB, dC, dD, aP, aQ, dE, dF, aR, aS, aT int64
	var aU, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, aV int64
	var aW, d, aX, d2, aY, d3, V, aZ, a0, f, d4, a1, d5, z, a2, a3 float64
	var g, d6, a4, d7, A, a5, a6, h, d8, a7, d9, B, a8, a9, ba float64
	bb = m.G0
	a = bb - 3584
	m.G0 = a
	if 33030144 <= uint32(a+1504) {
		goto n
	}
	bc = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bc-(a+1504)) < 131073 {
		goto n
	}
	Fn936(m, a+1504)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
n:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e
	i = *(*int32)(unsafe.Add(b, _consts[6]))
	c = i + l1
	aW = *(*float64)(unsafe.Add(b, uint32(c)+1672))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1680)))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(c)+1688)) = e
	*(*int64)(unsafe.Add(b, uint32(c)+1672)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 37
	C = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+1696)) = uint8(C)
	*(*uint8)(unsafe.Add(b, uint32(c)+1680)) = uint8(C)
	d = float64(0)
o:
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = base.I64_extend_i32_u(W) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = aW
	if W&255 != C {
		goto N
	}
	if base.F64_lt(d, aW) != 0 {
		goto p
	}
O:
	aV = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aV
	*(*int64)(unsafe.Add(b, uint32(l0))) = aV
	m.G0 = a + 3584
	return
a:
	return
P:
	Fn2536(m, 42, 67584)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2536(m, 42, 67584)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2536(m, 42, 67584)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2536(m, 42, 67584)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	aX = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(D)
	if D != 72 {
		goto T
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto q
	}
	j = base.I32_trunc_sat_f64_u(d)
U:
	if 2147483646 < uint32(j) {
		goto r
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto r
	}
	Y = base.I32_trunc_sat_f64_u(aX)
	E = i + Y
	bg = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(bg) <= uint32(j) {
		goto b
	}
	bh = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(bh) <= uint32(j) {
		goto b
	}
	bi = *(*int32)(unsafe.Add(b, uint32(E)+4))
	o = *(*int64)(unsafe.Add(b, uint32(i+bi+j<<3)))
	if o == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(o) {
		goto V
	}
	V = base.F64_reinterpret_i64(o)
	R = 1
s:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = R
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = V
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	aZ = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d
	if F == 72 {
		goto W
	}
	if F != 0 {
		goto X
	}
	Fn2536(m, 42, 67584)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = b9
	be = Fn2641(m, a+1120, a+1104)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != -1 {
		goto O
	}
	goto p
c:
	co = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d3 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	V = d3
	R = co
	goto s
T:
	if D&127 != 67 {
		goto Y
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cj
	Fn1119(m, a+3568, a+1056, a+1040)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
q:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Z
	}
	X = 0
aa:
	j = X
	goto U
Z:
	X = -1
	goto aa
r:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cf
	Fn1716(m, a+3568, a+1024, a+1008)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(Y)
	an = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = an
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cb
	Fn1616(m, a+3568, a+992, j)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto c
V:
	if o&4398046511104 == 0 {
		goto ab
	}
	Z = a + 3568
	*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	ca = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d2 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	aY = d2
	Q = ca
ac:
	if base.I32_wrap_i64(Q) != 0 {
		V = aY
		R = Q
		goto s
	}
	goto b
ab:
	aY = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	Q = int64(uint64(o)>>43) & 255
	goto ac
Y:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cn
	Fn1716(m, a+3568, a+1088, a+1072)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
j:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	a0 = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	f = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(G)
	if G != 72 {
		goto ad
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto t
	}
	k = base.I32_trunc_sat_f64_u(f)
ae:
	if 2147483646 < uint32(k) {
		goto u
	}
	if base.F64_ne(f, base.F64_convert_i32_u(k)) != 0 {
		goto u
	}
	ac = base.I32_trunc_sat_f64_u(a0)
	H = i + ac
	bq = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(bq) <= uint32(k) {
		goto d
	}
	br = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(br) <= uint32(k) {
		goto d
	}
	bs = *(*int32)(unsafe.Add(b, uint32(H)+4))
	p = *(*int64)(unsafe.Add(b, uint32(i+bs+k<<3)))
	if p == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto af
	}
	z = base.F64_reinterpret_i64(p)
	w = 1
v:
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = z
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	a2 = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(I)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = f
	if I == 72 {
		goto ag
	}
	if I != 0 {
		goto ah
	}
	Fn2536(m, 42, 67584)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = as
	at = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = at
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = at
	Fn1159(m, a+3568, a+912, a+896, a+880)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto j
W:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto w
	}
	s = base.I32_trunc_sat_f64_u(d)
ai:
	if 2147483646 < uint32(s) {
		goto x
	}
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto x
	}
	ao = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ao
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ao
	Fn2613(m, base.I32_trunc_sat_f64_u(aZ), s, a+928)
	b = m.M
	goto j
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aj
	}
	aa = 0
ak:
	s = aa
	goto ai
aj:
	aa = -1
	goto ak
x:
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aq
	ar = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ar
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ar
	Fn1159(m, a+3568, a+976, a+960, a+944)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto j
e:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d5 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	z = d5
	w = cL
	goto v
ad:
	if G&127 != 67 {
		goto al
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cG
	Fn1119(m, a+3568, a+832, a+816)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto e
t:
	if base.F64_gt(f, float64(0)) != 0 {
		goto am
	}
	ab = 0
an:
	k = ab
	goto ae
am:
	ab = -1
	goto an
u:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cC
	Fn1716(m, a+3568, a+800, a+784)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
d:
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(ac)
	au = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = au
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cy
	Fn1616(m, a+3568, a+768, k)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto e
af:
	if p&4398046511104 == 0 {
		goto ao
	}
	ad = a + 3568
	*(*int64)(unsafe.Add(b, uint32(ad)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d4 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	a1 = d4
	S = cx
ap:
	if base.I32_wrap_i64(S) != 0 {
		z = a1
		w = S
		goto v
	}
	goto d
ao:
	a1 = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	S = int64(uint64(p)>>43) & 255
	goto ap
al:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cK
	Fn1716(m, a+3568, a+864, a+848)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto e
k:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	a3 = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	g = base.F64_add(f, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(J)
	if J != 72 {
		goto aq
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto y
	}
	l = base.I32_trunc_sat_f64_u(g)
ar:
	if 2147483646 < uint32(l) {
		goto z
	}
	if base.F64_ne(g, base.F64_convert_i32_u(l)) != 0 {
		goto z
	}
	ag = base.I32_trunc_sat_f64_u(a3)
	K = i + ag
	bA = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(bA) <= uint32(l) {
		goto f
	}
	bB = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(bB) <= uint32(l) {
		goto f
	}
	bC = *(*int32)(unsafe.Add(b, uint32(K)+4))
	q = *(*int64)(unsafe.Add(b, uint32(i+bC+l<<3)))
	if q == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(q) {
		goto as
	}
	A = base.F64_reinterpret_i64(q)
	x = 1
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = A
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	a5 = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(L)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = g
	if L == 72 {
		goto at
	}
	if L != 0 {
		goto au
	}
	Fn2536(m, 42, 67584)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = az
	aA = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aA
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aA
	Fn1159(m, a+3568, a+688, a+672, a+656)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto k
ag:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto B
	}
	t = base.I32_trunc_sat_f64_u(f)
av:
	if 2147483646 < uint32(t) {
		goto C
	}
	if base.F64_ne(f, base.F64_convert_i32_u(t)) != 0 {
		goto C
	}
	av = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = av
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = av
	Fn2613(m, base.I32_trunc_sat_f64_u(a2), t, a+704)
	b = m.M
	goto k
B:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aw
	}
	ae = 0
ax:
	t = ae
	goto av
aw:
	ae = -1
	goto ax
C:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ax
	ay = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ay
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ay
	Fn1159(m, a+3568, a+752, a+736, a+720)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto k
g:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d7 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	A = d7
	x = c8
	goto A
aq:
	if J&127 != 67 {
		goto ay
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c3
	Fn1119(m, a+3568, a+608, a+592)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto g
y:
	if base.F64_gt(g, float64(0)) != 0 {
		goto az
	}
	af = 0
aA:
	l = af
	goto ar
az:
	af = -1
	goto aA
z:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cZ
	Fn1716(m, a+3568, a+576, a+560)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto g
f:
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(ag)
	aB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aB
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cV
	Fn1616(m, a+3568, a+544, l)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto g
as:
	if q&4398046511104 == 0 {
		goto aB
	}
	ah = a + 3568
	*(*int64)(unsafe.Add(b, uint32(ah)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d6 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	a4 = d6
	T = cU
aC:
	if base.I32_wrap_i64(T) != 0 {
		A = a4
		x = T
		goto A
	}
	goto f
aB:
	a4 = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	T = int64(uint64(q)>>43) & 255
	goto aC
ay:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c7
	Fn1716(m, a+3568, a+640, a+624)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto g
l:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	a6 = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	h = base.F64_add(g, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(N)
	if N != 72 {
		goto aD
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto D
	}
	n = base.I32_trunc_sat_f64_u(h)
aE:
	if 2147483646 < uint32(n) {
		goto E
	}
	if base.F64_ne(h, base.F64_convert_i32_u(n)) != 0 {
		goto E
	}
	ak = base.I32_trunc_sat_f64_u(a6)
	O = i + ak
	bK = *(*int32)(unsafe.Add(b, uint32(O)))
	if uint32(bK) <= uint32(n) {
		goto h
	}
	bL = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(bL) <= uint32(n) {
		goto h
	}
	bM = *(*int32)(unsafe.Add(b, uint32(O)+4))
	r = *(*int64)(unsafe.Add(b, uint32(i+bM+n<<3)))
	if r == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(r) {
		goto aF
	}
	y = 1
	B = base.F64_reinterpret_i64(r)
F:
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = B
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	a8 = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(P)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = h
	if P == 72 {
		goto aG
	}
	if P != 0 {
		goto aH
	}
	Fn2536(m, 42, 67584)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aG
	aH = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aH
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aH
	Fn1159(m, a+3568, a+464, a+448, a+432)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto l
at:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto G
	}
	u = base.I32_trunc_sat_f64_u(g)
aI:
	if 2147483646 < uint32(u) {
		goto H
	}
	if base.F64_ne(g, base.F64_convert_i32_u(u)) != 0 {
		goto H
	}
	aC = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aC
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aC
	Fn2613(m, base.I32_trunc_sat_f64_u(a5), u, a+480)
	b = m.M
	goto l
G:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aJ
	}
	ai = 0
aK:
	u = ai
	goto aI
aJ:
	ai = -1
	goto aK
H:
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aE
	aF = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aF
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aF
	Fn1159(m, a+3568, a+528, a+512, a+496)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto l
i:
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d9 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	y = dv
	B = d9
	goto F
aD:
	if N&127 != 67 {
		goto aL
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dq
	Fn1119(m, a+3568, a+384, a+368)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto i
D:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aM
	}
	aj = 0
aN:
	n = aj
	goto aE
aM:
	aj = -1
	goto aN
E:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dm
	Fn1716(m, a+3568, a+352, a+336)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto i
h:
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(ak)
	aI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aI
	di = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = di
	Fn1616(m, a+3568, a+320, n)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto i
aF:
	if r&4398046511104 == 0 {
		goto aO
	}
	al = a + 3568
	*(*int64)(unsafe.Add(b, uint32(al)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	dh = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d8 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	U = dh
	a7 = d8
aP:
	if base.I32_wrap_i64(U) != 0 {
		y = U
		B = a7
		goto F
	}
	goto h
aO:
	U = int64(uint64(r)>>43) & 255
	a7 = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto aP
aL:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = du
	Fn1716(m, a+3568, a+416, a+400)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto i
m:
	aP = w & 4294967295
	if aP != 7 {
		goto aQ
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto I
	}
aQ:
	aQ = x & 4294967295
	if aQ != 7 {
		goto aR
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto I
	}
aR:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dF
	Fn2647(m, a+3568, a+192, 68624, 1139624)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aR
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = a9
	aS = aR & 4294967295
	if aS != 7 {
		goto J
	}
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto J
	}
	if aQ == 0 {
		goto S
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aT
	Fn1564(m, a+1488, a+96, 4208, a+80, 1139696, 1)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
K:
	if aP == 0 {
		goto P
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dV
	Fn1564(m, a+3568, a+64, 68624, a+48, 1139984, 1)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
I:
	ba = base.F64_add(h, float64(1))
	if y != 1 {
		goto aS
	}
	if base.F64_eq(B, float64(0)) != 0 {
		d = ba
		goto o
	}
aS:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a))) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d1
	Fn453(m, a+3568, l1, a+32, a+16, a)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d = ba
	goto o
aH:
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aN
	aO = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aO
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aO
	Fn1159(m, a+3568, a+240, a+224, a+208)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto m
aG:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto L
	}
	v = base.I32_trunc_sat_f64_u(h)
aT:
	if 2147483646 < uint32(v) {
		goto M
	}
	if base.F64_ne(h, base.F64_convert_i32_u(v)) != 0 {
		goto M
	}
	aJ = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aJ
	Fn2613(m, base.I32_trunc_sat_f64_u(a8), v, a+256)
	b = m.M
	goto m
L:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aU
	}
	am = 0
aV:
	v = am
	goto aT
aU:
	am = -1
	goto aV
M:
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aL
	aM = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aM
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aM
	Fn1159(m, a+3568, a+304, a+288, a+272)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto m
J:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dJ
	Fn2647(m, a+1456, a+176, 4208, 1139768)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(b, uint32(a)+1496))
	if bX == 0 {
		goto R
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dN
	Fn1564(m, a+3568, a+160, 4208, a+144, 1139840, 1)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if aS == 0 {
		goto Q
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dR
	Fn1564(m, a+3568, a+128, 4208, a+112, 1139912, 1)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto K
	goto K
}
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, aW, aX, aY, aZ, a0, u, v, a1, a2, a3, a4, a5, n, a6 int32
	var a7, a8, a9, w, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var x, o, h, bm, bn, bo, bp, bq, y, e, z, p, br, bs, bt, A int32
	var bu, bv, bw, bx, by, B, C, bz, bA, bB, bC, D, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, E, bL, bM, bN, q, bO, bP, bQ, bR, bS, r, bT int32
	var bU, bV, bW, bX, bY int32
	var c, F, G, bZ, b0, H, I, b1, b2, b3, b4, J, K, b5, b6, b7 int64
	var b8, b9, ca, i, L, N, cb, cc, j, O, P, Q, R, cd, ce, cf int64
	var cg, S, ch, ci, T, cj, ck, U, V, cl, cm, cn, co, cp, cq, cr int64
	var cs, W, ct, cu, cv, cw, cx, cy, cz, X, cA, cB, Y, cC, cD, cE int64
	var cF, cG, Z, aa, ab, ac, k, cH, cI, cJ, cK, ad, ae, cL, cM, af int64
	var ag, cN, cO, s, cP, cQ, ah, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, f, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, dh, ai, aj, di, ak, dj, dk, dl, dm, dn, al, am, an, do int64
	var ao, dp, dq, dr, ds, dt, du, ap, dv, aq, dw, dx, dy, dz, t, dA int64
	var dB, dC, dD, dE, ar, as, dF, dG, at, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, au, dS, av, aw, dT, dU, dV, dW, dX, dY, ax, ay int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, az, d8, d9, aA, ea, eb, aB int64
	var aC, ec, ed, ee, ef, eg, eh, aD int64
	var aE, aF, ei, ej, ek, aG, el, aH, aI, d, g, em, en, eo, ep, eq float64
	var aJ, aK, aL, er, aM, aN, l, aO, aP, es, aQ, et, aR, aS, aT, aU float64
	var eu, ev float64
	_ = bm
	aV = m.G0
	b = aV - 3680
	m.G0 = b
	if 33030144 <= uint32(b+1616) {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+1616)) < 131073 {
		goto k
	}
	Fn936(m, b+1616)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
k:
	c = 0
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
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = F
	G = 4682146022070157312
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = G
	Fn1543(m, b+1600, b+1120, 231454210)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b0
	Fn2647(m, b+1584, b+1104, 107832, 1337192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = I
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b4
	Fn1715(m, b+1344, b+1088, b+1072, b+1056)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if K != 1 {
		goto u
	}
	if J != 1 {
		goto b
	}
	if base.F64_eq(aF, aE) != 0 {
		goto c
	}
b:
	b9 = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b9
	ca = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ca
	Fn2647(m, b+1536, b+1008, 107856, 1337264)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i
	L = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = N
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cc
	Fn1715(m, b+1504, b+992, b+976, b+960)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j
	O = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = j
	P = 4679432977128620032
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j
	Fn1196(m, b+1488, b+944, b+928)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cg
	Fn1727(m, b+1472, b+912, b+896, b+880)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+1480))
	if n < 6 {
		goto d
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ei) == 0) != 0 {
		goto d
	}
	if n|128 == 195 {
		goto d
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = S
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ci
	T = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	Fn1160(m, b+1456, b+864, b+848)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
v:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = U
	V = 4682147671337598976
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cm
	Fn1201(m, b+1552, b+832, b+816)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
w:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cs
	Fn2647(m, b+3664, b+800, 72976, 1337336)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = W
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ct
	if base.I32_wrap_i64(W) == 0 {
		goto x
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cx
	Fn1564(m, b+3664, b+784, 99600, b+768, 1337408, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cz
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if X != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = 0
l:
	Z = 4681827713453916160
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aa
	Fn1543(m, b+3664, b+704, -1907177079)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ac
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cI
	Fn1715(m, l3, b+688, b+672, b+656)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cK
	Fn2647(m, b+3664, b+640, 98448, 1337624)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	bf = Fn2628(m, b+624, 107864, 6)
	a = m.M
	if bf == 0 {
		goto m
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cM
	Fn2647(m, b+3664, b+608, 103528, 1337696)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cO
	Fn1726(m, l2, b+592, b+576)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if s != 72 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	ek = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(ek))))
	aG = base.F64_convert_i32_u(bk)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = aG
	aH = aG
	x = bi
A:
	if x != 0 {
		goto B
	}
	if base.F64_eq(aH, float64(1)) != 0 {
		goto C
	}
B:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	h = base.I32_wrap_i64(s)
	bm = base.B2i32(h != 72)
	aI = float64(0)
	d = aI
	g = aI
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = d
	if h != 72 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	em = *(*float64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(em))))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(bn)
F:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if cW != 1 {
		goto n
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if cX != 1 {
		goto n
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.F64_lt(en, eo) != 0 {
		goto o
	}
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 2
	aO = float64(1)
	if base.F64_eq(g, aO) != 0 {
		goto H
	}
	aP = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = aP
	if base.F64_ne(g, float64(1)) != 0 {
		goto m
	}
J:
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dE
	Fn2647(m, b+3664, b+496, 72976, 1337912)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ar
	if s != 72 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[6]))
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+base.I32_trunc_sat_f64_u(es))))
	aQ = base.F64_convert_i32_u(bJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = aQ
	aR = aQ
	E = bH
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 195
	aS = float64(107880)
	if base.F64_ne(aR, float64(1)) != 0 {
		goto M
	}
	aT = float64(99704)
N:
	if E != 0 {
		goto O
	}
	aU = aT
P:
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aU
	bL = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if bL == 0 {
		goto Q
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dL
	Fn1564(m, b+3664, b+464, 98448, b+448, 1337984, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dR
	Fn2647(m, b+3664, b+432, 107896, 1338056)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = au
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dS
	q = base.I32_wrap_i64(au)
	if q < 6 {
		goto e
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eu) == 0) != 0 {
		goto e
	}
	if q|128 == 195 {
		goto e
	}
	av = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aw
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	Fn1160(m, b+3664, b+416, b+400)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dW
R:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ax
	ay = 4681280706419097600
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d0
	Fn1201(m, b+1424, b+384, b+368)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if bQ == 0 {
		goto S
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d4
	Fn1564(m, b+3664, b+352, 99736, b+336, 1338128, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d6
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1576)))
	Fn2647(m, b+1408, b+320, 107912, 1338200)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	if r < 6 {
		goto f
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ev) == 0) != 0 {
		goto f
	}
	if r|128 == 195 {
		goto f
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = az
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d9
	aA = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	Fn1160(m, b+1392, b+304, b+288)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
T:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aB
	aC = 4681280706419097600
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ed
	Fn1201(m, b+1376, b+272, b+256)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if d7 == 0 {
		goto U
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eh
	Fn1564(m, b+3664, b+240, 99768, b+224, 1338272, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
m:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	m.G0 = b + 3680
	return
a:
	return
c:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = co
	goto w
u:
	u = base.I32_wrap_i64(J)
	v = base.I32_wrap_i64(K)
	if v&-129 != 67 {
		goto V
	}
	if u&-129 == 67 {
		goto W
	}
V:
	if v != u {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aF) != base.I32_trunc_sat_f64_u(aE) {
		goto b
	}
	goto c
W:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b8
	a1 = Fn2629(m, b+1040, b+1024)
	a = m.M
	if a1 != 0 {
		goto c
	}
	goto b
d:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ck
	goto v
U:
	Fn2536(m, 42, 67584)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2536(m, 42, 67584)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2536(m, 42, 67584)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = 4607182418800017408
	goto J
x:
	Fn2536(m, 42, 67584)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn2536(m, 42, 67584)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	ej = *(*float64)(unsafe.Add(a, uint32(l3)))
	w = base.B2i32(X != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ej) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(w)
	if w != 1 {
		goto l
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cB
	Fn2647(m, b+3664, b+752, 72976, 1337480)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Y
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cC
	if base.I32_wrap_i64(Y) == 0 {
		goto X
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cG
	Fn1564(m, b+1568, b+736, 99648, b+720, 1337552, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto l
z:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cQ
	Fn1723(m, b+3664, b+560)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ah
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cR
	el = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aH = el
	x = base.B2i32(ah != 1)
	goto A
E:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cT
	Fn1723(m, b+3664, b+544)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cV
	goto F
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = d
	if h != 72 {
		goto Y
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	e = base.I32_trunc_sat_f64_u(d)
Z:
	if 2147483646 < uint32(e) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto q
	}
	ep = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = base.I32_trunc_sat_f64_u(ep)
	p = o + z
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(br) <= uint32(e) {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bs) <= uint32(e) {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = *(*int64)(unsafe.Add(a, uint32(o+bt+e<<3)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = f
h:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aj
	di = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = di
	if base.I32_wrap_i64(aj) != 0 {
		goto ab
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(z)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	Fn1616(m, b+3664, b+112, e)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dl
ab:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dn
i:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn2647(m, b+3664, b+96, 85056, 1337768)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = an
	do = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = 0
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ao
	if an != ao {
		goto ac
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 2
	aJ = float64(0)
	B = base.F64_gt(eq, aJ)
	if B != 0 {
		goto ad
	}
	aK = aJ
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aK
	if B != 0 {
		goto r
	}
s:
	t = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = t
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dA
	if 1 < uint64(t+-1) {
		goto af
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto t
	}
	l = g
j:
	d = base.F64_add(d, float64(1))
	g = l
	goto D
n:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c1
	bp = Fn2641(m, b+528, b+512)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != -1 {
		goto G
	}
	goto o
g:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ai
	goto h
Y:
	if h&-129 != 67 {
		goto ag
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c9
	Fn1119(m, b+3664, b+176, b+160)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = db
	goto i
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ah
	}
	y = 0
ai:
	e = y
	goto Z
ah:
	y = -1
	goto ai
q:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c5
	Fn1716(m, b+1520, b+144, b+128)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto i
aa:
	if f&4398046511104 != 0 {
		A = b + 3664
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
ag:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = df
	Fn1716(m, b+3664, b+208, b+192)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dh
	goto i
r:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = du
	Fn2647(m, b+3664, b+48, 85072, 1337840)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ap
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = 0
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aq
	if ap != aq {
		goto aj
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	D = base.F64_gt(er, float64(0))
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(D)
	goto s
ac:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	C = Fn2641(m, b+80, b+64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 2
	if C == -1 {
		goto al
	}
	aL = float64(0)
am:
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aL
	if C != -1 {
		goto s
	}
	goto r
ad:
	aK = float64(1)
	goto ae
al:
	aL = float64(1)
	goto am
aj:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dz
	bB = Fn2641(m, b+32, b+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	D = base.B2i32(bB == -1)
	goto ak
t:
	l = base.F64_add(g, float64(1))
	goto j
af:
	if t == 0 {
		l = g
		goto j
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b))) = dC
	bD = Fn2522(m, b)
	a = m.M
	if bD == 0 {
		l = g
		goto j
	}
	goto t
H:
	aP = aO
	goto I
K:
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dG
	Fn1723(m, b+3664, b+480)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = at
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dH
	et = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aR = et
	E = base.B2i32(at != 1)
	goto L
M:
	aT = aS
	goto N
O:
	aU = aS
	goto P
e:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dY
	goto R
f:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eb
	goto T
}
func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var d, k, aC, aD, l, aE, aF, n, o, p, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, q, r, aP, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY int64
	var aZ, e, a0, a1, t, a2, a3, u, a4, a5, v, w, x, y, z, a6 int64
	var a7, a8, a9, ba, bb, bc, A, B, bd, be, bf, bg, bh, bi, C, bj int64
	var bk, bl, bm, bn, f, bo, bp, D, bq, br, E, bs, bt, F, G, H int64
	var I, bu, bv, bw, bx, by, bz, J, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, g, bJ, bK, K, L, N, bL, bM, bN, O, P, Q, bO, bP, bQ int64
	var bR, R, S, T, bS, bT, bU, bV, h, U, bW, V, W, bX, bY, bZ float64
	var b0, i, X, b1, Y, Z, b2, j, aa, b3, b4 float64
	ab = m.G0
	b = ab - 3040
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+976)) < 131073 {
		goto d
	}
	Fn936(m, b+976)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	c = ae + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+848)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = k
	bR = *(*float64)(unsafe.Add(a, uint32(c)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bR
	R = base.F64_convert_i32_u(l1)
	if k != 6 {
		goto s
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aD
	Fn1540(m, b+880, b+720)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(l+-1) {
		goto t
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+880))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto e
	}
f:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+864)))
	bV = *(*float64)(unsafe.Add(a, uint32(c)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = s
	aV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	aX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	Fn1715(m, b+3024, b+608, b+592, b+576)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	e = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	h = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e
	if 1 < uint64(e+-1) {
		goto u
	}
	U = float64(0)
	if base.F64_gt(h, U)|base.F64_lt(h, U) == 1 {
		goto h
	}
i:
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+848)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = t
	bW = *(*float64)(unsafe.Add(a, uint32(c)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bW
	if t != 6 {
		goto v
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	Fn1540(m, b+864, b+464)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(u+-1) {
		goto w
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+864))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto j
	}
k:
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+880)))
	b0 = *(*float64)(unsafe.Add(a, uint32(c)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = C
	bj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	bl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	Fn1715(m, b+3024, b+352, b+336, b+320)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
l:
	f = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	i = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = f
	if 1 < uint64(f+-1) {
		goto x
	}
	X = float64(0)
	if base.F64_gt(i, X)|base.F64_lt(i, X) == 1 {
		goto m
	}
n:
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	b1 = *(*float64)(unsafe.Add(a, uint32(c)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = b1
	if D != 9 {
		goto y
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	Fn1540(m, b+848, b+224)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(E+-1) {
		goto z
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto o
	}
p:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	Fn1580(m, b+3024, b+128, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
q:
	g = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	j = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = g
	if 1 < uint64(g+-1) {
		goto A
	}
	aa = float64(0)
	if base.F64_gt(j, aa)|base.F64_lt(j, aa) == 1 {
		goto b
	}
r:
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = b4
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = P
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	bO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	Fn1718(m, b+3024, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 3040
	return
a:
	return
s:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aO
	Fn2647(m, b+3024, b+800, 67064, 1470968)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bT
	q = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	bU = *(*float64)(unsafe.Add(a, uint32(c)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+864)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = r
	aP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	aS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	Fn1722(m, b+3024, b+784, b+768, b+752, b+736)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto g
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	Fn2647(m, b+928, b+688, 67064, 1183184)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(c)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bS
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+864)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	aG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	aK = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	Fn1722(m, b+3024, b+672, b+656, b+640, b+624)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
t:
	if l == 0 {
		goto f
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aF
	af = Fn2522(m, b+704)
	a = m.M
	if af == 0 {
		goto f
	}
	goto e
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
u:
	if e == 0 {
		goto i
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a1
	al = Fn2522(m, b+560)
	a = m.M
	if al == 0 {
		goto i
	}
	goto h
v:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	Fn2647(m, b+3024, b+544, 67064, 1471040)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bY
	A = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	bZ = *(*float64)(unsafe.Add(a, uint32(c)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = A
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = B
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	be = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	bg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bi
	Fn1722(m, b+3024, b+528, b+512, b+496, b+480)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto l
j:
	v = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	Fn2647(m, b+3024, b+432, 67064, 1183256)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = y
	bX = *(*float64)(unsafe.Add(a, uint32(c)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bX
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ba
	Fn1722(m, b+3024, b+416, b+400, b+384, b+368)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto l
w:
	if u == 0 {
		goto k
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a5
	am = Fn2522(m, b+448)
	a = m.M
	if am == 0 {
		goto k
	}
	goto j
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
x:
	if f == 0 {
		goto n
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	as = Fn2522(m, b+304)
	a = m.M
	if as == 0 {
		goto n
	}
	goto m
y:
	by = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	Fn2647(m, b+3024, b+288, 82160, 1471112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = b2
	J = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	bA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	Fn1715(m, b+3024, b+272, b+256, b+240)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto q
o:
	F = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	Fn2647(m, b+3024, b+192, 82160, 1183328)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	bu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn1715(m, b+3024, b+176, b+160, b+144)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto q
z:
	if E == 0 {
		goto p
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	at = Fn2522(m, b+208)
	a = m.M
	if at == 0 {
		goto p
	}
	goto o
b:
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = b3
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = K
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+864)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	bL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	Fn1718(m, l0, b+80, b+64, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
A:
	if g == 0 {
		goto r
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	az = Fn2522(m, b+96)
	a = m.M
	if az == 0 {
		goto r
	}
	goto b
	goto b
}
func Fn646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c2, b, c3, c4, aq, c, g, c5, q, R, c6, ar, as, at, au, c7 int32
	var av, c8, aw, ax, c9, da, db, ay, h, dc, r, S, dd, az, aA, aB int32
	var aC, de, aD, df, aE, aF, dg, dh, di, aG, aH, i, dj, s, T, dk int32
	var aI, aJ, aK, dl, dm, aL, dn, aM, aN, do, dp, dq, aO, d, dr, t int32
	var U, ds, aP, aQ, aR, aS, dt, aT, du, aU, aV, dv, dw, dx, dy, u int32
	var V, dz, aW, aX, aY, aZ, dA, a0, dB, a1, a2, dC, dD, dE, dF, v int32
	var W, dG, a3, a4, a5, a6, dH, a7, dI, a8, a9, dJ, dK, dL, dM, w int32
	var X, dN, ba, bb, bc, bd, dO, be, dP, bf, bg, dQ, dR, dS, dT, x int32
	var Y, dU, bh, bi, bj, bk, dV, bl, dW, bm, bn, dX, dY, dZ, bo, y int32
	var d0, z, Z, d1, bp, bq, br, d2, d3, bs, j, d4, A, aa, d5, bt int32
	var bu, bv, d6, d7, bw, d8, bx, by, d9, ea, eb, ec, B, ab, ed, bz int32
	var bA, bB, ee, ef, bC, eg, bD, bE, eh, ei, ej, bF, k, ek, C, ac int32
	var el, bG, bH, bI, bJ, em, bK, en, bL, bM, eo, ep, eq, bN, l, er int32
	var D, ad, es, bO, bP, bQ, et, eu, bR, ev, bS, bT, ew, ex, ey, ez int32
	var E, ae, eA, bU, bV, bW, eB, eC, bX, eD, bY, bZ, eE, eF, eG, eH int32
	var F, af, eI, b0, b1, b2, eJ, eK, b3, eL, b4, b5, eM, eN, eO, eP int32
	var G, ag, eQ, b6, b7, b8, b9, eR, ca, eS, cb, cc, eT, eU, eV, cd int32
	var n, eW, H, ah, eX, ce, cf, cg, ch, eY, ci, eZ, cj, ck, e0, e1 int32
	var e2, cl, I, e3, J, ai, e4, cm, cn, co, e5, e6, e7, K, aj, e8 int32
	var cp, cq, cr, e9, fa, cs, o, fb, L, ak, fc, ct, cu, cv, fd, fe int32
	var cw, ff, cx, cy, fg, fh, fi, cz, N, fj, O, al, fk, cA, cB, cC int32
	var fl, fm, fn, P, am, fo, cD, cE, cF, fp, fq, cG, p, fr, Q, an int32
	var fs, cH, cI, cJ, ft, fu, cK, fv, cL, cM, fw, fx, fy, fz, fA int32
	var cN, e, fB, cO, fC, fD, fE, fF, fG, fH, fI, cP, fJ, fK, fL, fM int64
	var fN, fO, cQ, fP, fQ, fR, fS, fT, fU, fV, ao, fW, fX, fY, fZ, f0 int64
	var f1, f2, cR, f3, f4, f5, f6, f7, f8, cS, f9, ga, gb, gc, gd, ge int64
	var cT, gf, gg, gh, gi, gj, gk, cU, gl, gm, gn, gp, gq, gr, gs, gt int64
	var gu, gv, gw, cV, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, cW, gL, gM, gN, gO, gP, gQ, cX, gR, gS, gT, gU, gV, gW int64
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ap, ha, hb int64
	var hc, hd, he, hf, hg, hh, cY, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, hs, ht, hu, hv, hw, cZ, hx, hy, hz, hA, hB, hC, hD, hE, hF int64
	var hG, hH, hI, hJ, hK, hL, hM, c0, hN, hO, hP, hQ, hR, hS, hT, hU int64
	var hV, c1 int64
	var hW, hX, hY, hZ, f, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia float64
	var ib, ic, id, ie, ig, ih float64
	c2 = m.G0
	b = c2 - 2848
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c3-(b+752)) < 131073 {
		goto t
	}
	Fn936(m, b+752)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
t:
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cN
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto R
	}
	aq = 0
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	hW = *(*float64)(unsafe.Add(a, uint32(l2)))
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fB == 7 {
		goto S
	}
	g = aq
T:
	if g == 0 {
		q = aq
		goto U
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	q = c5
U:
	if q == 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[26])))
	if int32(uint32(R)>>16) != q {
		goto u
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ar = c + c6
	as = R & 65535
	at = 3
	au = as << (uint(at) % 32)
	hX = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(ar+au+R&65528)+8)) = hX
	*(*uint8)(unsafe.Add(a, uint32(ar+as+au&524224))) = uint8(cO)
	if uint32(base.I32_wrap_i64(cO)) < uint32(at) {
		goto b
	}
	c7 = 0
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	if av == c7 {
		goto b
	}
	if uint32(g) < uint32(av) {
		goto V
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[19]))
	aw = int32(uint32(g) >> 5)
	ax = c8 + aw&134217472 + aw&224
	fC = *(*int64)(unsafe.Add(a, uint32(ax)))
	fD = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	if fC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(fD^-1) == 0 {
		goto b
	}
V:
	c9 = *(*int32)(unsafe.Add(a, _consts[20]))
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(c9+int32(uint32(g)>>9)))) = uint8(da)
b:
	ay = 0
	hY = *(*float64)(unsafe.Add(a, uint32(l2)))
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fI == 7 {
		goto W
	}
	h = ay
X:
	if h == 0 {
		r = ay
		goto Y
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	r = dc
Y:
	if r == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[27])))
	if int32(uint32(S)>>16) != r {
		goto v
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	az = c + dd
	aA = S & 65535
	aB = 3
	aC = aA << (uint(aB) % 32)
	hZ = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(az+aC+S&65528)+8)) = hZ
	*(*uint8)(unsafe.Add(a, uint32(az+aA+aC&524224))) = uint8(cP)
	if uint32(base.I32_wrap_i64(cP)) < uint32(aB) {
		goto c
	}
	de = 0
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	if aD == de {
		goto c
	}
	if uint32(h) < uint32(aD) {
		goto Z
	}
	df = *(*int32)(unsafe.Add(a, _consts[19]))
	aE = int32(uint32(h) >> 5)
	aF = df + aE&134217472 + aE&224
	fJ = *(*int64)(unsafe.Add(a, uint32(aF)))
	fK = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	if fJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(fK^-1) == 0 {
		goto c
	}
Z:
	dg = *(*int32)(unsafe.Add(a, _consts[20]))
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(h)>>9)))) = uint8(dh)
c:
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	cQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cQ
	aG = 0
	aH = base.I32_trunc_sat_f64_u(f)
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fP == cQ {
		goto aa
	}
	i = aG
ab:
	if i == 0 {
		s = aG
		goto ac
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	s = dj
ac:
	if s == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[28])))
	if int32(uint32(T)>>16) != s {
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aI = c + dk
	aJ = T & 65535
	aK = aJ << 3
	*(*int64)(unsafe.Add(a, uint32(aI+aK+T&65528)+8)) = 0
	dl = 7
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))) = uint8(dl)
	dm = 0
	aL = *(*int32)(unsafe.Add(a, _consts[18]))
	if aL == dm {
		goto l
	}
	if uint32(i) < uint32(aL) {
		goto ad
	}
	dn = *(*int32)(unsafe.Add(a, _consts[19]))
	aM = int32(uint32(i) >> 5)
	aN = dn + aM&134217472 + aM&224
	fQ = *(*int64)(unsafe.Add(a, uint32(aN)))
	fR = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	if fQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(fR^-1) == 0 {
		goto l
	}
ad:
	do = *(*int32)(unsafe.Add(a, _consts[20]))
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(i)>>9)))) = uint8(dp)
l:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ao
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f
	aO = 0
	if e == 7 {
		goto ae
	}
	d = aO
af:
	if d == 0 {
		t = aO
		goto ag
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	t = dr
ag:
	if t == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[29])))
	if int32(uint32(U)>>16) != t {
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aP = c + ds
	aQ = U & 65535
	aR = 3
	aS = aQ << (uint(aR) % 32)
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(aP+aS+U&65528)+8)) = h0
	*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aS&524224))) = uint8(ao)
	if uint32(base.I32_wrap_i64(ao)) < uint32(aR) {
		goto d
	}
	dt = 0
	aT = *(*int32)(unsafe.Add(a, _consts[18]))
	if aT == dt {
		goto d
	}
	if uint32(d) < uint32(aT) {
		goto ah
	}
	du = *(*int32)(unsafe.Add(a, _consts[19]))
	aU = int32(uint32(d) >> 5)
	aV = du + aU&134217472 + aU&224
	fX = *(*int64)(unsafe.Add(a, uint32(aV)))
	fY = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	if fX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(fY^-1) == 0 {
		goto d
	}
ah:
	dv = *(*int32)(unsafe.Add(a, _consts[20]))
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(dv+int32(uint32(d)>>9)))) = uint8(dw)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f
	if d != 0 {
		goto ai
	}
	u = 0
aj:
	if u == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[30])))
	if int32(uint32(V)>>16) != u {
		goto y
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	dz = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aW = c + dz
	aX = V & 65535
	aY = 3
	aZ = aX << (uint(aY) % 32)
	h1 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(aW+aZ+V&65528)+8)) = h1
	*(*uint8)(unsafe.Add(a, uint32(aW+aX+aZ&524224))) = uint8(cR)
	if uint32(base.I32_wrap_i64(cR)) < uint32(aY) {
		goto e
	}
	dA = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a0 == dA {
		goto e
	}
	if uint32(d) < uint32(a0) {
		goto ak
	}
	dB = *(*int32)(unsafe.Add(a, _consts[19]))
	a1 = int32(uint32(d) >> 5)
	a2 = dB + a1&134217472 + a1&224
	f3 = *(*int64)(unsafe.Add(a, uint32(a2)))
	f4 = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	if f3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(f4^-1) == 0 {
		goto e
	}
ak:
	dC = *(*int32)(unsafe.Add(a, _consts[20]))
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(dC+int32(uint32(d)>>9)))) = uint8(dD)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f
	if d != 0 {
		goto al
	}
	v = 0
am:
	if v == 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[31])))
	if int32(uint32(W)>>16) != v {
		goto z
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	dG = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a3 = c + dG
	a4 = W & 65535
	a5 = 3
	a6 = a4 << (uint(a5) % 32)
	h2 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(a3+a6+W&65528)+8)) = h2
	*(*uint8)(unsafe.Add(a, uint32(a3+a4+a6&524224))) = uint8(cS)
	if uint32(base.I32_wrap_i64(cS)) < uint32(a5) {
		goto f
	}
	dH = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a7 == dH {
		goto f
	}
	if uint32(d) < uint32(a7) {
		goto an
	}
	dI = *(*int32)(unsafe.Add(a, _consts[19]))
	a8 = int32(uint32(d) >> 5)
	a9 = dI + a8&134217472 + a8&224
	f9 = *(*int64)(unsafe.Add(a, uint32(a9)))
	ga = *(*int64)(unsafe.Add(a, uint32(a9)+16))
	if f9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ga^-1) == 0 {
		goto f
	}
an:
	dJ = *(*int32)(unsafe.Add(a, _consts[20]))
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(d)>>9)))) = uint8(dK)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f
	if d != 0 {
		goto ao
	}
	w = 0
ap:
	if w == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[32])))
	if int32(uint32(X)>>16) != w {
		goto A
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	dN = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ba = c + dN
	bb = X & 65535
	bc = 3
	bd = bb << (uint(bc) % 32)
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(ba+bd+X&65528)+8)) = h3
	*(*uint8)(unsafe.Add(a, uint32(ba+bb+bd&524224))) = uint8(cT)
	if uint32(base.I32_wrap_i64(cT)) < uint32(bc) {
		goto g
	}
	dO = 0
	be = *(*int32)(unsafe.Add(a, _consts[18]))
	if be == dO {
		goto g
	}
	if uint32(d) < uint32(be) {
		goto aq
	}
	dP = *(*int32)(unsafe.Add(a, _consts[19]))
	bf = int32(uint32(d) >> 5)
	bg = dP + bf&134217472 + bf&224
	gf = *(*int64)(unsafe.Add(a, uint32(bg)))
	gg = *(*int64)(unsafe.Add(a, uint32(bg)+16))
	if gf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(gg^-1) == 0 {
		goto g
	}
aq:
	dQ = *(*int32)(unsafe.Add(a, _consts[20]))
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(dQ+int32(uint32(d)>>9)))) = uint8(dR)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f
	if d != 0 {
		goto ar
	}
	x = 0
as:
	if x == 0 {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[33])))
	if int32(uint32(Y)>>16) != x {
		goto B
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	dU = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bh = c + dU
	bi = Y & 65535
	bj = 3
	bk = bi << (uint(bj) % 32)
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(bh+bk+Y&65528)+8)) = h4
	*(*uint8)(unsafe.Add(a, uint32(bh+bi+bk&524224))) = uint8(cU)
	if uint32(base.I32_wrap_i64(cU)) < uint32(bj) {
		goto h
	}
	dV = 0
	bl = *(*int32)(unsafe.Add(a, _consts[18]))
	if bl == dV {
		goto h
	}
	if uint32(d) < uint32(bl) {
		goto at
	}
	dW = *(*int32)(unsafe.Add(a, _consts[19]))
	bm = int32(uint32(d) >> 5)
	bn = dW + bm&134217472 + bm&224
	gl = *(*int64)(unsafe.Add(a, uint32(bn)))
	gm = *(*int64)(unsafe.Add(a, uint32(bn)+16))
	if gl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(gm^-1) == 0 {
		goto h
	}
at:
	dX = *(*int32)(unsafe.Add(a, _consts[20]))
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(d)>>9)))) = uint8(dY)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	bo = 0
	h5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gs == 7 {
		goto au
	}
	y = bo
av:
	if y == 0 {
		z = bo
		goto aw
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = d0
aw:
	if z == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[34])))
	if int32(uint32(Z)>>16) != z {
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bp = c + d1
	bq = Z & 65535
	br = bq << 3
	*(*int64)(unsafe.Add(a, uint32(bp+br+Z&65528)+8)) = 0
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))) = uint8(d2)
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	cV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cV
	bs = 0
	h6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gx == cV {
		goto ay
	}
	j = bs
az:
	if j == 0 {
		A = bs
		goto aA
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	A = d4
aA:
	if A == 0 {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[35])))
	if int32(uint32(aa)>>16) != A {
		goto D
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	bt = c + d5
	bu = aa & 65535
	bv = bu << 3
	*(*int64)(unsafe.Add(a, uint32(bt+bv+aa&65528)+8)) = 0
	d6 = 7
	*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))) = uint8(d6)
	d7 = 0
	bw = *(*int32)(unsafe.Add(a, _consts[18]))
	if bw == d7 {
		goto m
	}
	if uint32(j) < uint32(bw) {
		goto aB
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[19]))
	bx = int32(uint32(j) >> 5)
	by = d8 + bx&134217472 + bx&224
	gy = *(*int64)(unsafe.Add(a, uint32(by)))
	gz = *(*int64)(unsafe.Add(a, uint32(by)+16))
	if gy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(gz^-1) == 0 {
		goto m
	}
aB:
	d9 = *(*int32)(unsafe.Add(a, _consts[20]))
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(j)>>9)))) = uint8(ea)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	if d != 0 {
		goto aC
	}
	B = 0
aD:
	if B == 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[36])))
	if int32(uint32(ab)>>16) != B {
		goto E
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bz = c + ed
	bA = ab & 65535
	bB = bA << 3
	*(*int64)(unsafe.Add(a, uint32(bz+bB+ab&65528)+8)) = 0
	ee = 7
	*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))) = uint8(ee)
	ef = 0
	bC = *(*int32)(unsafe.Add(a, _consts[18]))
	if bC == ef {
		goto n
	}
	if uint32(d) < uint32(bC) {
		goto aE
	}
	eg = *(*int32)(unsafe.Add(a, _consts[19]))
	bD = int32(uint32(d) >> 5)
	bE = eg + bD&134217472 + bD&224
	gE = *(*int64)(unsafe.Add(a, uint32(bE)))
	gF = *(*int64)(unsafe.Add(a, uint32(bE)+16))
	if gE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(gF^-1) == 0 {
		goto n
	}
aE:
	eh = *(*int32)(unsafe.Add(a, _consts[20]))
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(d)>>9)))) = uint8(ei)
n:
	bF = 0
	h7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gK == 7 {
		goto aF
	}
	k = bF
aG:
	if k == 0 {
		C = bF
		goto aH
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	C = ek
aH:
	if C == 0 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[37])))
	if int32(uint32(ac)>>16) != C {
		goto F
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	el = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	bG = c + el
	bH = ac & 65535
	bI = 3
	bJ = bH << (uint(bI) % 32)
	h8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(bG+bJ+ac&65528)+8)) = h8
	*(*uint8)(unsafe.Add(a, uint32(bG+bH+bJ&524224))) = uint8(cW)
	if uint32(base.I32_wrap_i64(cW)) < uint32(bI) {
		goto i
	}
	em = 0
	bK = *(*int32)(unsafe.Add(a, _consts[18]))
	if bK == em {
		goto i
	}
	if uint32(k) < uint32(bK) {
		goto aI
	}
	en = *(*int32)(unsafe.Add(a, _consts[19]))
	bL = int32(uint32(k) >> 5)
	bM = en + bL&134217472 + bL&224
	gL = *(*int64)(unsafe.Add(a, uint32(bM)))
	gM = *(*int64)(unsafe.Add(a, uint32(bM)+16))
	if gL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(gM^-1) == 0 {
		goto i
	}
aI:
	eo = *(*int32)(unsafe.Add(a, _consts[20]))
	ep = 1
	*(*uint8)(unsafe.Add(a, uint32(eo+int32(uint32(k)>>9)))) = uint8(ep)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	cX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cX
	bN = 0
	h9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gR == cX {
		goto aJ
	}
	l = bN
aK:
	if l == 0 {
		D = bN
		goto aL
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	D = er
aL:
	if D == 0 {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[38])))
	if int32(uint32(ad)>>16) != D {
		goto G
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bO = c + es
	bP = ad & 65535
	bQ = bP << 3
	*(*int64)(unsafe.Add(a, uint32(bO+bQ+ad&65528)+8)) = 0
	et = 7
	*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))) = uint8(et)
	eu = 0
	bR = *(*int32)(unsafe.Add(a, _consts[18]))
	if bR == eu {
		goto o
	}
	if uint32(l) < uint32(bR) {
		goto aM
	}
	ev = *(*int32)(unsafe.Add(a, _consts[19]))
	bS = int32(uint32(l) >> 5)
	bT = ev + bS&134217472 + bS&224
	gS = *(*int64)(unsafe.Add(a, uint32(bT)))
	gT = *(*int64)(unsafe.Add(a, uint32(bT)+16))
	if gS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(gT^-1) == 0 {
		goto o
	}
aM:
	ew = *(*int32)(unsafe.Add(a, _consts[20]))
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(ew+int32(uint32(l)>>9)))) = uint8(ex)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	if d != 0 {
		goto aN
	}
	E = 0
aO:
	if E == 0 {
		goto H
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[39])))
	if int32(uint32(ae)>>16) != E {
		goto H
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bU = c + eA
	bV = ae & 65535
	bW = bV << 3
	*(*int64)(unsafe.Add(a, uint32(bU+bW+ae&65528)+8)) = 0
	eB = 7
	*(*uint8)(unsafe.Add(a, uint32(bU+bV+bW&524224))) = uint8(eB)
	eC = 0
	bX = *(*int32)(unsafe.Add(a, _consts[18]))
	if bX == eC {
		goto p
	}
	if uint32(d) < uint32(bX) {
		goto aP
	}
	eD = *(*int32)(unsafe.Add(a, _consts[19]))
	bY = int32(uint32(d) >> 5)
	bZ = eD + bY&134217472 + bY&224
	gY = *(*int64)(unsafe.Add(a, uint32(bZ)))
	gZ = *(*int64)(unsafe.Add(a, uint32(bZ)+16))
	if gY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(gZ^-1) == 0 {
		goto p
	}
aP:
	eE = *(*int32)(unsafe.Add(a, _consts[20]))
	eF = 1
	*(*uint8)(unsafe.Add(a, uint32(eE+int32(uint32(d)>>9)))) = uint8(eF)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	if d != 0 {
		goto aQ
	}
	F = 0
aR:
	if F == 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[40])))
	if int32(uint32(af)>>16) != F {
		goto I
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	b0 = c + eI
	b1 = af & 65535
	b2 = b1 << 3
	*(*int64)(unsafe.Add(a, uint32(b0+b2+af&65528)+8)) = 0
	eJ = 7
	*(*uint8)(unsafe.Add(a, uint32(b0+b1+b2&524224))) = uint8(eJ)
	eK = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[18]))
	if b3 == eK {
		goto q
	}
	if uint32(d) < uint32(b3) {
		goto aS
	}
	eL = *(*int32)(unsafe.Add(a, _consts[19]))
	b4 = int32(uint32(d) >> 5)
	b5 = eL + b4&134217472 + b4&224
	g4 = *(*int64)(unsafe.Add(a, uint32(b5)))
	g5 = *(*int64)(unsafe.Add(a, uint32(b5)+16))
	if g4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(g5^-1) == 0 {
		goto q
	}
aS:
	eM = *(*int32)(unsafe.Add(a, _consts[20]))
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(eM+int32(uint32(d)>>9)))) = uint8(eN)
q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ap
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f
	if d != 0 {
		goto aT
	}
	G = 0
aU:
	if G == 0 {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[41])))
	if int32(uint32(ag)>>16) != G {
		goto J
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	b6 = c + eQ
	b7 = ag & 65535
	b8 = 3
	b9 = b7 << (uint(b8) % 32)
	ia = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b6+b9+ag&65528)+8)) = ia
	*(*uint8)(unsafe.Add(a, uint32(b6+b7+b9&524224))) = uint8(ap)
	if uint32(base.I32_wrap_i64(ap)) < uint32(b8) {
		goto j
	}
	eR = 0
	ca = *(*int32)(unsafe.Add(a, _consts[18]))
	if ca == eR {
		goto j
	}
	if uint32(d) < uint32(ca) {
		goto aV
	}
	eS = *(*int32)(unsafe.Add(a, _consts[19]))
	cb = int32(uint32(d) >> 5)
	cc = eS + cb&134217472 + cb&224
	hb = *(*int64)(unsafe.Add(a, uint32(cc)))
	hc = *(*int64)(unsafe.Add(a, uint32(cc)+16))
	if hb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(hc^-1) == 0 {
		goto j
	}
aV:
	eT = *(*int32)(unsafe.Add(a, _consts[20]))
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(eT+int32(uint32(d)>>9)))) = uint8(eU)
j:
	cd = 0
	ib = *(*float64)(unsafe.Add(a, uint32(l2)))
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hh == 7 {
		goto aW
	}
	n = cd
aX:
	if n == 0 {
		H = cd
		goto aY
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	H = eW
aY:
	if H == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[42])))
	if int32(uint32(ah)>>16) != H {
		goto K
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ce = c + eX
	cf = ah & 65535
	cg = 3
	ch = cf << (uint(cg) % 32)
	ic = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(ce+ch+ah&65528)+8)) = ic
	*(*uint8)(unsafe.Add(a, uint32(ce+cf+ch&524224))) = uint8(cY)
	if uint32(base.I32_wrap_i64(cY)) < uint32(cg) {
		goto k
	}
	eY = 0
	ci = *(*int32)(unsafe.Add(a, _consts[18]))
	if ci == eY {
		goto k
	}
	if uint32(n) < uint32(ci) {
		goto aZ
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[19]))
	cj = int32(uint32(n) >> 5)
	ck = eZ + cj&134217472 + cj&224
	hi = *(*int64)(unsafe.Add(a, uint32(ck)))
	hj = *(*int64)(unsafe.Add(a, uint32(ck)+16))
	if hi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(hj^-1) == 0 {
		goto k
	}
aZ:
	e0 = *(*int32)(unsafe.Add(a, _consts[20]))
	e1 = 1
	*(*uint8)(unsafe.Add(a, uint32(e0+int32(uint32(n)>>9)))) = uint8(e1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	cl = 0
	id = *(*float64)(unsafe.Add(a, uint32(l2)))
	ho = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ho == 7 {
		goto a0
	}
	I = cl
a1:
	if I == 0 {
		J = cl
		goto a2
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = e3
a2:
	if J == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[43])))
	if int32(uint32(ai)>>16) != J {
		goto L
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	cm = c + e4
	cn = ai & 65535
	co = cn << 3
	*(*int64)(unsafe.Add(a, uint32(cm+co+ai&65528)+8)) = 0
	e5 = 1
	*(*uint8)(unsafe.Add(a, uint32(cm+cn+co&524224))) = uint8(e5)
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	if d != 0 {
		goto a4
	}
	K = 0
a5:
	if K == 0 {
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[44])))
	if int32(uint32(aj)>>16) != K {
		goto M
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cp = c + e8
	cq = aj & 65535
	cr = cq << 3
	*(*int64)(unsafe.Add(a, uint32(cp+cr+aj&65528)+8)) = 0
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(cp+cq+cr&524224))) = uint8(e9)
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	cZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cZ
	cs = 0
	ie = *(*float64)(unsafe.Add(a, uint32(l2)))
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hx == cZ {
		goto a7
	}
	o = cs
a8:
	if o == 0 {
		L = cs
		goto a9
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	L = fb
a9:
	if L == 0 {
		goto N
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[45])))
	if int32(uint32(ak)>>16) != L {
		goto N
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ct = c + fc
	cu = ak & 65535
	cv = cu << 3
	*(*int64)(unsafe.Add(a, uint32(ct+cv+ak&65528)+8)) = 0
	fd = 7
	*(*uint8)(unsafe.Add(a, uint32(ct+cu+cv&524224))) = uint8(fd)
	fe = 0
	cw = *(*int32)(unsafe.Add(a, _consts[18]))
	if cw == fe {
		goto r
	}
	if uint32(o) < uint32(cw) {
		goto ba
	}
	ff = *(*int32)(unsafe.Add(a, _consts[19]))
	cx = int32(uint32(o) >> 5)
	cy = ff + cx&134217472 + cx&224
	hy = *(*int64)(unsafe.Add(a, uint32(cy)))
	hz = *(*int64)(unsafe.Add(a, uint32(cy)+16))
	if hy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(hz^-1) == 0 {
		goto r
	}
ba:
	fg = *(*int32)(unsafe.Add(a, _consts[20]))
	fh = 1
	*(*uint8)(unsafe.Add(a, uint32(fg+int32(uint32(o)>>9)))) = uint8(fh)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	cz = 0
	ig = *(*float64)(unsafe.Add(a, uint32(l2)))
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hE == 7 {
		goto bb
	}
	N = cz
bc:
	if N == 0 {
		O = cz
		goto bd
	}
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = fj
bd:
	if O == 0 {
		goto O
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[46])))
	if int32(uint32(al)>>16) != O {
		goto O
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	cA = c + fk
	cB = al & 65535
	cC = cB << 3
	*(*int64)(unsafe.Add(a, uint32(cA+cC+al&65528)+8)) = 0
	fl = 1
	*(*uint8)(unsafe.Add(a, uint32(cA+cB+cC&524224))) = uint8(fl)
be:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	if d != 0 {
		goto bf
	}
	P = 0
bg:
	if P == 0 {
		goto P
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[47])))
	if int32(uint32(am)>>16) != P {
		goto P
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cD = c + fo
	cE = am & 65535
	cF = cE << 3
	*(*int64)(unsafe.Add(a, uint32(cD+cF+am&65528)+8)) = 0
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(cD+cE+cF&524224))) = uint8(fp)
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	c0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = c0
	cG = 0
	ih = *(*float64)(unsafe.Add(a, uint32(l2)))
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hN == c0 {
		goto bi
	}
	p = cG
bj:
	if p == 0 {
		Q = cG
		goto bk
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	Q = fr
bk:
	if Q == 0 {
		goto Q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[48])))
	if int32(uint32(an)>>16) != Q {
		goto Q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	cH = c + fs
	cI = an & 65535
	cJ = cI << 3
	*(*int64)(unsafe.Add(a, uint32(cH+cJ+an&65528)+8)) = 0
	ft = 7
	*(*uint8)(unsafe.Add(a, uint32(cH+cI+cJ&524224))) = uint8(ft)
	fu = 0
	cK = *(*int32)(unsafe.Add(a, _consts[18]))
	if cK == fu {
		goto s
	}
	if uint32(p) < uint32(cK) {
		goto bl
	}
	fv = *(*int32)(unsafe.Add(a, _consts[19]))
	cL = int32(uint32(p) >> 5)
	cM = fv + cL&134217472 + cL&224
	hO = *(*int64)(unsafe.Add(a, uint32(cM)))
	hP = *(*int64)(unsafe.Add(a, uint32(cM)+16))
	if hO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(hP^-1) == 0 {
		goto s
	}
bl:
	fw = *(*int32)(unsafe.Add(a, _consts[20]))
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(fw+int32(uint32(p)>>9)))) = uint8(fx)
s:
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fz == 0 {
		goto bm
	}
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hV
bn:
	m.G0 = b + 2848
	return
a:
	return
R:
	Fn2536(m, 42, 67584)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	g = base.I32_trunc_sat_f64_u(hW)
	goto T
u:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fH
	Fn1564(m, b+2832, b+720, 87808, b+704, 1113272, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto b
W:
	h = base.I32_trunc_sat_f64_u(hY)
	goto X
v:
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fO
	Fn1564(m, b+2832, b+688, 68320, b+672, 1113344, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto c
aa:
	i = aH
	goto ab
w:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fV
	Fn1564(m, b+2832, b+656, 87896, b+640, 1113416, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto l
ae:
	d = aH
	goto af
x:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f2
	Fn1564(m, b+2832, b+624, 68472, b+608, 1113488, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto d
ai:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	u = dy
	goto aj
y:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f8
	Fn1564(m, b+2832, b+592, 87880, b+576, 1113560, 1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto e
al:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	v = dF
	goto am
z:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ge
	Fn1564(m, b+2832, b+560, 4488, b+544, 1113632, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto f
ao:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = dM
	goto ap
A:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gk
	Fn1564(m, b+2832, b+528, 87864, b+512, 1113704, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto g
ar:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	x = dT
	goto as
B:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gr
	Fn1564(m, b+2832, b+496, 87832, b+480, 1113776, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto h
au:
	y = base.I32_trunc_sat_f64_u(h5)
	goto av
C:
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gw
	Fn1564(m, b+2832, b+464, 30944, b+448, 1113848, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto ax
ay:
	j = base.I32_trunc_sat_f64_u(h6)
	goto az
D:
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gD
	Fn1564(m, b+2832, b+432, 68464, b+416, 1113920, 1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto m
aC:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	B = ec
	goto aD
E:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gJ
	Fn1564(m, b+2832, b+400, 87912, b+384, 1113992, 1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto n
aF:
	k = base.I32_trunc_sat_f64_u(h7)
	goto aG
F:
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gQ
	Fn1564(m, b+2832, b+368, 87928, b+352, 1114064, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto i
aJ:
	l = base.I32_trunc_sat_f64_u(h9)
	goto aK
G:
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gX
	Fn1564(m, b+2832, b+336, 88000, b+320, 1114136, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto o
aN:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	E = ez
	goto aO
H:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g3
	Fn1564(m, b+2832, b+304, 87984, b+288, 1114208, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto p
aQ:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	F = eH
	goto aR
I:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g9
	Fn1564(m, b+2832, b+272, 87960, b+256, 1114280, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto q
aT:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	G = eP
	goto aU
J:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hg
	Fn1564(m, b+2832, b+240, 87944, b+224, 1114352, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto j
aW:
	n = base.I32_trunc_sat_f64_u(ib)
	goto aX
K:
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hn
	Fn1564(m, b+2832, b+208, 88024, b+192, 1114424, 1)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto k
a0:
	I = base.I32_trunc_sat_f64_u(id)
	goto a1
L:
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hs
	Fn1564(m, b+2832, b+176, 32888, b+160, 1114496, 1)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto a3
a4:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	K = e7
	goto a5
M:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hw
	Fn1564(m, b+2832, b+144, 88032, b+128, 1114568, 1)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto a6
a7:
	o = base.I32_trunc_sat_f64_u(ie)
	goto a8
N:
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hD
	Fn1564(m, b+2832, b+112, 87816, b+96, 1114640, 1)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto r
bb:
	N = base.I32_trunc_sat_f64_u(ig)
	goto bc
O:
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hI
	Fn1564(m, b+2832, b+80, 88064, b+64, 1114712, 1)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto be
bf:
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	P = fn
	goto bg
P:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hM
	Fn1564(m, b+2832, b+48, 88048, b+32, 1114784, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto bh
bi:
	p = base.I32_trunc_sat_f64_u(ih)
	goto bj
Q:
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b))) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hT
	Fn1564(m, b+2832, b+16, 87848, b, 1114856, 1)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto s
bm:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
	*(*int64)(unsafe.Add(a, uint32(l0))) = c1
	goto bn
}
func Fn1031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, a4, a5, c3, a6, a7, c4, c5, c6, c7, c8, c9, a8, da, db, dc int64
	var w, dd, de, x, a9, ba, df, dg, dh, bb, y, bc, di, dj, dk, dl int64
	var bd, z, be, dm, dn, bf, do, dp, dq, bg, dr, ds, dt, du, aq, bh int64
	var ad, bi, V, bj, bk, bl, A, bm, bn, dv, dw, dx, bo, dy, dz, bp int64
	var bq, ae, br, W, bs, bt, bu, B, bv, bw, dA, dB, dC, bx, dD, dE int64
	var by, bz, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, C, dP, dQ, dR int64
	var dS, dT, dU, bA, dV, dW, bB, D, bC, bD, bE, bF, bG, bH, E, bI int64
	var bJ, bK, bL, bM, bN, dX, dY, bO, ar, F, bP, dZ, d0, d1, d2, d3 int64
	var bQ, d4, d5, bR, bS, d6, d7, d8, d9, ea, eb, ec, ed, bT, ee int64
	var ef, b, bU, bV, as, af, eg, eh, ei, ej, c, ek, bW, ag, bX, el int32
	var at, em, en, bY, g, bZ, eo, ep, au, b0, s, f, av, aw, k, h int32
	var b1, eq, er, b2, es, et, eu, ev, b3, ew, ex, ey, e, b4, ax, ez int32
	var eA, eB, eC, eD, eE, b5, b6, j, eF, eG, eH, b7, eI, b8, b9, eJ int32
	var ca, cb, cc, cd, ce, cf, cg, d, eK, eL, l, ch, ay, eM, eN, eO int32
	var eP, eQ, eR, eS, n, ci, az, eT, eU, eV, eW, eX, ah, cj, ai, eY int32
	var N, t, aA, eZ, e0, e1, ck, e2, G, o, cl, aB, e3, e4, e5, e6 int32
	var p, cm, aC, e7, e8, e9, fa, O, aD, cn, co, cp, cq, H, cr, cs int32
	var ct, fb, cu, X, I, cv, P, fc, fd, fe, cw, ff, cx, cy, cz, cA int32
	var aj, cB, fg, ak, cC, aE, fh, cD, cE, Q, al, aF, aG, aH, cF, cG int32
	var fi, fj, aI, cH, fk int32
	var fl, fm, fn, i, cI, cJ, fo, R, cK, fp, am, cL, aJ, cM, aK, J float64
	var cN, aL, cO, aM, K, fq, fr, cP, cQ, cR, u, Y, cS, S, fs, ft float64
	var aN, fu, fv, aO, aP, Z, aQ, aR, v, aa, cT, cU, T, q, cV, aS float64
	var cW, cX, aT, L, aU, ab, an, ao, ac, cY, aV, U, aW, cZ, ap, aX float64
	var c0, c1, aY, aZ, a0, a1, c2, a2, a3 float64
	_, _, _ = em, ex, eC
	r = 0
	ef = m.G0
	b = ef - 1056
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = r
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<1)+uint32(_consts[2]))))
	as = bU * 12
	af = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	eg = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[4])))
	if uint32(eg) <= uint32(af) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3]))) = af + bV
	eh = *(*int32)(unsafe.Add(a, _consts[5]))
	ei = 72
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(af)>>4)))) = uint8(ei)
	c = af
H:
	ek = 0
	bW = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = bW + c
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ek
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 4
	bX = c + 16
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	base.MemoryFill(m, bW+bX, int32(0), int32(32))
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(c)
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a5
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c3
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a6
	a7 = a5 & 4294967295
	if a7 == a6 {
		au = 0
		goto I
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c5
	Fn1545(m, b+992, b+640)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c7
	at = b + 624
	em = 0
	en = m.G0
	bY = 48
	g = en - bY
	m.G0 = g
	fl = *(*float64)(unsafe.Add(a, uint32(at)))
	c8 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c9
	bZ = base.I32_trunc_sat_f64_u(fl)
	Fn2613(m, bZ, 4, g+16)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, _consts[52]))
	ep = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(eo - ep)
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a8
	da = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = da
	Fn2613(m, bZ, 5, g)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, _consts[50])) = db
	dc = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, _consts[51])) = dc
	m.G0 = g + bY
	fm = *(*float64)(unsafe.Add(a, uint32(b)+992))
	au = base.I32_trunc_sat_f64_u(fm)
I:
	b0 = 0
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	f = s + c
	av = s + au
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aw = s + base.I32_trunc_sat_f64_u(fn)
	i = float64(0)
	k = b0
	h = b0
n:
	if a7 != 72 {
		goto J
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if b1 <= h {
		goto o
	}
	if uint32(b1) <= uint32(h) {
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(eq) <= uint32(h) {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	w = *(*int64)(unsafe.Add(a, uint32(s+er+h<<3)))
	if w == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(w) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = w
q:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dY
	O = h + 1
r:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bO
	ar = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ar
	if base.I32_wrap_i64(ar) != 1 {
		goto L
	}
	aD = 4
	q = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_ne(q, q) != 0 {
		H = aD
		goto c
	}
	if base.F64_ne(q, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto M
	}
	if k == 3 {
		H = aD
		goto c
	}
	cn = 4
	if k == cn {
		goto N
	}
	co = 2
O:
	H = co
c:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	cV = float64(0)
	if base.F64_eq(q, cV) != 0 {
		goto P
	}
	aS = cV
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aS
	if base.F64_ne(q, float64(0)) != 0 {
		L = aS
		goto R
	}
	cW = float64(1)
	cX = float64(0)
	if base.F64_lt(base.F64_div(cW, q), cX) != 0 {
		goto S
	}
	aT = cX
T:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aT
	L = aT
R:
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto y
	}
	ct = base.I32_trunc_sat_f64_s(L)
U:
	if ct|base.B2i32(1 < H) != 0 {
		k = H
		h = O
		goto n
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if fb != 0 {
		goto V
	}
	Q = 0
	a2 = i
	a3 = q
W:
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	aF = al + c
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(aG) <= uint32(Q) {
		aI = al
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(aH) <= uint32(Q) {
		aI = al
		goto z
	}
	if uint32(aG) < uint32(aH) {
		goto X
	}
	cF = aH
Y:
	cG = (cF - Q) << 3
	if cG == 0 {
		goto Z
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	base.MemoryFill(m, al+fi+Q<<3, int32(0), cG)
Z:
	fj = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = fj
z:
	*(*int32)(unsafe.Add(a, uint32(aI+c))) = Q
	cH = 1
	if base.F64_eq(a3, float64(0)) != 0 {
		i = a2
		k = cH
		h = O
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a3
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	ee = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = ee
	Fn2621(m, b+1040, c, b)
	a = m.M
	i = a2
	k = cH
	h = O
	goto n
G:
	ej = Fn2538(m, bV, 72)
	a = m.M
	c = ej
	goto H
a:
	return
L:
	Fn2536(m, 42, 30312)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bN
	goto q
o:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if dh != 0 {
		goto aa
	}
	if au == 0 {
		goto ab
	}
aa:
	ex = 0
	ey = m.G0
	e = ey - 16
	m.G0 = e
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	fo = *(*float64)(unsafe.Add(a, _consts[51]))
	ax = b4 + base.I32_trunc_sat_f64_u(fo)
	ez = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ez) < 5 {
		goto ac
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if 4 < uint32(eA) {
		goto ad
	}
ac:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(e))) = bb
g:
	eC = 0
	di = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[50])) = di
	dj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[51])) = dj
	m.G0 = e + 16
	dk = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dl
	Fn1016(m, b+1040, b+576)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
ab:
	switch k {
	case 0:
		goto ae
	default:
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	R = base.F64_add(base.F64_convert_i32_u(eE), float64(-1))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto A
	}
	j = base.I32_trunc_sat_f64_s(R)
ai:
	cK = float64(0)
	if base.F64_eq(i, cK) != 0 {
		N = j
		Z = cK
		goto h
	}
	if j < 0 {
		am = float64(0)
		goto aj
	}
	if j == 2147483647 {
		goto ak
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(eF) <= uint32(j) {
		goto al
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(j) < uint32(eG) {
		goto am
	}
al:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bd
i:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dn
an:
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	am = fp
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = i
	cL = float64(0)
	b8 = base.F64_gt(i, cL)
	if b8 != 0 {
		goto ao
	}
	aJ = cL
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aJ
	if b8 == 0 {
		J = aJ
		goto aq
	}
	cM = float64(0)
	if base.F64_gt(am, cM) != 0 {
		goto ar
	}
	aK = cM
as:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aK
	J = aK
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	cN = float64(0)
	b9 = base.F64_lt(i, cN)
	if b9 != 0 {
		goto at
	}
	aL = cN
au:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aL
	if b9 == 0 {
		K = aL
		goto av
	}
	cO = float64(0)
	if base.F64_lt(am, cO) != 0 {
		goto aw
	}
	aM = cO
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aM
	K = aM
av:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if bg != 1 {
		goto ay
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cP = fq
az:
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto B
	}
	cc = base.I32_trunc_sat_f64_s(J)
aA:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto C
	}
	cf = base.I32_trunc_sat_f64_s(K)
aB:
	if cc|base.F64_gt(base.F64_abs(cP), float64(1))|cf == 0 {
		goto aC
	}
	if base.F64_gt(i, float64(0)) == 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
b:
	m.G0 = b + 1056
	return
J:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = de
	Fn1121(m, b+944, b+608)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(et) < 3 {
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(eu) <= 2 {
		goto s
	}
	ev = *(*int32)(unsafe.Add(a, uint32(av)+4))
	x = *(*int64)(unsafe.Add(a, uint32(s+ev)+16))
	if x == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(x) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = x
t:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(ba+-1) {
		goto aF
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) != 1 {
		O = h
		goto r
	}
	goto o
K:
	if w&4398046511104 != 0 {
		b2 = b + 1040
		*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto q
s:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a9
	goto t
aE:
	if x&4398046511104 != 0 {
		b3 = b + 912
		*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto t
aF:
	if ba == 0 {
		O = h
		goto r
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dg
	ew = Fn2522(m, b+592)
	a = m.M
	if ew == 0 {
		O = h
		goto r
	}
	goto o
ad:
	eB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	y = *(*int64)(unsafe.Add(a, uint32(b4+eB)+32))
	if y == 0 {
		bc = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bc
		*(*int64)(unsafe.Add(a, uint32(e))) = bc
		goto g
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = y
		goto g
	}
	if y&4398046511104 != 0 {
		Fn2517(m, e, y)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto g
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = int64(-9223372036854775807 - 1)
	goto b
A:
	if base.F64_lt(R, float64(0)) != 0 {
		goto aG
	}
	b5 = 2147483647
aH:
	if base.F64_ne(R, R) != 0 {
		goto aI
	}
	b6 = b5
aJ:
	j = b6
	goto ai
aG:
	b5 = -2147483648
	goto aH
aI:
	b6 = 0
	goto aJ
h:
	if 0 <= N {
		goto aK
	}
	T = Z
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = T
	goto b
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(j)
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bf
	do = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	dq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dq
	Fn1154(m, b+1008, b+560, b+544)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto an
am:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int64)(unsafe.Add(a, uint32(s+eH+j<<3)))
	if z == 0 {
		be = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = be
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = be
		goto i
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
		goto i
	}
	if z&4398046511104 != 0 {
		b7 = b + 1040
		*(*int64)(unsafe.Add(a, uint32(b7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto i
ao:
	aJ = float64(1)
	goto ap
ar:
	aK = float64(1)
	goto as
at:
	aL = float64(1)
	goto au
aw:
	aM = float64(1)
	goto ax
ay:
	if base.I32_wrap_i64(bg) != 1 {
		goto aL
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ds
aM:
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cP = fr
	goto az
aL:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = du
	Fn1022(m, b+1040, b+528)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto aM
B:
	if base.F64_lt(J, float64(0)) != 0 {
		goto aN
	}
	ca = 2147483647
aO:
	if base.F64_ne(J, J) != 0 {
		goto aP
	}
	cb = ca
aQ:
	cc = cb
	goto aA
aN:
	ca = -2147483648
	goto aO
aP:
	cb = 0
	goto aQ
C:
	if base.F64_lt(K, float64(0)) != 0 {
		goto aR
	}
	cd = 2147483647
aS:
	if base.F64_ne(K, K) != 0 {
		goto aT
	}
	ce = cd
aU:
	cf = ce
	goto aB
aR:
	cd = -2147483648
	goto aS
aT:
	ce = 0
	goto aU
aC:
	cg = -2147483648
	if j == cg {
		goto aV
	}
	d = j + -1
aW:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = i
	cQ = base.F64_mul(i, float64(8.98846567431158e+307))
	cR = base.F64_mul(am, float64(0.5))
	u = base.F64_add(cQ, cR)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = u
	Y = base.F64_add(u, u)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = Y
	cS = base.F64_sub(cR, base.F64_sub(u, cQ))
	S = base.F64_add(cS, cS)
	if base.F64_ne(base.F64_abs(Y), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = u
	if base.F64_gt(u, float64(0)) == 0 {
		goto aY
	}
	bh = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bh
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
	bi = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	Fn1437(m, b+1040, b+224, b+208)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(u, fs) != 0 {
		goto j
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	bj = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	bk = 4651743426050523136
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = S
	Fn1437(m, b+1040, b+192, b+176)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(S, base.F64_neg(ft)) != 0 {
		goto j
	}
	if d < 0 {
		goto j
	}
	aN = base.F64_convert_i32_u(d)
	if base.F64_ne(aN, aN) != 0 {
		goto aZ
	}
	l = b + 976
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = ch + c
	eM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(eM) <= uint32(d) {
		goto a0
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(d) < uint32(eN) {
		goto a1
	}
a0:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l))) = bl
e:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bo
	dy = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dz
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	eQ = Fn2640(m, b+128, b+112)
	a = m.M
	if eQ != -1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405311
	goto b
aD:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
aV:
	d = cg
	goto aW
aX:
	if base.F64_ne(S, float64(0)) != 0 {
		goto a2
	}
	N = d
	Z = Y
	goto h
aY:
	bq = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bq
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ae
	br = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	Fn1437(m, b+1040, b+352, b+336)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(u, base.F64_neg(fu)) != 0 {
		goto k
	}
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = W
	bs = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	bt = 4651743426050523136
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = S
	Fn1437(m, b+1040, b+320, b+304)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(S, fv) != 0 {
		goto k
	}
	if d < 0 {
		goto k
	}
	aO = base.F64_convert_i32_u(d)
	if base.F64_ne(aO, aO) != 0 {
		goto a3
	}
	n = b + 976
	ci = *(*int32)(unsafe.Add(a, _consts[6]))
	az = ci + c
	eT = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(eT) <= uint32(d) {
		goto a4
	}
	eU = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(d) < uint32(eU) {
		goto a5
	}
a4:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(n))) = bu
f:
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	dD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dE
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	eX = Fn2640(m, b+256, b+240)
	a = m.M
	if eX != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370497
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto b
aZ:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aN
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bn
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	dx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dx
	Fn1154(m, b+976, b+160, b+144)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto e
a1:
	eO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	A = *(*int64)(unsafe.Add(a, uint32(ch+eO+d<<3)))
	if A == 0 {
		bm = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = bm
		*(*int64)(unsafe.Add(a, uint32(l))) = bm
		goto e
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = A
		goto e
	}
	if A&4398046511104 != 0 {
		Fn2517(m, l, A)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aO
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	dC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dC
	Fn1154(m, b+976, b+288, b+272)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto f
a5:
	eV = *(*int32)(unsafe.Add(a, uint32(az)+4))
	B = *(*int64)(unsafe.Add(a, uint32(ci+eV+d<<3)))
	if B == 0 {
		bv = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = bv
		*(*int64)(unsafe.Add(a, uint32(n))) = bv
		goto f
	}
	if !(18444492273895866367 < uint64(B)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = B
		goto f
	}
	if B&4398046511104 != 0 {
		Fn2517(m, n, B)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto f
a2:
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = S
	ah = d + 1
	aP = base.F64_convert_i32_s(ah)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aP
	if -2 < d {
		ai = ah
		goto a6
	}
	if base.F64_gt(aP, float64(0)) != 0 {
		goto a7
	}
	cj = 0
a8:
	ai = cj
a6:
	if 2147483646 < uint32(ai) {
		goto D
	}
	if base.F64_ne(aP, base.F64_convert_i32_u(ai)) != 0 {
		goto D
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dG
	Fn2613(m, c, ai, b+464)
	a = m.M
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dI
	N = ah
	Z = Y
	goto h
a7:
	cj = -1
	goto a8
D:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dO
	Fn1159(m, b+976, b+512, b+496, b+480)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	N = ah
	Z = Y
	goto h
aK:
	t = N
	aA = s + N<<3
	aQ = Z
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(t)
	if 2147483646 < uint32(t) {
		goto ba
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(eZ) <= uint32(t) {
		goto u
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(e0) <= uint32(t) {
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int64)(unsafe.Add(a, uint32(aA+e1)))
	if C == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(C) {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = C
v:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dW
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	aR = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aR
	G = t + -1
	v = base.F64_add(aQ, aR)
	aa = base.F64_sub(aR, base.F64_sub(v, aQ))
	if t == 0 {
		goto bd
	}
	if base.F64_eq(aa, float64(0)) != 0 {
		t = G
		aA = aA + -8
		aQ = v
		goto a9
	}
bd:
	if t+0 < 1 {
		T = v
		goto d
	}
	if base.F64_lt(aa, float64(0)) == 0 {
		goto be
	}
	o = b + 1040
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = cl + c
	e3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(e3) <= uint32(G) {
		goto bf
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(G) < uint32(e4) {
		goto bg
	}
bf:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(o))) = bB
l:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bE
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bD
	e6 = Fn2640(m, b+416, b+400)
	a = m.M
	if e6 == -1 {
		goto bh
	}
be:
	if base.F64_gt(aa, float64(0)) == 0 {
		T = v
		goto d
	}
	p = b + 1040
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = cm + c
	e7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(e7) <= uint32(G) {
		goto bi
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(G) < uint32(e8) {
		goto bj
	}
bi:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(p))) = bH
m:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bK
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	fa = Fn2640(m, b+384, b+368)
	a = m.M
	if fa != 1 {
		T = v
		goto d
	}
bh:
	cT = base.F64_add(aa, aa)
	cU = base.F64_add(v, cT)
	if base.F64_ne(cT, base.F64_sub(cU, v)) != 0 {
		T = v
		goto d
	}
	T = cU
	goto d
u:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bA
	goto v
ba:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dS
	Fn1154(m, b+1040, b+448, b+432)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dU
	goto bc
bb:
	if C&4398046511104 != 0 {
		ck = b + 1040
		*(*int64)(unsafe.Add(a, uint32(ck)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ck))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto v
bg:
	e5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cl+e5+G<<3)))
	if D == 0 {
		bC = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bC
		*(*int64)(unsafe.Add(a, uint32(o))) = bC
		goto l
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = D
		goto l
	}
	if D&4398046511104 != 0 {
		Fn2517(m, o, D)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto l
bj:
	e9 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cm+e9+G<<3)))
	if E == 0 {
		bI = 0
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = bI
		*(*int64)(unsafe.Add(a, uint32(p))) = bI
		goto m
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(p))) = E
		goto m
	}
	if E&4398046511104 != 0 {
		Fn2517(m, p, E)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto m
M:
	if base.F64_eq(q, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto bk
	}
	H = k
	goto c
N:
	co = cn
	goto O
bk:
	if k == 2 {
		H = aD
		goto c
	}
	cp = 4
	if k == cp {
		goto bl
	}
	cq = 3
bm:
	H = cq
	goto c
bl:
	cq = cp
	goto bm
P:
	aS = float64(1)
	goto Q
S:
	aT = cW
	goto T
y:
	if base.F64_lt(L, float64(0)) != 0 {
		goto bn
	}
	cr = 2147483647
bo:
	if base.F64_ne(L, L) != 0 {
		goto bp
	}
	cs = cr
bq:
	ct = cs
	goto U
bn:
	cr = -2147483648
	goto bo
bp:
	cs = 0
	goto bq
V:
	cu = 0
	X = cu
	aU = i
	I = cu
	ab = q
	an = float64(0)
br:
	if -1 < X {
		P = X
		goto bs
	}
	if base.F64_gt(an, float64(0)) != 0 {
		goto bt
	}
	cv = 0
bu:
	P = cv
bs:
	if 2147483646 < uint32(P) {
		goto E
	}
	if base.F64_ne(an, base.F64_convert_i32_u(P)) != 0 {
		goto E
	}
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(fc) <= uint32(P) {
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(fd) <= uint32(P) {
		goto w
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int64)(unsafe.Add(a, uint32(s+fe+P<<3)))
	if F == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(F) {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = F
x:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d5
bw:
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	ao = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ac = base.F64_add(ab, ao)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ac
	cY = base.F64_abs(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cY
	cx = base.F64_lt(cY, base.F64_abs(ao))
	if cx != 0 {
		goto bx
	}
	aV = ab
by:
	if cx != 0 {
		goto bz
	}
	U = ao
bA:
	if base.F64_eq(base.F64_abs(ac), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bB
	}
	aY = aU
	aZ = ac
	a0 = base.F64_sub(U, base.F64_sub(ac, aV))
bC:
	if base.F64_eq(a0, float64(0)) != 0 {
		ak = I
		goto bD
	}
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = a0
	a1 = base.F64_convert_i32_s(I)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a1
	cz = I + 1
	if -1 < I {
		aj = I
		goto bE
	}
	if base.F64_gt(a1, float64(0)) != 0 {
		goto bF
	}
	cA = 0
bG:
	aj = cA
bE:
	if cz < I {
		goto bH
	}
	cB = cz
bI:
	if 2147483646 < uint32(aj) {
		goto F
	}
	if base.F64_ne(a1, base.F64_convert_i32_u(aj)) != 0 {
		goto F
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d7
	Fn2613(m, c, aj, b+16)
	a = m.M
bJ:
	ak = cB
bD:
	cC = X + 1
	if cC < X {
		goto bK
	}
	aE = cC
bL:
	c2 = base.F64_convert_i32_s(aE)
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(c2, base.F64_convert_i32_u(fh)) != 0 {
		X = aE
		aU = aY
		I = ak
		ab = aZ
		an = c2
		goto br
	}
	cD = 0
	if cD < ak {
		goto bM
	}
	cE = cD
bN:
	Q = cE
	a2 = aY
	a3 = aZ
	goto W
bt:
	cv = -1
	goto bu
w:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bQ
	goto x
E:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = an
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bP
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d1
	Fn1154(m, b+1040, b+96, b+80)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d3
	goto bw
bv:
	if F&4398046511104 != 0 {
		cw = b + 1040
		*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto x
bx:
	aV = ao
	goto by
bz:
	U = ab
	goto bA
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bO
	}
	aW = float64(1)
bP:
	cZ = base.F64_mul(aW, float64(-8.98846567431158e+307))
	ap = base.F64_add(cZ, base.F64_add(cZ, aV))
	cy = base.F64_lt(base.F64_abs(ap), base.F64_abs(U))
	if cy != 0 {
		goto bQ
	}
	aX = U
bR:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aX
	c0 = base.F64_add(U, ap)
	if cy != 0 {
		goto bS
	}
	c1 = ap
bT:
	aY = base.F64_add(aU, aW)
	aZ = c0
	a0 = base.F64_sub(aX, base.F64_sub(c0, c1))
	goto bC
bO:
	aW = float64(-1)
	goto bP
bQ:
	aX = ap
	goto bR
bS:
	c1 = U
	goto bT
bF:
	cA = -1
	goto bG
bH:
	cB = 2147483647
	goto bI
F:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ed
	Fn1159(m, b+1040, b+64, b+48, b+32)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto bJ
bK:
	aE = 2147483647
	goto bL
bM:
	cE = ak
	goto bN
X:
	cF = aG
	goto Y
}
func Fn1052(m *base.Module) int32 {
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
	T = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = T + 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	bu = *(*float64)(unsafe.Add(a, _consts[55]))
	c = base.I32_trunc_sat_f64_u(bu)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(T)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	bn = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	U = b + 176
	Fn2621(m, U, c, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn2621(m, U, c, b+64)
	a = m.M
	e = Fn1051(m, 9, aD)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	V = *(*int32)(unsafe.Add(a, _consts[56]))
	aF = *(*int32)(unsafe.Add(a, _consts[57]))
	if aF <= V {
		goto c
	}
	i = V
n:
	aG = 0
	bv = *(*float64)(unsafe.Add(a, _consts[58]))
	k = d + base.I32_trunc_sat_f64_u(bv)
	aB = *(*float64)(unsafe.Add(a, _consts[59]))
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
	A = Fn1243(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, _consts[60]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[56]))
	aN = *(*int32)(unsafe.Add(a, _consts[57]))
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
	n = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	E = aS
f:
	*(*int32)(unsafe.Add(a, uint32(E+c))) = j
	S = e
g:
	m.G0 = b + 192
	return S
v:
	aV = 0
	J = Fn1051(m, 8, aV)
	a = m.M
	af = d + J*24
	bx = *(*float64)(unsafe.Add(a, _consts[60]))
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
	ah = *(*int32)(unsafe.Add(a, _consts[56]))
	aZ = *(*int32)(unsafe.Add(a, _consts[57]))
	if aZ <= ah {
		goto h
	}
	q = ah
	ai = 0
y:
	a0 = 0
	by = *(*float64)(unsafe.Add(a, _consts[58]))
	aj = d + base.I32_trunc_sat_f64_u(by)
	bz = *(*float64)(unsafe.Add(a, _consts[59]))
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
	*(*int32)(unsafe.Add(a, _consts[56])) = q + 1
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
	Fn2613(m, c, r, b)
	a = m.M
C:
	a6 = 0
	s = Fn1051(m, 9, a6)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[56]))
	a7 = *(*int32)(unsafe.Add(a, _consts[57]))
	if a7 <= am {
		goto b
	}
	L = am
D:
	a8 = 0
	bA = *(*float64)(unsafe.Add(a, _consts[58]))
	an = d + base.I32_trunc_sat_f64_u(bA)
	bB = *(*float64)(unsafe.Add(a, _consts[59]))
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
	N = Fn1243(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, _consts[60]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[56]))
	bf = *(*int32)(unsafe.Add(a, _consts[57]))
	if ar < bf {
		L = ar
		goto D
	}
b:
	bD = *(*float64)(unsafe.Add(a, _consts[60]))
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
	at = *(*int32)(unsafe.Add(a, _consts[56]))
	bj = *(*int32)(unsafe.Add(a, _consts[57]))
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
	v = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	R = bm
l:
	*(*int32)(unsafe.Add(a, uint32(R+c))) = g
	ax = Fn1228(m, J)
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
	o = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn1159(m, b+176, b+48, b+32, b+16)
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
func Fn1243(m *base.Module) int32 {
	a := m.M
	var ec, ed, b, l, c, g, ee, ef, eg, eh, ei, ej, S, ax, be, ek int32
	var bf, el, T, em, en, eo, ep, eq, er, U, bg, bh, es, et, eu, ev int32
	var ew, ex, V, ey, ez, bi, eA, eB, bj, eC, bk, f, n, eD, bl, eE int32
	var eF, ay, W, az, eG, bm, X, eH, eI, eJ, B, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, bn, bo, eS, eT, Y, eU, eV, eW, eX, eY, eZ, e0, bp int32
	var Z, bq, aA, aB, e1, br, aa, e2, e3, e4, C, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, bs, bt, fd, fe, aC, ff, fg, bu, bv, aD, fh, bw, ab int32
	var fi, fj, fk, u, fl, fm, fn, fo, fp, fq, fr, fs, bx, by, ft, fu int32
	var ac, bz, i, D, E, fv, fw, ad, o, p, fx, fy, bA, bB, bC, bD int32
	var ae, j, bE, bF, bG, bH, bI, aE, fz, af, fA, fB, bJ, bK, fC, aF int32
	var fD, bL, ag, fE, F, fF, fG, fH, fI, fJ, fK, fL, fM, bM, bN, fN int32
	var fO, fP, aG, fQ, fR, fS, bO, bP, fT, fU, fV, bQ, fW, fX, fY, fZ int32
	var f0, f1, aH, f2, f3, f4, f5, f6, f7, f8, d, bR, bS, aI, f9, bT int32
	var q, ga, bU, ah, aJ, v, gb, gc, gd, ge, gf, gg, gh, G, bV, aK int32
	var gi, gj, bW, bX, gk, gl, H, gm, bY, bZ, b0, gn, b1, b2, b3, aL int32
	var gp, b4, r, gq, b5, ai, aM, w, gr, gs, gt, gu, gv, gw, gx, I int32
	var b6, aN, gy, gz, b7, b8, gA, gB, gC, b9, ca, cb, gD, cc, cd, ce int32
	var aO, gE, cf, s, gF, cg, aj, aP, x, gG, gH, gI, gJ, gK, gL, gM int32
	var J, ch, aQ, gN, gO, ci, cj, gP, gQ, gR, ck, cl, cm, gS, gT, cn int32
	var gU, aR, aS, co, y, aT, cp, gV, cq, K, cr, cs, ct, cu, cv, cw int32
	var cx, gW, cy, cz, aU, cA, cB, cC, cD, cE, aV, gX, ak, al, cF, am int32
	var z, cG, aW, aX, cH, cI, cJ, gY, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var L, cS, aY, aZ, gZ, g0, an, a0, g1, cT, ao, a1, a2, cU, cV, cW int32
	var g2, g3, cX, cY, cZ, c0, c1, g4, g5, c2, ap, c3, c4, a3, aq, a4 int32
	var g6, g7, g8, c5, c6, c7, c8, g9, ha, c9, da, a5, db, dc, dd, hb int32
	var de, df, hc, hd, he, hf, hg, ar, dg, hh, hi, hj, hk, hl, hm, k int32
	var hn, ho, a6, hp, hq, hr, hs, ht, hu, a7, h, hv, hw, hx, hy, a8 int32
	var hz, hA, hB, as, at, hC, dh, di, dj, dk, hD, hE, a9, hF, dl, dm int32
	var hG, hH, hI, dn, do, dp, hJ, dq, dr, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, t, hV, au, hW, ds, dt, du, ba, hX, dv, av, hY int32
	var hZ, h0, N, h1, h2, dw, h3, h4, dx, h5, h6, e, h7 int32
	var dy, h8, h9, dz, dA, ia, ib, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2 int64
	var ic, id, ie, ig, ih, ii, aw, d3, d4, bb, ij, ik, il, im, in, io float64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, A, bc, d5, d6, O, iz float64
	var iA, iB, iC, iD, P, d7, iE, Q, d8, iF, R, d9, iG, iH, iI, iJ float64
	var bd, ea, eb, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW float64
	var iX, iY, iZ, i0, i1 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ec, ee, eh, em, ep, ez, eB, eD, eJ, eM, eP, eV, eY, e4, e7, fa
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fe, fk, fn, fq, fz, fB, fE, fH, fK, fR, fS, f8, gk, gl, gn, gA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gB, gD, gP, gQ, gS, gU, gX, g2, g4, g6, g9, hg, hh, hk, hp, hs
	_, _, _, _ = hv, hB, h0, h2
	ec = 0
	dy = 0
	ed = m.G0
	b = ed - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dy
	l = *(*int32)(unsafe.Add(a, _consts[61]))
	c = *(*int32)(unsafe.Add(a, _consts[56]))
	g = *(*int32)(unsafe.Add(a, _consts[57]))
	if g <= c {
		S = -1
		goto j
	}
	ic = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(ic, float64(0)) != 0 {
		goto Q
	}
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[6]))
	id = *(*float64)(unsafe.Add(a, _consts[58]))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ef+base.I32_trunc_sat_f64_u(id)+c<<1)+4)))
	S = eg
j:
	ax = l & 144
	be = l << 2 & 16
	switch S + -36 {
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
	if S&-33 == 93 {
		goto Z
	}
k:
	hg = 0
	ar = *(*int32)(unsafe.Add(a, _consts[56]))
	dg = *(*int32)(unsafe.Add(a, _consts[57]))
	if dg <= ar {
		k = -1
		goto l
	}
	iO = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(iO, float64(0)) != 0 {
		goto aa
	}
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[6]))
	iP = *(*float64)(unsafe.Add(a, _consts[58]))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(hi+base.I32_trunc_sat_f64_u(iP)+ar<<1)+4)))
	k = hj
l:
	*(*int32)(unsafe.Add(a, _consts[62])) = 1
	if k&-1024 != 55296 {
		h = k
		goto d
	}
	hn = 0
	ho = *(*int32)(unsafe.Add(a, _consts[61]))
	if ho&144 == hn {
		h = k
		goto d
	}
	a6 = ar + 1
	if dg <= a6 {
		h = k
		goto d
	}
	iR = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(iR, float64(0)) != 0 {
		goto ab
	}
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[6]))
	iS = *(*float64)(unsafe.Add(a, _consts[58]))
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(hq+base.I32_trunc_sat_f64_u(iS)+a6<<1)+4)))
	a7 = hr
ac:
	if a7&64512 != 56320 {
		h = k
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 2
	h = k<<10 + a7 + -56613888
d:
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[62]))
	hx = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = hw + hx
	hy = m.G0
	a8 = hy - 16
	m.G0 = a8
	hz = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if hz&2 != 0 {
		goto ad
	}
	hA = *(*int32)(unsafe.Add(a, _consts[6]))
	dp = hA
ae:
	hJ = 0
	dq = Fn1051(m, 1, hJ)
	a = m.M
	iX = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(dp+dq*24+base.I32_trunc_sat_f64_u(iX))+4)) = h
	dr = dq
af:
	m.G0 = a8 + 16
	hK = Fn1241(m, dr)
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
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[6]))
	ie = *(*float64)(unsafe.Add(a, _consts[58]))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei+base.I32_trunc_sat_f64_u(ie)+c)+4)))
	S = ej
	goto j
m:
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d1
	d2 = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d1
	Fn1207(m, N, b+144)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = V
	ds = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = ds + 1
	dt = Fn1051(m, 6, hW)
	a = m.M
	du = au + dt*24
	iY = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(du+base.I32_trunc_sat_f64_u(iY))+4)) = ds
	ba = Fn1052(m)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	iZ = *(*float64)(unsafe.Add(a, _consts[60]))
	dv = base.I32_trunc_sat_f64_u(iZ)
	av = du + dv
	hY = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if hY != -1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ba
ah:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = ba
	h0 = 0
	N = *(*int32)(unsafe.Add(a, _consts[56]))
	h1 = *(*int32)(unsafe.Add(a, _consts[57]))
	if h1 <= N {
		goto m
	}
	h2 = 0
	i0 = *(*float64)(unsafe.Add(a, _consts[58]))
	dw = au + base.I32_trunc_sat_f64_u(i0)
	i1 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(i1, float64(0)) != 0 {
		goto ai
	}
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(dw+N<<1)+4)))
	dx = h3
aj:
	if dx != 41 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = N + 1
	h5 = Fn1241(m, dt)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	e = h5
	goto b
c:
	dZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dZ
	d0 = 4673795231257198592
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dZ
	Fn1207(m, t, b+16)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dX
	dY = 4673885391210676224
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dY
	*(*int64)(unsafe.Add(a, uint32(b))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dX
	Fn1207(m, c, b)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dV
	dW = 4673874396094398464
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dV
	Fn1207(m, c, b+224)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dT
	dU = 4673885391210676224
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dT
	Fn1207(m, c, b+208)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dR
	dS = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	Fn1207(m, ag, b+32)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dP
	dQ = 4673817221489754112
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dP
	Fn1207(m, aE, b+48)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dN
	dO = 4673804027350220800
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dN
	Fn1207(m, j, b+64)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dL
	dM = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dL
	Fn1207(m, u, b+96)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dJ
	dK = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dJ
	Fn1207(m, aA, b+128)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dH
	dI = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	Fn1207(m, W, b+80)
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
	Fn1242(m, b+448)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(iN, float64(0)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = c
	goto k
T:
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dF
	dG = 4673874396094398464
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dF
	Fn1207(m, c, b+192)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = c + 1
	if l&8 == f4 {
		goto ao
	}
	f5 = Fn1051(m, 3, 0)
	a = m.M
	f6 = Fn1241(m, f5)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	e = f6
	goto b
V:
	fP = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = c + 1
	if l&128 == fP {
		goto ap
	}
	aG = Fn1238(m)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dz
	dA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dA
	fR = 0
	ia = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ia
	fS = 8
	ib = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dz
	iD = *(*float64)(unsafe.Add(a, _consts[64]))
	dB = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	bO = Fn2642(m, b+176, b+160)
	a = m.M
	if bO != 2 {
		bQ = bO
		goto aq
	}
	if dB == 2 {
		goto s
	}
	if dB&4294967167 != 67 {
		goto s
	}
	bP = base.I32_trunc_sat_f64_u(iD)
	if bP == 0 {
		aH = aG
		goto f
	}
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[6]))
	fV = *(*int32)(unsafe.Add(a, uint32(fU+bP)))
	bQ = base.B2i32(fV == fT)
aq:
	if bQ != 0 {
		aH = aG
		goto f
	}
s:
	fW = Fn1062(m, aG)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = Fn1241(m, fW)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	e = fY
	goto b
S:
	V = c + 1
	if V < g {
		goto ar
	}
	ey = *(*int32)(unsafe.Add(a, _consts[6]))
	au = ey
	goto n
W:
	T = c + 1
	if g <= T {
		U = -1
		goto t
	}
	ig = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(ig, float64(0)) != 0 {
		goto as
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[6]))
	ih = *(*float64)(unsafe.Add(a, _consts[58]))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(en+base.I32_trunc_sat_f64_u(ih)+T<<1)+4)))
	U = eo
t:
	bg = l << 3 & 16
	if U == 66 {
		goto at
	}
	if U != 98 {
		goto au
	}
	bh = 2
	*(*int32)(unsafe.Add(a, _consts[56])) = c + bh
	es = Fn1051(m, 4, bg|bh)
	a = m.M
	e = es
	goto b
R:
	bf = 1
	*(*int32)(unsafe.Add(a, _consts[56])) = c + bf
	el = Fn1051(m, 4, be|bf)
	a = m.M
	e = el
	goto b
X:
	*(*int32)(unsafe.Add(a, _consts[56])) = c + 1
	ek = Fn1051(m, 4, be)
	a = m.M
	e = ek
	goto b
as:
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[6]))
	ii = *(*float64)(unsafe.Add(a, _consts[58]))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq+base.I32_trunc_sat_f64_u(ii)+T)+4)))
	U = er
	goto t
au:
	*(*int32)(unsafe.Add(a, _consts[56])) = T
	eu = Fn1232(m)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = Fn1241(m, eu)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	e = ew
	goto b
at:
	*(*int32)(unsafe.Add(a, _consts[56])) = c + 2
	et = Fn1051(m, 4, bg|3)
	a = m.M
	e = et
	goto b
a:
	return 0
ar:
	aw = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(aw, float64(0)) != 0 {
		goto av
	}
	ez = 0
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	d3 = *(*float64)(unsafe.Add(a, _consts[58]))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(bi+base.I32_trunc_sat_f64_u(d3)+V<<1)+4)))
	bk = eA
	f = bi
	bb = d3
aw:
	if bk != 63 {
		au = f
		goto n
	}
	n = c + 2
	eD = base.B2i32(g <= n)
	if g <= n {
		goto ax
	}
	bl = f + base.I32_trunc_sat_f64_u(bb)
	if base.F64_eq(aw, float64(0)) != 0 {
		goto ay
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(bl+n<<1)+4)))
	ay = eE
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
	ac = f + base.I32_trunc_sat_f64_u(bb)
	bz = 0
	i = n
	D = bz
	E = bz
	A = float64(0)
aC:
	if base.F64_ne(aw, float64(0)) != 0 {
		goto aD
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ac+i)+4)))
	ad = fv
aE:
	o = 8
	switch ad + -105 {
	case 0:
		bC = i
		d5 = A
		goto u
	case 1, 2, 3, 5, 6, 7, 8, 9:
		goto aF
	case 4:
		bD = i
		d6 = A
		goto v
	case 10:
		ae = i
		j = o
		O = A
		goto e
	default:
	}
	if ad == 58 {
		goto aG
	}
aF:
	if base.F64_ne(A, float64(0)) != 0 {
		t = o
		goto c
	}
	if ad != 45 {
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
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(ac+p<<1)+4)))
	bA = fx
aI:
	bc = float64(1)
	bB = bA & 65535
	switch bB + -105 {
	case 0:
		bC = p
		d5 = bc
		goto u
	case 1, 2, 3, 5, 6, 7, 8, 9:
		t = o
		goto c
	case 4:
		bD = p
		d6 = bc
		goto v
	case 10:
		ae = p
		j = o
		O = bc
		goto e
	default:
	}
	if bB == 58 {
		goto aJ
	}
	t = o
	goto c
av:
	eB = 0
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	d4 = *(*float64)(unsafe.Add(a, _consts[58]))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(d4)+V)+4)))
	bk = eC
	f = bj
	bb = d4
	goto aw
ay:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bl+n)+4)))
	ay = eF
	goto az
aB:
	Y = c + 3
	if g <= Y {
		goto w
	}
	eU = *(*int32)(unsafe.Add(a, _consts[57]))
	if eU <= Y {
		bp = -1
		goto x
	}
	in = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(in, float64(0)) != 0 {
		goto aK
	}
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[6]))
	io = *(*float64)(unsafe.Add(a, _consts[58]))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(eW+base.I32_trunc_sat_f64_u(io)+Y<<1)+4)))
	Z = eX
aL:
	if Z == 61 {
		goto aM
	}
	if Z != 33 {
		goto w
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[56])) = c + 4
	if Z == 33 {
		goto aN
	}
	bq = 2
aO:
	aA = Fn1051(m, 7, bq)
	a = m.M
	aB = Fn1052(m)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iq = *(*float64)(unsafe.Add(a, _consts[60]))
	br = base.I32_trunc_sat_f64_u(iq)
	aa = f + aA*24 + br
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if e2 != -1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aB
aQ:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = aB
	e4 = 0
	C = *(*int32)(unsafe.Add(a, _consts[56]))
	e5 = *(*int32)(unsafe.Add(a, _consts[57]))
	if e5 <= C {
		goto q
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[57]))
	if e6 <= C {
		bs = -1
		goto y
	}
	ir = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(ir, float64(0)) != 0 {
		goto aR
	}
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[6]))
	is = *(*float64)(unsafe.Add(a, _consts[58]))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(e8+base.I32_trunc_sat_f64_u(is)+C<<1)+4)))
	bt = e9
aS:
	if bt != 41 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = C + 1
	e = aA
	goto b
aA:
	*(*int32)(unsafe.Add(a, _consts[56])) = c + 3
	W = Fn1051(m, 7, base.B2i32(ay == 33))
	a = m.M
	az = Fn1052(m)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ij = *(*float64)(unsafe.Add(a, _consts[60]))
	bm = base.I32_trunc_sat_f64_u(ij)
	X = f + W*24 + bm
	eH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if eH != -1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = az
aU:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = az
	eJ = 0
	B = *(*int32)(unsafe.Add(a, _consts[56]))
	eK = *(*int32)(unsafe.Add(a, _consts[57]))
	if eK <= B {
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, _consts[57]))
	if eL <= B {
		bn = -1
		goto z
	}
	ik = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(ik, float64(0)) != 0 {
		goto aV
	}
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[6]))
	il = *(*float64)(unsafe.Add(a, _consts[58]))
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(eN+base.I32_trunc_sat_f64_u(il)+B<<1)+4)))
	bo = eO
aW:
	if bo != 41 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = B + 1
	if ax != 0 {
		e = W
		goto b
	}
	eS = Fn1241(m, W)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	e = eS
	goto b
aT:
	eI = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(f+eI*24+bm)+16)) = az
	goto aU
z:
	bo = bn
	goto aW
aV:
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[6]))
	im = *(*float64)(unsafe.Add(a, _consts[58]))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+base.I32_trunc_sat_f64_u(im)+B)+4)))
	bn = eR
	goto z
w:
	*(*int32)(unsafe.Add(a, _consts[56])) = n
	Fn1233(m, b+432)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = 0
	aC = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = aC + 1
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h9
	Fn1206(m, b+448, b+112, aC)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = 0
	bu = Fn1051(m, 6, fg)
	a = m.M
	bv = f + bu*24
	iu = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(bv+base.I32_trunc_sat_f64_u(iu))+4)) = aC
	aD = Fn1052(m)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	iv = *(*float64)(unsafe.Add(a, _consts[60]))
	bw = base.I32_trunc_sat_f64_u(iv)
	ab = bv + bw
	fi = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if fi != -1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aD
aY:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = aD
	fk = 0
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	fl = *(*int32)(unsafe.Add(a, _consts[57]))
	if fl <= u {
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, _consts[57]))
	if fm <= u {
		bx = -1
		goto A
	}
	iw = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(iw, float64(0)) != 0 {
		goto aZ
	}
	fn = 0
	fo = *(*int32)(unsafe.Add(a, _consts[6]))
	ix = *(*float64)(unsafe.Add(a, _consts[58]))
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(fo+base.I32_trunc_sat_f64_u(ix)+u<<1)+4)))
	by = fp
a0:
	if by != 41 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = u + 1
	ft = Fn1241(m, bu)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	e = ft
	goto b
x:
	Z = bp
	goto aL
aK:
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[6]))
	ip = *(*float64)(unsafe.Add(a, _consts[58]))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+base.I32_trunc_sat_f64_u(ip)+Y)+4)))
	bp = e0
	goto x
aN:
	bq = 3
	goto aO
aP:
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	*(*int32)(unsafe.Add(a, uint32(f+e3*24+br)+16)) = aB
	goto aQ
y:
	bt = bs
	goto aS
aR:
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[6]))
	it = *(*float64)(unsafe.Add(a, _consts[58]))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb+base.I32_trunc_sat_f64_u(it)+C)+4)))
	bs = fc
	goto y
aX:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	*(*int32)(unsafe.Add(a, uint32(f+fj*24+bw)+16)) = aD
	goto aY
A:
	by = bx
	goto a0
aZ:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[6]))
	iy = *(*float64)(unsafe.Add(a, _consts[58]))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr+base.I32_trunc_sat_f64_u(iy)+u)+4)))
	bx = fs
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
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = bI + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = (l | E) & (D ^ -1)
	af = Fn1052(m)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = l
	iz = *(*float64)(unsafe.Add(a, _consts[60]))
	bJ = base.I32_trunc_sat_f64_u(iz)
	bK = f + af*24 + bJ
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if fC != 9 {
		ag = af
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if aF == -1 {
		ag = af
		goto D
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f+aF*24+bJ)+16))
	if fD == -1 {
		goto a1
	}
	bL = af
a2:
	ag = bL
D:
	fE = 0
	F = *(*int32)(unsafe.Add(a, _consts[56]))
	fF = *(*int32)(unsafe.Add(a, _consts[57]))
	if fF <= F {
		goto o
	}
	fG = *(*int32)(unsafe.Add(a, _consts[57]))
	if fG <= F {
		bM = -1
		goto E
	}
	iA = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(iA, float64(0)) != 0 {
		goto a3
	}
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[6]))
	iB = *(*float64)(unsafe.Add(a, _consts[58]))
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(fI+base.I32_trunc_sat_f64_u(iB)+F<<1)+4)))
	bN = fJ
a4:
	if bN != 41 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = F + 1
	fN = Fn1241(m, ag)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	e = fN
	goto b
aJ:
	bI = p
	aE = 0
	goto B
aG:
	bI = i
	aE = base.F64_eq(A, float64(0))
	goto B
aD:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(ac+i<<1)+4)))
	ad = fw
	goto aE
e:
	if j&(D|E) != 0 {
		goto an
	}
	bE = base.F64_ne(O, float64(0))
	if bE != 0 {
		goto a5
	}
	bF = 0
a6:
	if bE != 0 {
		goto a7
	}
	bG = j
a8:
	bH = ae + 1
	if bH < g {
		i = bH
		D = bF | D
		E = bG | E
		A = O
		goto aC
	}
	t = j
	goto c
v:
	ae = bD
	j = 4
	O = d6
	goto e
u:
	ae = bC
	j = 2
	O = d5
	goto e
aH:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ac+p)+4)))
	bA = fy
	goto aI
a5:
	bF = j
	goto a6
a7:
	bG = 0
	goto a8
a1:
	bL = aF
	goto a2
E:
	bN = bM
	goto a4
a3:
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[6]))
	iC = *(*float64)(unsafe.Add(a, _consts[58]))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL+base.I32_trunc_sat_f64_u(iC)+F)+4)))
	bM = fM
	goto E
f:
	f2 = Fn1241(m, aH)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	e = f2
	goto b
ap:
	f0 = Fn1234(m)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	aH = f0
	goto f
ao:
	f8 = 0
	d = *(*int32)(unsafe.Add(a, _consts[66]))
	bR = b + 448
	bS = (d + 1) << 3
	aI = *(*int32)(unsafe.Add(a, _consts[67]))
	if bS <= aI {
		goto a9
	}
	if aI != 0 {
		goto ba
	}
	P = float64(4096)
bb:
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto F
	}
	bT = base.I32_trunc_sat_f64_s(P)
bc:
	q = bT
bd:
	if q < bS {
		q = q << 1
		goto bd
	}
	if uint32(q) < 8193 {
		goto be
	}
	ga = Fn2538(m, q, 0)
	a = m.M
	G = ga
g:
	bV = 2147483647
	if uint32(G) < uint32(bV) {
		goto bf
	}
	aK = bV
bg:
	d7 = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(d7, float64(0)) != 0 {
		goto G
	}
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[66]))
	bW = gj << 3
	if bW == gi {
		goto G
	}
	bX = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryCopy(m, bX+aK, bX+base.I32_trunc_sat_f64_u(d7), bW)
G:
	*(*int64)(unsafe.Add(a, _consts[69])) = 195
	gk = 0
	*(*float64)(unsafe.Add(a, _consts[68])) = base.F64_convert_i32_u(aK)
	*(*int32)(unsafe.Add(a, _consts[67])) = q
a9:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = dC
	*(*int64)(unsafe.Add(a, uint32(bR))) = dC
	gl = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	gm = *(*int32)(unsafe.Add(a, _consts[66]))
	iE = *(*float64)(unsafe.Add(a, _consts[68]))
	bY = gm<<3 + base.I32_trunc_sat_f64_u(iE)
	bZ = 2147483647
	if uint32(bY) < uint32(bZ) {
		goto bh
	}
	b0 = bZ
bi:
	*(*int64)(unsafe.Add(a, uint32(H+b0))) = 42949672970
	gn = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = b1 + 1
	b2 = b + 448
	b3 = (b1 + 2) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[67]))
	if b3 <= aL {
		goto bj
	}
	if aL != 0 {
		goto bk
	}
	Q = float64(4096)
bl:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto H
	}
	b4 = base.I32_trunc_sat_f64_s(Q)
bm:
	r = b4
bn:
	if r < b3 {
		r = r << 1
		goto bn
	}
	if uint32(r) < 8193 {
		goto bo
	}
	gq = Fn2538(m, r, 0)
	a = m.M
	I = gq
h:
	b6 = 2147483647
	if uint32(I) < uint32(b6) {
		goto bp
	}
	aN = b6
bq:
	d8 = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(d8, float64(0)) != 0 {
		goto I
	}
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[66]))
	b7 = gz << 3
	if b7 == gy {
		goto I
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryCopy(m, b8+aN, b8+base.I32_trunc_sat_f64_u(d8), b7)
I:
	*(*int64)(unsafe.Add(a, _consts[69])) = 195
	gA = 0
	*(*float64)(unsafe.Add(a, _consts[68])) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, _consts[67])) = r
bj:
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = dD
	*(*int64)(unsafe.Add(a, uint32(b2))) = dD
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[66]))
	iF = *(*float64)(unsafe.Add(a, _consts[68]))
	b9 = gC<<3 + base.I32_trunc_sat_f64_u(iF)
	ca = 2147483647
	if uint32(b9) < uint32(ca) {
		goto br
	}
	cb = ca
bs:
	*(*int64)(unsafe.Add(a, uint32(H+cb))) = 55834574861
	gD = 0
	cc = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = cc + 1
	cd = b + 448
	ce = (cc + 2) << 3
	aO = *(*int32)(unsafe.Add(a, _consts[67]))
	if ce <= aO {
		goto bt
	}
	if aO != 0 {
		goto bu
	}
	R = float64(4096)
bv:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto J
	}
	cf = base.I32_trunc_sat_f64_s(R)
bw:
	s = cf
bx:
	if s < ce {
		s = s << 1
		goto bx
	}
	if uint32(s) < 8193 {
		goto by
	}
	gF = Fn2538(m, s, 0)
	a = m.M
	J = gF
i:
	ch = 2147483647
	if uint32(J) < uint32(ch) {
		goto bz
	}
	aQ = ch
bA:
	d9 = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_eq(d9, float64(0)) != 0 {
		goto K
	}
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[66]))
	ci = gO << 3
	if ci == gN {
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryCopy(m, cj+aQ, cj+base.I32_trunc_sat_f64_u(d9), ci)
K:
	*(*int64)(unsafe.Add(a, _consts[69])) = 195
	gP = 0
	*(*float64)(unsafe.Add(a, _consts[68])) = base.F64_convert_i32_u(aQ)
	*(*int32)(unsafe.Add(a, _consts[67])) = s
bt:
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = dE
	*(*int64)(unsafe.Add(a, uint32(cd))) = dE
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[66]))
	iG = *(*float64)(unsafe.Add(a, _consts[68]))
	ck = gR<<3 + base.I32_trunc_sat_f64_u(iG)
	cl = 2147483647
	if uint32(ck) < uint32(cl) {
		goto bB
	}
	cm = cl
bC:
	*(*int64)(unsafe.Add(a, uint32(H+cm))) = 35360465756200
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = gT + 1
	cn = 3 + d
	gU = 0
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	iH = *(*float64)(unsafe.Add(a, _consts[68]))
	aS = base.I32_trunc_sat_f64_u(iH)
	co = aR + aS
	y = d + 1
bD:
	aT = y << 3
	cp = co + aT
	gV = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if y <= d {
		aU = aT
		goto L
	}
	K = aT
	cr = y + -1
bE:
	cs = co + K
	ct = *(*int32)(unsafe.Add(a, uint32(cs+-8)))
	if ct <= cq {
		aU = K
		goto L
	}
	cu = aS + K
	cv = 2147483647
	if uint32(cu) < uint32(cv) {
		goto bF
	}
	cw = cv
bG:
	cx = aR + cw
	gW = *(*int32)(unsafe.Add(a, uint32(cs+-4)))
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(cx))) = ct
	cy = K + -8
	cz = cr + -1
	if d <= cz {
		K = cy
		cr = cz
		goto bE
	}
	aU = cy
L:
	cA = aU + aS
	cB = 2147483647
	if uint32(cA) < uint32(cB) {
		goto bH
	}
	cC = cB
bI:
	cD = aR + cC
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(cD))) = cq
	cE = y + 1
	if cE < y {
		goto bJ
	}
	aV = cE
bK:
	if aV < cn {
		y = aV
		goto bD
	}
	gX = 0
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	iI = *(*float64)(unsafe.Add(a, _consts[68]))
	al = base.I32_trunc_sat_f64_u(iI)
	cF = ak + al
	am = ak + (al + d<<3)
	z = d
	cG = d
bL:
	aW = z << 3
	aX = *(*int32)(unsafe.Add(a, uint32(am+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	if z <= d {
		goto M
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cF+aW+-4)))
	if cI+1 < cH {
		goto M
	}
	if aX <= cI {
		L = z
		goto N
	}
	cJ = aW + -8
	gY = *(*int32)(unsafe.Add(a, uint32(cF+cJ)))
	cK = cJ + al
	cL = 2147483647
	if uint32(cK) < uint32(cL) {
		goto bM
	}
	cM = cL
bN:
	cN = ak + cM
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cN))) = gY
	L = z
N:
	cS = cG + 1
	if cS < cn {
		am = am + 8
		z = L
		cG = cS
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = L
	aY = L - d
	aZ = 1114111
	gZ = 0
	g0 = m.G0
	an = g0 - 16
	m.G0 = an
	a0 = *(*int32)(unsafe.Add(a, _consts[66]))
	if aY < 1 {
		aq = gZ
		a4 = a0
		goto O
	}
	g1 = 0
	cT = *(*int32)(unsafe.Add(a, _consts[6]))
	iJ = *(*float64)(unsafe.Add(a, _consts[68]))
	ao = cT + d<<3
	a1 = d + 1
	a2 = g1
	cU = a0
	bd = iJ
bO:
	cV = base.I32_trunc_sat_f64_u(bd)
	cW = *(*int32)(unsafe.Add(a, uint32(ao+cV)))
	if cW <= a2 {
		ap = cU
		eb = bd
		c3 = cV
		goto bP
	}
	Fn1053(m, an, 1)
	a = m.M
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[66]))
	ea = *(*float64)(unsafe.Add(a, _consts[68]))
	cX = base.I32_trunc_sat_f64_u(ea)
	cY = g3<<3 + cX
	cZ = 2147483647
	if uint32(cY) < uint32(cZ) {
		goto bQ
	}
	c0 = cZ
bR:
	c1 = cT + c0
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = a2
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[66]))
	c2 = g5 + 1
	*(*int32)(unsafe.Add(a, _consts[66])) = c2
	ap = c2
	eb = ea
	c3 = cX
bP:
	c4 = *(*int32)(unsafe.Add(a, uint32(ao+c3+4)))
	a3 = c4 + 1
	if aZ <= c4 {
		aq = a3
		a4 = ap
		goto O
	}
	if a1 < aY+d {
		ao = ao + 8
		a1 = a1 + 1
		a2 = a3
		cU = ap
		bd = eb
		goto bO
	}
	aq = a3
	a4 = ap
O:
	if aZ < aq {
		da = a4
		goto bS
	}
	Fn1053(m, an, 1)
	a = m.M
	g6 = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[6]))
	g8 = *(*int32)(unsafe.Add(a, _consts[66]))
	iK = *(*float64)(unsafe.Add(a, _consts[68]))
	c5 = g8<<3 + base.I32_trunc_sat_f64_u(iK)
	c6 = 2147483647
	if uint32(c5) < uint32(c6) {
		goto bT
	}
	c7 = c6
bU:
	c8 = g7 + c7
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c8))) = aq
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[66]))
	c9 = ha + 1
	*(*int32)(unsafe.Add(a, _consts[66])) = c9
	da = c9
bS:
	m.G0 = an + 16
	a5 = da - a0
	db = a5 << 3
	if db == 0 {
		goto bV
	}
	iL = *(*float64)(unsafe.Add(a, _consts[68]))
	dc = H + base.I32_trunc_sat_f64_u(iL)
	dd = 3
	base.MemoryCopy(m, dc+d<<(uint(dd)%32), dc+(aY+d)<<(uint(dd)%32), db)
bV:
	hb = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = a5 + d
	de = Fn1051(m, 2, hb)
	a = m.M
	iM = *(*float64)(unsafe.Add(a, _consts[60]))
	df = H + de*24 + base.I32_trunc_sat_f64_u(iM)
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = d
	hc = Fn1241(m, de)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	e = hc
	goto b
F:
	f9 = Fn2525(m, P)
	a = m.M
	bT = f9
	goto bc
ba:
	P = base.F64_convert_i32_s(aI)
	goto bb
be:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[70]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<1)+uint32(_consts[2]))))
	aJ = bU * 12
	v = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3])))
	gb = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	if uint32(gb) <= uint32(v) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3]))) = v + ah
	gc = 0
	gd = *(*int32)(unsafe.Add(a, _consts[5]))
	ge = 254
	*(*uint8)(unsafe.Add(a, uint32(gd+int32(uint32(v)>>4)))) = uint8(ge)
	if ah == gc {
		G = v
		goto g
	}
	gf = 0
	gg = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, gg+v, gf, ah)
	G = v
	goto g
bW:
	gh = Fn2538(m, ah, 0)
	a = m.M
	G = gh
	goto g
bf:
	aK = G
	goto bg
bh:
	b0 = bY
	goto bi
H:
	gp = Fn2525(m, Q)
	a = m.M
	b4 = gp
	goto bm
bk:
	Q = base.F64_convert_i32_s(aL)
	goto bl
bo:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[70]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b5<<1)+uint32(_consts[2]))))
	aM = b5 * 12
	w = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	gr = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4])))
	if uint32(gr) <= uint32(w) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3]))) = w + ai
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[5]))
	gu = 254
	*(*uint8)(unsafe.Add(a, uint32(gt+int32(uint32(w)>>4)))) = uint8(gu)
	if ai == gs {
		I = w
		goto h
	}
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, gw+w, gv, ai)
	I = w
	goto h
bX:
	gx = Fn2538(m, ai, 0)
	a = m.M
	I = gx
	goto h
bp:
	aN = I
	goto bq
br:
	cb = b9
	goto bs
J:
	gE = Fn2525(m, R)
	a = m.M
	cf = gE
	goto bw
bu:
	R = base.F64_convert_i32_s(aO)
	goto bv
by:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[70]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<1)+uint32(_consts[2]))))
	aP = cg * 12
	x = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	gG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	if uint32(gG) <= uint32(x) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3]))) = x + aj
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[5]))
	gJ = 254
	*(*uint8)(unsafe.Add(a, uint32(gI+int32(uint32(x)>>4)))) = uint8(gJ)
	if aj == gH {
		J = x
		goto i
	}
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, gL+x, gK, aj)
	J = x
	goto i
bY:
	gM = Fn2538(m, aj, 0)
	a = m.M
	J = gM
	goto i
bz:
	aQ = J
	goto bA
bB:
	cm = ck
	goto bC
bF:
	cw = cu
	goto bG
bH:
	cC = cA
	goto bI
bJ:
	aV = 2147483647
	goto bK
M:
	cO = aW + al
	cP = 2147483647
	if uint32(cO) < uint32(cP) {
		goto bZ
	}
	cQ = cP
b0:
	cR = ak + cQ
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cR))) = cH
	L = z + 1
	goto N
bM:
	cM = cK
	goto bN
bZ:
	cQ = cO
	goto b0
bQ:
	c0 = cY
	goto bR
bT:
	c7 = c5
	goto bU
aa:
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[6]))
	iQ = *(*float64)(unsafe.Add(a, _consts[58]))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl+base.I32_trunc_sat_f64_u(iQ)+ar)+4)))
	k = hm
	goto l
ab:
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[6]))
	iT = *(*float64)(unsafe.Add(a, _consts[58]))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ht+base.I32_trunc_sat_f64_u(iT)+a6)+4)))
	a7 = hu
	goto ac
ad:
	hB = 0
	as = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn1053(m, a8, 1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	hC = *(*int32)(unsafe.Add(a, _consts[66]))
	iU = *(*float64)(unsafe.Add(a, _consts[68]))
	dh = hC<<3 + base.I32_trunc_sat_f64_u(iU)
	di = 2147483647
	if uint32(dh) < uint32(di) {
		goto b1
	}
	dj = di
b2:
	dk = at + dj
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(dk))) = h
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[66]))
	a9 = 1
	*(*int32)(unsafe.Add(a, _consts[66])) = hE + a9
	hF = *(*int32)(unsafe.Add(a, _consts[61]))
	dl = Fn1211(m, as, a9, base.B2i32(hF&144 == hD))
	a = m.M
	if a9 < dl {
		goto P
	}
	iV = *(*float64)(unsafe.Add(a, _consts[68]))
	dm = at + base.I32_trunc_sat_f64_u(iV) + as<<3
	hG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if hG != h {
		goto P
	}
	hH = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if hH == h {
		goto b3
	}
P:
	hI = 0
	dn = Fn1051(m, 2, hI)
	a = m.M
	iW = *(*float64)(unsafe.Add(a, _consts[60]))
	do = at + dn*24 + base.I32_trunc_sat_f64_u(iW)
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = as
	dr = dn
	goto af
b1:
	dj = dh
	goto b2
b3:
	*(*int32)(unsafe.Add(a, _consts[66])) = as
	dp = at
	goto ae
ag:
	hZ = *(*int32)(unsafe.Add(a, uint32(av)+20))
	*(*int32)(unsafe.Add(a, uint32(au+hZ*24+dv)+16)) = ba
	goto ah
ai:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(dw+N)+4)))
	dx = h4
	goto aj
}
func Fn1301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, bq, eB, eC, eD, eE, eF, eG, eH, br, e, bs, eI, eJ, eK, eL int64
	var bt, bu, eM, eN, bv, eO, eP, eQ, eR, eS, eT, bw, bx, eU, eV, eW int64
	var eX, eY, eZ, e0, av, by, e1, bz, bA, aw, e2, e3, e4, e5, bB, bC int64
	var bD, bE, bF, e6, e7, e8, e9, bG, bH, fa, fb, bI, fc, fd, bJ, fe int64
	var ff, fg, fh, A, bK, fi, fj, fk, fl, fm, fn, fo, bL, bM, fp, fq int64
	var fr, fs, B, bN, ft, fu, fv, bO, fw, fx, fy, fz, fA, bP, fB, fC int64
	var ax, fD, fE, fF, fG, bQ, fH, fI, fJ, fK, fL, fM, bR, ay, fN, fO int64
	var bS, bT, az, bU, aA, bV, bW, U, bX, bY, bZ, fP, aB, fQ, fR, fS int64
	var fT, b0, aC, fU, fV, b1, b2, aD, b3, aE, b4, b5, V, b6, b7, b8 int64
	var fW, b9, C, ca, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, b, aF, f5, cb, f6, aG, cc, f7, c, i, n, j, f8, aH, D int32
	var cd, ce, cf, cg, W, ch, f9, ga, ci, cj, E, aI, gb, ck, gc, cl int32
	var cm, gd, cn, X, ge, aJ, aK, Y, co, cp, gf, Z, aL, aa, gg, cq int32
	var F, cr, cs, gh, ct, cu, gi, cv, aM, gj, gk, cw, aN, cx, cy, G int32
	var cz, gl, gm, aO, aP, aQ, gn, cA, gp, s, gq, cB, cC, gr, gs, gt int32
	var ab, aR, gu, gv, cD, cE, cF, cG, cH, ac, gw, aS, aT, gx, cI, cJ int32
	var gy, ad, cK, gz, cL, cM, gA, cN, aU, gB, cO, gC, gD, gE, cP, gF int32
	var gG, cQ, gH, gI, gJ, gK, gL, o, cR, cS, H, d, ae, gM, aV, I int32
	var cT, af, cU, gN, gO, cV, cW, J, aW, gP, cX, gQ, cY, cZ, gR, c0 int32
	var ag, gS, aX, aY, ah, c1, c2, gT, ai, aZ, aj, gU, c3, K, c4, c5 int32
	var gV, c6, c7, gW, c8, a0, gX, gY, c9, a1, da, db, L, dc, gZ, g0 int32
	var a2, a3, a4, g1, dd, g2, t, g3, de, df, a5, dg, g4, g5, g6, ak int32
	var a6, g7, g8, dh, di, dj, dk, dl, al, g9, a7, a8, ha, dm, dn, hb int32
	var am, do, hc, dp, dq, hd, p, q, dr, a9, ba, he, hf, hg, hh, hi int32
	var hj, ds, dt, du, hk, hl, f, hm, dv, hn, dw, dx, ho, hp, bb, k int32
	var an, hq, hr, hs, dy, dz, dA, ht, dB, dC, dD, hu, dE, hv, dF, dG int32
	var dH, dI, hw, dJ, dK, dL, dM, dN, dO, N, bc, dP, dQ, dR, ao, dS int32
	var bd, be, hx, hy, hz, hA, hB, hC, dT, dU, dV, hD, hE, g, hF, dW int32
	var hG, dX, dY, dZ, hH, hI, hJ, d0, hK, d1, hL, hM, hN, d2, hO, hP int32
	var hQ, d3, hR, hS, u, O, hT, hU, hV, bf, hW, ap, bg, v, hX, hY int32
	var hZ, h0, h1, aq, h2, h3, h4, h5, h6, h7, d4, d5, d6, d7, d8, ar int32
	var bh, d9, ea, eb, bi, h8, P, l, as, h9, ec, ia, ed, ib, ee, ef int32
	var ic, id, w, Q, ie, ig, ih, bj, ii, at, bk, x, ij, ik, il, im int32
	var in, au, io, ip, iq, ir, is, it, eg, eh, ei, ej, ek, R, iu, el int32
	var em, en, eo, bl, iv, iw, ix, iy, iz, iA, ep, eq, er, iB, es, et int32
	var iC int32
	var bm, eu, ev, h, iD, S, y, iE, iF, ew, iG, bn, bo, bp, iH, T float64
	var z, ex, iI, iJ, ey, iK, iL, ez, iM, eA, iN float64
	_, _, _, _, _, _, _ = hP, hU, h2, h5, ig, io, ir
	r = 0
	f4 = m.G0
	b = f4 - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = base.I32_wrap_i64(bq)
	if aF != 6 {
		goto G
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eC
	Fn1162(m, b+688, b+560)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto b
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	eu = *(*float64)(unsafe.Add(a, uint32(b)+688))
	br = eD
	ev = eu
	aG = base.I32_trunc_sat_f64_u(eu)
	cc = 65536
H:
	f7 = 0
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	i = c + aG
	n = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	j = cc | n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aG == f7 {
		goto d
	}
	if n != 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ev
	f8 = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = f8 * 20
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cd = aH + D
	if base.I32_wrap_i64(e) != 5 {
		goto J
	}
	if aH < 1 {
		goto d
	}
	ce = base.I32_trunc_sat_f64_u(h)
	cf = 2147483647
	if uint32(ce) < uint32(cf) {
		goto K
	}
	cg = cf
L:
	W = D
M:
	ch = c + W
	f9 = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	if f9 != cg {
		goto N
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ch+18))))
	if ga&255 == 5 {
		s = W
		goto e
	}
N:
	ci = W + 20
	if ci < cd {
		W = ci
		goto M
	}
d:
	if n != 0 {
		goto f
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	Fn1172(m, l0, b+16, b, l3)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto b
	}
a:
	m.G0 = b + 704
	return
G:
	cb = base.I32_trunc_sat_f64_u(bm)
	if cb == 0 {
		goto O
	}
	if aF == 7 {
		br = bq
		ev = bm
		aG = cb
		cc = 0
		goto H
	}
O:
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eH
	Fn1172(m, l0, b+592, b+576, l3)
	a = m.M
	f6 = m.ExcPending
	if f6 == 0 {
		goto a
	}
b:
	return
g:
	l = P + -1
	as = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if n == 0 {
		el = as
		goto l
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[71]))
	if as != 0 {
		goto P
	}
	ec = i + 12
Q:
	ia = *(*int32)(unsafe.Add(a, uint32(ec)))
	if as != 0 {
		goto R
	}
	ed = 20
S:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(c+ia+l*ed+16))))
	if ib&1 != 0 {
		ee = -2
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c+l4+n<<2&28))) = l | n<<16
	ee = -3
T:
	ef = *(*int32)(unsafe.Add(a, _consts[72]))
	if ef != 0 {
		eg = ef
		goto m
	}
	ic = 0
	id = m.G0
	w = id - 32
	m.G0 = w
	Q = 81920
n:
	ie = *(*int32)(unsafe.Add(a, _consts[18]))
	if ie != 0 {
		goto U
	}
	Fn2540(m)
	a = m.M
	goto n
f:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	if aF != 6 {
		goto V
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	eU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eU
	cO = base.I32_wrap_i64(bx)
	if cO == 7 {
		goto o
	}
	if cO != 33 {
		goto W
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eW
	Fn1164(m, b+672, b+384)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto b
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	iE = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ew = iE
	av = eX
X:
	if base.I32_wrap_i64(av) == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ew
Y:
	by = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e1
	iG = *(*float64)(unsafe.Add(a, uint32(b)+640))
	bo = iG
	aw = by
Z:
	if base.I32_wrap_i64(aw) != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(bo) != 0 {
		goto aa
	}
q:
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e5
	Fn1172(m, l0, b+48, b+32, l3)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto b
	}
	goto a
r:
	if base.F64_lt(y, float64(0)) != 0 {
		goto ab
	}
	cN = 2147483647
ac:
	if base.F64_ne(y, y) != 0 {
		goto ad
	}
	aU = cN
ae:
	if aU != 0 {
		P = aU
		goto g
	}
	goto d
I:
	if base.I32_wrap_i64(e) != 5 {
		goto af
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cC == 0 {
		goto f
	}
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[71]))
	gt = *(*int32)(unsafe.Add(a, uint32(c+gs+n*24)+8))
	ab = gt + c + 17
	aR = gr
ag:
	gu = *(*int32)(unsafe.Add(a, uint32(ab+-5)))
	if gu != base.I32_trunc_sat_f64_u(h) {
		goto ah
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if gv&255 == 5 {
		goto ai
	}
ah:
	cD = aR + 1
	if cC != cD {
		ab = ab + 12
		aR = cD
		goto ag
	}
	goto d
e:
	if s == 0 {
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(s-gq), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto r
	}
	cB = base.I32_trunc_sat_f64_s(y)
	if cB != 0 {
		P = cB
		goto g
	}
	goto d
J:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cj&8 != 0 {
		goto aj
	}
	if aH < 1 {
		goto d
	}
	E = D
ak:
	aI = c + E
	gb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if gb != l3 {
		goto al
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if ck == base.I32_trunc_sat_f64_u(h) {
		s = E
		goto e
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(aI+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(ck)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	eI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eJ
	gc = Fn2629(m, b+464, b+448)
	a = m.M
	if gc != 0 {
		s = E
		goto e
	}
al:
	cl = E + 20
	if cl < cd {
		E = cl
		goto ak
	}
	goto d
K:
	cg = ce
	goto L
aj:
	if cj&32 == 0 {
		goto am
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eL
	cm = b + 688
	gd = 0
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	iD = *(*float64)(unsafe.Add(a, uint32(b+512)))
	X = cn + base.I32_trunc_sat_f64_u(iD)
	ge = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aJ = cn + ge
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+19)))
	Y = aK & 31
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	cp = int32(1) << (uint(aK) % 32)
	if cp < 16 {
		Z = gd
		goto s
	}
	if 15 < uint32(Y) {
		goto an
	}
	S = base.F64_convert_i32_u(int32(5) << (uint(Y) % 32))
ao:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto t
	}
	Z = base.I32_trunc_sat_f64_s(S)
s:
	aL = int32(int64(aJ) + int64(int32(20)<<(uint(aK)%32)))
	if Z == 0 {
		goto ap
	}
	base.MemoryFill(m, aL, int32(0), Z)
ap:
	if co < 1 {
		goto aq
	}
	aa = 0
ar:
	gg = *(*int32)(unsafe.Add(a, uint32(aJ+aa*20)))
	cq = gg
as:
	F = cq & int32(int64(int32(2)<<(uint(Y)%32))+int64(int32(-1)))
	if cp < 32769 {
		goto at
	}
	cr = 2
	cs = aL + int32(uint32(F)>>(uint(cr)%32))*20 + F<<(uint(cr)%32)&12
	gh = *(*int32)(unsafe.Add(a, uint32(cs)))
	if gh != 0 {
		goto u
	}
	ct = aa + 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	aM = ct
au:
	if aM != co {
		aa = aM
		goto ar
	}
aq:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(cm))) = bt
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = bt
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	gk = gj & 223
	*(*uint8)(unsafe.Add(a, uint32(X)+4)) = uint8(gk)
am:
	cw = c + D
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+19)))
	cx = int32(int64(cw) + int64(int32(20)<<(uint(aN)%32)))
	cy = l3
av:
	G = cy & int32(int64(int32(2)<<(uint(aN)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aN)%32) < 32769 {
		goto aw
	}
	cz = 2
	gl = *(*int32)(unsafe.Add(a, uint32(cx+int32(uint32(G)>>(uint(cz)%32))*20+G<<(uint(cz)%32)&12)))
	aO = gl
ax:
	if aO == 0 {
		goto d
	}
	aP = D + -20 + aO*20
	aQ = c + aP
	gn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if gn != l3 {
		goto ay
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if cA == base.I32_trunc_sat_f64_u(h) {
		s = aP
		goto e
	}
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cA)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	eM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eN
	gp = Fn2629(m, b+496, b+480)
	a = m.M
	if gp != 0 {
		s = aP
		goto e
	}
ay:
	cy = G + 1
	goto av
t:
	gf = Fn2525(m, S)
	a = m.M
	Z = gf
	goto s
an:
	S = base.F64_convert_i32_s(int32(10) << (uint(Y) % 32))
	goto ao
az:
	cv = aa + 1
	*(*uint16)(unsafe.Add(a, uint32(cu))) = uint16(cv)
	aM = cv
	goto au
u:
	cq = F + 1
	goto as
at:
	cu = aL + F>>3*20 + F<<1&14
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if gi == 0 {
		goto az
	}
	goto u
aw:
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(cx+G>>3*20+G<<1&14))))
	aO = gm
	goto ax
ai:
	P = aR + 1
	goto g
af:
	if n == 1 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, _consts[71]))
	cF = n * 24
	cG = cE + cF
	cH = c + cG
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(cH)+6)))
	if 11 < uint32(ac) {
		goto aA
	}
	if ac == 0 {
		goto f
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	aS = c + gw + 8
	aT = 0
aB:
	gx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if gx == l3 {
		goto aC
	}
	cI = aT + 1
	if ac != cI {
		aS = aS + 12
		aT = cI
		goto aB
	}
	goto d
v:
	gz = *(*int32)(unsafe.Add(a, uint32(c+cK+cF)+8))
	cL = c + gz + ad*12
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM == base.I32_trunc_sat_f64_u(h) {
		P = ad
		goto g
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(cL+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cM)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	eO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eP
	gA = Fn2629(m, b+544, b+528)
	a = m.M
	if gA != 0 {
		P = ad
		goto g
	}
	goto d
aC:
	ad = aT + 1
	cK = cE
	goto v
aA:
	cJ = Fn1618(m, cG, ac, l3)
	a = m.M
	if cJ == 0 {
		goto f
	}
	gy = *(*int32)(unsafe.Add(a, _consts[71]))
	ad = cJ
	cK = gy
	goto v
ab:
	cN = -2147483648
	goto ac
ad:
	aU = 0
	goto ae
aa:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	o = base.I32_trunc_sat_f64_u(h)
	cR = 2147483647
	if uint32(o) < uint32(cR) {
		goto aD
	}
	cS = cR
aE:
	bD = e & 4294967295
	bp = bo
	bE = aw
aF:
	H = base.I32_trunc_sat_f64_u(bp)
	if H == 0 {
		goto c
	}
	d = c + H
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if ae != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bp
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = gM * 20
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cT = aV + I
	if bD != 5 {
		goto aH
	}
	if aV < 1 {
		goto c
	}
	af = I
aI:
	cU = c + af
	gN = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	if gN != cS {
		goto aJ
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(cU+18))))
	if gO&255 == 5 {
		t = af
		goto h
	}
aJ:
	cV = af + 20
	if cV < cT {
		af = cV
		goto aI
	}
c:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bO
	fw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fw
	dZ = base.I32_wrap_i64(bO)
	if dZ == 7 {
		goto w
	}
	if dZ != 33 {
		goto aK
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fy
	Fn1164(m, b+672, b+144)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto b
	}
x:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fC
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ax
	d1 = base.I32_wrap_i64(ax)
	if d1 != 0 {
		goto aL
	}
	hL = Fn1361(m)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(hL)
	bQ = 7
aM:
	ez = *(*float64)(unsafe.Add(a, uint32(b)+640))
	d2 = base.I32_trunc_sat_f64_u(ez)
	if d2 == 0 {
		goto aN
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if d2 != base.I32_trunc_sat_f64_u(iM) {
		goto aO
	}
aN:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fK
	Fn1302(m, b+688, b+80, b+64)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto b
	}
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[73]))
	d3 = *(*int32)(unsafe.Add(a, _consts[72]))
	if d3 != 0 {
		d4 = d3
		goto y
	}
	hR = 0
	hS = m.G0
	u = hS - 32
	m.G0 = u
	O = 81920
z:
	hT = *(*int32)(unsafe.Add(a, _consts[18]))
	if hT != 0 {
		goto aP
	}
	Fn2540(m)
	a = m.M
	goto z
V:
	cQ = c + base.I32_trunc_sat_f64_u(bm)
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+5)))
	switch gH {
	case 0:
		goto aQ
	default:
		goto q
	case 7:
		goto aR
	}
p:
	Fn1445(m, b+688, 6)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto b
	}
	goto Y
o:
	iF = *(*float64)(unsafe.Add(a, uint32(b)+688))
	cP = c + base.I32_trunc_sat_f64_u(iF)
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(cP)+5)))
	gF = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	ew = base.F64_convert_i32_s(gF)
	av = e0
	goto X
W:
	eY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eZ
	Fn1162(m, b+688, b+368)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if gE != 7 {
		goto p
	}
	goto o
A:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bn
	bo = bn
	aw = bA
	goto Z
aR:
	bz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	gK = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	bn = base.F64_convert_i32_s(gK)
	bA = bz
	goto A
aQ:
	gI = Fn1361(m)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 7
	bn = base.F64_convert_i32_u(gI)
	bA = 7
	goto A
aD:
	cS = o
	goto aE
i:
	if p < 65536 {
		goto aS
	}
	q = p + -1
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if dr != 0 {
		goto aT
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = q * 20
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c+a9+ba+16))))
	if he&1 == 0 {
		goto aU
	}
	ds = a9
	dt = ba + 8
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	du = *(*int32)(unsafe.Add(a, uint32(c+dt+ds)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(du)
	if du != 0 {
		goto aW
	}
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto a
aG:
	if bD != 5 {
		goto aX
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if dg == 0 {
		goto c
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[71]))
	g6 = *(*int32)(unsafe.Add(a, uint32(c+g5+ae*24)+8))
	ak = c + 17 + g6
	a6 = g4
aY:
	g7 = *(*int32)(unsafe.Add(a, uint32(ak+-5)))
	if g7 != o {
		goto aZ
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if g8&255 == 5 {
		goto a0
	}
aZ:
	dh = a6 + 1
	if dg != dh {
		ak = ak + 12
		a6 = dh
		goto aY
	}
	goto c
h:
	if t == 0 {
		goto c
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = base.F64_add(base.F64_div(base.F64_convert_i32_s(t-g3), float64(20)), float64(1))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto B
	}
	de = base.I32_trunc_sat_f64_s(z)
	if de == 0 {
		goto c
	}
	p = de
	goto i
aH:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cW&8 != 0 {
		goto a1
	}
	if aV < 1 {
		goto c
	}
	J = I
a2:
	aW = c + J
	gP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if gP != l3 {
		goto a3
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	if cX == o {
		t = J
		goto h
	}
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(aW+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cX)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e7
	gQ = Fn2629(m, b+272, b+256)
	a = m.M
	if gQ != 0 {
		t = J
		goto h
	}
a3:
	cY = J + 20
	if cY < cT {
		J = cY
		goto a2
	}
	goto c
a1:
	if cW&32 == 0 {
		goto a4
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e9
	cZ = b + 688
	gR = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	iH = *(*float64)(unsafe.Add(a, uint32(b+320)))
	ag = c0 + base.I32_trunc_sat_f64_u(iH)
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aX = c0 + gS
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+19)))
	ah = aY & 31
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	c2 = int32(1) << (uint(aY) % 32)
	if c2 < 16 {
		ai = gR
		goto C
	}
	if 15 < uint32(ah) {
		goto a5
	}
	T = base.F64_convert_i32_u(int32(5) << (uint(ah) % 32))
a6:
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto D
	}
	ai = base.I32_trunc_sat_f64_s(T)
C:
	aZ = int32(int64(aX) + int64(int32(20)<<(uint(aY)%32)))
	if ai == 0 {
		goto a7
	}
	base.MemoryFill(m, aZ, int32(0), ai)
a7:
	if c1 < 1 {
		goto a8
	}
	aj = 0
a9:
	gU = *(*int32)(unsafe.Add(a, uint32(aX+aj*20)))
	c3 = gU
ba:
	K = c3 & int32(int64(int32(2)<<(uint(ah)%32))+int64(int32(-1)))
	if c2 < 32769 {
		goto bb
	}
	c4 = 2
	c5 = aZ + int32(uint32(K)>>(uint(c4)%32))*20 + K<<(uint(c4)%32)&12
	gV = *(*int32)(unsafe.Add(a, uint32(c5)))
	if gV != 0 {
		goto E
	}
	c6 = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	a0 = c6
bc:
	if a0 != c1 {
		aj = a0
		goto a9
	}
a8:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(cZ))) = bG
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = bG
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	gY = gX & 223
	*(*uint8)(unsafe.Add(a, uint32(ag)+4)) = uint8(gY)
a4:
	c9 = c + I
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+19)))
	da = int32(int64(c9) + int64(int32(20)<<(uint(a1)%32)))
	db = l3
bd:
	L = db & int32(int64(int32(2)<<(uint(a1)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a1)%32) < 32769 {
		goto be
	}
	dc = 2
	gZ = *(*int32)(unsafe.Add(a, uint32(da+int32(uint32(L)>>(uint(dc)%32))*20+L<<(uint(dc)%32)&12)))
	a2 = gZ
bf:
	if a2 == 0 {
		goto c
	}
	a3 = I + -20 + a2*20
	a4 = c + a3
	g1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if g1 != l3 {
		goto bg
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if dd == o {
		t = a3
		goto h
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dd)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	fa = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fb
	g2 = Fn2629(m, b+304, b+288)
	a = m.M
	if g2 != 0 {
		t = a3
		goto h
	}
bg:
	db = L + 1
	goto bd
D:
	gT = Fn2525(m, T)
	a = m.M
	ai = gT
	goto C
a5:
	T = base.F64_convert_i32_s(int32(10) << (uint(ah) % 32))
	goto a6
bh:
	c8 = aj + 1
	*(*uint16)(unsafe.Add(a, uint32(c7))) = uint16(c8)
	a0 = c8
	goto bc
E:
	c3 = K + 1
	goto ba
bb:
	c7 = aZ + K>>3*20 + K<<1&14
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	if gW == 0 {
		goto bh
	}
	goto E
be:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(da+L>>3*20+L<<1&14))))
	a2 = g0
	goto bf
B:
	if base.F64_lt(z, float64(0)) != 0 {
		goto bi
	}
	df = 2147483647
bj:
	if base.F64_ne(z, z) != 0 {
		goto bk
	}
	a5 = df
bl:
	if a5 == 0 {
		goto c
	}
	p = a5
	goto i
bi:
	df = -2147483648
	goto bj
bk:
	a5 = 0
	goto bl
a0:
	p = a6 + 1
	goto i
aX:
	if ae == 1 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, _consts[71]))
	dj = ae * 24
	dk = di + dj
	dl = c + dk
	al = int32(*(*uint16)(unsafe.Add(a, uint32(dl)+6)))
	if 11 < uint32(al) {
		goto bm
	}
	if al == 0 {
		goto c
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	a7 = c + g9 + 8
	a8 = 0
bn:
	ha = *(*int32)(unsafe.Add(a, uint32(a7)))
	if ha == l3 {
		goto bo
	}
	dm = a8 + 1
	if al != dm {
		a7 = a7 + 12
		a8 = dm
		goto bn
	}
	goto c
F:
	hc = *(*int32)(unsafe.Add(a, uint32(c+do+dj)+8))
	dp = c + hc + am*12
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if dq == o {
		p = am
		goto i
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(dp+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dq)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bI
	fc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fd
	hd = Fn2629(m, b+352, b+336)
	a = m.M
	if hd == 0 {
		goto c
	}
	p = am
	goto i
bo:
	am = a8 + 1
	do = di
	goto F
bm:
	dn = Fn1618(m, dk, al, l3)
	a = m.M
	if dn == 0 {
		goto c
	}
	hb = *(*int32)(unsafe.Add(a, _consts[71]))
	am = dn
	do = hb
	goto F
aS:
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if H == base.I32_trunc_sat_f64_u(iJ) {
		bb = -1
		goto bp
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fo
	Fn1302(m, b+688, b+240, b+224)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, _consts[73]))
	bb = hp
bp:
	k = p + -1
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if an != 0 {
		goto bq
	}
	hq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dy = c + hq + k*20
	dz = 0
br:
	dA = b + 688
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(dy+16))))
	if ht&1 != 0 {
		goto bs
	}
	dB = dz
bt:
	if an != 0 {
		goto bu
	}
	dC = 0
bv:
	dD = dC | k
	hu = 0
	dE = *(*int32)(unsafe.Add(a, _consts[72]))
	if dE == hu {
		goto bw
	}
	hv = *(*int32)(unsafe.Add(a, _consts[6]))
	dJ = dE
	dK = hv
bx:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(dA))) = bL
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = bL
	dL = 15
	dM = l3 ^ j<<(uint(dL)%32)
	dN = (int32(uint32(dM)>>(uint(dL)%32)) ^ dM) * -2048144777
	dO = (int32(uint32(dN)>>13) ^ dN) * -1028477379
	N = dK + dJ + (int32(uint32(dO)>>16)^dO)&4095*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	bc = l4 + 32
	dP = *(*int32)(unsafe.Add(a, uint32(c+bc)))
	if dP != 0 {
		goto by
	}
	dQ = bc
bz:
	if dP != j {
		goto bA
	}
	dR = bc
bB:
	ao = c + dR
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ao))) = j
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if dS != 0 {
		goto bC
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = k * 20
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c+bd+be+16))))
	if hx&1 == 0 {
		goto bD
	}
	dT = bd
	dU = be + 8
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	dV = *(*int32)(unsafe.Add(a, uint32(c+dU+dT)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(dV)
	if dV != 0 {
		goto bF
	}
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto a
bG:
	hn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dw = c + hn
	dx = q << 3
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(dw+q+dx&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fk
	iI = *(*float64)(unsafe.Add(a, uint32(dw+dx+q&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iI
	goto a
aU:
	hl = m.G0
	f = hl - 48
	m.G0 = f
	hm = *(*int32)(unsafe.Add(a, _consts[6]))
	dv = hm + (a9 + ba)
	ex = *(*float64)(unsafe.Add(a, uint32(dv)+8))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(dv)+17)))
	if A != 58 {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = ex
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = A
	bK = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bK
	*(*int64)(unsafe.Add(a, uint32(f))) = bK
	Fn2626(m, f+32, f)
	a = m.M
	fi = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fj
bI:
	m.G0 = f + 48
	goto a
aT:
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[71]))
	hh = *(*int32)(unsafe.Add(a, uint32(c+hg+dr*24)+8))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(c+hh+q*12+16))))
	if hi&1 == hf {
		goto bG
	}
	hj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ds = hj
	dt = q<<3 + q&-8 + 8
	goto aV
aW:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fh
	Fn1726(m, l0, b+176, b+160)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto b
	}
	goto a
bH:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = ex
	goto bI
bq:
	hr = *(*int32)(unsafe.Add(a, _consts[71]))
	hs = *(*int32)(unsafe.Add(a, uint32(c+hr+an*24)+8))
	dy = c + hs + k*12
	dz = an << 16
	goto br
bs:
	dB = 0
	goto bt
bu:
	dC = dB
	goto bv
bw:
	dF = 0
	dG = 81920
	dH = Fn2538(m, dG, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[72])) = dH
	dI = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, dH+dI, dF, dG)
	hw = *(*int32)(unsafe.Add(a, _consts[72]))
	dJ = hw
	dK = dI
	goto bx
by:
	dQ = l4 + 48
	goto bz
bA:
	dR = dQ
	goto bB
bJ:
	hG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dX = c + hG
	dY = k << 3
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(dX+k+dY&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fv
	iK = *(*float64)(unsafe.Add(a, uint32(dX+dY+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iK
	goto a
bD:
	hE = m.G0
	g = hE - 48
	m.G0 = g
	hF = *(*int32)(unsafe.Add(a, _consts[6]))
	dW = hF + (bd + be)
	ey = *(*float64)(unsafe.Add(a, uint32(dW)+8))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(dW)+17)))
	if B != 58 {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = B
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = ey
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = B
	bN = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(g))) = bN
	Fn2626(m, g+32, g)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fu
bL:
	m.G0 = g + 48
	goto a
bC:
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[71]))
	hA = *(*int32)(unsafe.Add(a, uint32(c+hz+dS*24)+8))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c+hA+k*12+16))))
	if hB&1 == hy {
		goto bJ
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dT = hC
	dU = k<<3 + k&-8 + 8
	goto bE
bF:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fs
	Fn1726(m, l0, b+208, b+192)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto b
	}
	goto a
bK:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l0))) = ey
	goto bL
w:
	iL = *(*float64)(unsafe.Add(a, uint32(b)+688))
	d0 = c + base.I32_trunc_sat_f64_u(iL)
	fB = int64(*(*uint8)(unsafe.Add(a, uint32(d0)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fB
	hK = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(hK)
	goto x
aK:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fA
	Fn1162(m, b+688, b+128)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if hJ == 7 {
		goto w
	}
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bP
	goto x
aL:
	if d1 == 7 {
		bQ = ax
		goto aM
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fG
	Fn1172(m, l0, b+112, b+96, l3)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto b
	}
	goto a
aO:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fR
	bp = ez
	bE = bQ
	goto aF
y:
	d5 = 15
	d6 = j<<(uint(d5)%32) ^ l3
	d7 = (int32(uint32(d6)>>(uint(d5)%32)) ^ d6) * -2048144777
	d8 = (int32(uint32(d7)>>13) ^ d7) * -1028477379
	ar = c + d4 + (int32(uint32(d8)>>16)^d8)&4095*20
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = hQ
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	bh = l4 + 32
	d9 = *(*int32)(unsafe.Add(a, uint32(c+bh)))
	if d9 != 0 {
		goto bM
	}
	ea = bh
bN:
	if d9 != j {
		goto bO
	}
	eb = bh
bP:
	bi = c + eb
	h8 = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = h8
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(bi)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bi))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto a
bQ:
	*(*int32)(unsafe.Add(a, _consts[72])) = aq
	h6 = 0
	base.MemoryFill(m, c+aq, h6, int32(81920))
	h7 = *(*int32)(unsafe.Add(a, _consts[72]))
	d4 = h7
	goto y
bR:
	h2 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = h3
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	fP = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(fP) >> 20)
	h4 = *(*int32)(unsafe.Add(a, _consts[76]))
	h5 = Fn2510(m, h4, 33561962, u)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = u + 32
	goto bQ
bS:
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3]))) = v + ap
	hY = *(*int32)(unsafe.Add(a, _consts[5]))
	hZ = -2
	*(*uint8)(unsafe.Add(a, uint32(hY+int32(uint32(v)>>4)))) = uint8(hZ)
	if ap == 0 {
		aq = v
		goto j
	}
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, h1+v, h0, ap)
	aq = v
	goto j
aP:
	hU = 0
	fL = *(*int64)(unsafe.Add(a, _consts[77]))
	fM = *(*int64)(unsafe.Add(a, _consts[78]))
	bR = fL + fM
	ay = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	fN = *(*int64)(unsafe.Add(a, _consts[80]))
	if fN < 51 {
		aA = ay
		goto bT
	}
	fO = *(*int64)(unsafe.Add(a, _consts[81]))
	bS = fO << 1
	bT = 134217728
	if bS < bT {
		goto bU
	}
	az = bT
bV:
	if ay < az {
		goto bW
	}
	bU = ay
bX:
	aA = bU
bT:
	bV = 134217728
	bW = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	if uint64(bW) < uint64(bV) {
		goto bY
	}
	U = 0
bZ:
	bX = 1048576
	if uint64(bX) < uint64(U) {
		goto b0
	}
	bY = bX
b1:
	if uint64(U) < uint64(aA) {
		goto b2
	}
	bZ = aA
b3:
	if bR < bZ {
		goto b4
	}
	*(*int64)(unsafe.Add(a, _consts[77])) = 0
	Fn2559(m, bR)
	a = m.M
b4:
	if uint32(O) < 8193 {
		goto b5
	}
	hV = Fn2560(m, O, hR)
	a = m.M
	aq = hV
	goto j
bU:
	az = bS
	goto bV
bW:
	bU = az
	goto bX
bY:
	U = int64(uint64(bV-bW) >> 2)
	goto bZ
b0:
	bY = U
	goto b1
b2:
	bZ = bY
	goto b3
b5:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[70]))))
	hW = Fn2558(m, bf)
	a = m.M
	if hW == 0 {
		goto bR
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[2]))))
	bg = bf * 12
	v = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	hX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	if uint32(hX) <= uint32(v) {
		O = ap
		goto z
	}
	goto bS
bM:
	ea = l4 + 48
	goto bN
bO:
	eb = ea
	goto bP
l:
	em = el & 65535
	if em != 0 {
		goto b6
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eo = l * 20
	bl = c + en + eo
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bl+16))))
	if iv&1 == 0 {
		goto b7
	}
	ep = en
	eq = eo + 8
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	er = *(*int32)(unsafe.Add(a, uint32(c+eq+ep)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(er)
	if er != 0 {
		goto b9
	}
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto a
P:
	ec = c + h9 + as*24 + 8
	goto Q
R:
	ed = 12
	goto S
m:
	eh = 15
	ei = j<<(uint(eh)%32) ^ l3
	ej = (int32(uint32(ei)>>(uint(eh)%32)) ^ ei) * -2048144777
	ek = (int32(uint32(ej)>>13) ^ ej) * -1028477379
	R = c + eg + (int32(uint32(ek)>>16)^ek)&4095*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = base.I32_trunc_sat_f64_u(h)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	el = iu
	goto l
ca:
	*(*int32)(unsafe.Add(a, _consts[72])) = au
	is = 0
	base.MemoryFill(m, c+au, is, int32(81920))
	it = *(*int32)(unsafe.Add(a, _consts[72]))
	eg = it
	goto m
cb:
	io = 0
	ip = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = ip
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	fW = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fW) >> 20)
	iq = *(*int32)(unsafe.Add(a, _consts[76]))
	ir = Fn2510(m, iq, 33561962, w)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = w + 32
	goto ca
cc:
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3]))) = x + at
	ik = *(*int32)(unsafe.Add(a, _consts[5]))
	il = -2
	*(*uint8)(unsafe.Add(a, uint32(ik+int32(uint32(x)>>4)))) = uint8(il)
	if at == 0 {
		au = x
		goto k
	}
	im = 0
	in = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, in+x, im, at)
	au = x
	goto k
U:
	ig = 0
	fS = *(*int64)(unsafe.Add(a, _consts[77]))
	fT = *(*int64)(unsafe.Add(a, _consts[78]))
	b0 = fS + fT
	aC = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	fU = *(*int64)(unsafe.Add(a, _consts[80]))
	if fU < 51 {
		aE = aC
		goto cd
	}
	fV = *(*int64)(unsafe.Add(a, _consts[81]))
	b1 = fV << 1
	b2 = 134217728
	if b1 < b2 {
		goto ce
	}
	aD = b2
cf:
	if aC < aD {
		goto cg
	}
	b3 = aC
ch:
	aE = b3
cd:
	b4 = 134217728
	b5 = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	if uint64(b5) < uint64(b4) {
		goto ci
	}
	V = 0
cj:
	b6 = 1048576
	if uint64(b6) < uint64(V) {
		goto ck
	}
	b7 = b6
cl:
	if uint64(V) < uint64(aE) {
		goto cm
	}
	b8 = aE
cn:
	if b0 < b8 {
		goto co
	}
	*(*int64)(unsafe.Add(a, _consts[77])) = 0
	Fn2559(m, b0)
	a = m.M
co:
	if uint32(Q) < 8193 {
		goto cp
	}
	ih = Fn2560(m, Q, ic)
	a = m.M
	au = ih
	goto k
ce:
	aD = b1
	goto cf
cg:
	b3 = aD
	goto ch
ci:
	V = int64(uint64(b4-b5) >> 2)
	goto cj
ck:
	b7 = V
	goto cl
cm:
	b8 = b7
	goto cn
cp:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[70]))))
	ii = Fn2558(m, bj)
	a = m.M
	if ii == 0 {
		goto cb
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[2]))))
	bk = bj * 12
	x = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3])))
	ij = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4])))
	if uint32(ij) <= uint32(x) {
		Q = at
		goto n
	}
	goto cc
b9:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f3
	Fn1726(m, l0, b+432, b+416)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto b
	}
	goto a
cq:
	iB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	es = c + iB
	et = l << 3
	fZ = int64(*(*uint8)(unsafe.Add(a, uint32(es+l+et&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fZ
	iN = *(*float64)(unsafe.Add(a, uint32(es+et+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iN
	goto a
b7:
	eA = *(*float64)(unsafe.Add(a, uint32(bl)+8))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+17)))
	if C != 58 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	ca = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	Fn2626(m, b+688, b+400)
	a = m.M
	fX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fY
	goto a
b6:
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[71]))
	iy = *(*int32)(unsafe.Add(a, uint32(c+ix+em*24)+8))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c+iy+l*12+16))))
	if iz&1 == iw {
		goto cq
	}
	iA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ep = iA
	eq = l<<3 + l&-8 + 8
	goto b8
cr:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l0))) = eA
	goto a
}

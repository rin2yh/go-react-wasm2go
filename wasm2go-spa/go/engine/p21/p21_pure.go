package p21

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p20"
	"math"
	"unsafe"
)

func Fn81(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, bZ, b, ay, az, aA, aB, aC, aD, A, B, C, J, K, S, T int32
	var aa, ab, U, aE, D, e, y, E, F, b0, ai, aF, G, b1, H, I int32
	var b2, L, N, b3, b4, b5, ac, V, W, aG, b6, ad, aH, b7, b8, b9 int32
	var aI, ca, aJ, aK, cb, cc, cd, aL, l, c, h, n, f, o, p, i int32
	var q, r, j, k, s, g, u, aj, aM, ce, aN, aO, cf, cg, aP, ak int32
	var al, X, aQ, ch, ci, aR, cj, aS, ck, aT, aU, ae, cl, Y, Q, cm int32
	var O, aV, aW, cn, af, co, cp, cq, cr, cs, aX, ct, aY, aZ, cu, cv int32
	var cw, cx, cy, am, cz, cA, cB, cC, a0, cD, a1, a2, cE, cF, cG, a3 int32
	var an, cH, ao, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, a4, cT int32
	var a5, a6, cU, cV, Z, a7, cW, cX, a8, cY, a9, ba, cZ, c0, c1, bb int32
	var c2, bc, bd, c3, c4, c5, c6, c7, c8, c9, be, da, db, bf, dc, bg int32
	var bh, dd, de, df, dg, dh, di, dj, dk, bi, bj, ap, bk, bl, dl, aq int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var bm, bn, bo, z, x, dC, P, bp, ar, bq, br, dD, dE, dF, dG, as float64
	var bs, at, bt, dH, bu, t, d, R, bv, dI, dJ, dK, dL, dM, dN, dO float64
	var dP, dQ, bw, bx, dR, au, by, dS, dT, bz, av, aw, bA, ag, bB, dU float64
	var dV, dW, dX, dY, bC, dZ, d0, d1 float64
	var v, d2, d3, bD, d4, d5, bE, d6, d7, d8, d9, ea, bF, eb, ec, ed int64
	var ee, bG, ef, eg, eh, ei, ej, ek, el, em, en, eo, bH, bI, bJ, ep int64
	var ax, bK, eq, er, bL, es, et, eu, ev, ew, bM, ex, bN, ey, bO, ez int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, bP, bQ, eJ, eK, eL, eM, bR int64
	var bS, bT, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, bU, eY, bV int64
	var ah, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, bW int64
	var fd, fe, ff, fg, fh, fi, bX, fj, fk, fl, fm, bY, fn, fo, fp, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy int64
	_, _, _, _, _, _ = ce, cg, ch, cl, cI, dh
	w = 0
	bm = float64(0)
	bZ = m.G0
	b = bZ - 1184
	m.G0 = b
	ay = -1
	az = w
	aA = w
	aB = w
	bn = bm
	bo = bm
	aC = w
	aD = w
	A = w
	B = w
	C = w
	J = w
	K = w
	S = w
	T = w
	aa = w
	ab = w
	U = w
	aE = w
B:
	if ay == 1 {
		goto C
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = v
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	e = D + l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2544)))
	z = *(*float64)(unsafe.Add(a, uint32(e)+2536))
	x = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = base.I64_extend_i32_u(y)
	E = e + 2536
	F = b + 920
	if y == 1 {
		P = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = x
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d3
	Fn1001(m, b+752, b+544)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+752))
	P = dC
D:
	if base.F64_lt(base.F64_abs(P), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
	G = U
F:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	br = base.F64_convert_i32_s(aF | 2)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = br
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2544)) = uint8(b1)
	*(*float64)(unsafe.Add(a, uint32(e)+2536)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = E
	H = b + 904
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = H
	I = e + 2544
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = x
	Fn83(m, b+880, l1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bD
	dD = *(*float64)(unsafe.Add(a, uint32(e)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = F
	L = e + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = L
	N = e + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bD
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d4
	Fn2612(m, b+960, b+528, 67840, 1359440)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bE
	dF = *(*float64)(unsafe.Add(a, uint32(e)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dF
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d6
	dG = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dG
	if bE != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = x
	Fn2501(m, 42, 67560)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dk = int32(m.ExcTag)
	fy = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dk == 0 {
		goto H
	}
	m.ExcPending = 1
I:
	return
k:
	aj = aL
	aM = aE
l:
	switch aj {
	case 0:
		goto J
	default:
	}
	if aM != 0 {
		goto K
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	cl = base.B2i32(ae != 1)
	if ae != 1 {
		goto L
	}
	if base.F64_eq(R, float64(0)) != 0 {
		goto c
	}
L:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = d
	bv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	if bJ != 7 {
		goto M
	}
	if base.I32_trunc_sat_f64_u(bv) == 0 {
		goto c
	}
M:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bJ
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ep
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = R
	dI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = base.I64_extend_i32_u(ae)
	if ae != 1 {
		goto N
	}
	if base.F64_eq(R, float64(8)) != 0 {
		goto O
	}
	if base.F64_eq(R, float64(3)) != 0 {
		goto e
	}
	if base.F64_eq(R, float64(2)) != 0 {
		goto e
	}
	if base.F64_eq(R, float64(9)) != 0 {
		goto e
	}
N:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	bK = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	eq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	Y = b + 352
	Q = b + 336
	cm = m.G0
	O = cm - 32
	m.G0 = O
	bL = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if bL != ax {
		goto P
	}
	es = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	dJ = *(*float64)(unsafe.Add(a, uint32(Y)))
	dK = *(*float64)(unsafe.Add(a, uint32(Q)))
	af = base.B2i32(es == 1) & base.F64_eq(dJ, dK)
f:
	m.G0 = O + 32
	if af == 0 {
		goto Q
	}
e:
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bM
	dN = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	ex = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ex
	Fn2612(m, b+680, b+256, 69792, 1464632)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if cp != 7 {
		goto m
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+680))
	if base.I32_trunc_sat_f64_u(dO) != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 4607182418800017408
	dP = *(*float64)(unsafe.Add(a, uint32(b)+680))
	*(*float64)(unsafe.Add(a, uint32(l3))) = dP
	bN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bN
	*(*int64)(unsafe.Add(a, uint32(i))) = bN
m:
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint8(cq)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ey
	*(*int64)(unsafe.Add(a, uint32(g))) = 37
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = bO
	dQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = bO
	cr = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = uint8(cr)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	cs = 0
	aX = *(*int32)(unsafe.Add(a, _consts[9]))
	if aX == cs {
		goto n
	}
	if uint32(l1) < uint32(aX) {
		goto R
	}
	ct = *(*int32)(unsafe.Add(a, _consts[10]))
	aY = int32(uint32(l1) >> 5)
	aZ = ct + aY&134217472 + aY&224
	ez = *(*int64)(unsafe.Add(a, uint32(aZ)))
	eA = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	if ez&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eA^-1) == 0 {
		goto n
	}
R:
	cu = *(*int32)(unsafe.Add(a, _consts[11]))
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(l1)>>9)))) = uint8(cv)
n:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eI
	Fn245(m, b+664, l1, b+240, b+224, b+208, b+192)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bP+-1) {
		goto S
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l4)))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto o
	}
c:
	bz = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	if a3 != 7 {
		goto T
	}
	if base.I32_trunc_sat_f64_u(bz) == 0 {
		goto U
	}
T:
	an = a3
	av = bz
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = av
	bU = base.I64_extend_i32_u(an) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eY
	Fn86(m, b+1056, l1, b+144)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	if ao != 7 {
		an = ao
		av = aw
		goto p
	}
	if base.I32_trunc_sat_f64_u(aw) != 0 {
		an = ao
		av = aw
		goto p
	}
U:
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 37
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(p))))
	bA = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bV
q:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = cJ + -1
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ag
	if 1 < uint64(ah+-1) {
		goto V
	}
	bB = float64(0)
	if base.F64_gt(ag, bB)|base.F64_lt(ag, bB) == 1 {
		goto r
	}
g:
	bW = 37
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bW
	*(*int64)(unsafe.Add(a, uint32(f))) = bW
	*(*int64)(unsafe.Add(a, uint32(c)+2136)) = 0
	cR = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2144)) = uint8(cR)
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	cS = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a4 == cS {
		goto s
	}
	if uint32(l1) < uint32(a4) {
		goto W
	}
	cT = *(*int32)(unsafe.Add(a, _consts[10]))
	a5 = int32(uint32(l1) >> 5)
	a6 = cT + a5&134217472 + a5&224
	fd = *(*int64)(unsafe.Add(a, uint32(a6)))
	fe = *(*int64)(unsafe.Add(a, uint32(a6)+16))
	if fd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fe^-1) == 0 {
		goto s
	}
W:
	cU = *(*int32)(unsafe.Add(a, _consts[11]))
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(l1)>>9)))) = uint8(cV)
s:
	dV = *(*float64)(unsafe.Add(a, uint32(b)+936))
	Z = base.I32_trunc_sat_f64_u(dV)
	a7 = l + Z
	cW = 7
	*(*uint8)(unsafe.Add(a, uint32(a7)+2160)) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(a7)+2152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	cX = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a8 == cX {
		goto t
	}
	if uint32(Z) < uint32(a8) {
		goto X
	}
	cY = *(*int32)(unsafe.Add(a, _consts[10]))
	a9 = int32(uint32(Z) >> 5)
	ba = cY + a9&134217472 + a9&224
	ff = *(*int64)(unsafe.Add(a, uint32(ba)))
	fg = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if ff&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(Z)>>4)))%64))&(fg^-1) == 0 {
		goto t
	}
X:
	cZ = *(*int32)(unsafe.Add(a, _consts[11]))
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(Z)>>9)))) = uint8(c0)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*float64)(unsafe.Add(a, uint32(n))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 37
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(h)
	if uint32(h&255) < 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	c1 = 0
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	if bb == c1 {
		goto h
	}
	if uint32(l1) < uint32(bb) {
		goto Y
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[10]))
	bc = int32(uint32(l1) >> 5)
	bd = c2 + bc&134217472 + bc&224
	fh = *(*int64)(unsafe.Add(a, uint32(bd)))
	fi = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	if fh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fi^-1) == 0 {
		goto h
	}
Y:
	c3 = *(*int32)(unsafe.Add(a, _consts[11]))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(l1)>>9)))) = uint8(c4)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = d
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(f))) = bX
	dW = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dW
	if bX != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto d
C:
	aL = 1
	l = az
	c = aA
	h = aB
	t = bn
	d = bo
	n = aC
	f = aD
	o = A
	p = B
	i = C
	q = J
	r = K
	j = S
	k = T
	s = aa
	g = ab
	u = U
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = x
	if 9218868437227405311 < base.I64_reinterpret_f64(P)&9223372036854775807 {
		ai = 0
		goto aa
	}
	bp = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(P, base.F64_mul(base.F64_trunc(base.F64_mul(P, float64(2.3283064365386963e-10))), bp)), P)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto ab
	}
	bq = ar
ac:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bq))
aa:
	aF = ai
	G = ai
	goto F
ab:
	bq = base.F64_add(ar, bp)
	goto ac
G:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = x
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ea
	Fn1531(m, b+944, b+512, 67840, b+496, 1359512, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dE
	as = *(*float64)(unsafe.Add(a, uint32(e)+2392))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = base.I64_extend_i32_u(ac)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = as
	V = e + 2400
	W = e + 2392
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	if ac != 1 {
		goto ad
	}
	if bF != 1 {
		goto b
	}
	if base.F64_eq(as, bs) != 0 {
		goto i
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = x
	b8 = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = D
	b9 = 0
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	if aI == b9 {
		goto u
	}
	if uint32(l1) < uint32(aI) {
		goto ae
	}
	ca = *(*int32)(unsafe.Add(a, _consts[10]))
	aJ = int32(uint32(l1) >> 5)
	aK = ca + aJ&134217472 + aJ&224
	ej = *(*int64)(unsafe.Add(a, uint32(aK)))
	ek = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	if ej&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ek^-1) == 0 {
		goto u
	}
ae:
	cb = *(*int32)(unsafe.Add(a, _consts[11]))
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(l1)>>9)))) = uint8(cc)
u:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = x
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eo
	Fn82(m, b+736, l1, b+416, b+400)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 0
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(l3))) = dH
	bH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bH
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 37
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3360)))
	bu = *(*float64)(unsafe.Add(a, uint32(e)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bI
	aL = 0
	l = D
	c = e
	h = y
	t = z
	d = x
	n = E
	f = F
	o = e + 3352
	p = e + 3360
	i = l3 + 8
	q = V
	r = W
	j = L
	k = N
	s = I
	g = H
	u = G
	goto k
i:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	at = *(*float64)(unsafe.Add(a, uint32(e)+2584))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = base.I64_extend_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = at
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	if ad != 1 {
		goto af
	}
	if bG != 1 {
		goto b
	}
	if base.F64_ne(at, bt) != 0 {
		goto b
	}
	goto j
ad:
	aG = base.I32_wrap_i64(bF)
	if ac&127 != 67 {
		goto ag
	}
	if aG&-129 == 67 {
		goto ah
	}
ag:
	if ac != aG {
		goto b
	}
	if base.I32_trunc_sat_f64_u(as) == base.I32_trunc_sat_f64_u(bs) {
		goto i
	}
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = x
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ee
	b6 = Fn2594(m, b+480, b+464)
	a = m.M
	if b6 == 0 {
		goto b
	}
	goto i
af:
	aH = base.I32_wrap_i64(bG)
	if ad&127 != 67 {
		goto ai
	}
	if aH&-129 == 67 {
		goto aj
	}
ai:
	if ad != aH {
		goto b
	}
	if base.I32_trunc_sat_f64_u(at) != base.I32_trunc_sat_f64_u(bt) {
		goto b
	}
	goto j
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = x
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ei
	b7 = Fn2594(m, b+448, b+432)
	a = m.M
	if b7 != 0 {
		goto j
	}
	goto b
J:
	ce = 0
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = aN + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = aO
	cf = *(*int32)(unsafe.Add(a, _consts[15]))
	if aN < cf {
		aS = aO
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	cg = 0
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	if aP <= ak {
		aQ = ak
		goto ak
	}
	al = ak
al:
	if al != 0 {
		goto am
	}
	X = 8
an:
	if X < aP {
		al = X
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = X
	aQ = X
ak:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[16]))
	aR = Fn906(m, ci, aQ*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = aR
	if aR != 0 {
		goto ao
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ck = *(*int32)(unsafe.Add(a, _consts[16]))
	aT = ck + aS*164 + -164
	aU = b + 564
	if aU == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	aj = 1
	aM = 0
	goto l
ao:
	cj = *(*int32)(unsafe.Add(a, _consts[12]))
	aS = cj
	goto v
am:
	X = al << 1
	goto an
ap:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = di + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fv
	fw = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fw
	fx = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fx
	Fn241(m, b+632, l1, b+384, b+368)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aj = 0
	goto l
Q:
	bS = 37
	*(*int64)(unsafe.Add(a, uint32(g))) = bS
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = bT
	cA = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = uint8(cA)
	dT = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = bT
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	cC = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a0 == cC {
		goto w
	}
	if uint32(l1) < uint32(a0) {
		goto aq
	}
	cD = *(*int32)(unsafe.Add(a, _consts[10]))
	a1 = int32(uint32(l1) >> 5)
	a2 = cD + a1&134217472 + a1&224
	eO = *(*int64)(unsafe.Add(a, uint32(a2)))
	eP = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	if eO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eP^-1) == 0 {
		goto w
	}
aq:
	cE = *(*int32)(unsafe.Add(a, _consts[11]))
	cF = 1
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(l1)>>9)))) = uint8(cF)
w:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eX
	Fn245(m, b+648, l1, b+320, b+304, b+288, b+272)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(g))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	au = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = base.I64_extend_i32_u(am) & 255
	if 1 < uint32((am+-1)&255) {
		goto ar
	}
	by = float64(0)
	if base.F64_gt(au, by)|base.F64_lt(au, by) == 1 {
		goto x
	}
	goto c
S:
	if bP == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eK
	cy = Fn2487(m, b+176)
	a = m.M
	if cy == 0 {
		goto c
	}
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	Fn84(m, b+704, l1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 4618441417868443648
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bQ
	dR = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bQ
	goto q
P:
	aV = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aW = base.I32_wrap_i64(bL)
	if aW&-129 != 67 {
		goto as
	}
	if aV&-129 == 67 {
		et = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+24)) = et
		eu = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(O)+16)) = eu
		ev = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(O))) = ev
		ew = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = ew
		cn = Fn2594(m, O+16, O)
		a = m.M
		af = cn
		goto f
	}
as:
	if aW != aV {
		af = 0
		goto f
	}
	dL = *(*float64)(unsafe.Add(a, uint32(Y)))
	dM = *(*float64)(unsafe.Add(a, uint32(Q)))
	af = base.B2i32(base.I32_trunc_sat_f64_u(dL) == base.I32_trunc_sat_f64_u(dM))
	goto f
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 0
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bR
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bR
	goto q
ar:
	if am&255 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eM
	cz = Fn2487(m, b+160)
	a = m.M
	if cz == 0 {
		goto c
	}
	goto x
r:
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e2
	Fn2612(m, b+912, b+112, 88440, 1464704)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if cM != 1 {
		goto at
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e4
au:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	dU = *(*float64)(unsafe.Add(a, uint32(b)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(dU, float64(1))
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e8
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if cO != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto d
V:
	if ah == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e0
	cK = Fn2487(m, b+128)
	a = m.M
	if cK == 0 {
		goto g
	}
	goto r
at:
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e6
	Fn989(m, b+616, b+96)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fc
	Fn1531(m, b+600, b+80, 88440, b+64, 1464776, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	fj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fm
	Fn1531(m, b+896, b+48, 67832, b+32, 1464848, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = d
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(f))) = bY
	dX = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dX
	if bY != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	fn = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fq
	Fn1531(m, b+584, b+16, 67840, b, 1464920, 1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 37
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	if c9 != 7 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	dY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	be = base.I32_trunc_sat_f64_u(dY)
	if be != 0 {
		goto ax
	}
	bC = float64(1)
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bC
	if be != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	da = 7
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(da)
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	db = 0
	bf = *(*int32)(unsafe.Add(a, _consts[9]))
	if bf == db {
		goto z
	}
	if uint32(l1) < uint32(bf) {
		goto az
	}
	dc = *(*int32)(unsafe.Add(a, _consts[10]))
	bg = int32(uint32(l1) >> 5)
	bh = dc + bg&134217472 + bg&224
	fr = *(*int64)(unsafe.Add(a, uint32(bh)))
	fs = *(*int64)(unsafe.Add(a, uint32(bh)+16))
	if fr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fs^-1) == 0 {
		goto z
	}
az:
	dd = *(*int32)(unsafe.Add(a, _consts[11]))
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(l1)>>9)))) = uint8(de)
z:
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2592)) = uint8(df)
	*(*int64)(unsafe.Add(a, uint32(c)+2584)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1151)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d
	Fn415(m, b+568, l1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
y:
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+856))
	*(*float64)(unsafe.Add(a, uint32(l0))) = dZ
	ft = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ft
	m.G0 = b + 1184
	return
ax:
	bC = float64(0)
	goto ay
H:
	bi = int32(fy)
	m.G0 = b
	bj = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = b + 564
	bl = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bl == 0 {
		goto A
	}
	if bk == 0 {
		goto A
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dl == bk {
		goto aA
	}
	aq = 0
aB:
	if aq != 0 {
		d0 = *(*float64)(unsafe.Add(a, uint32(b)+1176))
		dm = *(*int32)(unsafe.Add(a, uint32(b)+1172))
		dn = *(*int32)(unsafe.Add(a, uint32(b)+1168))
		do = *(*int32)(unsafe.Add(a, uint32(b)+1164))
		d1 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
		dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1151)))
		dq = *(*int32)(unsafe.Add(a, uint32(b)+1144))
		dr = *(*int32)(unsafe.Add(a, uint32(b)+1140))
		ds = *(*int32)(unsafe.Add(a, uint32(b)+1136))
		dt = *(*int32)(unsafe.Add(a, uint32(b)+1132))
		du = *(*int32)(unsafe.Add(a, uint32(b)+1128))
		dv = *(*int32)(unsafe.Add(a, uint32(b)+1124))
		dw = *(*int32)(unsafe.Add(a, uint32(b)+1120))
		dx = *(*int32)(unsafe.Add(a, uint32(b)+1116))
		dy = *(*int32)(unsafe.Add(a, uint32(b)+1112))
		dz = *(*int32)(unsafe.Add(a, uint32(b)+1108))
		dA = *(*int32)(unsafe.Add(a, uint32(b)+1104))
		ay = aq
		az = dm
		aA = dn
		aB = dp
		bn = d1
		bo = d0
		aC = do
		aD = dq
		A = dz
		B = dA
		C = dy
		J = dx
		K = dw
		S = dv
		T = du
		aa = dt
		ab = ds
		U = dr
		aE = bj
		goto B
	}
	Fn20(m, ap, bj)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aq = bl
	goto aB
}
func Fn164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, cr, cs, ct, cu, cv, cw, cx, T, U, cy, cz, s, cA, cB, cC int64
	var cD, cE, cF, cG, cH, V, W, X, cI, cJ, cK, cL, cM, Y, cN, cO int64
	var cP, Z, aa, cQ, cR, cS, cT, ab, ac, cU, cV, ad, ae, cW, cX, cY int64
	var cZ, af, c0, c1, c2, c3, x, ag, y, c4, c5, ah, h, ai, aj, c6 int64
	var c7, c8, c9, da, ak, db, z, dc, dd, de, df, dg, al, dh, di, dj int64
	var am, i, an, ao, dk, dl, dm, dn, do, ap, dp, A, dq, dr, ds, dt int64
	var du, aq, dv, dw, dx, dy, dz, dA, dB, dC, dD, ar, dE, dF, as, dG int64
	var dH, dI, dJ, at, au, dK, dL, dM, dN, av, aw, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, ax, dW, dX, dY, dZ, d0, d1, d2, d3, d4, ay, az, d5 int64
	var d6, d7, d8, d9, ea, aA, aB, eb, ec, aC, aD, ed, ee, ef, eg, aE int64
	var eh, aF, ei, ej, aG, ek, el, em, aH, en, eo, ep, eq, er, es, et int64
	var eu, ev, ew, ex, aI, aJ, aK, ey, ez, eA, eB, eC, t, aL, eD, eE int64
	var eF, eG, eH, eI, eJ, eK, eL, eM, aM, eN, eO, eP, u, aN, eQ, eR int64
	var eS, eT, eU, eV, aO, aP, B, C, aQ, aR, eW, eX, aS, aT, aU, aV int64
	var aW, eY, D, eZ, e0, v, aX, aY, aZ, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, a0, a1, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int64
	var a2, fm, fn, fo, a3, a4, j, a5, fp, fq, fr, fs, ft, fu, fv, fw int64
	var fx, fy, a6, a7, fz, fA, fB, fC, fD, fE, a8, a9, r, E, fF, fG int64
	var fH, fI, ba, bb, bc, fJ, fK, fL, F, fM, fN, fO, fP, fQ, bd, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, be, f0, f1, bf, f2, f3, bg, bh int64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int64
	var bi, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, bj, bk, bl, bm int64
	var gw, gx, gy, gz, gA, gB, bn, bo, bp, bq, gC, gD, gE, gF, br int64
	var gG, b, bs, bt, G, w, gH, gI, gJ, gK, f, gL, bu, gM, bv, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, bw, bx, by, gZ, g0 int32
	var k, g, g1, g2, g3, g4, g5, g6, g7, bz, H, l, g8, g9, d, bA int32
	var I, ha, hb, hc, bB, hd, he, hf, bC, n, hg, hh, e, bD, J, hi int32
	var hj, hk, bE, hl, hm, hn, ho, hp, hq, hr, bF, hs, ht, hu, hv, hw int32
	var hx, hy, K, hz, L, hA, hB, hC, hD, hE, hF, hG, bG, bH, bI, hH int32
	var hI, hJ, hK, bJ, hL, hM, hN, hO, hP, hQ, hR, bK, bL, hS, hT, hU int32
	var hV, hW, hX, bM, hY, bN, hZ, bO, h0, bP, bQ, h1, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, ic, bR, id, ie, ig, ih, ii, ij, ik, il int32
	var im, in, io, bS, bT, bU, ip, iq, ir, is, it, N, iu, bV, iv, iw int32
	var ix, iy, iz, iA, iB, iC, iD, iE, O, iF, P, iG, iH, iI, iJ, iK int32
	var iL, o, bW, Q, bX, iM, bY, bZ, iN, b0, iO, iP, b1, b2, b3, iQ float64
	var iR, b4, b5, b6, b7, iS, iT, b8, b9, p, ca, R, cb, iU, cc, cd float64
	var iV, ce, cf, iW, cg, iX, ch, ci, cj, q, ck, S, cl, cm, cn, co float64
	var iY, iZ, cp, cq float64
	c = 0
	gG = m.G0
	b = gG - 2736
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[22]))))
	G = bs * 12
	w = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	gH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	if uint32(gH) <= uint32(w) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23]))) = w + bt
	gI = *(*int32)(unsafe.Add(a, _consts[25]))
	gJ = 37
	*(*uint8)(unsafe.Add(a, uint32(gI+int32(uint32(w)>>4)))) = uint8(gJ)
	f = w
E:
	gL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gL+f))) = l1
	bu = 0
	gM = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = gM + f + bu
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bv)+16)) = uint8(bu)
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gN+f)+4)) = 1
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cs
	Fn2612(m, b+2672, b+2128, 68448, 1320416)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cu
	gP = Fn2593(m, b+2112, 88200, 10)
	a = m.M
	if gP == 0 {
		goto b
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cw
	Fn2612(m, b+2656, b+2096, 73248, 1320488)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if cx&4294967167 != 67 {
		goto m
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = T
	U = 4682097093802721280
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = T
	Fn1510(m, b+2640, b+2080, -2085094342)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cz
	Fn2612(m, b+2624, b+2064, 73248, 1320560)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = s
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cD
	Fn1682(m, b+2608, b+2048, b+2032, b+2016)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cF
	Fn2612(m, b+2592, b+2000, 107128, 1320632)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if gV != 2 {
		goto m
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if base.I32_trunc_sat_f64_u(iL) == 0 {
		goto b
	}
m:
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cH
	Fn2612(m, b+2720, b+1984, 97256, 1320704)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = V
	Fn2612(m, b+2720, b+1968, 98264, 1320776)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = X
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cI
	if X == 1 {
		bw = b + 2640
		goto F
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cK
	Fn1001(m, b+2720, b+1952)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	bw = b + 2720
F:
	o = *(*float64)(unsafe.Add(a, uint32(bw)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	by = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
H:
	if by&4 != 0 {
		goto b
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cM
	Fn2612(m, b+2720, b+1936, 92000, 1320848)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = Y
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cN
	if base.I32_wrap_i64(Y) != 7 {
		goto n
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.I32_trunc_sat_f64_u(iM) != 0 {
		goto n
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cP
	Fn2612(m, b+2720, b+1920, 88152, 1320920)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aa
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	g = k + f
	g1 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aa
	Fn167(m, b+2576, g1, b+1904)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cT
	Fn2612(m, b+2720, b+1888, 97888, 1320992)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ab
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cV
	Fn168(m, b+2720, b+1872)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ae
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cY
	Fn1682(m, b+2560, b+1856, b+1840, b+1824)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if 1 < uint64(af+-1) {
		goto I
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto o
	}
p:
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eC
	Fn2612(m, b+2720, b+1088, 94816, 1324376)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = t
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = t
	if 1 < uint64(t+-1) {
		goto J
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) != 1 {
		goto f
	}
q:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eI
	hQ = *(*int32)(unsafe.Add(a, uint32(g)))
	eJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eK
	Fn169(m, b+2720, hQ, b+1056)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(l5))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(bK)
	bL = k + bK
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[26]))))
	iV = *(*float64)(unsafe.Add(a, uint32(bL)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eP
	Fn1680(m, b+2720, b+1040, b+1024)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = u
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = u
	if 1 < uint64(u+-1) {
		goto K
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto r
	}
g:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aO
	Fn2612(m, b+2720, b+960, 69736, 1324448)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = B
	aQ = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = B
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eX
	Fn1682(m, b+2720, b+944, b+928, b+912)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aT
	hX = *(*int32)(unsafe.Add(a, uint32(g)))
	bM = k + hX
	iW = *(*float64)(unsafe.Add(a, uint32(bM)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = iW
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aU
	aV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aV
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(bM)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eY
	Fn1685(m, b+2688, b+896, b+880, b+864)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	D = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = cg
	bN = base.I32_wrap_i64(D)
	if uint32(bN) < 3 {
		goto h
	}
	hZ = 0
	bO = *(*int32)(unsafe.Add(a, _consts[9]))
	if bO == hZ {
		goto h
	}
	if uint32(f) < uint32(bO) {
		goto L
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[10]))
	bP = int32(uint32(f) >> 5)
	bQ = h0 + bP&134217472 + bP&224
	eZ = *(*int64)(unsafe.Add(a, uint32(bQ)))
	e0 = *(*int64)(unsafe.Add(a, uint32(bQ)+16))
	if eZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(e0^-1) == 0 {
		goto h
	}
L:
	h1 = *(*int32)(unsafe.Add(a, _consts[11]))
	h2 = 1
	*(*uint8)(unsafe.Add(a, uint32(h1+int32(uint32(f)>>9)))) = uint8(h2)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cg
	h3 = *(*int32)(unsafe.Add(a, _consts[28]))
	h4 = Fn2579(m, h3+828, f)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(h4)
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = v
	aX = 4678152595838074880
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = v
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aY
	aZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e1
	Fn1366(m, b+2720, b+848, b+832, b+816)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = e3
	if bN == 0 {
		goto M
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e7
	Fn1531(m, b+2720, b+800, 98312, b+784, 1324664, 1)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e9
	a0 = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a1
	h8 = *(*int32)(unsafe.Add(a, uint32(g)))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a1
	fc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fd
	Fn283(m, b+2720, h8, b+768, b+752, b+736)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ia == 0 {
		goto N
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fh
	Fn1531(m, b+2720, b+720, 92000, b+704, 1324736, 1)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fj
n:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fl
	Fn2612(m, b+2720, b+688, 106888, 1324808)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a2
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fm
	if base.I32_wrap_i64(a2) == 7 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
s:
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fy
	Fn2612(m, b+2720, b+592, 106888, 1324952)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a6
	fz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fC
	Fn1687(m, b+2720, b+576, b+560, b+544)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fE
	Fn2612(m, b+2720, b+528, 97256, 1325024)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	Fn2612(m, b+2720, b+512, 73176, 1325096)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = r
	E = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = E
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l3))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = r
	if 1 < uint64(r+-1) {
		goto P
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto t
	}
i:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = F
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fM
	if 1 < uint64(F+-1) {
		goto Q
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto u
	}
b:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	m.G0 = b + 2736
	return
D:
	gK = Fn2503(m, bt, 37)
	a = m.M
	f = gK
	goto E
a:
	return
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		bx = 0
		goto R
	}
	bW = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bW)), o)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto S
	}
	bX = Q
T:
	bx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bX))
R:
	by = bx
	goto H
S:
	bX = base.F64_add(Q, bW)
	goto T
v:
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gv
	Fn2612(m, b+2496, b+144, 82112, 1325528)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	bj = 4681447282430705664
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gw
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gz
	Fn1689(m, b+2720, b+128, b+112, b+96, b+80)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gB
	Fn2612(m, b+2720, b+64, 82112, 1325600)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bo
	bp = 4679409887384436736
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gC
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b))) = gF
	Fn1689(m, b+2720, b+48, b+32, b+16, b)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto b
w:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gr
	goto v
j:
	iE = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	O = Fn2481(m, iE, 72)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	P = N + O
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(O)
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gm
	Fn1138(m, b+2512, b+192, b+176, b+160)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	goto w
U:
	Fn2501(m, 42, 67560)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2501(m, 42, 67560)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2501(m, 42, 67560)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2501(m, 42, 67560)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c3
	Fn2612(m, b+2720, b+1792, 98312, 1321064)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = x
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l3))) = ag
	y = x & 4294967295
	if y == 7 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4607182418800017408
X:
	H = base.I32_wrap_i64(y)
	if H != 33 {
		goto Y
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c5
	l = b + 2400
	g8 = 0
	g9 = m.G0
	d = g9 - 48
	m.G0 = d
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	iO = *(*float64)(unsafe.Add(a, uint32(b+1776)))
	I = bA + base.I32_trunc_sat_f64_u(iO)
	ha = *(*int32)(unsafe.Add(a, uint32(I)))
	if ha == g8 {
		goto Z
	}
	hb = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if hb != 0 {
		goto aa
	}
Z:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ah
c:
	aj = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aj
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c6
	bB = base.I32_wrap_i64(aj)
	if bB == 33 {
		goto ab
	}
	if bB != 6 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665034322607079424
x:
	m.G0 = d + 48
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = da
	hd = Fn2593(m, b+1760, 7576, 6)
	a = m.M
	b1 = base.F64_convert_i32_s(hd)
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = b1
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ak
	db = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = db
ae:
	z = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = z
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dc
	if 1 < uint64(z+-1) {
		goto af
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto y
	}
k:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = A
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = dq
	if 1 < uint64(A+-1) {
		goto ag
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto z
	}
d:
	ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eg
	Fn2612(m, b+2720, b+1264, 97256, 1324160)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aE
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = eh
	if base.I32_wrap_i64(aE) == 0 {
		goto ah
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aF
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ej
	aG = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aF
	Fn1139(m, b+2464, b+1248, b+1232, 775144822)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if ek == 1 {
		bG = b + 2464
		goto ai
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = em
	Fn1001(m, b+2704, b+1216)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	bG = b + 2704
ai:
	p = *(*float64)(unsafe.Add(a, uint32(bG)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	bI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_s(bI | 4)
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aH
	en = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aH
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ep
	Fn1531(m, b+2720, b+1200, 98264, b+1184, 1324232, 1)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = er
	hI = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hI == 0 {
		goto al
	}
	es = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ev
	Fn1531(m, b+2720, b+1168, 92000, b+1152, 1324304, 1)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ex
	hK = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = k + hK
	iU = *(*float64)(unsafe.Add(a, uint32(bJ)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = iU
	aI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aI
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aJ
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(bJ)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aK
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aJ
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eA
	Fn1685(m, b+2688, b+1136, b+1120, b+1104)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto b
I:
	if af == 0 {
		goto p
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c1
	g6 = Fn2487(m, b+1808)
	a = m.M
	if g6 == 0 {
		goto p
	}
	goto o
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	iN = *(*float64)(unsafe.Add(a, uint32(l3)))
	bz = base.I32_trunc_sat_f64_u(iN)
	if bz != 0 {
		goto am
	}
	b0 = float64(0)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = b0
	if bz == 0 {
		goto ae
	}
	goto X
am:
	b0 = float64(1)
	goto an
Y:
	b1 = base.F64_convert_i32_u(base.B2i32(2 < uint32(H&-5)) & base.B2i32(H&-129 != 67))
	goto ad
aa:
	hc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = *(*int64)(unsafe.Add(a, uint32(bA+hc)))
	if h == 0 {
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ai
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		Fn2482(m, d+32, h)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
ac:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665051914793123840
	goto x
ab:
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c8
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	iP = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iP))
	goto x
y:
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dg
	Fn2612(m, b+2720, b+1728, 31232, 1321136)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = al
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = dh
	bC = base.I32_wrap_i64(al)
	if bC != 33 {
		goto ao
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dj
	n = b + 2384
	hg = 0
	hh = m.G0
	e = hh - 48
	m.G0 = e
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	iQ = *(*float64)(unsafe.Add(a, uint32(b+1712)))
	J = bD + base.I32_trunc_sat_f64_u(iQ)
	hi = *(*int32)(unsafe.Add(a, uint32(J)))
	if hi == hg {
		goto ap
	}
	hj = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hj != 0 {
		goto aq
	}
ap:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = am
e:
	ao = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ao
	dk = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dk
	bE = base.I32_wrap_i64(ao)
	if bE == 33 {
		goto ar
	}
	if bE != 6 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665034322607079424
A:
	m.G0 = e + 48
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = do
	hl = Fn2593(m, b+1696, 7560, 8)
	a = m.M
	b5 = base.F64_convert_i32_s(hl)
at:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = b5
	ap = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ap
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dp
	goto k
af:
	if z == 0 {
		goto k
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = de
	he = Fn2487(m, b+1744)
	a = m.M
	if he == 0 {
		goto k
	}
	goto y
ao:
	if bC == 6 {
		goto au
	}
	b4 = float64(0)
av:
	b5 = b4
	goto at
aq:
	hk = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = *(*int64)(unsafe.Add(a, uint32(bD+hk)))
	if i == 0 {
		an = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = an
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = an
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		Fn2482(m, e+32, i)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
as:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665051914793123840
	goto A
ar:
	dl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dm
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	iR = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iR))
	goto A
au:
	b4 = float64(1)
	goto av
z:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = du
	Fn2612(m, b+2720, b+1664, 68920, 1321208)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aq
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dv
	if base.I32_wrap_i64(aq) != 1 {
		goto aw
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dx
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_add(iS, float64(1))
	hp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hp == 0 {
		goto ay
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dD
	Fn1531(m, b+2528, b+1632, 68920, b+1616, 1321280, 1)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(g)))
	bF = k + hr
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ar
	iT = *(*float64)(unsafe.Add(a, uint32(bF)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = iT
	if ar != 6 {
		goto az
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dF
	Fn1507(m, b+2368, b+1536)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(as+-1) {
		goto aA
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto B
	}
C:
	hy = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	K = Fn2481(m, hy, 72)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	L = k + K
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(K)
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dY
	Fn1138(m, b+2512, b+1440, b+1424, b+1408)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
aB:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d2
aC:
	if y != 32 {
		goto aD
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d4
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = az
	Fn1421(m, b+2720, b+1312, b+1296, b+1280)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d6
	goto d
ag:
	if A == 0 {
		goto d
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ds
	hm = Fn2487(m, b+1680)
	a = m.M
	if hm == 0 {
		goto d
	}
	goto z
aw:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dz
	Fn989(m, b+2720, b+1648)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto ax
ay:
	Fn2501(m, 42, 67560)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = av
	Fn2612(m, b+2448, b+1600, 69336, 1478312)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dT
	Fn1682(m, b+2720, b+1584, b+1568, b+1552)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dV
	goto aC
B:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dJ
	Fn2612(m, b+2480, b+1504, 69336, 1324088)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = au
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dN
	Fn1682(m, b+2512, b+1488, b+1472, b+1456)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto aB
aA:
	if as == 0 {
		goto C
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dH
	hs = Fn2487(m, b+1520)
	a = m.M
	if hs == 0 {
		goto C
	}
	goto B
aD:
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ea
	Fn2612(m, b+2720, b+1392, 31232, 1478384)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aA
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aD
	Fn1689(m, b+2720, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ee
	goto d
al:
	Fn2501(m, 42, 67560)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn2501(m, 42, 67560)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bH = 0
		goto aE
	}
	ca = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), ca)), p)
	if base.F64_lt(R, float64(0)) != 0 {
		goto aF
	}
	cb = R
aG:
	bH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cb))
aE:
	bI = bH
	goto ak
aF:
	cb = base.F64_add(R, ca)
	goto aG
f:
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eG
	goto q
J:
	if t == 0 {
		goto f
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eE
	hP = Fn2487(m, b+1072)
	a = m.M
	if hP != 0 {
		goto q
	}
	goto f
r:
	eS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eV
	Fn170(m, b+2720, b+992, b+976)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto g
K:
	if u == 0 {
		goto g
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eR
	hT = Fn2487(m, b+1008)
	a = m.M
	if hT == 0 {
		goto g
	}
	goto r
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bR = base.I32_trunc_sat_f64_u(iX)
	if bR != 0 {
		goto aH
	}
	ch = float64(1)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = ch
	if bR != 0 {
		goto s
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fo
	a3 = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = a3
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a4
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = j
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	Fn986(m, b+2720, b+672, b+656, b+640)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fq
	ie = *(*int32)(unsafe.Add(a, uint32(b)+2632))
	if ie == 0 {
		goto V
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fu
	Fn1531(m, b+2720, b+624, 106888, b+608, 1324880, 1)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fw
	goto s
aH:
	ch = float64(0)
	goto aI
t:
	fH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fI
	Fn2612(m, b+2720, b+480, 97256, 1325168)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	Fn2612(m, b+2720, b+464, 98264, 1325240)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bc
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fJ
	if bc == 1 {
		bS = b + 2592
		goto aJ
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fL
	Fn1001(m, b+2720, b+448)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	bS = b + 2720
aJ:
	q = *(*float64)(unsafe.Add(a, uint32(bS)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aK
	}
	bU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 2
	if bU&3 != 0 {
		goto aM
	}
	cm = float64(1)
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = cm
	goto i
P:
	if r == 0 {
		goto i
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fG
	il = Fn2487(m, b+496)
	a = m.M
	if il == 0 {
		goto i
	}
	goto t
aK:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bT = 0
		goto aO
	}
	ck = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), ck)), q)
	if base.F64_lt(S, float64(0)) != 0 {
		goto aP
	}
	cl = S
aQ:
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
aO:
	bU = bT
	goto aL
aP:
	cl = base.F64_add(S, ck)
	goto aQ
aM:
	cm = float64(0)
	goto aN
u:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fQ
	Fn2612(m, b+2720, b+416, 68920, 1325312)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bd
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fR
	if base.I32_wrap_i64(bd) != 1 {
		goto aR
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fT
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	iY = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_add(iY, float64(1))
	is = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if is == 0 {
		goto U
	}
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fZ
	Fn1531(m, b+2528, b+384, 68920, b+368, 1325384, 1)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	iu = *(*int32)(unsafe.Add(a, uint32(N+f)))
	bV = N + iu
	be = int64(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = be
	iZ = *(*float64)(unsafe.Add(a, uint32(bV)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = iZ
	if be != 6 {
		goto aT
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f1
	Fn1507(m, b+2192, b+288)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(bf+-1) {
		goto aU
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) == 1 {
		goto l
	}
	goto j
Q:
	if F == 0 {
		goto b
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fO
	ip = Fn2487(m, b+432)
	a = m.M
	if ip == 0 {
		goto b
	}
	goto u
aR:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fV
	Fn989(m, b+2720, b+400)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto aS
aT:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gb
	Fn2612(m, b+2448, b+352, 69336, 1478456)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gh
	Fn1682(m, b+2720, b+336, b+320, b+304)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gj
	goto v
l:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	Fn2612(m, b+2480, b+256, 69336, 1325456)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f9
	Fn1682(m, b+2512, b+240, b+224, b+208)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	goto w
aU:
	if bf == 0 {
		goto j
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f3
	iv = Fn2487(m, b+272)
	a = m.M
	if iv == 0 {
		goto j
	}
	goto l
	goto l
}
func Fn426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, X, b4, Y, Z, b5, b6, aa, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ab, ci, cj, ck, cl, cm, h, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, ac, ad, cD, ae, cE, cF int64
	var cG, cH, cI, af, ag, E, F, s, ah, ai, cJ, cK, aj, ak, cL, cM int64
	var al, am, an, ao, ap, cN, cO, cP, cQ, cR, cS, aq, cT, cU, cV, cW int64
	var cX, cY, cZ, ar, as, at, au, c0, c1, c2, c3, c4, c5, c6, c7, av int64
	var aw, c8, c9, t, da, db, dc, dd, de, df, dg, dh, di, dj, i, dk int64
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, ax, ay, dC, az, dD, dE, dF, dG, dH, aA, aB, dI, dJ, dK, dL int64
	var aC, aD, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, aE, aF, dW, dX int64
	var dY, dZ, aG, aH, d0, d1, aI, aJ, d2, d3, d4, d5, aK, aL, aM, aN int64
	var d6, d7, G, d8, d9, ea, H, eb, ec, ed, I, ee, ef, eg, aO, aP int64
	var J, K, eh, ei, ej, ek, aQ, aR, el, em, aS, aT, en, eo, u, ep int64
	var eq, er, es, et, eu, ev, ew, L, aU, ex, ey, ez, eA, eB, eC, aV int64
	var aW, eD, eE, eF, eG, N, eH, eI, eJ, j, aX, aY, eK, eL, eM, eN int64
	var aZ, a0, eO, eP, eQ, eR, a1, a2, eS, a3, eT, eU, eV, eW, eX, a4 int64
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, a5 int64
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, a6, k, fm, O, a7, fn, fo int64
	var P, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, a8, fB, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, a9, ba, fK, fL, fM, fN, fO, fP, bb int64
	var v, fQ, fR, fS, bc int64
	var fT, a, d, p, fU, fV, bd, fW, be, bf, Q, w, fX, fY, fZ, f0 int32
	var x, f1, f2, y, bg, bh, bi, z, f3, f4, bj, f5, f6, f7, f8, f9 int32
	var A, ga, gb, gc, gd, ge, bk, l, bl, R, gf, gg, gh, bm, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, B, gu, C, bn, gv, gw, gx int32
	var gy, gz, gA, f, gB, gC, gD, gE, gF, gG, bo, n, bp, S, gH, gI int32
	var gJ, bq, gK, gL, gM, gN, gO, gP, br, bs, gQ, gR, gS, bt, bu, gT int32
	var gU, gV, gW, bv, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, bw, bx, ha, hb, by, bz, hc, D, hd, bA, T, he, hf, hg, bB int32
	var hh, hi, hj, hk, hl, hm, hn, bC, ho, hp, bD, o, bE, U, hq, hr int32
	var hs, bF, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, e, hG, hH, hI, hJ, bG, bH, bI, g, hK, hL, hM, hN, hO float64
	var bJ, bK, hP, bL, bM, bN, bO, hQ, bP, bQ, bR, hR, bS, bT, bU, V float64
	var bV, bW, bX, bY, q, bZ, b0, hS, hT, hU, b1, b2, r, hV, hW, b3 float64
	var hX, W, hY float64
	_, _, _ = ga, gB, gC
	c = 0
	fT = m.G0
	a = fT - 2336
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	p = d + l1
	X = int64(*(*uint8)(unsafe.Add(b, uint32(p)+16)))
	hE = *(*float64)(unsafe.Add(b, uint32(p)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = hE
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = X
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = b4
	Fn2612(m, a+2272, a+1728, 97168, 1347848)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = Y
	Fn2612(m, a+2240, a+1712, 103088, 1347920)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = b6
	bd = a + 2208
	fW = 2
	be = int32(*(*uint8)(unsafe.Add(b, _consts[32])))
	bf = int32(*(*uint16)(unsafe.Add(b, uint32(be<<1)+uint32(_consts[22]))))
	Q = be * 12
	w = *(*int32)(unsafe.Add(b, uint32(Q)+uint32(_consts[23])))
	fX = *(*int32)(unsafe.Add(b, uint32(Q)+uint32(_consts[24])))
	if uint32(fX) <= uint32(w) {
		goto O
	}
	*(*int32)(unsafe.Add(b, uint32(Q)+uint32(_consts[23]))) = w + bf
	fY = *(*int32)(unsafe.Add(b, _consts[25]))
	fZ = 7
	*(*uint8)(unsafe.Add(b, uint32(fY+int32(uint32(w)>>4)))) = uint8(fZ)
	x = w
P:
	*(*int64)(unsafe.Add(b, uint32(bd)+8)) = 7
	*(*float64)(unsafe.Add(b, uint32(bd))) = base.F64_convert_i32_u(x)
	f1 = 0
	f2 = *(*int32)(unsafe.Add(b, _consts[0]))
	y = f2 + x
	*(*uint16)(unsafe.Add(b, uint32(y)+2)) = uint16(fW)
	*(*uint16)(unsafe.Add(b, uint32(y))) = uint16(f1)
	*(*int64)(unsafe.Add(b, uint32(y)+4)) = 65536
	bg = x + 16
	bh = 2147483647
	if uint32(bg) < uint32(bh) {
		goto Q
	}
	bi = bh
R:
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = bi
	hF = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	z = d + base.I32_trunc_sat_f64_u(hF)
	f3 = 2
	*(*uint8)(unsafe.Add(b, uint32(z)+16)) = uint8(f3)
	*(*int64)(unsafe.Add(b, uint32(z)+24)) = 4607182418800017408
	f4 = 1
	*(*uint16)(unsafe.Add(b, uint32(z))) = uint16(f4)
	bj = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[33])))
	if bj != 0 {
		goto S
	}
	f5 = Fn2581(m, 108136)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_convert_i32_u(f5)
	aa = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aa
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = b9
	Fn1456(m, a+2320, a+1696, 1070360, a+1680)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
T:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cf
	Fn1682(m, a+2304, a+1664, a+1648, a+1632)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	A = *(*int32)(unsafe.Add(b, uint32(a)+2312))
	ga = base.B2i32(A != 72)
	e = float64(0)
U:
	if A != 72 {
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = 1
	hG = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	gb = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hG))))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(gb)
W:
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = e
	ab = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ab
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	if ci != ab {
		goto X
	}
	hH = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	if base.F64_lt(e, hH) != 0 {
		goto u
	}
Y:
	bb = int64(*(*uint8)(unsafe.Add(b, uint32(p)+112)))
	hY = *(*float64)(unsafe.Add(b, uint32(p)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = hY
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = v
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fQ
	Fn1693(m, a+2320, a+1568, a+1552)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if hD == 0 {
		goto Z
	}
	fR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fS
aa:
	m.G0 = a + 2336
	return
a:
	return
O:
	f0 = Fn2503(m, bf, 7)
	b = m.M
	x = f0
	goto P
Q:
	bi = bg
	goto R
S:
	*(*uint16)(unsafe.Add(b, uint32(z)+6)) = uint16(bj)
	goto T
ab:
	Fn2501(m, 42, 67560)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn2501(m, 42, 67560)
	b = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ch
	Fn1690(m, a+2288, a+1616)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto W
u:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = e
	if A != 72 {
		goto ad
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto v
	}
	l = base.I32_trunc_sat_f64_u(e)
ae:
	if 2147483646 < uint32(l) {
		goto w
	}
	if base.F64_ne(e, base.F64_convert_i32_u(l)) != 0 {
		goto w
	}
	hI = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	bl = base.I32_trunc_sat_f64_u(hI)
	R = d + bl
	gf = *(*int32)(unsafe.Add(b, uint32(R)))
	if uint32(gf) <= uint32(l) {
		goto f
	}
	gg = *(*int32)(unsafe.Add(b, uint32(R)+8))
	if uint32(gg) <= uint32(l) {
		goto f
	}
	gh = *(*int32)(unsafe.Add(b, uint32(R)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+gh+l<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = h
g:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ad
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cD
	if base.I32_wrap_i64(ad) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(bl)
	ae = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ae
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cE
	Fn1583(m, a+2320, a+1440, l)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cG
ag:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cI
h:
	af = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = af
	Fn2612(m, a+2320, a+1424, 103152, 1347992)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = E
	Fn2612(m, a+2320, a+1408, 83256, 1348064)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = s
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ah
	if s == 0 {
		goto c
	}
	if s != 7 {
		goto ah
	}
	hJ = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.I32_trunc_sat_f64_u(hJ) == 0 {
		goto c
	}
ah:
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ai
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cK
	aj = 4682169111814340608
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ai
	Fn1684(m, a+1952, a+1392, a+1376)
	b = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	if 1 < uint64(ak+-1) {
		goto ai
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto x
	}
c:
	e = base.F64_add(e, float64(1))
	goto U
X:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cm
	gd = Fn2606(m, a+1600, a+1584)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd != -1 {
		goto Y
	}
	goto u
f:
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ac
	goto g
ad:
	if A&-129 != 67 {
		goto aj
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cu
	Fn1086(m, a+2320, a+1504, a+1488)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cw
	goto h
v:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ak
	}
	bk = 0
al:
	l = bk
	goto ae
ak:
	bk = -1
	goto al
w:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cq
	Fn1683(m, a+2256, a+1472, a+1456)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto h
af:
	if h&4398046511104 != 0 {
		bm = a + 2320
		*(*int64)(unsafe.Add(b, uint32(bm)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
aj:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cA
	Fn1683(m, a+2320, a+1536, a+1520)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cC
	goto h
x:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(l1)
	al = int64(*(*uint8)(unsafe.Add(b, uint32(p)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = al
	bI = *(*float64)(unsafe.Add(b, uint32(p)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = bI
	if al != 72 {
		goto am
	}
	gr = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(bI))+12))
	if gr == 0 {
		goto an
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = am
	Fn2612(m, a+2144, a+1280, 68512, 1348136)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ao
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cQ
	Fn1682(m, a+2224, a+1264, a+1248, a+1232)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
ao:
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cZ
ap:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c7
	Fn2612(m, a+2320, a+1168, 108184, 1348208)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = av
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c9
	Fn1693(m, a+2192, a+1152, a+1136)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 4607182418800017408
	f = *(*int32)(unsafe.Add(b, uint32(a)+2200))
	gB = base.B2i32(f&-129 != 67)
	g = float64(0)
aq:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = g
	gC = base.B2i32(f != 72)
	if f != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 1
	hK = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	gD = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hK))))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(gD)
as:
	de = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if de != 1 {
		goto y
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	if df != 1 {
		goto y
	}
	hL = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	hM = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	if base.F64_lt(hL, hM) != 0 {
		goto z
	}
A:
	G = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = G
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = d8
	if 1 < uint64(G+-1) {
		goto at
	}
	bN = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto B
	}
i:
	H = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = H
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = eb
	if 1 < uint64(H+-1) {
		goto au
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto C
	}
j:
	I = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = I
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ee
	if 1 < uint64(I+-1) {
		goto av
	}
	bT = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) == 1 {
		goto D
	}
k:
	N = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = N
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = eH
	if 1 < uint64(N+-1) {
		goto aw
	}
	bZ = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto E
	}
	goto c
ai:
	if ak == 0 {
		goto c
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cM
	gq = Fn2487(m, a+1360)
	b = m.M
	if gq == 0 {
		goto c
	}
	goto x
am:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ar
	Fn2612(m, a+2064, a+1344, 68512, 1479464)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = at
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c3
	Fn1682(m, a+2320, a+1328, a+1312, a+1296)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = c5
	goto ap
an:
	B = Fn2481(m, f9, 72)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	C = d + B
	*(*int64)(unsafe.Add(b, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = B + 16
	bn = 0
	*(*int32)(unsafe.Add(b, uint32(C))) = bn
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cS
	Fn2575(m, B, bn, a+1216)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(C))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_convert_i32_u(B)
	aq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aq
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cV
	Fn1136(m, a+2320, a+1200, a+1184)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = cX
	goto ao
ax:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 0
	goto A
ar:
	da = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = db
	Fn1690(m, a+2320, a+1120)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = dd
	goto as
z:
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = g
	if f != 72 {
		goto ay
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto F
	}
	n = base.I32_trunc_sat_f64_u(g)
az:
	if 2147483646 < uint32(n) {
		goto G
	}
	if base.F64_ne(g, base.F64_convert_i32_u(n)) != 0 {
		goto G
	}
	hN = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	bp = base.I32_trunc_sat_f64_u(hN)
	S = d + bp
	gH = *(*int32)(unsafe.Add(b, uint32(S)))
	if uint32(gH) <= uint32(n) {
		goto l
	}
	gI = *(*int32)(unsafe.Add(b, uint32(S)+8))
	if uint32(gI) <= uint32(n) {
		goto l
	}
	gJ = *(*int32)(unsafe.Add(b, uint32(S)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+gJ+n<<3)))
	if i == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(i) {
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = i
m:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ay
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = dC
	if base.I32_wrap_i64(ay) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(bp)
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = az
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dD
	Fn1583(m, a+2320, a+976, n)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = dF
aB:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = dH
n:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aA
	Fn2612(m, a+2320, a+960, 85032, 1348280)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = dJ
	gP = *(*int32)(unsafe.Add(b, uint32(a)+2168))
	if gP != 0 {
		goto H
	}
	hO = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.I32_trunc_sat_f64_u(hO) != 0 {
		goto H
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = dL
o:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dR
	Fn2612(m, a+2320, a+912, 85048, 1348352)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = dT
	gS = *(*int32)(unsafe.Add(b, uint32(a)+2120))
	if gS != 0 {
		goto I
	}
	hP = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	if base.I32_trunc_sat_f64_u(hP) != 0 {
		goto I
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dV
p:
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aG
	aH = 4680579767756390400
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = aH
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aG
	Fn1229(m, a+2320, a+112, a+96)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	aI = 4680580867268018176
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aJ
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d3
	Fn1229(m, a+2320, a+80, a+64)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d5
	Fn2612(m, a+2320, a+48, 108200, 1348424)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aK
	bv = Fn2593(m, a+32, 98440, 4)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_s(bv)
	if bv == 0 {
		goto aC
	}
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aM
	aN = 4682171860593410048
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aN
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d7
	*(*int64)(unsafe.Add(b, uint32(a))) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aM
	Fn1229(m, a+2320, a+16, a)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
aC:
	g = base.F64_add(g, float64(1))
	goto aq
y:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dj
	gF = Fn2606(m, a+1104, a+1088)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if gF != -1 {
		goto A
	}
	goto z
l:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ax
	goto m
ay:
	if f&-129 != 67 {
		goto aD
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dt
	Fn1086(m, a+2320, a+1040, a+1024)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = dv
	goto n
F:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aE
	}
	bo = 0
aF:
	n = bo
	goto az
aE:
	bo = -1
	goto aF
G:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dn
	Fn1683(m, a+2320, a+1008, a+992)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = dp
	goto n
aA:
	if i&4398046511104 != 0 {
		bq = a + 2320
		*(*int64)(unsafe.Add(b, uint32(bq)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto m
aD:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dz
	Fn1683(m, a+2320, a+1072, a+1056)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = dB
	goto n
b:
	goto ax
H:
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	bK = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if aD != 1 {
		goto aG
	}
	if aC != 1 {
		goto b
	}
	if base.F64_ne(bJ, bK) != 0 {
		goto b
	}
	goto o
aG:
	br = base.I32_wrap_i64(aC)
	bs = base.I32_wrap_i64(aD)
	if bs&-129 != 67 {
		goto aH
	}
	if br&-129 == 67 {
		goto aI
	}
aH:
	if bs != br {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bJ) == base.I32_trunc_sat_f64_u(bK) {
		goto o
	}
	goto b
aI:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dP
	gQ = Fn2594(m, a+944, a+928)
	b = m.M
	if gQ == 0 {
		goto b
	}
	goto o
I:
	bL = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	bM = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if aF != 1 {
		goto aJ
	}
	if aE != 1 {
		goto b
	}
	if base.F64_ne(bL, bM) != 0 {
		goto b
	}
	goto p
aJ:
	bt = base.I32_wrap_i64(aE)
	bu = base.I32_wrap_i64(aF)
	if bu&-129 != 67 {
		goto aK
	}
	if bt&-129 == 67 {
		goto aL
	}
aK:
	if bu != bt {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bL) != base.I32_trunc_sat_f64_u(bM) {
		goto b
	}
	goto p
aL:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dZ
	gT = Fn2594(m, a+896, a+880)
	b = m.M
	if gT == 0 {
		goto b
	}
	goto p
B:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 2
	gZ = *(*int32)(unsafe.Add(b, uint32(a)+2168))
	hQ = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if gZ|base.I32_trunc_sat_f64_u(hQ) != 0 {
		goto aM
	}
	bP = float64(0)
aN:
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = bP
	goto i
at:
	if G == 0 {
		goto i
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ea
	gY = Fn2487(m, a+864)
	b = m.M
	if gY == 0 {
		goto i
	}
	goto B
aM:
	bP = float64(1)
	goto aN
C:
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 2
	g1 = *(*int32)(unsafe.Add(b, uint32(a)+2120))
	hR = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	if g1|base.I32_trunc_sat_f64_u(hR) != 0 {
		goto aO
	}
	bS = float64(0)
aP:
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = bS
	goto j
au:
	if H == 0 {
		goto j
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ed
	g0 = Fn2487(m, a+848)
	b = m.M
	if g0 == 0 {
		goto j
	}
	goto C
aO:
	bS = float64(1)
	goto aP
D:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aO
	Fn2612(m, a+2320, a+816, 108216, 1348496)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = J
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ek
	Fn1682(m, a+2320, a+800, a+784, a+768)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	aQ = 4681826064186474496
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aR
	Fn1510(m, a+2128, a+752, -1907177079)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = em
	Fn2612(m, a+2320, a+736, 82352, 1348568)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aS
	en = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = eo
	Fn2612(m, a+2032, a+720, 83256, 1348640)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = u
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eu
	Fn1689(m, a+2096, a+704, a+688, a+672, a+656)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ew
	Fn2612(m, a+2320, a+640, 85032, 1348712)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	L = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = L
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = V
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	bV = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if L != 1 {
		goto aQ
	}
	bW = float64(1)
	if aU != 1 {
		q = bW
		goto d
	}
	if base.F64_ne(V, bV) != 0 {
		q = bW
		goto d
	}
J:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = eC
	Fn2612(m, a+2016, a+592, 85048, 1348784)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	bY = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if aW != 1 {
		goto aR
	}
	D = base.B2i32(aV != 1) | base.F64_ne(bX, bY)
q:
	q = base.F64_convert_i32_u(D)
d:
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = q
	goto k
av:
	if I == 0 {
		goto k
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = eg
	g2 = Fn2487(m, a+832)
	b = m.M
	if g2 == 0 {
		goto k
	}
	goto D
aQ:
	bw = base.I32_wrap_i64(aU)
	bx = base.I32_wrap_i64(L)
	if bx&-129 != 67 {
		goto aS
	}
	if bw&-129 == 67 {
		goto aT
	}
aS:
	if bx == bw {
		goto aU
	}
	q = float64(1)
	goto d
aT:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = eA
	ha = Fn2594(m, a+624, a+608)
	b = m.M
	if ha != 0 {
		goto J
	}
	q = float64(1)
	goto d
aU:
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(bV) {
		goto J
	}
	q = float64(1)
	goto d
aR:
	by = base.I32_wrap_i64(aV)
	bz = base.I32_wrap_i64(aW)
	if bz&-129 != 67 {
		goto aV
	}
	if by&-129 == 67 {
		eD = *(*int64)(unsafe.Add(b, uint32(a)+2024))
		*(*int64)(unsafe.Add(b, uint32(a)+584)) = eD
		eE = *(*int64)(unsafe.Add(b, uint32(a)+2016))
		*(*int64)(unsafe.Add(b, uint32(a)+576)) = eE
		eF = *(*int64)(unsafe.Add(b, uint32(a)+2112))
		*(*int64)(unsafe.Add(b, uint32(a)+560)) = eF
		eG = *(*int64)(unsafe.Add(b, uint32(a)+2120))
		*(*int64)(unsafe.Add(b, uint32(a)+568)) = eG
		hc = Fn2594(m, a+576, a+560)
		b = m.M
		D = base.B2i32(hc == 0)
		goto q
	}
aV:
	if bz != by {
		D = 1
		goto q
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(bX) != base.I32_trunc_sat_f64_u(bY))
	goto q
E:
	if f != 72 {
		goto aW
	}
	hS = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	bA = base.I32_trunc_sat_f64_u(hS)
	T = d + bA
	he = *(*int32)(unsafe.Add(b, uint32(T)))
	if he == 0 {
		goto r
	}
	hf = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if hf == 0 {
		goto r
	}
	hg = *(*int32)(unsafe.Add(b, uint32(T)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+hg)))
	if j == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(j) {
		goto aX
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = j
s:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = a2
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = eS
	if base.I32_wrap_i64(a2) != 0 {
		goto aY
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_u(bA)
	a3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a3
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = eT
	Fn1583(m, a+2320, a+464, 0)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = eV
aY:
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = eX
K:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = a4
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eY
	if base.I32_wrap_i64(a4) == 0 {
		goto ac
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = e2
	Fn1531(m, a+2320, a+448, 85032, a+432, 1348856, 1)
	b = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e8
	Fn1531(m, a+2320, a+416, 85048, a+400, 1348928, 1)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fa
	if f == 72 {
		goto aZ
	}
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fc
	Fn1690(m, a+2320, a+384)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a5
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fd
	if a5 == 1 {
		bC = a + 2064
		goto a0
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ff
	Fn1001(m, a+2320, a+368)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	bC = a + 2320
a0:
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 1
	hT = *(*float64)(unsafe.Add(b, uint32(bC)))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_add(hT, float64(-1))
	if f&-129 != 67 {
		goto a1
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fj
	Fn1086(m, a+2320, a+320, a+304)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fl
t:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = a8
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fB
	if base.I32_wrap_i64(a8) == 0 {
		goto ab
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fF
	Fn1531(m, a+2320, a+240, 85032, a+224, 1349000, 1)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fJ
	Fn1531(m, a+2320, a+208, 85048, a+192, 1349072, 1)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ba
	Fn2612(m, a+2000, a+176, 108216, 1349144)
	b = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = fP
	Fn1682(m, a+2320, a+160, a+144, a+128)
	b = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	goto c
aw:
	if N == 0 {
		goto c
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = eJ
	hd = Fn2487(m, a+544)
	b = m.M
	if hd == 0 {
		goto c
	}
	goto E
r:
	a1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = a1
	goto s
aW:
	if f&-129 != 67 {
		goto a2
	}
	aX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aX
	aY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aY
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aY
	Fn1086(m, a+2320, a+496, a+480)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = eN
	goto K
aX:
	if j&4398046511104 != 0 {
		bB = a + 2320
		*(*int64)(unsafe.Add(b, uint32(bB)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto s
a2:
	aZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = a0
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a0
	Fn1683(m, a+2320, a+528, a+512)
	b = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = eR
	goto K
a1:
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fy
	Fn1683(m, a+2320, a+352, a+336)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fA
	goto t
aZ:
	a6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = a6
	hU = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	hp = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hU))))
	b1 = base.F64_convert_i32_u(hp)
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = b1
	b2 = float64(-1)
	r = base.F64_add(b1, b2)
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = r
	if base.F64_gt(r, b2) == 0 {
		goto L
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto L
	}
	o = base.I32_trunc_sat_f64_u(r)
a3:
	if 2147483646 < uint32(o) {
		goto M
	}
	if base.F64_ne(r, base.F64_convert_i32_u(o)) != 0 {
		goto M
	}
	hV = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	bE = base.I32_trunc_sat_f64_u(hV)
	U = d + bE
	hq = *(*int32)(unsafe.Add(b, uint32(U)))
	if uint32(hq) <= uint32(o) {
		goto e
	}
	hr = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if uint32(hr) <= uint32(o) {
		goto e
	}
	hs = *(*int32)(unsafe.Add(b, uint32(U)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+hs+o<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto a4
	}
	P = 1
	W = base.F64_reinterpret_i64(k)
N:
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = P
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = W
	goto t
L:
	if base.F64_gt(r, float64(0)) != 0 {
		goto a5
	}
	bD = 0
a6:
	o = bD
	goto a3
a5:
	bD = -1
	goto a6
M:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fs
	Fn1683(m, a+2320, a+288, a+272)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fu
	goto t
e:
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_convert_i32_u(bE)
	a7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a7
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fn
	Fn1583(m, a+2320, a+256, o)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	hX = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	P = fo
	W = hX
	goto N
a4:
	if k&4398046511104 == 0 {
		goto a7
	}
	bF = a + 2320
	*(*int64)(unsafe.Add(b, uint32(bF)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(bF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	hW = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	O = fm
	b3 = hW
a8:
	if base.I32_wrap_i64(O) != 0 {
		P = O
		W = b3
		goto N
	}
	goto e
a7:
	O = int64(uint64(k)>>43) & 255
	b3 = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto a8
Z:
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bc
	*(*int64)(unsafe.Add(b, uint32(l0))) = bc
	goto aa
}
func Fn500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, S, bC, bD, B, w, bE, bF, T, bG, U, u, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, V, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, o, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, W, X, cm, Y, cn, co, cp, k, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, v, cC, cD, cE, cF int64
	var C, cG, cH, cI, cJ, cK, cL, Z, D, cM, cN, cO, cP, cQ, cR, cS int64
	var aa, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd, de, df, dg, dh, ab, ac, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, ad, ae, dw, dx, af, dy int64
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, p, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, ag int64
	var ah, d3, ai, d4, d5, d6, l, d7, d8, d9, ea, eb, ec, ed, ee, aj int64
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, ak, al, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, am, eG, eH int64
	var q, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, an, ao, e0, ap, e1, e2, e3, n, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, aq, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, ar, fv, fw, fx, fy, fz, fA, fB, fC int64
	var fD, fE, fF, fG, fH, as, at, fI, fJ, au, av, fK, fL, fM, aw, fN int64
	var fO, ax, fP, fQ, fR, ay, fS, fT, az, fU, fV, fW int64
	var fX, b, d, aA, aB, E, x, fY, fZ, f0, f1, g, f2, aC, f3, aD int32
	var f4, e, f5, aE, f6, aF, aG, f7, f8, f9, y, aH, z, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, aI, aJ, r, aK, F, gj, gk, gl, aL, gm int32
	var gn, gp, gq, gr, gs, gt, gu, gv, j, gw, aM, aN, G, gx, gy, gz int32
	var gA, gB, gC, gD, gE, gF, gG, gH, H, gI, aO, aP, gJ, aQ, aR, I int32
	var gK, gL, gM, gN, aS, aT, aU, J, gO, gP, gQ, gR, gS, aV, A, gT int32
	var aW, gU, gV, gW, gX, aX, s, gY, gZ, g0, aY, g1, g2, g3, g4, g5 int32
	var g6, g7, g8, g9, aZ, ha, hb, hc, hd, he, hf, hg, a0, hh, hi, hj int32
	var hk, a1, t, a2, K, hl, hm, hn, a3, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, a4, hx, a5, L, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, a6, a7, N, hJ, hK, hL, hM, a8, a9, ba, O, hN, bb, hO, hP int32
	var hQ, bc, bd, be, P, hR, bf, hS, hT int32
	var hU, f, bg, hV, hW, hX, hY, hZ, h0, h1, h2, bh, bi, bj, bk, h3 float64
	var bl, bm, h4, bn, bo, Q, bp, h5, bq, h6, br, bs, h7, h8, i, h9 float64
	var ia, ib, bt, ic, h, id, ie, ig, ih, ii, bu, R, bv, ij, ik, il float64
	var im, bw, bx, in, io, by, bz, ip, bA, bB float64
	_, _, _ = ga, gT, hg
	c = 0
	fX = m.G0
	b = fX - 2080
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[22]))))
	E = aA * 12
	x = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	fY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[24])))
	if uint32(fY) <= uint32(x) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23]))) = x + aB
	fZ = *(*int32)(unsafe.Add(a, _consts[25]))
	f0 = 37
	*(*uint8)(unsafe.Add(a, uint32(fZ+int32(uint32(x)>>4)))) = uint8(f0)
	g = x
X:
	f2 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f2+g))) = l1
	aC = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = f3 + g + aC
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aD)+16)) = uint8(aC)
	f4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f4+g)+4)) = 1
	e = d + g
	hU = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = hU
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto g
	}
	f5 = 0
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	if aE == f5 {
		goto g
	}
	if uint32(g) < uint32(aE) {
		goto Y
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[10]))
	aF = int32(uint32(g) >> 5)
	aG = f6 + aF&134217472 + aF&224
	bC = *(*int64)(unsafe.Add(a, uint32(aG)))
	bD = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if bC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(bD^-1) == 0 {
		goto g
	}
Y:
	f7 = *(*int32)(unsafe.Add(a, _consts[11]))
	f8 = 1
	*(*uint8)(unsafe.Add(a, uint32(f7+int32(uint32(g)>>9)))) = uint8(f8)
g:
	B = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = w
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bF
	f9 = 0
	y = *(*int32)(unsafe.Add(a, _consts[28]))
	aH = f9
	f = float64(0)
Z:
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2024)))
	if T == 7 {
		goto aa
	}
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	u = bG
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = f
	z = base.I32_wrap_i64(u)
	ga = base.B2i32(z != 72)
	if z != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	hV = *(*float64)(unsafe.Add(a, uint32(l4)))
	gb = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(hV))))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(gb)
ad:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if bJ != 1 {
		goto w
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if bK != 1 {
		goto w
	}
	hW = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	hX = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_lt(hW, hX) != 0 {
		goto x
	}
	v = u
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = f
	j = base.I32_wrap_i64(v)
	if j != 72 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	h1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	gw = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(h1))))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(gw)
af:
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if ac != 1 {
		goto ag
	}
	if ab != 1 {
		goto c
	}
	if base.F64_ne(bn, bo) != 0 {
		goto c
	}
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dn
	aR = d + aQ
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	Q = *(*float64)(unsafe.Add(a, uint32(aR)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = base.I64_extend_i32_u(I) & 255
	if 1 < uint32((I+-1)&255) {
		goto ah
	}
	bp = float64(0)
	if base.F64_gt(Q, bp)|base.F64_lt(Q, bp) == 1 {
		goto z
	}
e:
	ae = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ae
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(d+aS)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aT)
	aU = d + aT
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2048)))
	h6 = *(*float64)(unsafe.Add(a, uint32(aU)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = base.I64_extend_i32_u(J) & 255
	if 1 < uint32((J+-1)&255) {
		goto ai
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto A
	}
b:
	m.G0 = b + 2080
	return
W:
	f1 = Fn2503(m, aB, 37)
	a = m.M
	g = f1
	goto X
ae:
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = df
	Fn1690(m, b+2064, b+1104)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dh
	goto af
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(aM)
	aN = d + aM
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	h2 = *(*float64)(unsafe.Add(a, uint32(aN)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = base.I64_extend_i32_u(G) & 255
	if 1 < uint32((G+-1)&255) {
		goto aj
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto C
	}
h:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = C
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cG
	if 1 < uint64(C+-1) {
		goto ak
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto D
	}
i:
	D = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = D
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cM
	if 1 < uint64(D+-1) {
		goto al
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto E
	}
j:
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = f
	gD = *(*int32)(unsafe.Add(a, uint32(e)))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cV
	Fn499(m, b+2064, gD, b+1184, b+1168, b+1152)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cZ
	gF = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	switch gF {
	case 0:
		goto am
	default:
	case 7:
		goto an
	}
ao:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c5
	Fn1531(m, b+2064, b+1136, 87808, b+1120, 1130048, 1)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c7
	H = b + 1968
ap:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dd
	aH = 1
	f = base.F64_add(f, float64(1))
	goto Z
aa:
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		v = U
		goto d
	}
	u = U
	goto ab
ac:
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bI
	Fn1690(m, b+1968, b+1616)
	a = m.M
	gc = m.ExcPending
	if gc == 0 {
		goto ad
	}
a:
	return
x:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bQ
	Fn2612(m, b+1984, b+1568, 30856, 1124720)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = V
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if bR != V {
		goto aq
	}
	hY = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.F64_gt(hY, f) != 0 {
		goto F
	}
ar:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bZ
	Fn2612(m, b+1952, b+1520, 87808, 1124792)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b1
	aI = base.B2i32(T != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bg) != 0)
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = f
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = b3
	if z != 72 {
		goto at
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto G
	}
	r = base.I32_trunc_sat_f64_u(f)
au:
	if 2147483646 < uint32(r) {
		goto H
	}
	if base.F64_ne(f, base.F64_convert_i32_u(r)) != 0 {
		goto H
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	aK = base.I32_trunc_sat_f64_u(hZ)
	F = d + aK
	gj = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(gj) <= uint32(r) {
		goto k
	}
	gk = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(gk) <= uint32(r) {
		goto k
	}
	gl = *(*int32)(unsafe.Add(a, uint32(F)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+gl+r<<3)))
	if o == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(o) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = o
l:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = X
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cm
	if base.I32_wrap_i64(X) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(aK)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Y
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cn
	Fn1583(m, b+1920, b+1408, r)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
aw:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cp
m:
	if aH&1 != 0 {
		goto ax
	}
	gr = Fn2579(m, y+360, g)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(gr)
ax:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	gt = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = k
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cz
	Fn28(m, b+1936, b+1392, gt, b+1376, b+1360, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if gv != 7 {
		goto B
	}
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(h0) != 0 {
		goto B
	}
	if aI != 0 {
		v = u
		goto d
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cB
	v = u
	goto d
w:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bO
	gd = Fn2606(m, b+1600, b+1584)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd != -1 {
		v = u
		goto d
	}
	goto x
F:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 0
	aI = 0
	goto as
aq:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bV
	gg = Fn2606(m, b+1552, b+1536)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if gg != 1 {
		goto ar
	}
	goto F
k:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = W
	goto l
at:
	if z&-129 != 67 {
		goto ay
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cd
	Fn1086(m, b+2064, b+1472, b+1456)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cf
	goto m
G:
	if base.F64_gt(f, float64(0)) != 0 {
		goto az
	}
	aJ = 0
aA:
	r = aJ
	goto au
az:
	aJ = -1
	goto aA
H:
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b7
	Fn1683(m, b+2064, b+1440, b+1424)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b9
	goto m
av:
	if o&4398046511104 != 0 {
		aL = b + 2064
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto l
ay:
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cj
	Fn1683(m, b+2064, b+1504, b+1488)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cl
	goto m
C:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cF
	goto h
aj:
	if G&255 == 0 {
		goto h
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cD
	gx = Fn2487(m, b+1280)
	a = m.M
	if gx == 0 {
		goto h
	}
	goto C
D:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cK
	Fn2612(m, b+2064, b+1248, 87824, 1129544)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cL
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(Z) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(h3) == 0))
	goto i
ak:
	if C == 0 {
		goto i
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cI
	gy = Fn2487(m, b+1264)
	a = m.M
	if gy == 0 {
		goto i
	}
	goto D
E:
	gB = *(*int32)(unsafe.Add(a, uint32(e)))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cS
	Fn497(m, b+2064, gB, b+1216, b+1200)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto j
al:
	if D == 0 {
		goto j
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cO
	gA = Fn2487(m, b+1232)
	a = m.M
	if gA == 0 {
		goto j
	}
	goto E
am:
	Fn2501(m, 42, 67560)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(h4) != 0 {
		goto ao
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c1
	H = b + 1936
	goto ap
c:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if gS != 7 {
		goto I
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(h7) != 0 {
		goto I
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aV = base.I32_trunc_sat_f64_u(h8)
	A = d + aV
	gT = base.B2i32(j != 72)
	i = f
	aW = 0
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = i
	if j != 72 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	gU = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(gU)
aD:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if dF != 1 {
		goto J
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if dG != 1 {
		goto J
	}
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	ia = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_lt(h9, ia) != 0 {
		goto K
	}
aE:
	ay = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ay
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(d+bc)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(bd)
	be = d + bd
	P = int32(*(*uint8)(unsafe.Add(a, uint32(be)+2048)))
	ip = *(*float64)(unsafe.Add(a, uint32(be)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = base.I64_extend_i32_u(P) & 255
	if 1 < uint32((P+-1)&255) {
		goto aF
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto n
	}
	goto b
ag:
	aO = base.I32_wrap_i64(ab)
	aP = base.I32_wrap_i64(ac)
	if aP&-129 != 67 {
		goto aG
	}
	if aO&-129 == 67 {
		goto aH
	}
aG:
	if aP != aO {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bn) == base.I32_trunc_sat_f64_u(bo) {
		goto y
	}
	goto c
aH:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dl
	gJ = Fn2594(m, b+1088, b+1072)
	a = m.M
	if gJ == 0 {
		goto c
	}
	goto y
z:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if gL != 7 {
		goto o
	}
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	if base.I32_trunc_sat_f64_u(h5) == 0 {
		goto e
	}
o:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dt
	Fn497(m, b+2064, aQ, b+1040, b+1024)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dv
	Fn2612(m, b+2064, b+1008, 87808, 1113056)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ad
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = bq
	if base.I32_wrap_i64(ad) != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(bq) != 0 {
		goto o
	}
	goto e
ah:
	if I&255 == 0 {
		goto e
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dp
	gK = Fn2487(m, b+1056)
	a = m.M
	if gK == 0 {
		goto e
	}
	goto z
A:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = f
	gP = *(*int32)(unsafe.Add(a, uint32(e)))
	gQ = *(*int32)(unsafe.Add(a, uint32(d+gP)))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dy
	Fn494(m, b+1888, gQ, b+976, b+960)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
ai:
	if J&255 == 0 {
		goto b
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dx
	gO = Fn2487(m, b+992)
	a = m.M
	if gO == 0 {
		goto b
	}
	goto A
I:
	es = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = et
	Fn498(m, b+2064, b+944)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ev
	hg = base.B2i32(j != 72)
	a0 = 0
	h = f
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = h
	if j != 72 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	id = *(*float64)(unsafe.Add(a, uint32(l4)))
	hh = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(id))))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(hh)
aK:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if eA != 1 {
		goto L
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if eB != 1 {
		goto L
	}
	ie = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	ig = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_lt(ie, ig) != 0 {
		goto M
	}
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(a6)
	a7 = d + a6
	N = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+16)))
	im = *(*float64)(unsafe.Add(a, uint32(a7)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = base.I64_extend_i32_u(N) & 255
	if 1 < uint32((N+-1)&255) {
		goto aM
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto N
	}
p:
	aw = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aw
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(d+a8)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(a9)
	ba = d + a9
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+2048)))
	io = *(*float64)(unsafe.Add(a, uint32(ba)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = base.I64_extend_i32_u(O) & 255
	if 1 < uint32((O+-1)&255) {
		goto aN
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto O
	}
	goto b
aC:
	dB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dC
	Fn1690(m, b+2064, b+368)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dE
	goto aD
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = i
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dM
	if j != 72 {
		goto aO
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto P
	}
	s = base.I32_trunc_sat_f64_u(i)
aP:
	if 2147483646 < uint32(s) {
		goto Q
	}
	if base.F64_ne(i, base.F64_convert_i32_u(s)) != 0 {
		goto Q
	}
	gY = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(gY) <= uint32(s) {
		goto q
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(gZ) <= uint32(s) {
		goto q
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+g0+s<<3)))
	if p == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(p) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = p
r:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ah
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d3
	if base.I32_wrap_i64(ah) != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(aV)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d4
	Fn1583(m, b+1872, b+176, s)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
aR:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d6
s:
	if aW&1 != 0 {
		goto aS
	}
	g5 = Fn2579(m, y+359, g)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(g5)
aS:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = l
	g7 = *(*int32)(unsafe.Add(a, uint32(e)))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ee
	Fn27(m, b+2016, b+160, g7, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if g9 == 7 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 4607182418800017408
aU:
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = i
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eh
	Fn499(m, b+2064, ha, b+64, b+48, b+32)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(l3))) = el
	hc = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	switch hc {
	case 0:
		goto aV
	default:
	case 7:
		goto aW
	}
aX:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b))) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = er
	Fn1531(m, b+2064, b+16, 87808, b, 1131128, 1)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
aY:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ak
aZ:
	i = base.F64_add(i, float64(1))
	aW = 1
	goto aB
J:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dK
	gW = Fn2606(m, b+352, b+336)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if gW != -1 {
		goto aE
	}
	goto K
q:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ag
	goto r
aO:
	if j&-129 != 67 {
		goto a0
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dU
	Fn1086(m, b+2064, b+240, b+224)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dW
	goto s
P:
	if base.F64_gt(i, float64(0)) != 0 {
		goto a1
	}
	aX = 0
a2:
	s = aX
	goto aP
a1:
	aX = -1
	goto a2
Q:
	dN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dQ
	Fn1683(m, b+1888, b+208, b+192)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	goto s
aQ:
	if p&4398046511104 != 0 {
		aY = b + 2064
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto r
a0:
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d0
	Fn1683(m, b+2064, b+272, b+256)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d2
	goto s
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 2
	ib = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	aZ = base.I32_trunc_sat_f64_u(ib)
	if aZ != 0 {
		goto a3
	}
	bt = float64(0)
a4:
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = bt
	if aZ == 0 {
		goto aZ
	}
	goto aU
a3:
	bt = float64(1)
	goto a4
aV:
	Fn2501(m, 42, 67560)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	ic = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(ic) != 0 {
		goto aX
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l0))) = en
	goto aY
aJ:
	ew = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ex
	Fn1690(m, b+2064, b+928)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ez
	goto aK
M:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = h
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eH
	if j != 72 {
		goto a5
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto R
	}
	t = base.I32_trunc_sat_f64_u(h)
a6:
	if 2147483646 < uint32(t) {
		goto S
	}
	if base.F64_ne(h, base.F64_convert_i32_u(t)) != 0 {
		goto S
	}
	ih = *(*float64)(unsafe.Add(a, uint32(l4)))
	a2 = base.I32_trunc_sat_f64_u(ih)
	K = d + a2
	hl = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(hl) <= uint32(t) {
		goto t
	}
	hm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(hm) <= uint32(t) {
		goto t
	}
	hn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+hn+t<<3)))
	if q == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(q) {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = q
u:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ao
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e0
	if base.I32_wrap_i64(ao) != 0 {
		goto a8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(a2)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e1
	Fn1583(m, b+1856, b+688, t)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
a8:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e3
v:
	if a0&1 != 0 {
		goto a9
	}
	hs = Fn2579(m, y+361, g)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(hs)
a9:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = n
	hu = *(*int32)(unsafe.Add(a, uint32(e)))
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ff
	Fn29(m, b+2000, b+672, hu, b+656, b+640, b+624, b+608, b+592, b+576, b+560)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if hw == 7 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 4607182418800017408
bb:
	hx = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = d + hx
	L = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+16)))
	R = *(*float64)(unsafe.Add(a, uint32(a5)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = base.I64_extend_i32_u(L) & 255
	if 1 < uint32((L+-1)&255) {
		goto bc
	}
	bv = float64(0)
	if base.F64_gt(R, bv)|base.F64_lt(R, bv) == 1 {
		goto T
	}
f:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = h
	hE = *(*int32)(unsafe.Add(a, uint32(e)))
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fx
	Fn499(m, b+2064, hE, b+448, b+432, b+416)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fB
	hG = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	switch hG {
	case 0:
		goto bd
	default:
	case 7:
		goto be
	}
bf:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fH
	Fn1531(m, b+2064, b+400, 87808, b+384, 1132208, 1)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
bg:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = as
bh:
	a0 = 1
	h = base.F64_add(h, float64(1))
	goto aI
L:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eF
	hj = Fn2606(m, b+912, b+896)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	if hj != -1 {
		goto aL
	}
	goto M
t:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = an
	goto u
a5:
	if j&-129 != 67 {
		goto bi
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eR
	Fn1086(m, b+2064, b+752, b+736)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eT
	goto v
R:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bj
	}
	a1 = 0
bk:
	t = a1
	goto a6
bj:
	a1 = -1
	goto bk
S:
	eI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eL
	Fn1683(m, b+2064, b+720, b+704)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eN
	goto v
a7:
	if q&4398046511104 != 0 {
		a3 = b + 2064
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto u
bi:
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eX
	Fn1683(m, b+2064, b+784, b+768)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eZ
	goto v
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	ii = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	a4 = base.I32_trunc_sat_f64_u(ii)
	if a4 != 0 {
		goto bl
	}
	bu = float64(0)
bm:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bu
	if a4 == 0 {
		goto bh
	}
	goto bb
bl:
	bu = float64(1)
	goto bm
T:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fj
	Fn2612(m, b+1808, b+528, 87824, 1131992)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aq
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fk
	if base.I32_wrap_i64(aq) != 7 {
		goto bn
	}
	ij = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(ij) == 0 {
		goto f
	}
bn:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fm
	Fn2612(m, b+2064, b+512, 68296, 1132064)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if hB != 7 {
		goto U
	}
	ik = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.I32_trunc_sat_f64_u(ik) != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = h
bo:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fu
	Fn1701(m, b+2064, b+480, b+464)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto f
bc:
	if L&255 == 0 {
		goto f
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fh
	hy = Fn2487(m, b+544)
	a = m.M
	if hy == 0 {
		goto f
	}
	goto T
U:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fo
	Fn2612(m, b+1776, b+496, 68296, 1132136)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fq
	goto bo
bd:
	Fn2501(m, 42, 67560)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	il = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(il) != 0 {
		goto bf
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	goto bg
V:
	Fn2501(m, 42, 68376)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if au == 0 {
		goto V
	}
	if au != 7 {
		goto bp
	}
	in = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(in) == 0 {
		goto V
	}
bp:
	hK = Fn2579(m, y+363, g)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(hK)
	av = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = av
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fM
	Fn1700(m, b+2064, b+864, b+848)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto p
aM:
	if N&255 == 0 {
		goto p
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fJ
	hJ = Fn2487(m, b+880)
	a = m.M
	if hJ == 0 {
		goto p
	}
	goto N
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = h
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ax
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(bb)
	hO = *(*int32)(unsafe.Add(a, uint32(d+bb)))
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ax
	Fn494(m, b+2064, hO, b+816, b+800)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto b
aN:
	if O&255 == 0 {
		goto b
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fO
	hN = Fn2487(m, b+832)
	a = m.M
	if hN == 0 {
		goto b
	}
	goto O
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = i
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = az
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(bf)
	hS = *(*int32)(unsafe.Add(a, uint32(d+bf)))
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	Fn494(m, b+2064, hS, b+304, b+288)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	goto b
aF:
	if P&255 == 0 {
		goto b
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fT
	hR = Fn2487(m, b+320)
	a = m.M
	if hR == 0 {
		goto b
	}
	goto n
	goto n
}
func Fn637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, cA, cB, an, cC, ao, cD, cE, cF, cG, cH, cI, cJ, N, cK, cL int64
	var ap, cM, cN, cO, cP, cQ, O, P, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, aq, c1, c2, c3, c4, ar, as, at, c5, c6, c7, c8, au, av int64
	var c9, da, i, aw, db, dc, dd, ax, de, ay, df, dg, az, dh, di, dj int64
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, Q, dv, aA, dw, dx int64
	var dy, aB, aC, dz, dA, aD, dB, dC, aE, dD, dE, aF, aG, aH, aI, aJ int64
	var aK, aL, dF, dG, dH, dI, dJ, dK, dL, aM, aN, aO, aP, aQ, aR, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, aS, aT, aU, dZ int64
	var d0, d1, d2, d3, d4, d5, aV, aW, d6, d7, aX, aY, aZ, d8, d9, a0 int64
	var ea, eb, a1, a2, a3, a4, ec, ed, ee, y, a5, a6, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, a7, a8, ep, eq, er, z, a9, ba, es, et int64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, bb int64
	var bc, bd, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, eY, be, eZ, bf, e0, e1, e2, e3, e4, e5, e6, e7, e8, bg, e9 int64
	var fa, bh, fb, fc, bi, bj, bk, bl, bm, bn, bo, fd, R, bp, bq, br int64
	var bs, fe, S, bt, bu, bv, bw, ff, T, bx, by, bz, bA, fg, U, fh int64
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, bB, bC, bD, ft, V int64
	var bE, bF, bG, bH, fu, W, bI, bJ, bK, bL, fv, X, bM, bN, bO, bP int64
	var fw, Y, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, bQ, bR, bS, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int64
	var ge, gf, gg int64
	var gh, b, g, c, Z, gi, gj, aa, gk, ab, gl, gm, gn, gp, gq, gr int32
	var gs, gt, gu, gv, gw, gx, gy, bT, gz, bU, bV, gA, gB, gC, gD, gE int32
	var A, gF, B, bW, gG, gH, gI, gJ, gK, gL, gM, gN, bX, bY, gO, bZ int32
	var b0, ac, C, gP, gQ, gR, gS, D, gT, gU, E, b1, b2, b3, f, gV int32
	var gW, gX, b4, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, n int32
	var ha, F, b5, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, o, hp, l, b6, hq, b7, hr, hs, ht, b8, hu, b9, ca, ad, G int32
	var hv, hw, hx, hy, H, hz, hA, I, cb, cc, cd, h, ce, hB, cf, hC int32
	var hD, hE, hF, hG, hH, hI, cg, hJ, hK, hL, hM, hN, hO, ch, hP, hQ int32
	var hR, hS, hT, hU, hV, j, hW, J, ci, hX, hY, hZ, h0, h1, h2, h3 int32
	var h4, cj, ck, ae, K, h5, h6, h7, h8, k, cl, h9, L, ia, ib, cm int32
	var ic, af, ag, ah int32
	var e, ai, cn, id, ie, ig, aj, ak, al, co, ih, am, ii, cp, ij, cq float64
	var cr, ik, p, cs, ct, il, im, in, cu, cv, io, ip, iq, ir, is, cw float64
	var cx, it, iu, iv, iw, ix, iy, iz, cy, cz, q, r, s, t, u, v float64
	var w, x, iA, iB float64
	d = 0
	gh = m.G0
	b = gh - 2448
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	ai = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(Z) & 255
	if 1 < uint32((Z+-1)&255) {
		goto H
	}
	cn = float64(0)
	if base.F64_gt(ai, cn)|base.F64_lt(ai, cn) == 1 {
		goto m
	}
b:
	Fn631(m, b+2400, l1)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = di
	gK = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if gK == 0 {
		goto I
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dm
	Fn1531(m, b+2384, b+1312, 88784, b+1296, 1266272, 1)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if gM == 0 {
		goto J
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dq
	Fn1531(m, b+2368, b+1280, 87936, b+1264, 1266344, 1)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3088)))
	ct = *(*float64)(unsafe.Add(a, uint32(c)+3080))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = ct
	dr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(bX) & 255
	bY = b + 2432
	gO = 5
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[22]))))
	ac = bZ * 12
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[23])))
	gP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[24])))
	if uint32(gP) <= uint32(C) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[23]))) = C + b0
	gQ = *(*int32)(unsafe.Add(a, _consts[25]))
	gR = 7
	*(*uint8)(unsafe.Add(a, uint32(gQ+int32(uint32(C)>>4)))) = uint8(gR)
	D = C
L:
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bY))) = base.F64_convert_i32_u(D)
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[0]))
	E = gU + D
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(gO)
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(gT)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 65536
	b1 = D + 16
	b2 = 2147483647
	if uint32(b1) < uint32(b2) {
		goto M
	}
	b3 = b2
N:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b3
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = du
	il = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	f = g + base.I32_trunc_sat_f64_u(il)
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = Q
	gV = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(gV)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = Q
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ct
	gW = 1793
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(gW)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bX)
	im = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = im
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(dv)
	gX = 5
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(gX)
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	if b4 != 0 {
		goto O
	}
	gY = Fn2581(m, 100192)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(gY)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aA
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dy
	Fn1456(m, b+2432, b+1248, 1064312, b+1232)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
P:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aC
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aB
	Fn1531(m, b+2416, b+1216, 88816, b+1200, 1266416, 1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3104)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aD
	in = *(*float64)(unsafe.Add(a, uint32(c)+3096))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = in
	if aD != 6 {
		goto Q
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dC
	Fn1507(m, b+2064, b+1088)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(aE+-1) {
		goto R
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = e
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dU
	ir = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = ir
	g9 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	n = Fn2481(m, g9, 72)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	F = g + n
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n + 16
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = b5
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dW
	Fn2575(m, n, b5, b+960)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dY
	Fn2575(m, n, 1, b+944)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 2
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(n)
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aT
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aU
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aS
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d1
	Fn1138(m, b+2432, b+928, b+912, b+896)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d3
S:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d5
T:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aW
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	Fn1531(m, b+2432, b+880, 89152, b+864, 1064384, 1)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aX
	aY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aY
	Fn636(m, b+2336, l1, b+848)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3120)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aZ
	is = *(*float64)(unsafe.Add(a, uint32(c)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = is
	if aZ != 6 {
		goto U
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d9
	Fn1507(m, b+1968, b+704)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(a0+-1) {
		goto V
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) == 1 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = e
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = eC
	iv = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = iv
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eE
	Fn2612(m, b+2256, b+544, 88816, 1266704)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	o = Fn2481(m, ho, 72)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	l = g + o
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o + 16
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eG
	Fn2575(m, o, b6, b+528)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	b7 = 2
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = -2234207627640832
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eI
	Fn2575(m, o, b7, b+512)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(o)
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bc
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bd
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bb
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eL
	Fn1138(m, b+2432, b+496, b+480, b+464)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eN
W:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eP
X:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = eR
	Fn631(m, b+2336, l1)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eV
	b8 = b + 2432
	hu = 4
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[22]))))
	ad = b9 * 12
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[23])))
	hv = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[24])))
	if uint32(hv) <= uint32(G) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[23]))) = G + ca
	hw = *(*int32)(unsafe.Add(a, _consts[25]))
	hx = 7
	*(*uint8)(unsafe.Add(a, uint32(hw+int32(uint32(G)>>4)))) = uint8(hx)
	H = G
Z:
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b8))) = base.F64_convert_i32_u(H)
	hz = 0
	hA = *(*int32)(unsafe.Add(a, _consts[0]))
	I = hA + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(hu)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(hz)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	cb = H + 16
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto aa
	}
	cd = cc
ab:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cd
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eX
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	h = g + base.I32_trunc_sat_f64_u(iw)
	ix = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ix
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	be = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = be
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(eY)
	ce = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(ce)
	iy = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = iy
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(eZ)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = be
	hB = 4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(hB)
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	if cf != 0 {
		goto ac
	}
	hC = Fn2581(m, 100320)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(hC)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e2
	Fn1456(m, b+2432, b+448, 1064528, b+432)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
ad:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = e4
	hF = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if hF == 0 {
		goto ae
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e8
	Fn1531(m, b+2432, b+416, 88816, b+400, 1266776, 1)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bg
	iz = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = iz
	if bg != 6 {
		goto af
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fa
	Fn1507(m, b+1840, b+320)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(bh+-1) {
		goto ag
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = e
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fF
	iA = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = iA
	hV = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	j = Fn2481(m, hV, 72)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	J = g + j
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j + 16
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fH
	Fn2575(m, j, ci, b+224)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fJ
	Fn2575(m, j, 1, b+208)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fL
	Fn2575(m, j, 2, b+192)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fN
	Fn2575(m, j, 3, b+176)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 4
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+1752)) = base.F64_convert_i32_u(j)
	bR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bR
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bS
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fQ
	Fn1138(m, b+2432, b+160, b+144, b+128)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fS
ah:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fU
ai:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fY
	Fn1531(m, b+2432, b+112, 89152, b+96, 1065032, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f2
	Fn1531(m, b+2432, b+80, 87936, b+64, 1269584, 1)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f4
	h4 = 3
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[22]))))
	ae = cj * 12
	K = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[23])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[24])))
	if uint32(h5) <= uint32(K) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[23]))) = K + ck
	h6 = *(*int32)(unsafe.Add(a, _consts[25]))
	h7 = 72
	*(*uint8)(unsafe.Add(a, uint32(h6+int32(uint32(K)>>4)))) = uint8(h7)
	k = K
ak:
	cl = 0
	h9 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = h9 + k
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = h4
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = cl
	f5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f6
	Fn2575(m, k, 0, b+48)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f8
	Fn2575(m, k, 1, b+32)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	cm = g + k
	*(*int64)(unsafe.Add(a, uint32(cm)+32)) = -2234207627640832
	*(*int32)(unsafe.Add(a, uint32(cm))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 72
	ic = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ic == 0 {
		goto al
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gc
	af = b + 16
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ag < 6 {
		goto t
	}
	if ag&2147483519 == 67 {
		goto t
	}
	iB = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.B2i32(ag != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iB) != 0) != 0 {
		ah = af
		goto am
	}
t:
	ah = b
am:
	gd = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ge
an:
	m.G0 = b + 2448
	return
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	id = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = an
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cC
	Fn2612(m, b+2352, b+1664, 100160, 1265552)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ao
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cD
	if base.I32_wrap_i64(ao) != 7 {
		goto ao
	}
	ie = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.I32_trunc_sat_f64_u(ie) == 0 {
		goto b
	}
ao:
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	ig = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = ig
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	aj = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(aa) & 255
	if 1 < uint32((aa+-1)&255) {
		goto ap
	}
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto u
	}
	p = ak
v:
	ax = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = p
	de = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = de
	cs = float64(0)
	if base.F64_gt(p, cs)|base.F64_lt(p, cs) != 1 {
		goto b
	}
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ay
	df = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dg
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ay
	Fn1683(m, l5, b+1344, b+1328)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto b
H:
	if Z&255 == 0 {
		goto b
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cB
	gi = Fn2487(m, b+1680)
	a = m.M
	if gi == 0 {
		goto b
	}
	goto m
a:
	return
d:
	p = float64(0)
	goto v
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = e
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2064)))
	al = *(*float64)(unsafe.Add(a, uint32(c)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(ab) & 255
	if 1 < uint32((ab+-1)&255) {
		goto aq
	}
	co = float64(0)
	if base.F64_gt(al, co)|base.F64_lt(al, co) == 1 {
		goto w
	}
c:
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	A = Fn2481(m, gE, 72)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	B = g + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = da
	Fn2575(m, A, bW, b+1424)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(A)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = i
	db = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aw
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dd
	Fn682(m, b+2432, l1, b+1408, b+1392, b+1376, b+1360)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto d
ap:
	if aa&255 == 0 {
		goto d
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cG
	gk = Fn2487(m, b+1648)
	a = m.M
	if gk == 0 {
		goto d
	}
	goto u
w:
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2064)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	ih = *(*float64)(unsafe.Add(a, uint32(c)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = ih
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2032)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = N
	am = *(*float64)(unsafe.Add(a, uint32(c)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = am
x:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cL
	Fn2612(m, b+2432, b+1616, 72672, 1265624)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ap
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cM
	if ap != 1 {
		goto ar
	}
	ii = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.F64_eq(ii, float64(8)) != 0 {
		goto as
	}
ar:
	if 1 < uint64(N+-1) {
		goto at
	}
	cp = float64(0)
	if base.F64_gt(am, cp)|base.F64_lt(am, cp) != 1 {
		goto e
	}
au:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cY
	Fn2612(m, b+2288, b+1536, 97008, 1265912)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c0
	Fn638(m, b+2320, b+1520)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if gu != 7 {
		goto x
	}
	ij = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.I32_trunc_sat_f64_u(ij) != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
y:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(aq+-1) {
		goto av
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) != 1 {
		goto c
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = e
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c4
	Fn2612(m, b+2432, b+1488, 97008, 1266056)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ar
	Fn638(m, b+2272, b+1472)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	ik = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = ik
	at = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(at)
	if uint32(base.I32_wrap_i64(at)) < 3 {
		goto f
	}
	gy = 0
	bT = *(*int32)(unsafe.Add(a, _consts[9]))
	if bT == gy {
		goto f
	}
	if uint32(l1) < uint32(bT) {
		goto ax
	}
	gz = *(*int32)(unsafe.Add(a, _consts[10]))
	bU = int32(uint32(l1) >> 5)
	bV = gz + bU&134217472 + bU&224
	c5 = *(*int64)(unsafe.Add(a, uint32(bV)))
	c6 = *(*int64)(unsafe.Add(a, uint32(bV)+16))
	if c5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(c6^-1) == 0 {
		goto f
	}
ax:
	gA = *(*int32)(unsafe.Add(a, _consts[11]))
	gB = 1
	*(*uint8)(unsafe.Add(a, uint32(gA+int32(uint32(l1)>>9)))) = uint8(gB)
f:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c8
	Fn2612(m, b+2432, b+1456, 73896, 1266128)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = au
	gD = Fn2593(m, b+1440, 100176, 2)
	a = m.M
	p = base.F64_convert_i32_s(gD)
	goto v
aq:
	if ab&255 == 0 {
		goto c
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cI
	gl = Fn2487(m, b+1632)
	a = m.M
	if gl == 0 {
		goto c
	}
	goto w
as:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cQ
	Fn2612(m, b+2432, b+1600, 73896, 1265984)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = O
	gq = Fn2593(m, b+1584, 100176, 2)
	a = m.M
	if gq != 0 {
		goto ay
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cS
	gr = Fn2593(m, b+1568, 100184, 1)
	a = m.M
	if gr == 0 {
		goto az
	}
ay:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cU
aA:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cW
	goto y
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	goto y
at:
	if N == 0 {
		goto e
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cO
	gn = Fn2487(m, b+1552)
	a = m.M
	if gn != 0 {
		goto au
	}
	goto e
az:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 0
	goto aA
av:
	if aq == 0 {
		goto c
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c2
	gv = Fn2487(m, b+1504)
	a = m.M
	if gv == 0 {
		goto c
	}
	goto aw
J:
	Fn2501(m, 42, 67560)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2501(m, 42, 67560)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gS = Fn2503(m, b0, 7)
	a = m.M
	D = gS
	goto L
M:
	b3 = b1
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(b4)
	goto P
Q:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aM
	Fn2612(m, b+2432, b+1184, 69336, 1475864)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = ip
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	iq = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aO
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aQ
	aR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aR
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aR
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dR
	Fn2439(m, b+2432, b+1168, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dT
	goto T
n:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aF
	Fn2612(m, b+2272, b+1056, 69336, 1266488)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aI
	io = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = io
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aK
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aL
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dJ
	Fn2439(m, b+2432, b+1040, b+1024, b+1008, b+992, b+976)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dL
	goto S
R:
	if aE == 0 {
		goto o
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dE
	g2 = Fn2487(m, b+1072)
	a = m.M
	if g2 == 0 {
		goto o
	}
	goto n
U:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a7
	Fn2612(m, b+2192, b+832, 69336, 1475936)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ep
	iu = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = iu
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = er
	Fn2612(m, b+2160, b+816, 88816, 1476008)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = z
	a9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = z
	ba = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a9
	es = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = z
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ez
	Fn2440(m, b+2432, b+800, b+784, b+768, b+752, b+736, b+720)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eB
	goto X
p:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a1
	Fn2612(m, b+2432, b+672, 69336, 1266560)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a3
	it = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ec
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = it
	Fn2612(m, b+2224, b+656, 88816, 1266632)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = y
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = y
	a6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a5
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	el = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = em
	Fn2440(m, b+2432, b+640, b+624, b+608, b+592, b+576, b+560)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eo
	goto W
V:
	if a0 == 0 {
		goto q
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eb
	hg = Fn2487(m, b+688)
	a = m.M
	if hg == 0 {
		goto q
	}
	goto p
Y:
	hy = Fn2503(m, ca, 7)
	a = m.M
	H = hy
	goto Z
aa:
	cd = cb
	goto ab
ac:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(cf)
	goto ad
ae:
	Fn2501(m, 42, 67560)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fq
	Fn2612(m, b+2432, b+384, 69336, 1476224)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fs
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bB
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = -2190227162529792
	u = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	switch ch + -1 {
	case 0:
		goto aB
	default:
	case 3:
		goto aC
	}
aD:
	V = base.I64_extend_i32_u(ch)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = V
	v = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	bF = bE + -1
	if 3 < uint64(bF) {
		goto g
	}
	switch base.I32_wrap_i64(bF) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aE
	}
	bG = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(bG) {
		goto aF
	}
	bH = bG
aG:
	W = bH
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = W
	w = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	bJ = bI + -1
	if 3 < uint64(bJ) {
		goto h
	}
	switch base.I32_wrap_i64(bJ) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aH
	}
	bK = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(bK) {
		goto aI
	}
	bL = bK
aJ:
	X = bL
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = X
	x = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	bN = bM + -1
	if 3 < uint64(bN) {
		goto i
	}
	switch base.I32_wrap_i64(bN) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aK
	}
	bO = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(bO) {
		goto aL
	}
	bP = bO
aM:
	Y = bP
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = Y
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fC
	Fn1718(m, b+2432, b+368, b+352, b+336, 5, b+1696)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fE
	goto ai
r:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	Fn2612(m, b+2432, b+288, 69336, 1269512)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bk
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bm
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = -2190227162529792
	q = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	switch cg + -1 {
	case 0:
		goto aN
	default:
	case 3:
		goto aO
	}
aP:
	R = base.I64_extend_i32_u(cg)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = R
	r = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	bq = bp + -1
	if 3 < uint64(bq) {
		goto j
	}
	switch base.I32_wrap_i64(bq) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aQ
	}
	br = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(br) {
		goto aR
	}
	bs = br
aS:
	S = bs
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = S
	s = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	bu = bt + -1
	if 3 < uint64(bu) {
		goto k
	}
	switch base.I32_wrap_i64(bu) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aT
	}
	bv = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(bv) {
		goto aU
	}
	bw = bv
aV:
	T = bw
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = T
	t = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	by = bx + -1
	if 3 < uint64(by) {
		goto l
	}
	switch base.I32_wrap_i64(by) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aW
	}
	bz = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(bz) {
		goto aX
	}
	bA = bz
aY:
	U = bA
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = U
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fm
	Fn1718(m, b+2432, b+272, b+256, b+240, 5, b+1784)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fo
	goto ah
ag:
	if bh == 0 {
		goto s
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fc
	hH = Fn2487(m, b+304)
	a = m.M
	if hH == 0 {
		goto s
	}
	goto r
aO:
	if base.F64_ge(q, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto aP
	}
aZ:
	fd = Fn2603(m, q)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	R = fd
	goto D
aN:
	bn = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(bn) {
		goto a0
	}
	bo = bn
a1:
	R = bo
	goto D
a0:
	bo = 9221120237041090560
	goto a1
j:
	S = bp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto E
aQ:
	if base.F64_ge(r, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto j
	}
a2:
	fe = Fn2603(m, r)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	S = fe
	goto E
aR:
	bs = 9221120237041090560
	goto aS
k:
	T = bt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto F
aT:
	if base.F64_ge(s, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto k
	}
a3:
	ff = Fn2603(m, s)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	T = ff
	goto F
aU:
	bw = 9221120237041090560
	goto aV
l:
	U = bx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto G
aW:
	if base.F64_ge(t, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto l
	}
a4:
	fg = Fn2603(m, t)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	U = fg
	goto G
aX:
	bA = 9221120237041090560
	goto aY
aC:
	if base.F64_ge(u, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto aD
	}
a5:
	ft = Fn2603(m, u)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	V = ft
	goto z
aB:
	bC = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(bC) {
		goto a6
	}
	bD = bC
a7:
	V = bD
	goto z
a6:
	bD = 9221120237041090560
	goto a7
g:
	W = bE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto A
aE:
	if base.F64_ge(v, float64(0)) == 0 {
		goto a8
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto g
	}
a8:
	fu = Fn2603(m, v)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	W = fu
	goto A
aF:
	bH = 9221120237041090560
	goto aG
h:
	X = bI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto B
aH:
	if base.F64_ge(w, float64(0)) == 0 {
		goto a9
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto h
	}
a9:
	fv = Fn2603(m, w)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	X = fv
	goto B
aI:
	bL = 9221120237041090560
	goto aJ
i:
	Y = bM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto C
aK:
	if base.F64_ge(x, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto i
	}
ba:
	fw = Fn2603(m, x)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	Y = fw
	goto C
aL:
	bP = 9221120237041090560
	goto aM
aj:
	h8 = Fn2503(m, ck, 72)
	a = m.M
	k = h8
	goto ak
al:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gg
	goto an
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ad, aS, eb, ec, ed, ee, ef, eg, bC, aT, eh, ei, ej, ek, el int64
	var em, en, eo, ep, bD, eq, er, bE, es, et, bF, bG, eu, ev, bH, ew int64
	var ex, ey, ez, eA, eB, bI, bJ, eC, eD, bK, eE, eF, eG, eH, bL, bM int64
	var eI, eJ, L, eK, eL, eM, eN, eO, N, bN, bO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, ae, bP, e5, o, bQ int64
	var e6, e7, bR, O, aU, p, bS, e8, e9, fa, fb, q, fc, r, bT, fd int64
	var fe, bU, bV, bW, bX, bY, ff, fg, fh, fi, fj, fk, bZ, b0, fl, fm int64
	var b1, fn, fo, fp, fq, af, fr, fs, ft, fu, fv, aV, fw, b2, fx, fy int64
	var b3, fz, fA, s, b4, fB, fC, fD, b5, fE, fF, fG, fH, b6, fI, fJ int64
	var fK, fL, fM, k, fN, fO, fP, fQ, b7, fR, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, aW, b8, ag, f7, f8, f9, b9 int64
	var ah, ga, gb, gc, ca, cb, cc, aX, aY, gd, cd, ai, P, ge, gf, ce int64
	var aj, gg, gh, gi, cf, ak, gj, gk, gl, cg, ch, gm, gn, aZ, ci, cj int64
	var ck, cl, gp, gq, gr, gs, gt, gu, gv, cm, cn, gw, gx, gy, co, gz int64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, cp, cq, cr, gK, gL, gM int64
	var gN int64
	var gO, b, a0, a1, gP, t, d, al, cs, gQ, am, an, ct, cu, Q, a2 int32
	var cv, cw, a3, cx, cy, cz, R, gR, ao, cA, gS, gT, gU, cB, ap, gV int32
	var cC, cD, gW, cE, gX, l, gY, gZ, g0, g1, g2, g3, g4, cF, cG, S int32
	var cH, g5, cI, g6, g7, cJ, cK, a4, aq, g8, g9, ha, hb, u, hc, cL int32
	var ar, cM, a5, a6, cN, hd, he, cO, cP, cQ, cR, hf, hg, cS, hh, a7 int32
	var hi, hj, hk, cT, hl, as, a8, cU, v, a9, cV, w, hm, hn, ho, cW int32
	var hp, hq, hr, ba, hs, ht, hu, cX, hv, hw, hx, hy, cY, cZ, bb, at int32
	var hz, hA, hB, hC, x, hD, c0, au, c1, av, hE, hF, hG, c2, bc, hH int32
	var c3, c4, bd, be, aw, c5, ax, ay, c6, hI, c7, c8, bf, az, hJ, hK int32
	var hL, hM, g, c9, da, aA, db, hN, bg, T, dc, y, hO, hP, hQ, dd int32
	var hR, hS, de, bh, hT, hU, hV, hW, hX, hY, hZ, df, dg, dh, h0, di int32
	var dj, dk, h1, h2, dl, aB, dm, h3, aC, aD, U, dn, do, V, bi, dp int32
	var dq, bj, dr, ds, dt, bk, du, dv, aE, dw, bl, bm, h4, h5, n, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int32
	var io, aF, dx, ip, aG, aH, W, dy, dz, X, bn, dA, dB, bo, dC, dD int32
	var dE, bp, iq, dF, ir, is, it, iu, dG, aI, iv, Y, dH, dI, dJ, iw int32
	var dK, ix, iy, dL, dM, iz, iA, iB, dN, dO, iC int32
	var bq, iD, aJ, z, h, iE, iF, iG, iH, dP, Z, aa, dQ, iI, dR, ab float64
	var A, iJ, iK, br, dS, bs, bt, bu, iL, B, iM, iN, dT, iO, dU, iP float64
	var C, D, bv, dV, dW, ac, dX, bw, bx, iQ, dY, e, E, aK, dZ, iR float64
	var iS, iT, iU, iV, d0, by, iW, d1, d2, iX, aL, F, i, G, aM, bz float64
	var iY, d3, d4, iZ, i0, bA, i1, i2, aN, H, j, i3, i4, i5, I, bB float64
	var d5, d6, aO, d7, d8, J, aP, K, i6, i7, aQ, d9, ea, aR, f float64
	c = 0
	gO = m.G0
	b = gO - 1792
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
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
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a0 = base.I32_wrap_i64(ad)
	if a0&-129 == 67 {
		goto k
	}
	if a0 < 6 {
		goto k
	}
	aS = ad & 4294967295
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = base.I32_trunc_sat_f64_u(bq)
	if base.B2i32(aS == 7)&base.B2i32(a1 == 0) != 0 {
		goto k
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eb&4294967167 != 67 {
		goto ad
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ed
ae:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eg
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bC
	t = base.I32_wrap_i64(bC)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	iD = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	al = d + base.I32_trunc_sat_f64_u(iD)
	cs = *(*int32)(unsafe.Add(a, uint32(al)))
	if cs != -1 {
		R = cs
		goto v
	}
	aJ = float64(0)
	gQ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d+(gQ-am)+-4)))
	if an < 0 {
		h = aJ
		goto f
	}
	if 83 <= t {
		goto af
	}
	Q = 1
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if -1 < a2 {
		goto ag
	}
	if an < am {
		h = aJ
		goto f
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(an-am), base.F64_convert_i32_u(Q)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto w
	}
	a3 = base.I32_trunc_sat_f64_s(z)
ah:
	if a3 < 0 {
		h = aJ
		goto f
	}
	cx = a3
ai:
	h = base.F64_convert_i32_u(cx)
f:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto x
	}
	R = base.I32_trunc_sat_f64_s(h)
v:
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aT == 6 {
		goto aj
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eh&4294967167 != 67 {
		goto ak
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ej
al:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(l3))) = en
aj:
	ao = 0
	if a0 != 9 {
		l = ao
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bq
	if aS != 9 {
		l = ao
		goto c
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ep
	Fn1507(m, b+1776, b+1376)
	a = m.M
	iE = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cA = base.I32_trunc_sat_f64_u(iE)
	if cA == 0 {
		goto am
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(d+cA))))
	if gS != 0 {
		l = ao
		goto c
	}
am:
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bD
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = er
	bE = 4674180060326920192
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bD
	Fn1164(m, b+1760, b+1360, b+1344)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	iF = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	cB = base.I32_trunc_sat_f64_u(iF)
	ap = base.B2i32(gU == 6) & base.B2i32(cB == 62872)
	if aT == 6 {
		goto m
	}
	if ap == 0 {
		goto m
	}
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = et
	Fn1093(m, b+1536, b+1328, 36)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bF
	bG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bG
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bF
	iG = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1544)))
	cC = Fn2607(m, b+1312, b+1296)
	a = m.M
	if cC != 2 {
		cE = cC
		goto an
	}
	if bH == 2 {
		goto y
	}
	if bH&4294967167 != 67 {
		goto y
	}
	cD = base.I32_trunc_sat_f64_u(iG)
	if cD == 0 {
		goto ao
	}
	gW = *(*int32)(unsafe.Add(a, uint32(d+cD)))
	cE = base.B2i32(gW == 0)
an:
	if cE == 0 {
		goto m
	}
ao:
	ew = *(*int64)(unsafe.Add(a, uint32(l1)))
	ex = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ew
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eB
	Fn1021(m, l0, b+32, b+16, b)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
z:
	m.G0 = b + 1792
	return
d:
	cH = base.F64_eq(ab, float64(0))
	if cH != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g5 != 9 {
		goto B
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cI = d + base.I32_trunc_sat_f64_u(iJ)
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+20)))
	if g6 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = 0
A:
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[22]))))
	a4 = cJ * 12
	aq = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[23])))
	g8 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
	if uint32(g8) <= uint32(aq) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[23]))) = aq + cK
	g9 = *(*int32)(unsafe.Add(a, _consts[25]))
	ha = 72
	*(*uint8)(unsafe.Add(a, uint32(g9+int32(uint32(aq)>>4)))) = uint8(ha)
	u = aq
aq:
	hc = 0
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = cL + u
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = hc
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 4
	cM = u + 16
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	base.MemoryFill(m, cL+cM, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(u)
	a5 = d + a1
g:
	if S == 0 {
		goto ar
	}
	iK = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = d + base.I32_trunc_sat_f64_u(iK)
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+4)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+20)))
	if hd == 0 {
		goto as
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eW
	Fn1193(m, b+1776, b+1088, b+1072, 0, cN)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
C:
	br = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cS = base.I32_trunc_sat_f64_u(br)
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	bP = ae & 4294967295
	if bP != 7 {
		goto at
	}
	if cS == 0 {
		goto D
	}
at:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ae
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e5
	Fn2586(m, b+1776, u, b+1024)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if cH != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = br
	if bP != 72 {
		goto E
	}
	a7 = d + cS
	hi = *(*int32)(unsafe.Add(a, uint32(a7)))
	if hi == 0 {
		goto E
	}
	hj = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if hj == 0 {
		goto F
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+hk)))
	if o == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(o) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = o
n:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cj
av:
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = i1
	if cl&4294967167 != 67 {
		goto aw
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gq
ax:
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	aF = d + base.I32_trunc_sat_f64_u(i2)
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dx != -1 {
		bp = dx
		goto G
	}
	aN = float64(0)
	ip = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d+(ip-aG)+-4)))
	if aH < 0 {
		j = aN
		goto h
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	W = base.I32_wrap_i64(gt)
	if 83 <= W {
		goto ay
	}
	X = 1
o:
	bn = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if -1 < bn {
		goto az
	}
	if aH < aG {
		j = aN
		goto h
	}
	H = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aH-aG), base.F64_convert_i32_u(X)))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto H
	}
	bo = base.I32_trunc_sat_f64_s(H)
aA:
	if bo < 0 {
		j = aN
		goto h
	}
	dC = bo
aB:
	j = base.F64_convert_i32_u(dC)
h:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto I
	}
	bp = base.I32_trunc_sat_f64_s(j)
G:
	if bp != 0 {
		goto g
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gv
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if iq != 9 {
		goto J
	}
	i3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dF = d + base.I32_trunc_sat_f64_u(i3)
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+20)))
	if ir != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	is = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(is)
aC:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gy
	co = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = co
	if base.I32_wrap_i64(co) != 1 {
		goto aD
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	I = i4
aE:
	bB = float64(0)
	if base.F64_gt(I, bB)|base.F64_lt(I, bB) != 1 {
		J = bB
		goto i
	}
	if base.F64_eq(base.F64_abs(I), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aO = I
		goto aF
	}
	d5 = float64(0)
	d6 = base.F64_trunc(I)
	if base.F64_eq(d6, d5) != 0 {
		J = d5
		goto i
	}
	aO = d6
aF:
	d7 = float64(0)
	if base.F64_le(aO, d7) != 0 {
		J = d7
		goto i
	}
	d8 = float64(9.007199254740991e+15)
	if base.F64_gt(aO, d8) != 0 {
		J = d8
		goto i
	}
	J = aO
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = A
	if base.F64_ne(A, float64(0)) != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_add(J, float64(1))
aH:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gJ
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bq
	if aS != 9 {
		goto b
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+20)))
	if iB != 0 {
		goto b
	}
	if cp&4294967295 != 1 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.F64_ne(f, base.F64_trunc(f)) != 0 {
		goto b
	}
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(f, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto aI
	}
	if base.F64_lt(base.F64_div(float64(1), f), float64(0)) != 0 {
		goto b
	}
aI:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = base.I32_trunc_sat_f64_s(f)
	goto g
L:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(d+a1)+4)))
	if cG&144 != 0 {
		goto aJ
	}
	dR = float64(0)
aK:
	ab = base.F64_convert_i32_u(cG & 1)
	S = cF
	A = dR
	N = 2
	goto d
k:
	Fn2501(m, 42, 37352)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ef
	Fn982(m, b+1776, b+1408)
	a = m.M
	gP = m.ExcPending
	if gP == 0 {
		goto ae
	}
a:
	return
af:
	if !(85 <= uint32(t)) {
		Q = 2
		goto l
	}
	if !(87 <= uint32(t)) {
		Q = 4
		goto l
	}
	if t == 90 {
		goto aL
	}
	ct = 8
aM:
	if t == 89 {
		goto aN
	}
	cu = ct
aO:
	Q = cu
	goto l
aL:
	ct = 4
	goto aM
aN:
	cu = 2
	goto aO
w:
	if base.F64_lt(z, float64(0)) != 0 {
		goto aP
	}
	cv = 2147483647
aQ:
	if base.F64_ne(z, z) != 0 {
		goto aR
	}
	cw = cv
aS:
	a3 = cw
	goto ah
ag:
	if a2*Q+am <= an {
		cx = a2
		goto ai
	}
	h = aJ
	goto f
aP:
	cv = -2147483648
	goto aQ
aR:
	cw = 0
	goto aS
x:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aT
	}
	cy = 2147483647
aU:
	if base.F64_ne(h, h) != 0 {
		goto aV
	}
	cz = cy
aW:
	R = cz
	goto v
aT:
	cy = -2147483648
	goto aU
aV:
	cz = 0
	goto aW
ak:
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = el
	Fn982(m, b+1776, b+1392)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto al
c:
	bI = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bJ
	eC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bJ
	Fn1164(m, b+1776, b+1280, b+1264)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iH
	if bK&4294967167 != 67 {
		goto aX
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eF
aY:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bM
	Fn1093(m, b+1776, b+1232, 103)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	dP = float64(0)
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_ne(Z, dP) != 0 {
		goto aZ
	}
	ab = Z
	S = l
	A = dP
	N = 2
	goto d
y:
	if cB == 62872 {
		cF = ap
		goto L
	}
	l = ap
	goto c
m:
	if ap == 0 {
		l = ao
		goto c
	}
	cF = 1
	goto L
aX:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eH
	Fn982(m, b+1760, b+1248)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto aY
aZ:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eJ
	Fn1093(m, b+1776, b+1216, 117)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = aa
	if 1 < uint64(L+-1) {
		goto a0
	}
	dQ = float64(0)
	if base.F64_gt(aa, dQ)|base.F64_lt(aa, dQ) == 1 {
		ab = Z
		S = l
		A = aa
		N = L
		goto d
	}
M:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eN
	Fn1093(m, b+1776, b+1184, 118)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iI = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ab = Z
	S = l
	A = iI
	N = eO
	goto d
a0:
	if L == 0 {
		goto M
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eL
	g2 = Fn2487(m, b+1200)
	a = m.M
	if g2 != 0 {
		ab = Z
		S = l
		A = aa
		N = L
		goto d
	}
	goto M
aJ:
	dR = float64(1)
	goto aK
B:
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bN
	bO = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bO
	eP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bN
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eS
	Fn1126(m, b+1760, b+1168, b+1152, b+1136)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto A
ap:
	hb = Fn2503(m, cK, 72)
	a = m.M
	u = hb
	goto aq
ar:
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e4
	Fn1536(m, b+1776, b+1120, b+1104)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto C
as:
	if cN&33 != 0 {
		goto a1
	}
	cR = 0
a2:
	eX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e0
	Fn1014(m, b+1776, b+1056, b+1040, 0, cR)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto C
a1:
	cO = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	cP = 0
	if cP < cO {
		goto a3
	}
	cQ = cP
a4:
	cR = cQ
	goto a2
a3:
	cQ = cO
	goto a4
F:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ci
	goto n
D:
	as = d + u
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1 <= a8 {
		goto a5
	}
	bm = 0
	P = 195
	bz = float64(0)
a6:
	if a8 != 0 {
		goto a7
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gf
	goto z
E:
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bQ
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e7
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bQ
	Fn1121(m, b+1728, b+1008, b+992)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto av
au:
	if o&4398046511104 != 0 {
		cT = b + 1760
		*(*int64)(unsafe.Add(a, uint32(cT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
a8:
	Fn2501(m, 42, 56592)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	dS = base.F64_convert_i32_s(R)
	cU = 0
	v = cU
	a9 = cU
	O = 195
	bs = float64(0)
a9:
	bt = base.F64_convert_i32_s(v)
	if -1 < v {
		w = v
		goto ba
	}
	if base.F64_gt(bt, float64(0)) != 0 {
		goto bb
	}
	cV = 0
bc:
	w = cV
ba:
	if 2147483646 < uint32(w) {
		goto N
	}
	if base.F64_ne(bt, base.F64_convert_i32_u(w)) != 0 {
		goto N
	}
	bu = float64(0)
	aU = 0
	hm = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(hm) <= uint32(w) {
		q = aU
		B = bu
		goto e
	}
	hn = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(hn) <= uint32(w) {
		q = aU
		B = bu
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(as)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+ho+w<<3)))
	if p == 0 {
		q = aU
		B = bu
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto bd
	}
	q = 1
	B = base.F64_reinterpret_i64(p)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fc
	Fn1122(m, b+1776, b+784)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if hr != 72 {
		goto O
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	ba = d + base.I32_trunc_sat_f64_u(iN)
	hs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if hs == 0 {
		goto O
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if ht == 0 {
		goto P
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+hu)))
	if r == 0 {
		goto P
	}
	if 18444492273895866367 < uint64(r) {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = r
p:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bW
bf:
	dT = base.F64_add(iM, float64(-1))
	iO = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iO
	if bY&4294967167 != 67 {
		goto bg
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fg
bh:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fk
	bZ = 4674210846652497920
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b0
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b0
	Fn1121(m, b+1776, b+720, b+704)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dU
	if base.I32_wrap_i64(b1) == 1 {
		C = dU
		goto bi
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fo
	Fn989(m, b+1776, b+688)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	iP = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	C = iP
bi:
	if base.F64_lt(dT, float64(0)) != 0 {
		goto bj
	}
	D = dT
bk:
	bv = float64(0)
	if base.F64_gt(C, bv)|base.F64_lt(C, bv) != 1 {
		ac = bv
		goto q
	}
	if base.F64_ne(base.F64_abs(C), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bl
	}
	ac = C
q:
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cY<<1)+uint32(_consts[22]))))
	bb = cY * 12
	at = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[23])))
	hz = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[24])))
	if uint32(hz) <= uint32(at) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[23]))) = at + cZ
	hA = *(*int32)(unsafe.Add(a, _consts[25]))
	hB = 72
	*(*uint8)(unsafe.Add(a, uint32(hA+int32(uint32(at)>>4)))) = uint8(hB)
	x = at
bn:
	hD = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	au = c0 + x
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 4
	c1 = x + 16
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	base.MemoryFill(m, c0+c1, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(x)
	dX = float64(0)
	if base.F64_lt(ac, dX) != 0 {
		goto bo
	}
	bw = ac
bp:
	if base.F64_ge(D, float64(1)) == 0 {
		goto bq
	}
	av = 1
br:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fq
	Fn1592(m, b+1776, b+672, av)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if base.I32_wrap_i64(af) != 0 {
		goto bs
	}
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		aV = af
		dY = bx
		goto bt
	}
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = af
	if af&4294967167 != 67 {
		goto bu
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fs
bv:
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	aV = fv
	dY = iQ
bt:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aV
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fw
	Fn2586(m, b+1776, x, b+640)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	c2 = av + 1
	if c2 < av {
		goto bw
	}
	bc = c2
bx:
	if base.F64_ge(D, base.F64_convert_i32_s(bc)) != 0 {
		av = bc
		goto br
	}
bq:
	if base.F64_gt(bw, dS) != 0 {
		goto by
	}
	e = bw
bz:
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b2
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fy
	b3 = 4674219642745520128
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b2
	Fn1121(m, b+1568, b+624, b+608)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	if aT != 6 {
		goto bA
	}
	E = base.F64_add(D, float64(4))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	bd = base.I32_trunc_sat_f64_s(E)
bB:
	be = 0
	if be < bd {
		goto bC
	}
	aw = be
bD:
	c5 = 4
	if c5 < aw {
		goto bE
	}
	ax = c5
bF:
	if 16777217 <= aw {
		goto bG
	}
	ay = ax << 3
	c6 = ay + 16
	if uint32(c6) < 8193 {
		goto bH
	}
	hI = Fn2503(m, c6, 72)
	a = m.M
	g = hI
R:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = da + g
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	db = g + 16
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aA))) = be
	if ay == c9 {
		goto bI
	}
	base.MemoryFill(m, da+db, int32(0), ay)
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(g)
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fA
	Fn2586(m, b+1776, g, b+592)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if base.F64_gt(D, float64(0)) == 0 {
		goto bJ
	}
	bg = d + x
	T = 0
	aK = float64(0)
bK:
	if -1 < T {
		y = T
		goto bL
	}
	if base.F64_gt(aK, float64(0)) != 0 {
		goto bM
	}
	dc = 0
bN:
	y = dc
bL:
	if 2147483646 < uint32(y) {
		goto S
	}
	if base.F64_ne(aK, base.F64_convert_i32_u(y)) != 0 {
		goto S
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(hO) <= uint32(y) {
		goto r
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if uint32(hP) <= uint32(y) {
		goto r
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+hQ+y<<3)))
	if s == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(s) {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = s
s:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fF
bP:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fH
	Fn2586(m, b+1776, g, b+544)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	de = T + 1
	if de < T {
		goto bQ
	}
	bh = de
bR:
	dZ = base.F64_convert_i32_s(bh)
	if base.F64_gt(D, dZ) != 0 {
		T = bh
		aK = dZ
		goto bK
	}
bJ:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = e
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b6
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fI
	Fn2586(m, b+1776, g, b+528)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fK
	Fn2586(m, b+1776, g, b+512)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if hV != 0 {
		goto bS
	}
	iR = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(iR) == 0 {
		goto bT
	}
bS:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fM
	Fn2586(m, b+1776, g, b+496)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
bT:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fQ
	Fn2446(m, b+1776, b+480, b+464, b+448, b+432)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	iS = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iS
	if b7&4294967167 != 67 {
		goto bU
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fS
bV:
	iT = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	aW = fV
	d0 = iT
bW:
	by = base.F64_convert_i32_s(a9)
	if base.F64_ge(e, by) == 0 {
		aE = a9
		ai = O
		aM = bs
		goto T
	}
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto U
	}
	dk = base.I32_trunc_sat_f64_s(e)
bX:
	iW = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iW))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 0
	d1 = base.F64_convert_i32_s(dk)
	if t != 195 {
		goto bY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d1
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b8
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ag
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f9
	Fn1562(m, b+1728, b+272, b+256, b+240)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
bZ:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = O
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	dl = b + 1760
	Fn2587(m, dl, b+224, b+208)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aW
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gd
	Fn2587(m, dl, b+192, b+176)
	a = m.M
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	iX = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aB = d + base.I32_trunc_sat_f64_u(iX)
	dm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dm != -1 {
		bk = dm
		goto V
	}
	aL = float64(0)
	h3 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d+(h3-aC)+-4)))
	if aD < 0 {
		i = aL
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if 83 <= U {
		goto b0
	}
	V = 1
t:
	bi = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if -1 < bi {
		goto b1
	}
	if aD < aC {
		i = aL
		goto j
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aD-aC), base.F64_convert_i32_u(V)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto W
	}
	bj = base.I32_trunc_sat_f64_s(F)
b2:
	if bj < 0 {
		i = aL
		goto j
	}
	dr = bj
b3:
	i = base.F64_convert_i32_u(dr)
j:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto X
	}
	bk = base.I32_trunc_sat_f64_s(i)
V:
	G = base.F64_add(e, base.F64_convert_i32_s(bk))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	aE = base.I32_trunc_sat_f64_s(G)
	ai = cd
	aM = d2
T:
	dw = v + 1
	if dw < v {
		goto b4
	}
	bl = dw
b5:
	if bl < a8 {
		v = bl
		a9 = aE
		O = ai
		bs = aM
		goto a9
	}
	bm = aE
	P = ai
	bz = aM
	goto a6
bb:
	cV = -1
	goto bc
Z:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iL = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	q = fb
	B = iL
	goto e
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bt
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bS
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bS
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fa
	Fn1121(m, b+1776, b+816, b+800)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto Z
bd:
	if p&4398046511104 != 0 {
		cW = b + 1776
		*(*int64)(unsafe.Add(a, uint32(cW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto Z
	}
	q = int64(uint64(p)>>43) & 255
	B = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
P:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bV
	goto p
O:
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bT
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fe
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	Fn1121(m, b+1744, b+768, b+752)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto bf
be:
	if r&4398046511104 != 0 {
		cX = b + 1760
		*(*int64)(unsafe.Add(a, uint32(cX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto p
bg:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fi
	Fn982(m, b+1760, b+736)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto bh
bj:
	D = float64(0)
	goto bk
bl:
	dV = float64(0)
	dW = base.F64_trunc(C)
	if base.F64_eq(dW, dV) != 0 {
		ac = dV
		goto q
	}
	ac = dW
	goto q
bm:
	hC = Fn2503(m, cZ, 72)
	a = m.M
	x = hC
	goto bn
bo:
	bw = dX
	goto bp
bu:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fu
	Fn982(m, b+1760, b+656)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto bv
bw:
	bc = 2147483647
	goto bx
by:
	e = dS
	goto bz
bA:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if hZ != 7 {
		goto b6
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(iU) == 0 {
		goto a8
	}
b6:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	dh = base.I32_trunc_sat_f64_s(e)
b7:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f5
	Fn1192(m, b+1776, b+400, b+384, dh, b+368, b+352, b+336)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iV = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aW = f6
	d0 = iV
	goto bW
Q:
	if base.F64_lt(E, float64(0)) != 0 {
		goto b8
	}
	c3 = 2147483647
b9:
	if base.F64_ne(E, E) != 0 {
		goto ca
	}
	c4 = c3
cb:
	bd = c4
	goto bB
b8:
	c3 = -2147483648
	goto b9
ca:
	c4 = 0
	goto cb
bC:
	aw = bd
	goto bD
bE:
	ax = aw
	goto bF
bG:
	Fn2571(m, base.I64_extend_i32_u(ax))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay+23)>>3))+uint32(_consts[39]))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[22]))))
	bf = c7 * 12
	az = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[23])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[24])))
	if !(uint32(hJ) <= uint32(az)) {
		*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[23]))) = az + c8
		hK = *(*int32)(unsafe.Add(a, _consts[25]))
		hL = 72
		*(*uint8)(unsafe.Add(a, uint32(hK+int32(uint32(az)>>4)))) = uint8(hL)
		g = az
		goto R
	}
	hM = Fn2503(m, c8, 72)
	a = m.M
	g = hM
	goto R
bM:
	dc = -1
	goto bN
r:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b5
	goto s
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = aK
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b4
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b4
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fD
	Fn1121(m, b+1664, b+576, b+560)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto bP
bO:
	if s&4398046511104 != 0 {
		dd = b + 1776
		*(*int64)(unsafe.Add(a, uint32(dd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto s
bQ:
	bh = 2147483647
	goto bR
bU:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fU
	Fn982(m, b+1760, b+416)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	goto bV
aa:
	if base.F64_lt(e, float64(0)) != 0 {
		goto cc
	}
	df = 2147483647
cd:
	if base.F64_ne(e, e) != 0 {
		goto ce
	}
	dg = df
cf:
	dh = dg
	goto b7
cc:
	df = -2147483648
	goto cd
ce:
	dg = 0
	goto cf
U:
	if base.F64_lt(e, float64(0)) != 0 {
		goto cg
	}
	di = 2147483647
ch:
	if base.F64_ne(e, e) != 0 {
		goto ci
	}
	dj = di
cj:
	dk = dj
	goto bX
cg:
	di = -2147483648
	goto ch
ci:
	dj = 0
	goto cj
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d1
	b9 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b9
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ah
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gc
	Fn1111(m, b+1728, b+320, b+304, b+288)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	goto bZ
b0:
	if !(85 <= uint32(U)) {
		V = 2
		goto t
	}
	if !(87 <= uint32(U)) {
		V = 4
		goto t
	}
	if U == 90 {
		goto ck
	}
	dn = 8
cl:
	if U == 89 {
		goto cm
	}
	do = dn
cn:
	V = do
	goto t
ck:
	dn = 4
	goto cl
cm:
	do = 2
	goto cn
W:
	if base.F64_lt(F, float64(0)) != 0 {
		goto co
	}
	dp = 2147483647
cp:
	if base.F64_ne(F, F) != 0 {
		goto cq
	}
	dq = dp
cr:
	bj = dq
	goto b2
b1:
	if bi*V+aC <= aD {
		dr = bi
		goto b3
	}
	i = aL
	goto j
co:
	dp = -2147483648
	goto cp
cq:
	dq = 0
	goto cr
X:
	if base.F64_lt(i, float64(0)) != 0 {
		goto cs
	}
	ds = 2147483647
ct:
	if base.F64_ne(i, i) != 0 {
		goto cu
	}
	dt = ds
cv:
	bk = dt
	goto V
cs:
	ds = -2147483648
	goto ct
cu:
	dt = 0
	goto cv
Y:
	if base.F64_lt(G, float64(0)) != 0 {
		goto cw
	}
	du = 2147483647
cx:
	if base.F64_ne(G, G) != 0 {
		goto cy
	}
	dv = du
cz:
	aE = dv
	ai = cd
	aM = d2
	goto T
cw:
	du = -2147483648
	goto cx
cy:
	dv = 0
	goto cz
b4:
	bl = 2147483647
	goto b5
a7:
	if R <= bm {
		aZ = P
		bA = bz
		goto cA
	}
	iY = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iY))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 0
	d3 = base.F64_convert_i32_s(R)
	d4 = base.F64_convert_i32_s(bm)
	if t != 195 {
		goto cB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = d4
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d3
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ce
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aj
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gi
	Fn1562(m, b+1728, b+112, b+96, b+80)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
cC:
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iZ
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gm
	Fn2587(m, b+1744, b+64, b+48)
	a = m.M
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	aZ = gn
	bA = i0
cA:
	if aZ&-129 != 67 {
		goto ab
	}
	n = base.I32_trunc_sat_f64_u(bA)
	h6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if h6 != n {
		goto cD
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = h7
cD:
	h8 = *(*int32)(unsafe.Add(a, _consts[42]))
	if h8 != n {
		goto cE
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = h9
cE:
	ia = *(*int32)(unsafe.Add(a, _consts[44]))
	if ia != n {
		goto cF
	}
	ib = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = ib
cF:
	ic = *(*int32)(unsafe.Add(a, _consts[46]))
	if ic != n {
		goto cG
	}
	id = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = id
cG:
	ie = *(*int32)(unsafe.Add(a, _consts[48]))
	if ie != n {
		goto cH
	}
	ig = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = ig
cH:
	ih = *(*int32)(unsafe.Add(a, _consts[50]))
	if ih != n {
		goto cI
	}
	ii = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = ii
cI:
	ij = *(*int32)(unsafe.Add(a, _consts[52]))
	if ij != n {
		goto cJ
	}
	ik = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = ik
cJ:
	il = *(*int32)(unsafe.Add(a, _consts[54]))
	if il != n {
		goto ab
	}
	im = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = im
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*float64)(unsafe.Add(a, uint32(l0))) = bA
	goto z
cB:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = d4
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d3
	cf = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cf
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ak
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gl
	Fn1111(m, b+1728, b+160, b+144, b+128)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	goto cC
aw:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gs
	Fn982(m, b+1760, b+976)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto ax
ay:
	if !(85 <= uint32(W)) {
		X = 2
		goto o
	}
	if !(87 <= uint32(W)) {
		X = 4
		goto o
	}
	if W == 90 {
		goto cK
	}
	dy = 8
cL:
	if W == 89 {
		goto cM
	}
	dz = dy
cN:
	X = dz
	goto o
cK:
	dy = 4
	goto cL
cM:
	dz = 2
	goto cN
H:
	if base.F64_lt(H, float64(0)) != 0 {
		goto cO
	}
	dA = 2147483647
cP:
	if base.F64_ne(H, H) != 0 {
		goto cQ
	}
	dB = dA
cR:
	bo = dB
	goto aA
az:
	if bn*X+aG <= aH {
		dC = bn
		goto aB
	}
	j = aN
	goto h
cO:
	dA = -2147483648
	goto cP
cQ:
	dB = 0
	goto cR
I:
	if base.F64_lt(j, float64(0)) != 0 {
		goto cS
	}
	dD = 2147483647
cT:
	if base.F64_ne(j, j) != 0 {
		goto cU
	}
	dE = dD
cV:
	bp = dE
	goto G
cS:
	dD = -2147483648
	goto cT
cU:
	dE = 0
	goto cV
J:
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cm
	cn = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cn
	gw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cm
	Fn1121(m, b+1760, b+960, b+944)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	goto aC
aD:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gA
	Fn989(m, b+1776, b+928)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	I = i5
	goto aE
aG:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gG
	dG = b + 1744
	aI = b + 912
	iv = m.G0
	Y = iv - 16
	m.G0 = Y
	aP = *(*float64)(unsafe.Add(a, uint32(b+896)))
	K = base.F64_add(aP, float64(1))
	i6 = *(*float64)(unsafe.Add(a, uint32(b+880)))
	if base.F64_eq(i6, float64(0)) != 0 {
		aR = K
		goto u
	}
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	i7 = *(*float64)(unsafe.Add(a, uint32(aI)))
	dI = base.I32_trunc_sat_f64_u(i7)
	dJ = *(*int32)(unsafe.Add(a, uint32(dH+dI)))
	if dJ != -1 {
		dK = dJ
		goto cW
	}
	gH = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = gI
	iw = Fn1067(m, Y)
	a = m.M
	dK = iw
cW:
	if base.F64_ge(K, base.F64_convert_i32_s(dK)) != 0 {
		aR = K
		goto u
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if ix != 67 {
		aR = K
		goto u
	}
	aQ = base.F64_add(base.F64_add(aP, aP), base.F64_convert_i32_u(dI))
	if base.F64_gt(aQ, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(aQ, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	dL = base.I32_trunc_sat_f64_s(aQ)
cX:
	dM = dH + dL
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(dM)+6)))
	if uint32((iz+8192)&65535) < 64512 {
		goto cY
	}
	d9 = base.F64_add(aP, float64(2))
cZ:
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(dM)+4)))
	if iA&64512 != 55296 {
		goto c0
	}
	ea = d9
c1:
	aR = ea
u:
	*(*int64)(unsafe.Add(a, uint32(dG)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(dG))) = aR
	m.G0 = Y + 16
	goto aH
ac:
	iy = Fn2490(m, aQ)
	a = m.M
	dL = iy
	goto cX
cY:
	d9 = K
	goto cZ
c0:
	ea = K
	goto c1
b:
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cq
	cr = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cr
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cq
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gN
	Fn1126(m, b+1760, b+864, b+848, b+832)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto g
K:
	if base.F64_lt(f, float64(0)) != 0 {
		goto c2
	}
	dN = 2147483647
c3:
	if base.F64_ne(f, f) != 0 {
		goto c4
	}
	dO = dN
c5:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dO
	goto g
c2:
	dN = -2147483648
	goto c3
c4:
	dO = 0
	goto c5
}
func Fn1276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, ct, b, a2, v, i, j, k, av, J, Q, ae, aw, a3, R, cu int32
	var r, a4, a5, ax, af, cv, cw, cx, cy, q, cz, a6, ag, a7, cA, x int32
	var a8, a9, ay, ah, cB, cC, cD, cE, ai, cF, ba, aj, bb, z, cG, bc int32
	var K, az, aA, cH, cI, cJ, bd, aB, aC, cK, cL, cM, be, S, cN, cO int32
	var cP, bf, bg, cQ, cR, bh, aD, aE, T, bi, cS, cT, bj, cU, bk, cV int32
	var bl, bm, c, U, d, f, g, e, bn, h, cW, cX, V, bo, bp, cY int32
	var bq, br, aF, ak, cZ, c0, c1, c2, W, c3, bs, al, bt, c4, am, bu int32
	var c5, c6, c7, aG, bv, c8, aH, aI, an, aJ, l, n, aK, X, bw, t int32
	var aL, o, L, c9, da, db, bx, dc, dd, de, df, dg, dh, di, aM, ao int32
	var N, dj, dk, dl, by, dm, dn, do, dp, y, aN, Y, ap, dq, dr, ds int32
	var bz, bA, O, P, Z, bB, aO, dt, du, dv, aP, dw, dx, dy, dz, bC int32
	var dA, dB, bD, dC, dD, aQ, aR, aS, aq, w, bE, dE, dF, bF, dG, dH int32
	var dI, dJ, bG, dK, dL, dM, s, bH, aT, dN, dO, dP, dQ, dR, ar, dS int32
	var bI, bJ, aa, ab, ac, dT, dU, dV, bK, bL, bM, aU, dW, dX, dY, dZ int32
	var bN, d0, bO, bP, aV, bQ, bR, d1, aW, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, eb int32
	var p, ec, ed, bS, bT, ee, ef, bU, eg, eh, ei, A, B, bV, ej, ek int64
	var bW, el, em, bX, bY, en, eo, as, bZ, b0, b1, ep, eq, b2, b3, er int64
	var es, et, eu, ev, ew, ex, C, b4, ey, ez, eA, b5, eB, eC, eD, eE int64
	var eF, eG, eH, eI, b6, b7, eJ, eK, aX, eL, eM, eN, D, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, b8, e8, e9, fa, fb, b9, ca, fc, fd, fe, ff, cb, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var E, cc, fz, fA, at, fB, fC, fD, fE, fF, fG, cd, ce, fH, fI, cf int64
	var cg, F, fJ, fK, G, ch, ci, fL, fM, fN, cj, H, ck, fO, fP, fQ int64
	var fR, cl, fS, fT, aY, aZ, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, cm, I, cn, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, au, gi, co, cp, ad, a0, cq float64
	var gj, gk, cr, cs, gl, a1 float64
	_, _, _, _, _, _, _ = cP, cR, cS, du, dL, dQ, dU
	u = 0
	ct = m.G0
	b = ct - 1472
	m.G0 = b
	a2 = -1
	v = u
	i = u
	j = u
	k = u
	av = u
	J = u
	Q = u
	ae = u
	aw = u
	a3 = u
J:
	if a2 != 1 {
		goto K
	}
	c = v
	U = av
	d = J
	f = Q
	g = ae
	e = aw
	bn = a3
L:
	if bn != 0 {
		goto M
	}
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b0
	b1 = 4675641311280234496
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	h = U & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b0
	Fn1139(m, b+1416, b+624, b+608, 1460139388)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	if base.I32_wrap_i64(b2) == 6 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	Fn2501(m, 42, 39368)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f8
	m.G0 = b + 1472
	return
O:
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto b
a:
	d0 = int32(m.ExcTag)
	f6 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if d0 == 0 {
		goto P
	}
	m.ExcPending = 1
Q:
	return
K:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = v
	R = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = aw
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ed
	Fn1277(m, b+1176, b+752)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 72
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+1176))
	r = base.I32_trunc_sat_f64_u(f9)
	*(*float64)(unsafe.Add(a, uint32(b)+1384)) = base.F64_convert_i32_u(r)
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = ae
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[22]))))
	ax = a4 * 12
	af = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[23])))
	cv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[24])))
	if uint32(cv) <= uint32(af) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[23]))) = af + a5
	cw = *(*int32)(unsafe.Add(a, _consts[25]))
	cx = 72
	*(*uint8)(unsafe.Add(a, uint32(cw+int32(uint32(af)>>4)))) = uint8(cx)
	q = af
S:
	cz = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = a6 + q
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 4
	a7 = q + 16
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	base.MemoryFill(m, a6+a7, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = 72
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bS
	bT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1368)) = base.F64_convert_i32_u(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bT
	Fn2578(m, q, 0, b+736)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(R)
	x = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = x
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[22]))))
	ay = a8 * 12
	ah = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[23])))
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[24])))
	if uint32(cB) <= uint32(ah) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[23]))) = ah + a9
	cC = *(*int32)(unsafe.Add(a, _consts[25]))
	cD = 72
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(ah)>>4)))) = uint8(cD)
	ai = ah
U:
	cF = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = ba + ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 4
	bb = ai + 16
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	base.MemoryFill(m, ba+bb, int32(0), int32(32))
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1352)) = base.F64_convert_i32_u(ai)
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(R)
	z = b + 1360
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = z
	ga = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bU
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eg
	Fn2578(m, base.I32_trunc_sat_f64_u(ga), 1, b+720)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ei
	bc = 2
	K = base.B2i32(l3 == bc)
	if l3 != bc {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = az + r
	cH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(cH) < 3 {
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(cI) <= 2 {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	A = *(*int64)(unsafe.Add(a, uint32(az+cJ)+16))
	if A == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(A) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = A
i:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = em
	S = az
X:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = S
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	gb = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bY
	Fn2578(m, base.I32_trunc_sat_f64_u(gb), 2, b+704)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eo
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = S
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = as
	Fn2578(m, q, 3, b+688)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	cP = 0
	bf = *(*int32)(unsafe.Add(a, _consts[12]))
	bg = bf + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = bg
	cQ = *(*int32)(unsafe.Add(a, _consts[15]))
	if bf < cQ {
		bk = bg
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = S
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	cR = 0
	bh = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = *(*int32)(unsafe.Add(a, _consts[15]))
	if bh <= aD {
		bi = aD
		goto Y
	}
	aE = aD
Z:
	if aE != 0 {
		goto aa
	}
	T = 8
ab:
	if T < bh {
		aE = T
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = T
	bi = T
Y:
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[16]))
	bj = Fn906(m, cT, bi*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = bj
	if bj != 0 {
		goto ac
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cy = Fn2503(m, a5, 72)
	a = m.M
	q = cy
	goto S
T:
	cE = Fn2503(m, a9, 72)
	a = m.M
	ai = cE
	goto U
h:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bW
	goto i
V:
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = aB + r
	cK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(cK) < 2 {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(cL) <= 1 {
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	B = *(*int64)(unsafe.Add(a, uint32(aB+cM)+8))
	if B == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(B) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = B
k:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ek
	S = aB
	goto X
W:
	if A&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = v
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(K)
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = z
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
		bd = b + 1144
		*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto i
j:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bV
	goto k
ad:
	if B&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = v
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(K)
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = z
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
		be = b + 1128
		*(*int64)(unsafe.Add(a, uint32(be)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(be))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1128)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto k
x:
	cV = *(*int32)(unsafe.Add(a, _consts[16]))
	bl = cV + bk*164 + -164
	bm = b + 772
	if bm == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	c = S
	U = K
	d = z
	f = x
	g = q
	e = r
	bn = 0
	goto L
ac:
	cU = *(*int32)(unsafe.Add(a, _consts[12]))
	bk = cU
	goto x
aa:
	T = aE << 1
	goto ab
ae:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aU = c + e
	dW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if dW == 0 {
		goto af
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if dX != 0 {
		goto ag
	}
af:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cm
	goto b
c:
	if l3 == 3 {
		goto ah
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f3
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	if h != 0 {
		goto ai
	}
	a1 = float64(0)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+1352)) = a1
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b))) = f5
	Fn1455(m, b+840, b, base.I32_trunc_sat_f64_s(a1))
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
ah:
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = dV + -1
	bK = aa
	bL = ab
	bM = ac
	goto y
ak:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fG
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cd
	bD = 0
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	if ce == 72 {
		aQ = bD
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fI
	Fn1512(m, b+920, b+592)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cg
	Fn2582(m, b+576)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1352))
	aQ = base.I32_trunc_sat_f64_u(gj)
al:
	aR = c + aQ
	gk = *(*float64)(unsafe.Add(a, uint32(l0)))
	aS = c + base.I32_trunc_sat_f64_u(gk)
	aq = bD
	w = 0
am:
	if ce != 72 {
		goto an
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bE <= w {
		goto l
	}
	if uint32(bE) <= uint32(w) {
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uint32(dE) <= uint32(w) {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	F = *(*int64)(unsafe.Add(a, uint32(c+dF+w<<3)))
	if F == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(F) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = F
n:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fT
	ar = w + 1
o:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f1
	Fn1275(m, b+872, b+512, b+496, b+480, b+464, b+448, aq, l3)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bI = aq + 1
	if bI < aq {
		goto ap
	}
	bJ = bI
aq:
	aq = bJ
	w = ar
	goto am
M:
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = dv + -1
	fx = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fx
	fy = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fy
	aP = c + e
	dw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(dw) < 3 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(dx) <= 2 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	E = *(*int64)(unsafe.Add(a, uint32(c+dy)+16))
	if E == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(E) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
q:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fA
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	dA = U & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(dA)
	fB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = at
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fE
	Fn1682(m, b+792, b+672, b+656, b+640)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bK = i
	bL = j
	bM = k
	goto y
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b2
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+1320)) = gc
	gd = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(gd, float64(0)) != 0 {
		goto ak
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V&-129 == 67 {
		goto z
	}
	if V < 6 {
		goto z
	}
	ge = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = base.I32_trunc_sat_f64_u(ge)
	bp = 0
	if base.B2i32(V == 7)&base.B2i32(bo == bp) == bp {
		goto as
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	Fn2501(m, 42, 39408)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[22]))))
	aF = bq * 12
	ak = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[23])))
	cZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[24])))
	if uint32(cZ) <= uint32(ak) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[23]))) = ak + br
	c0 = *(*int32)(unsafe.Add(a, _consts[25]))
	c1 = 72
	*(*uint8)(unsafe.Add(a, uint32(c0+int32(uint32(ak)>>4)))) = uint8(c1)
	W = ak
au:
	c3 = 0
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	al = bs + W
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 4
	bt = W + 16
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	base.MemoryFill(m, bs+bt, int32(0), int32(32))
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = base.F64_convert_i32_u(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	er = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = er
	Fn2578(m, g, 3, b+432)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = et
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am&-129 == 67 {
		goto A
	}
	if am < 6 {
		goto A
	}
	gf = *(*float64)(unsafe.Add(a, uint32(l2)))
	bu = 0
	if base.B2i32(am == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gf) == bu) == bu {
		goto av
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	Fn2501(m, 42, 31696)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto g
at:
	c2 = Fn2503(m, br, 72)
	a = m.M
	W = c2
	goto au
av:
	if am != 33 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ev
	Fn1008(m, b+1096, b+400)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 72
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1096))
	aG = base.I32_trunc_sat_f64_u(gg)
	*(*float64)(unsafe.Add(a, uint32(b)+1288)) = base.F64_convert_i32_u(aG)
	bv = c + aG
	c8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if c8 == 0 {
		aa = i
		ab = j
		ac = k
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gh = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = 0
	an = c + aG
	aJ = c + bo
	l = i
	n = j
	aK = k
	au = float64(0)
	X = aI
	bw = bv
	t = aI
ay:
	if X <= -1 {
		goto az
	}
	o = aK
	L = X
aA:
	if 2147483646 < uint32(L) {
		goto B
	}
	if base.F64_ne(au, base.F64_convert_i32_u(L)) != 0 {
		goto B
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(c9) <= uint32(L) {
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(da) <= uint32(L) {
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(an)+4))
	C = *(*int64)(unsafe.Add(a, uint32(c+db+L<<3)))
	if C == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(C) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = C
s:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eC
aC:
	eD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eE
	if base.B2i32(aH&-129 == 67)|(base.B2i32(aH < 6)|base.B2i32(aH == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gh) == aI)) == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	Fn2501(m, 42, 37512)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto g
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ex
	Fn1146(m, b+1096, b+416, 3)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	if base.F64_gt(au, float64(0)) != 0 {
		goto aE
	}
	aL = 0
aF:
	o = aL
	L = aL
	goto aA
aE:
	aL = -1
	goto aF
r:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b5
	goto s
B:
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+1064)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b4
	Fn1121(m, l0, b+384, b+368)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aC
aB:
	if C&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
		bx = b + 1080
		*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1080)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto s
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eI
	Fn1141(m, b+1256, b+352, b+336)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if df != 0 {
		goto aG
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1256))
	if base.I32_trunc_sat_f64_u(gi) == 0 {
		O = l
		P = n
		Z = t
		goto d
	}
aG:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b6
	b7 = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b6
	Fn1139(m, b+1048, b+320, b+304, -2091850227)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eL
	if 1 < uint64(aX+-1) {
		goto aH
	}
	co = *(*float64)(unsafe.Add(a, uint32(l0)))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto C
	}
	O = l
	P = n
	Z = t
d:
	bB = X + 1
	if bB < X {
		goto aI
	}
	aO = bB
aJ:
	cq = base.F64_convert_i32_s(aO)
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(cq, base.F64_convert_i32_u(dt)) != 0 {
		l = O
		n = P
		aK = o
		au = cq
		X = aO
		bw = an
		t = Z
		goto ay
	}
	aa = O
	ab = P
	ac = o
	goto c
C:
	di = *(*int32)(unsafe.Add(a, uint32(b)+1280))
	if di != 1 {
		goto aK
	}
	switch V + -67 {
	case 0:
		goto D
	case 1, 2, 3, 4:
		goto aL
	case 5:
		goto aM
	default:
	}
	if V == 195 {
		goto D
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eV
	Fn1121(m, b+1000, b+176, b+160)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eX
	y = n
t:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b9
	a0 = base.F64_convert_i32_s(t)
	if t <= -1 {
		goto aN
	}
	Y = l
	ap = t
aO:
	if 2147483646 < uint32(ap) {
		goto E
	}
	if base.F64_ne(a0, base.F64_convert_i32_u(ap)) != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fd
	Fn2578(m, W, ap, b+96)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ff
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fw
	Fn1275(m, b+936, b+80, b+64, b+48, b+32, b+16, t, l3)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bz = t + 1
	if bz < t {
		goto aQ
	}
	bA = bz
aR:
	O = Y
	P = y
	Z = bA
	goto d
aH:
	if aX == 0 {
		O = l
		P = n
		Z = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eN
	dh = Fn2487(m, b+288)
	a = m.M
	if dh == 0 {
		O = l
		P = n
		Z = t
		goto d
	}
	goto C
F:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fb
	y = ao
	goto t
e:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e9
	goto F
u:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b8
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e7
	Fn1086(m, b+1352, b+240, b+224)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	y = n
	goto t
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e1
	Fn1121(m, b+984, b+272, b+256)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e3
	y = n
	goto t
aM:
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1272))
	if base.F64_gt(ad, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) == 0 {
		goto G
	}
	ao = n
	N = base.I32_trunc_sat_f64_u(ad)
aS:
	if 2147483646 < uint32(N) {
		goto H
	}
	if base.F64_ne(ad, base.F64_convert_i32_u(N)) != 0 {
		goto H
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(dj) <= uint32(N) {
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(dk) <= uint32(N) {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	D = *(*int64)(unsafe.Add(a, uint32(c+dl+N<<3)))
	if D == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(D) {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = D
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	if base.F64_gt(ad, float64(0)) != 0 {
		goto aU
	}
	aM = 0
aV:
	ao = aM
	N = aM
	goto aS
aU:
	aM = -1
	goto aV
H:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eR
	Fn1121(m, b+1336, b+208, b+192)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto F
aT:
	if D&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = ao
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
		by = b + 1016
		*(*int64)(unsafe.Add(a, uint32(by)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(by))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto e
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	if base.F64_gt(a0, float64(0)) != 0 {
		goto aW
	}
	aN = 0
aX:
	Y = aN
	ap = aN
	goto aO
aW:
	aN = -1
	goto aX
E:
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+952)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fk
	Fn1126(m, b+968, b+144, b+128, b+112)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	goto aP
aQ:
	bA = 2147483647
	goto aR
aI:
	aO = 2147483647
	goto aJ
p:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cc
	goto q
ar:
	if E&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
		dz = U & 1
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(dz)
		bC = b + 824
		*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+824)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto q
m:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cl
	goto n
l:
	fN = *(*int64)(unsafe.Add(a, uint32(d)))
	if fN != 0 {
		goto aY
	}
	if aQ == 0 {
		aa = i
		ab = j
		ac = k
		goto c
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	dL = 0
	dM = m.G0
	s = dM - 16
	m.G0 = s
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	gl = *(*float64)(unsafe.Add(a, _consts[56]))
	aT = bH + base.I32_trunc_sat_f64_u(gl)
	dN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(dN) < 5 {
		goto aZ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if 4 < uint32(dO) {
		goto a0
	}
aZ:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cj
	*(*int64)(unsafe.Add(a, uint32(s))) = cj
f:
	dQ = 0
	fO = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, _consts[57])) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, _consts[56])) = fP
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fR
	Fn983(m, b+856, b+528)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	aa = i
	ab = j
	ac = k
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fK
	Fn1088(m, b+1208, b+560)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(dH) < 3 {
		goto v
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(dI) <= 2 {
		goto v
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	G = *(*int64)(unsafe.Add(a, uint32(c+dJ)+16))
	if G == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(G) {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = G
w:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+896))
	if 1 < uint64(ci+-1) {
		goto a2
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+888))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) != 1 {
		ar = w
		goto o
	}
	goto l
ao:
	if F&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
		bF = b + 904
		*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto n
v:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ch
	goto w
a1:
	if G&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
		bG = b + 888
		*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+888)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto w
a2:
	if ci == 0 {
		ar = w
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fM
	dK = Fn2487(m, b+544)
	a = m.M
	if dK == 0 {
		ar = w
		goto o
	}
	goto l
a0:
	dP = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	H = *(*int64)(unsafe.Add(a, uint32(bH+dP)+32))
	if H == 0 {
		ck = 0
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = ck
		*(*int64)(unsafe.Add(a, uint32(s))) = ck
		goto f
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(s))) = H
		goto f
	}
	if H&4398046511104 != 0 {
		Fn2482(m, s, H)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto f
ap:
	bJ = 2147483647
	goto aq
ai:
	a1 = float64(3)
	goto aj
ag:
	dY = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	I = *(*int64)(unsafe.Add(a, uint32(c+dY)))
	if I == 0 {
		cn = 0
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = cn
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = cn
		goto b
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
		goto b
	}
	if I&4398046511104 == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	dZ = U & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(dZ)
	bN = b + 776
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
	goto b
P:
	bO = int32(f6)
	m.G0 = b
	bP = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = b + 772
	bR = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if bR == 0 {
		goto I
	}
	if bQ == 0 {
		goto I
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if d1 == bQ {
		goto a3
	}
	aW = 0
a4:
	if aW != 0 {
		d2 = *(*int32)(unsafe.Add(a, uint32(b)+1468))
		d3 = *(*int32)(unsafe.Add(a, uint32(b)+1464))
		d4 = *(*int32)(unsafe.Add(a, uint32(b)+1460))
		d5 = *(*int32)(unsafe.Add(a, uint32(b)+1456))
		d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1455)))
		d7 = *(*int32)(unsafe.Add(a, uint32(b)+1448))
		d8 = *(*int32)(unsafe.Add(a, uint32(b)+1444))
		d9 = *(*int32)(unsafe.Add(a, uint32(b)+1440))
		ea = *(*int32)(unsafe.Add(a, uint32(b)+1436))
		a2 = aW
		v = d7
		i = ea
		j = d9
		k = d8
		av = d6
		J = d5
		Q = d4
		ae = d3
		aw = d2
		a3 = bP
		goto J
	}
	Fn20(m, aV, bP)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	aW = bR
	goto a4
}
func Fn1595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, V, W, p, q, r, s, c, t, u, d, X, Y int32
	var Z, aa, v, ab, ac, ad, o, w, x, y, z, ae, af, ag int32
	var ah, ai, e, A, B, C, D, E, F, G float64
	var H, f, aj, ak, al, I, g, am, an, ao, J, K, h, ap, aq, L int64
	var N, i, ar, as, O, j, at, au, av, P, k, aw, ax, ay, Q, l int64
	var az, aA, aB, R, n, aC, aD, aE int64
	_ = W
	S = m.G0
	b = S - 464
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T != 6 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ah) != 57656 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[58]))
	switch U {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	W = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, _consts[59]))
	q = base.I32_trunc_sat_f64_u(ai)
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto f
	}
	s = r
g:
	c = p + s
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	e = *(*float64)(unsafe.Add(a, _consts[61]))
	switch l2 {
	case 0:
		goto h
	default:
		w = l2
	case 10:
		goto i
	case 11:
		goto j
	case 12:
		goto k
	}
l:
	x = c + w<<3
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if y == -1 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if z != -1 {
		goto n
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 464
	return
c:
	Fn2501(m, 42, 44344)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	Fn2501(m, 42, 44416)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	s = q
	goto g
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	v = base.I32_trunc_sat_f64_u(e)
	ab = *(*int32)(unsafe.Add(a, uint32(p+v)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	D = base.F64_convert_i32_s(ab)
	E = base.F64_convert_i32_s(t)
	if d != 195 {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = D
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	Fn1562(m, l0, b+320, b+304, b+288)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
j:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	C = base.F64_convert_i32_s(u)
	if d != 195 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = C
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	Fn1562(m, l0, b+224, b+208, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
h:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	A = base.F64_convert_i32_s(t)
	B = base.F64_convert_i32_s(u)
	if d != 195 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = A
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn1562(m, l0, b+128, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
r:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = A
	I = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn1111(m, l0, b+176, b+160, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
q:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = C
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	N = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	Fn1111(m, l0, b+272, b+256, b+240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
p:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = D
	P = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	Fn1111(m, l0, b+368, b+352, b+336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
o:
	if o < 10 {
		w = o
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
n:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	F = base.F64_convert_i32_s(z)
	G = base.F64_convert_i32_s(y)
	if d != 195 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = F
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn1562(m, l0, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
s:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = F
	R = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn1111(m, l0, b+80, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
	goto a
}

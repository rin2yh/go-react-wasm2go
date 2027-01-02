package p111

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p110"
	"unsafe"
)

func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, bd, b, H, l, j, o, p, r, s, I, be, bf, k, bg, i int32
	var bh, f, e, J, bi, c, d, bj, bk, bl, g, bm, bn, bo, bp, bq int32
	var br, h, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, K, L, c8, c9, N, C int32
	var D, t, O, da, db, P, dc, Q, dd, R, S, u, v, w, x, y int32
	var z, T, de, U, df, dg, dh, V, W, E, X, Y, di, F, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr int32
	var q, ds, dt, du, dv, dw, Z, dx, dy, dz, dA, dB, G, dC, dD, dE int64
	var dF, dG, dH, aa, dI, ab, ac, dJ, dK, dL, dM, ad, dN, ae, af, dO int64
	var dP, dQ, dR, ag, dS, ah, ai, dT, dU, dV, dW, aj, dX, ak, al, dY int64
	var dZ, d0, d1, am, d2, an, ao, d3, d4, d5, d6, ap, d7, aq, ar, d8 int64
	var d9, ea, eb, as, ec, at, au, ed, ee, ef, eg, av, eh, aw, ax, ei int64
	var ej, ek, el, ay, em, az, aA, en, eo, ep, eq, aB, er, aC, aD, es int64
	var et, eu, ev, aE, ew, aF, aG, ex, ey, ez, eA, aH, eB, aI, aJ, eC int64
	var eD, eE, eF, aK, eG, aL, aM, eH, eI, eJ, eK, aN, eL, aO, aP, eM int64
	var eN, eO, eP, aQ, eQ, aR, aS, eR, eS, eT, eU, aT, eV, aU, aV, eW int64
	var eX, eY, eZ, aW, e0, aX, aY, e1, e2, e3, e4, aZ, e5, a0, a1, e6 int64
	var e7, e8, e9, a2, fa, a3, a4, fb, fc, fd, fe, a5, ff, a6, a7, fg int64
	var fh, fi, fj, a8, fk, a9, ba, fl, fm, fn, fo, fp, A, fq, fr, fs int64
	var ft, fu, B, fv, fw, fx, fy, fz, bb int64
	var fA, fB, fC, bc, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO float64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ float64
	_, _, _, _, _ = bg, c7, c9, da, dq
	n = 0
	bd = m.G0
	b = bd - 4096
	m.G0 = b
	H = -1
	l = n
	j = n
	o = n
	p = n
	r = n
	s = n
	I = n
h:
	if H == 1 {
		u = l
		v = j
		w = o
		x = p
		y = r
		z = s
		T = I
		goto c
	}
	if 33030144 <= uint32(b+2016) {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(be-(b+2016)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = s
	Fn8678(m, b+2016)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = q
	k = Fn10114(m, l1, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = s
	bg = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = Fn10113(m, i+4235, k)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	e = f + k
	J = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_convert_i32_u(bh)
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	Fn10056(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	bi = Fn10113(m, i+4209, k)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_convert_i32_u(bi)
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	c = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	d = e + 8
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	Fn10056(m, k)
	a = m.M
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ds
	fA = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fA
	bj = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bj != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = dr + -1
	m.G0 = b + 4096
	return
e:
	goto j
a:
	dh = int32(m.ExcTag)
	fz = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dh == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
c:
	if T != 0 {
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(y)))
	U = z + de
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(U)+3056)))
	*(*int64)(unsafe.Add(a, uint32(u))) = fp
	fY = *(*float64)(unsafe.Add(a, uint32(U)+3048))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = A
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9881(m, b+1248, b+72, b+56)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ft
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*int64)(unsafe.Add(a, uint32(v))) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = x
	fZ = *(*float64)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = fZ
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = z
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fy
	Fn9870(m, b+1200, b+40, b+24, b+8)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dw
	Fn9166(m, b+1984, b+1176, 96504, b+1160, 4349184, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = Z
	fB = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fB
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	fC = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dx
	g = b + 1992
	if Z != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dB
	Fn9166(m, b+1968, b+1144, 487960, b+1128, 4349904, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = G
	bc = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = bc
	if G != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dF
	Fn9166(m, b+1936, b+1112, 465008, b+1096, 4349976, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fD = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aa
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dI
	Fn10157(m, b+1920, b+1080, 376, 4350048)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	br = Fn10113(m, i+4211, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(br)
	h = b + 1960
	bs = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if bs != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dM
	Fn9166(m, b+1904, b+1064, 487976, b+1048, 4351128, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fE = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ad
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dN
	Fn10157(m, b+1888, b+1032, 376, 4351200)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	bw = Fn10113(m, i+4212, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if bx != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dR
	Fn9166(m, b+1872, b+1016, 488048, b+1000, 4352136, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fF = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ag
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dS
	Fn10157(m, b+1856, b+984, 376, 4352208)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	bB = Fn10113(m, i+4213, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if bC != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dW
	Fn9166(m, b+1840, b+968, 488064, b+952, 4353144, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fG = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aj
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dX
	Fn10157(m, b+1824, b+936, 376, 4353216)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	bG = Fn10113(m, i+4214, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if bH != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d1
	Fn9166(m, b+1808, b+920, 111680, b+904, 4353792, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fH = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = am
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d2
	Fn10157(m, b+1792, b+888, 376, 4353864)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	bL = Fn10113(m, i+4215, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if bM != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d6
	Fn9166(m, b+1776, b+872, 435512, b+856, 4354440, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fI = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ap
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d7
	Fn10157(m, b+1760, b+840, 376, 4354512)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	bQ = Fn10113(m, i+4216, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if bR != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eb
	Fn9166(m, b+1744, b+824, 212544, b+808, 4355376, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	as = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fJ = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = as
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ec
	Fn10157(m, b+1728, b+792, 376, 4355448)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	bV = Fn10113(m, i+4217, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if bW != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eg
	Fn9166(m, b+1712, b+776, 212672, b+760, 4356312, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	av = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fK = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = av
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eh
	Fn10157(m, b+1696, b+744, 376, 4356384)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	b0 = Fn10113(m, i+4218, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if b1 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = el
	Fn9166(m, b+1680, b+728, 167048, b+712, 4356816, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fL = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ay
	em = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = em
	Fn10157(m, b+1664, b+696, 376, 4356888)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	b5 = Fn10113(m, i+4219, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if b6 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	en = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eq
	Fn9166(m, b+1648, b+680, 488080, b+664, 4357320, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fM = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aB
	er = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = er
	Fn10157(m, b+1632, b+648, 376, 4357392)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	ca = Fn10113(m, i+4220, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cb != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	es = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ev
	Fn9166(m, b+1616, b+632, 3120, b+616, 4357680, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fN = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aE
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ew
	Fn10157(m, b+1600, b+600, 376, 4357752)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	cf = Fn10113(m, i+4221, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cg != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eA
	Fn9166(m, b+1584, b+584, 488104, b+568, 4358040, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fO = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aH
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eB
	Fn10157(m, b+1568, b+552, 376, 4358112)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	ck = Fn10113(m, i+4222, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(ck)
	cl = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cl != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eF
	Fn9166(m, b+1552, b+536, 97256, b+520, 4358688, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fP = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eG
	Fn10157(m, b+1536, b+504, 376, 4358760)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	cp = Fn10113(m, i+4223, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cq != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eK
	Fn9166(m, b+1520, b+488, 488120, b+472, 4359336, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fQ = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eL
	Fn10157(m, b+1504, b+456, 376, 4359408)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	cu = Fn10113(m, i+4224, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cv != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eP
	Fn9166(m, b+1488, b+440, 221528, b+424, 4360056, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fR = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eQ
	Fn10157(m, b+1472, b+408, 376, 4360128)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	cz = Fn10113(m, i+4225, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cA != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eU
	Fn9166(m, b+1456, b+392, 488184, b+376, 4360776, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fS = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eV
	Fn10157(m, b+1440, b+360, 376, 4360848)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	cE = Fn10113(m, i+4226, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cF != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eZ
	Fn9166(m, b+1424, b+344, 348448, b+328, 4361136, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fT = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e0
	Fn10157(m, b+1408, b+312, 376, 4361208)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	cJ = Fn10113(m, i+4227, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cK != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e4
	Fn9166(m, b+1392, b+296, 488208, b+280, 4361496, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fU = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	Fn10157(m, b+1376, b+264, 376, 4361568)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	cO = Fn10113(m, i+4228, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cP != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e9
	Fn9166(m, b+1360, b+248, 435496, b+232, 4362144, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fV = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fa
	Fn10157(m, b+1344, b+216, 376, 4362216)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	cT = Fn10113(m, i+4229, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cU != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fe
	Fn9166(m, b+1328, b+200, 488232, b+184, 4362792, 1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fW = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ff
	Fn10157(m, b+1312, b+168, 376, 4362864)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	cY = Fn10113(m, i+4230, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cZ != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fj
	Fn9166(m, b+1296, b+152, 262536, b+136, 4364304, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	fX = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fk
	Fn10157(m, b+1280, b+120, 376, 4364376)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	c3 = Fn10113(m, i+4231, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(c3)
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if c4 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fo
	Fn9166(m, b+1264, b+104, 317672, b+88, 4365096, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = 0
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[3])) = L
	c8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if K < c8 {
		Q = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = f
	c9 = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	if N <= C {
		O = C
		goto J
	}
	D = C
K:
	if D != 0 {
		goto L
	}
	t = 8
M:
	if t < N {
		D = t
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = t
	O = t
J:
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[5]))
	P = Fn8674(m, db, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[5])) = P
	if P != 0 {
		goto N
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dd = *(*int32)(unsafe.Add(a, _consts[5]))
	R = dd + Q*164 + -164
	S = b + 1196
	if S == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	u = g
	v = h
	w = c
	x = d
	y = e
	z = f
	T = 0
	goto c
N:
	dc = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = dc
	goto f
L:
	t = D << 1
	goto M
O:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	V = int32(fz)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	E = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 1196
	Y = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if Y == 0 {
		goto g
	}
	if X == 0 {
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if di == X {
		goto P
	}
	F = 0
Q:
	if F != 0 {
		dj = *(*int32)(unsafe.Add(a, uint32(b)+4092))
		dk = *(*int32)(unsafe.Add(a, uint32(b)+4088))
		dl = *(*int32)(unsafe.Add(a, uint32(b)+4084))
		dm = *(*int32)(unsafe.Add(a, uint32(b)+4080))
		dn = *(*int32)(unsafe.Add(a, uint32(b)+4076))
		do = *(*int32)(unsafe.Add(a, uint32(b)+4072))
		H = F
		l = dn
		j = do
		o = dm
		p = dl
		r = dk
		s = dj
		I = W
		goto h
	}
	Fn66(m, E, W)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	F = Y
	goto Q
}
func Fn3993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bS, b, bT, bU, bV, f, e, d, bW, bX, bY, z, bZ, b0, b1, b2 int32
	var A, b3, b4, b5, b6, B, b7, b8, b9, ca, C, cb, cc, cd, ce, D int32
	var cf, cg, ch, ci, cj, ck, E, F, cl, cm, cn, co, G, cp, cq, cr int32
	var cs, ct, H, cu, cv, cw, I, cx, cy, cz, cA, cB, cC, cD, J, K int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, L, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var N, O, c9, da, db, P, Q, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var c, dN, dO, R, dP, dQ, S, dR, dS, dT, dU, dV, T, dW, dX, U int64
	var V, dY, dZ, W, X, d0, d1, Y, d2, d3, Z, aa, d4, d5, ab, d6 int64
	var d7, q, d8, ac, d9, ea, ad, eb, ec, ae, af, ed, ee, ef, eg, eh int64
	var ag, ei, ej, ah, ek, el, ai, em, en, eo, aj, ep, eq, ak, er, es int64
	var al, et, am, eu, ev, an, ew, ex, ao, ey, ez, eA, eB, eC, eD, eE int64
	var eF, eG, eH, i, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, ap, aq, ar int64
	var eR, eS, eT, eU, eV, eW, as, eX, eY, eZ, at, au, e0, e1, j, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, av, fb, fc, fd, fe, ff, fg, fh int64
	var aw, ax, fi, fj, ay, az, fk, fl, fm, fn, fo, fp, fq, aA, aB, fr int64
	var fs, aC, aD, ft, fu, fv, fw, fx, fy, fz, aE, aF, fA, fB, aG, aH int64
	var fC, fD, fE, fF, fG, fH, fI, aI, aJ, fJ, fK, fL, fM, fN, fO, fP int64
	var r, fQ, fR, fS, fT, fU, fV, fW, fX, fY, aK, aL, aM, fZ, f0, aN int64
	var aO, f1, f2, aP, f3, f4, f5, f6, f7, f8, f9, aQ, aR, aS, ga, gb int64
	var aT, gc, gd, aU, ge, gf, gg, gh, gi, aV, aW, aX, gj, aY, gk, gl int64
	var gm, k, aZ, a0, gn, gp, gq, gr, a1, gs, gt, gu, gv, a2, a3, s int64
	var a4, gw, gx, a5, gy, gz, gA, l, a6, a7, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, a8, a9, ba, gK, gL, gM, bb, bc, bd, gN, gO, gP, gQ int64
	var be, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl int64
	var hm, bf, bg, bh, hn, ho, hp, hq, t, bi, hr, hs, ht, hu, bj, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, bk, bl, bm, hS, hT, hU, hV, bn, bo, bp int64
	var hW, hX, hY, bq, br, bs, hZ, h0, h1, h2, g, h3, n, h4, h5, h6 int64
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int64
	var io, ip, iq, ir, is, it, iu, o, iv, iw, ix, iy, bt, bu, bv, iz int64
	var iA, iB, iC, u, bw, iD, iE, iF, iG, h, iH, p, iI, iJ, iK, iL int64
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int64
	var i2, i3, bx, by, bz, i4, i5, i6, i7, bA, bB int64
	var i8, bC, bD, bE, bF, i9, ja, jb, bG, bH, bI, jc, jd, je, bJ, jf float64
	var bK, jg, jh, ji, bL, bM, bN, bO, bP, bQ, v, w, bR, x, y float64
	bS = m.G0
	b = bS - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bT-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dO
	Fn10157(m, b+3552, b+1872, 125304, 5720496)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(i8)
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bW + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695142524388376576
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bO
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bp
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hY
	Fn10157(m, b+5616, b+704, 747848, 5721000)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bq
	Fn3992(m, b+3392, l1, b+688)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bs+-1) {
		goto L
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto i
	}
j:
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iG
	Fn10157(m, b+5616, b+528, 747848, 5721288)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iH
	if h == 0 {
		goto M
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		p = h
		y = x
		goto k
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		p = h
		y = x
		goto k
	}
M:
	p = 67
	y = float64(802032)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = p
	if p&4294967167 != 67 {
		goto N
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iJ
O:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iO&4294967167 != 67 {
		goto P
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iQ
Q:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iW
	Fn10157(m, b+3472, b+480, 724936, 5721360)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iY
	Fn9896(m, b+3456, b+464)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if iZ&4294967167 != 67 {
		goto R
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = i1
l:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = by
	bz = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695136064757563392
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4695137232988667904
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i7
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bA
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bB
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bO = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bL
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ba
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gM
	Fn10157(m, b+5616, b+1040, 747848, 5721504)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bb
	Fn3992(m, b+3344, l1, b+1024)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bd+-1) {
		goto S
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto o
	}
p:
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hu
	Fn10157(m, b+5616, b+864, 747848, 5721792)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bj
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hv
	if bj&4294967167 != 67 {
		goto T
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hx
U:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hC&4294967167 != 67 {
		goto V
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hE
W:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hK
	Fn10157(m, b+3488, b+816, 725136, 5721864)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hM
	Fn9896(m, b+3472, b+800)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hN&4294967167 != 67 {
		goto X
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hP
Y:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bl
	bm = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695137439147098112
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4695137232988667904
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hV
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bn
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bo
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bL = float64(127448)
	goto n
d:
	a5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(P)
	Q = e + P
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[8]))))
	ji = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gA
	Fn10157(m, b+3488, b+368, 473728, 5720856)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = l
	a6 = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gE
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gF&4294967167 != 67 {
		goto Z
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gH
aa:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695135446282272768
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bK
	aX = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aX
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gj
	aY = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(N)
	O = e + N
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gk
	jg = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jg
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gm
	Fn10157(m, b+3424, b+1696, 212688, 5722800)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = k
	aZ = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aZ
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gr
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jh
	if a1&4294967167 != 67 {
		goto ab
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gt
ac:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = a3
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = s
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a4
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a4
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bK = float64(802592)
	goto r
ad:
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gd
	Fn10157(m, b+5616, b+1568, 747848, 5722944)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aU
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ge
	if aU&4294967167 != 67 {
		goto ae
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gg
af:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4695142799266283520
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aS
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gb
	aT = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aS
	c6 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c6 != 0 {
		goto ad
	}
	goto b
t:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4695142180790992896
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f9
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4607182418800017408
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aP
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f3 != aP {
		goto ai
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jf, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f2
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto u
w:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695140737681981440
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f0
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto w
al:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fj
	Fn10157(m, b+5616, b+1376, 444352, 5722080)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ay
	cM = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cM == 0 {
		goto am
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fl
	Fn10157(m, b+3520, b+1344, 722640, 5722152)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fm&4294967167 != 67 {
		goto an
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = fo
ao:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695138607378202624
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695137920183435264
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fh
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto x
e:
	bL = float64(127432)
	goto n
aq:
	if q == 0 {
		goto e
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ff
	cJ = Fn10003(m, b+1056)
	a = m.M
	if cJ != 0 {
		goto q
	}
	goto e
f:
	bO = float64(127440)
	goto h
ar:
	if Z == 0 {
		goto f
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fd
	cI = Fn10003(m, b+720)
	a = m.M
	if cI != 0 {
		goto m
	}
	goto f
as:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eU
	Fn10157(m, b+3536, b+400, 473728, 5720712)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cB != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jb = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cC = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jb))))
	bG = base.F64_convert_i32_u(cC)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bG
	bI = bG
au:
	if base.F64_eq(bI, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eE
	I = e + l1
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(I)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eF
	ja = *(*float64)(unsafe.Add(a, uint32(I)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = ja
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eH
	Fn10157(m, b+3472, b+64, 45304, 5720640)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eL
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eM&4294967167 != 67 {
		goto av
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eO
aw:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aq
	ar = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695134759087505408
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695135240123842560
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eC
	Fn9072(m, b+5616, b+80)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cs
az:
	if H != 105 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = am
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ev
	an = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = am
	cu = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cu == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ex
	Fn10157(m, b+5616, b+1824, 747848, 5722872)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ao
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ey
	if ao&4294967167 != 67 {
		goto ah
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eA
	goto t
K:
	if f != 195 {
		goto aA
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = cn
aB:
	if G != 117 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aj
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eq
	ak = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aj
	cp = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cp == 0 {
		goto b
	}
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = es
	Fn10157(m, b+5616, b+1760, 212688, 5722728)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = al
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = et
	if base.I32_wrap_i64(al) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cr = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i9))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cr)
	goto u
J:
	if f != 195 {
		goto aC
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = cj
aD:
	F = E & 65535
	if F == 105 {
		goto ag
	}
	if F != 110 {
		goto b
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ag
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ej
	ah = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ag
	cl = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cl == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = el
	Fn10157(m, b+5616, b+1504, 748272, 5722656)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ai
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = em
	if ai&4294967167 != 67 {
		goto ak
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eo
	goto w
I:
	if f != 195 {
		goto aE
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = cd
aF:
	if D != 105 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ac
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ea
	ad = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ac
	cf = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cf == 0 {
		goto b
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ec
	Fn10157(m, b+5616, b+1440, 444352, 5721936)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ae
	ch = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if ch == 0 {
		goto al
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ee
	Fn10157(m, b+3520, b+1408, 142880, 5722008)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ef&4294967167 != 67 {
		goto ap
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eh
	goto x
E:
	if f != 195 {
		goto aG
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = b9
aH:
	if C != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aa
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d5
	ab = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	cb = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cb == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d7
	Fn10157(m, b+5616, b+1072, 723208, 5721432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = q
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d8
	if 1 < uint64(q+-1) {
		goto aq
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = b5
aJ:
	if B != 116 {
		goto b
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = X
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d1
	Y = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	b7 = Fn10130(m, b+768, b+752)
	a = m.M
	if b7 == 0 {
		goto b
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d3
	Fn10157(m, b+3536, b+736, 723208, 5720928)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(Z+-1) {
		goto ar
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = b1
aL:
	if A != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = T
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	U = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	b3 = Fn10130(m, b+432, b+416)
	a = m.M
	if b3 != 0 {
		goto as
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = V
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	W = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	b4 = Fn10130(m, b+160, b+144)
	a = m.M
	if b4 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695142524388376576
	goto c
G:
	if f != 195 {
		goto aM
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = bX
aN:
	if z != 105 {
		goto b
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = R
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dQ
	S = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	bZ = Fn10130(m, b+128, b+112)
	a = m.M
	if bZ == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dS
	Fn10157(m, b+3536, b+96, 232304, 5720568)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dT&4294967167 != 67 {
		goto ax
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dV
	goto z
aM:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	z = bY
	goto aN
aK:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = b2
	goto aL
aI:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = b6
	goto aJ
aG:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = ca
	goto aH
aE:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = ce
	goto aF
aC:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = ck
	goto aD
aA:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = co
	goto aB
ay:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = ct
	goto az
av:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eQ
	Fn9072(m, b+5616, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(J)
	K = e + J
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[10]))))
	jc = *(*float64)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eZ
	Fn10157(m, b+3456, b+272, 473728, 5720784)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e1
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e5
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e6&4294967167 != 67 {
		goto aO
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e8
aP:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fb
	jd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4694888880799744000
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(as) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bH) != 1 {
		goto d
	}
	goto y
at:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eW
	Fn9872(m, b+3520, b+384)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	as = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if as != 1 {
		goto aQ
	}
	bI = bH
	goto au
aO:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fa
	Fn9072(m, b+5616, b+176)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto aP
am:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fs
	Fn10157(m, b+5616, b+1312, 444352, 5722224)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aC
	cQ = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cQ == 0 {
		goto aR
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fu
	Fn10157(m, b+3520, b+1280, 206696, 5722296)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fv&4294967167 != 67 {
		goto aS
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = fx
aT:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695139294572969984
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fq
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto ao
aR:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fB
	Fn10157(m, b+5616, b+1248, 444352, 5722368)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aG
	cU = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cU == 0 {
		goto aU
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fD
	Fn10157(m, b+3520, b+1216, 137896, 5722440)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fE&4294967167 != 67 {
		goto aV
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = fG
aW:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695139913048260608
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fz
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	L = e + l1
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fJ
	je = *(*float64)(unsafe.Add(a, uint32(L)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = je
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fL
	Fn10157(m, b+3504, b+1184, 444352, 5722512)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fP
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if r == 0 {
		goto A
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if r != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bJ
aY:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fU&4294967167 != 67 {
		goto aZ
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = fW
a0:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4694891698298290176
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fI
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aW
A:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fR
	Fn10157(m, b+3472, b+1136, 444352, 5722584)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fT
	goto aY
aZ:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fY
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto a0
v:
	bK = float64(802640)
	goto r
ai:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f7
	c3 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 1 {
		goto s
	}
	goto v
ae:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gi
	Fn9072(m, b+5616, b+1552)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto af
ab:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gv
	Fn9072(m, b+2912, b+1616)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto ac
Z:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gJ
	Fn9072(m, b+5616, b+288)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto aa
o:
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gQ
	Fn10157(m, b+5616, b+992, 747848, 5721576)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = be
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gR
	if be&4294967167 != 67 {
		goto a1
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gT
a2:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if gY&4294967167 != 67 {
		goto a3
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = g0
a4:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g6
	Fn10157(m, b+3488, b+944, 725136, 5721648)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g8
	Fn9896(m, b+3472, b+928)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if g9&4294967167 != 67 {
		goto a5
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hb
a6:
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hh
	Fn10157(m, b+3440, b+896, 760424, 5721720)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hi&4294967167 != 67 {
		goto a7
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hk
a8:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bg
	bh = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695137439147098112
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695136820671807488
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hq
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = t
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bi
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bi
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bd == 0 {
		goto p
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gO
	dh = Fn10003(m, b+1008)
	a = m.M
	if dh == 0 {
		goto p
	}
	goto o
a1:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gV
	Fn9072(m, b+5616, b+976)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto a2
a3:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g2
	Fn9072(m, b+5616, b+960)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a4
a5:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hd
	Fn9072(m, b+5616, b+912)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a6
a7:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hm
	Fn9072(m, b+5616, b+880)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a8
T:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hz
	Fn9072(m, b+5616, b+848)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto U
V:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hG
	Fn9072(m, b+5616, b+832)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto W
X:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hR
	Fn9072(m, b+5616, b+784)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto Y
i:
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h2
	Fn10157(m, b+5616, b+656, 747848, 5721072)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h3
	if g == 0 {
		goto a9
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if g != 7 {
		n = g
		w = v
		goto B
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		n = g
		w = v
		goto B
	}
a9:
	n = 67
	w = float64(802032)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = n
	if n&4294967167 != 67 {
		goto ba
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h5
bb:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ia&4294967167 != 67 {
		goto bc
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ic
bd:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ij
	Fn10157(m, b+3472, b+608, 724936, 5721144)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = il
	Fn9896(m, b+3456, b+592)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if im&4294967167 != 67 {
		goto be
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = io
bf:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iu
	Fn10157(m, b+3424, b+560, 760424, 5721216)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if o == 0 {
		goto bg
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if o != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bR) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4695137026830237696
bh:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iw
bi:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bu
	bv = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695136064757563392
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695136820671807488
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iC
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = u
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bw
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bw
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bs == 0 {
		goto j
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h0
	dy = Fn10003(m, b+672)
	a = m.M
	if dy == 0 {
		goto j
	}
	goto i
ba:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h7
	Fn9072(m, b+5616, b+640)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bb
bc:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ie
	Fn9072(m, b+5616, b+624)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bd
be:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iq
	Fn9072(m, b+5616, b+576)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bf
bj:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iy
	Fn9072(m, b+2912, b+544)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	if o&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iL
	Fn9072(m, b+5616, b+512)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto O
P:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iS
	Fn9072(m, b+5616, b+496)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto Q
R:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i3
	Fn9072(m, b+5616, b+448)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4048(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dV, b, dW, dX, c, e, dY, dZ, d0, d1, bd, d2, au, d3, av, be int32
	var J, bf, af, d4, d5, d6, d7, d8, d9, ag, ea, eb, ec, ed, ee, ef int32
	var eg, bg, aw, ah, ax, eh, bh, n, E, ay, az, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, es, et, eu, ai, ev, ew, F, ex, f, bi, bj int32
	var ey, aA, ez, bk, bl, bm, p, bn, aB, eA, eB, eC, eD, eE, eF, eG int32
	var eH, aC, eI, bo, bp, q, bq, aD, eJ, eK, eL, eM, eN, eO, eP, br int32
	var bs, G, eQ, bt, eR, eS, K, aj, eT, j, bu, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, bv, bw, r, bx, aE, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var aF, fa, by, ak, fb, fc, fd, bz, al, bA, bB, aG, fe, ff, L, bC int32
	var bD, fg, fh, fi, bE, bF, bG, bH, bI, fj, bJ, bK, fk, fl, bL, fm int32
	var bM, N, bN, am, fn, fo, fp, fq, fr, fs, an, ft, fu, fv, fw, fx int32
	var fy, fz, bO, aH, ao, O, fA, aI, aJ, i, s, aK, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, aL, fK, aM, fL, fM, fN, g, bP, bQ, fO, aN int32
	var fP, bR, bS, bT, t, bU, aO, fQ, fR, fS, fT, fU, fV, fW, bV, bW int32
	var H, fX, bX, fY, fZ, P, ap, f0, k, bY, f1, f2, f3, f4, bZ, f5 int32
	var f6, f7, f8, aP, f9, ga, gb, h, b0, b1, gc, aQ, gd, b2, b3, b4 int32
	var u, b5, aR, ge, gf, gg, gh, gi, gj, gk, gl, aS, gm, b6, aq, gn int32
	var gp, gq, b7, ar, b8, b9, aT, gr, gs, Q, ca, cb, gt, gu, gv, cc int32
	var cd, ce, cf, cg, gw, ch, ci, gx, gy, cj, gz, ck, gA, gB int32
	var d, cl, gC, gD, gE, gF, gG, gH, gI, gJ, cm, cn, as, gK, gL, gM int64
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, v, co, cp, gW, gX, gY, gZ int64
	var g0, g1, cq, g2, g3, cr, cs, g4, g5, g6, g7, g8, g9, ha, ct, cu int64
	var cv, cw, I, cx, cy, hb, hc, hd, he, aU, hf, hg, R, cz, hh, hi int64
	var hj, hk, w, hl, aV, cA, hm, hn, aW, ho, hp, hq, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, cB, hH, hI, hJ int64
	var hK, hL, hM, cC, hN, hO, hP, cD, cE, hQ, hR, x, hS, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, cF, aX, h6, cG, h7, h8 int64
	var cH, aY, cI, h9, ia, ib, ic, id, ie, ig, ih, ii, cJ, ij, ik, il int64
	var im, in, io, ip, iq, cK, cL, cM, cN, ir, aZ, cO, cP, is, it, a0 int64
	var iu, y, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int64
	var iJ, iK, iL, cQ, cR, iM, cS, iN, iO, iP, iQ, iR, iS, iT, cT, iU int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, cU, i4, i5, i6, i7, i8, i9 int64
	var ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp int64
	var jq, jr, js, jt, ju, jv, jw, cV, jx, cW, jy, jz, jA, jB, jC, jD int64
	var z, cX, cY, jE, jF, jG, jH, jI, jJ, cZ, jK, jL, jM, jN, jO, S int64
	var c0, jP, jQ, jR, c1, c2, jS, jT, jU, T, c3, jV, jW, jX, c4, jY int64
	var A, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, c5, a1 int64
	var kc, c6, kd, c7, ke, c8, a2, c9, kf, kg, da, kh, ki, kj, kk, kl int64
	var km, kn, ko, kp, db, kq, kr, ks, kt, ku, kv, dc, dd, kw, kx, de int64
	var df, dg, dh, ky, a3, di, dj, kz, kA, kB, kC, a4, kD, kE, U, dk int64
	var kF, kG, kH, kI, kJ, B, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT int64
	var kU, kV, kW, kX, kY, kZ, k0, k1, dl, dm, k2, dn, k3, k4, k5, k6 int64
	var k7, k8, k9, la, lb, do, lc, ld, le, lf, lg, lh, li, lj, lk, ll int64
	var lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB int64
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, dp int64
	var dq, dr, at, ds, dt, lR, lS, lT, lU, lV int64
	var lW, du, a5, o, dv, dw, lX, lY, dx, dy, lZ, V, l3, dz, l4, W float64
	var l5, dA, l6, a6, dB, dC, a7, dD, l7, X, l8, l9, ma, a8, Y, mb float64
	var dE, dF, Z, mc, md, aa, me, mf, dG, mg, mh, C, ab, mi, mj, dH float64
	var a9, dI, mk, dJ, dK, dL, dM, l, ba, dN, ml, mm, mn, dO, mo, mp float64
	var mq, mr, ms, bb, dP, ac, mt, dQ, dR, mu, mv, dS, mw, mx, my, ad float64
	var mz, mA, D, ae, mB, mC, dT, bc, dU, mD float64
	_, _, _, _ = d6, ed, fp, fw
	dV = m.G0
	b = dV - 4544
	m.G0 = b
	if 33030144 <= uint32(b+2480) {
		goto M
	}
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dW-(b+2480)) < 131073 {
		goto M
	}
	Fn8678(m, b+2480)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
M:
	d = 0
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
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	e = c + l1
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	lW = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cl
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gC
	Fn10157(m, b+2432, b+1840, 721928, 5514864)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gE
	Fn10157(m, b+2416, b+1824, 722080, 5514936)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gG
	Fn10157(m, b+2400, b+1808, 710072, 5515008)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gI
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = c + d1
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+1616)))
	du = *(*float64)(unsafe.Add(a, uint32(bd)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gJ
	Fn9120(m, b+4528, 2)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cn
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = as
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cm
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gN
	Fn9876(m, l0, b+1792, b+1776, b+1760, b+1744)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	a5 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.I64_extend_i32_u(au) & 255
	o = base.F64_convert_i32_u(l1)
	if 1 < uint32((au+-1)&255) {
		goto ax
	}
	dv = float64(0)
	if base.F64_gt(a5, dv)|base.F64_lt(a5, dv) == 1 {
		goto N
	}
O:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cV
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jx
	bM = 0
	cW = cV & 4294967295
	if cW != 7 {
		an = bM
		goto n
	}
	mk = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	N = base.I32_trunc_sat_f64_u(mk)
	bN = c + N
	am = int32(*(*uint16)(unsafe.Add(a, uint32(bN)+6)))
	if am == 0 {
		an = N
		goto n
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jz
	fn = Fn9094(m, b+768)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn != 0 {
		an = N
		goto n
	}
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[2]))
	fr = *(*int32)(unsafe.Add(a, _consts[14]))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fq+fr+am*24)+22)))
	if fs == 0 {
		goto ay
	}
	an = N
n:
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jB
	Fn8826(m, b+4528, b+752)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jD
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	fu = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dJ))))
	bO = bM
	dK = dJ
	aH = fu
	ao = an
	O = 65536
az:
	fA = *(*int32)(unsafe.Add(a, _consts[15]))
	if aH == 0 {
		goto o
	}
	aI = c + ao
	aJ = c + base.I32_trunc_sat_f64_u(dK)
	i = 0
	s = bO + c + 9
	aK = c
aA:
	if O != 65536 {
		goto aB
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(fB) <= uint32(i) {
		goto p
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(fC) <= uint32(i) {
		goto p
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	z = *(*int64)(unsafe.Add(a, uint32(aK+fD)))
	if z == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(z) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
q:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jF
aD:
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+6)))
	if O == fG {
		goto f
	}
	if cW != 7 {
		goto aE
	}
	fH = *(*int32)(unsafe.Add(a, _consts[15]))
	if fH == fA {
		goto f
	}
aE:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jJ
	Fn9434(m, b+1960, b+736, b+720)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	if 1 < uint64(cZ+-1) {
		goto aF
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1960))
	dM = float64(0)
	if base.F64_gt(dL, dM)|base.F64_lt(dL, dM) == 1 {
		goto f
	}
c:
	cj = i + 1
	if aH != cj {
		i = cj
		s = s + 12
		aK = aK + 8
		goto aA
	}
o:
	gz = *(*int32)(unsafe.Add(a, uint32(e)))
	ck = c + gz
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[16]))))
	mD = *(*float64)(unsafe.Add(a, uint32(ck)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = mD
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = at
	ds = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ds
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lS
	lU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lV
	Fn9933(m, b+4528, b+64, b+48, b+32, b+16, b)
	a = m.M
	gA = m.ExcPending
	if gA == 0 {
		m.G0 = b + 4544
		return
	}
a:
	return
aG:
	Fn10017(m, 42, 96824)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = o
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	dw = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(av)
	be = 0
	if av != 7 {
		ag = be
		goto r
	}
	J = base.I32_trunc_sat_f64_u(dw)
	bf = c + J
	af = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+6)))
	if af == 0 {
		ag = J
		goto r
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gR
	d4 = Fn9094(m, b+1712)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 != 0 {
		ag = J
		goto r
	}
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[2]))
	d8 = *(*int32)(unsafe.Add(a, _consts[14]))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+d8+af*24)+22)))
	if d9 == 0 {
		goto aH
	}
	ag = J
r:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gT
	Fn8826(m, b+4528, b+1696)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gV
	lX = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	eb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lX))))
	bg = be
	aw = ag
	ah = 65536
	ax = eb
aI:
	eh = *(*int32)(unsafe.Add(a, _consts[15]))
	if ax == 0 {
		goto o
	}
	bh = c + aw
	n = 0
	E = bg + c + 9
	ay = c
aJ:
	if ah != 65536 {
		goto aK
	}
	lY = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	az = c + base.I32_trunc_sat_f64_u(lY)
	ei = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(ei) <= uint32(n) {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(ej) <= uint32(n) {
		goto s
	}
	ek = *(*int32)(unsafe.Add(a, uint32(az)+4))
	v = *(*int64)(unsafe.Add(a, uint32(ay+ek)))
	if v == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(v) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = v
t:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gX
aM:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+6)))
	if ah == en {
		goto g
	}
	if av != 7 {
		goto aN
	}
	eo = *(*int32)(unsafe.Add(a, _consts[15]))
	if eo == eh {
		goto g
	}
aN:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g1
	Fn9434(m, b+2176, b+1680, b+1664)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(cq+-1) {
		goto aO
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto g
	}
b:
	bL = n + 1
	if ax != bL {
		n = bL
		E = E + 12
		ay = ay + 8
		goto aJ
	}
	goto o
ax:
	if au&255 == 0 {
		goto O
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gP
	d3 = Fn10003(m, b+1728)
	a = m.M
	if d3 == 0 {
		goto O
	}
	goto N
aH:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[2]))
	ef = *(*int32)(unsafe.Add(a, _consts[14]))
	eg = *(*int32)(unsafe.Add(a, uint32(ee+ef+af*24)+8))
	bg = eg + 8
	aw = J
	ah = af
	ax = ec
	goto aI
aP:
	Fn10017(m, 42, 96824)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cp
	goto t
aK:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(E+-1))))
	if el&4 == 0 {
		goto b
	}
	co = int64(*(*uint8)(unsafe.Add(a, uint32(E))))
	if co == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = co
	em = *(*int32)(unsafe.Add(a, uint32(E+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(em)
	goto aM
aL:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto t
g:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cs
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cr
	Fn8774(m, b+4528, b+1632, b+1616)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	lZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.F64_ne(lZ, float64(0)) != 0 {
		goto aQ
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if g6&4294967167 != 67 {
		goto aR
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g8
aS:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 4694607337103556608
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4683926956029247488
	Fn10143(m, b+2336, 3, b+2128)
	a = m.M
	cw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cw
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = I
	cx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = I
	cy = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = I
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hc
	Fn9118(m, b+2112, b+848, b+832, b+816, b+800)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = he
	Fn10015(m, b+784)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if cq == 0 {
		goto b
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g3
	eq = Fn10003(m, b+1648)
	a = m.M
	if eq == 0 {
		goto b
	}
	goto g
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = o
	V = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = V
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	aU = base.I64_extend_i32_u(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aU
	if ai != 7 {
		goto aT
	}
	if aw != base.I32_trunc_sat_f64_u(V) {
		goto u
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+6)))
	if ah != ev {
		goto u
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(E+-1))))
	if ew&1 != 0 {
		goto u
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hg
	F = b + 2336
	ex = m.G0
	f = ex - 48
	m.G0 = f
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	l3 = *(*float64)(unsafe.Add(a, uint32(b+1488)))
	bj = bi + base.I32_trunc_sat_f64_u(l3)
	ey = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aA = bi + ey
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+6)))
	if ez != 0 {
		goto aU
	}
	bk = aA + n*20
	dz = *(*float64)(unsafe.Add(a, uint32(bk)+8))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(bk)+17)))
	if R != 58 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = R
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = dz
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = R
	cz = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cz
	*(*int64)(unsafe.Add(a, uint32(f))) = cz
	Fn10127(m, f+32, f)
	a = m.M
	hh = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(F))) = hi
P:
	m.G0 = f + 48
aW:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(cB+-1) {
		goto aX
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto Q
	}
	goto b
aR:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ha
	Fn9072(m, b+4528, b+864)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto aS
h:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hG
	goto aW
i:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hC
	Fn9878(m, b+4528, b+1520, b+1504)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hE
	goto h
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = V
	goto i
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = V
	if ai != 72 {
		goto aY
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if hk != 1 {
		goto i
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.F64_gt(W, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(W, float64(4.294967296e+09)) == 0 {
		goto R
	}
	p = base.I32_trunc_sat_f64_u(W)
aZ:
	if 2147483646 < uint32(p) {
		goto S
	}
	if base.F64_ne(W, base.F64_convert_i32_u(p)) != 0 {
		goto S
	}
	bn = base.I32_trunc_sat_f64_u(V)
	aB = c + bn
	eA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(eA) <= uint32(p) {
		goto j
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(eB) <= uint32(p) {
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	w = *(*int64)(unsafe.Add(a, uint32(c+eC+p<<3)))
	if w == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(w) {
		goto a0
	}
	aW = 1
	a6 = base.F64_reinterpret_i64(w)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = a6
	goto h
aU:
	bl = n << 3
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(aA+n+bl&-64))))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = hj
	l4 = *(*float64)(unsafe.Add(a, uint32(aA+bl+n&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(F))) = l4
	goto P
aV:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(F))) = dz
	goto P
aY:
	if ai&127 != 67 {
		goto i
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if hs != 1 {
		goto i
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hw
	Fn9060(m, b+4528, b+1600, b+1584)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hy
	goto h
R:
	if base.F64_gt(W, float64(0)) != 0 {
		goto a1
	}
	bm = 0
a2:
	p = bm
	goto aZ
a1:
	bm = -1
	goto a2
S:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hr
	Fn9878(m, b+2288, b+1568, b+1552)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto h
j:
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(bn)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cA
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hm
	Fn9424(m, b+4528, b+1536, p)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	l6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	aW = hn
	a6 = l6
	goto T
a0:
	if w&4398046511104 == 0 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	l5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	aV = hl
	dA = l5
a4:
	if base.I32_wrap_i64(aV) != 0 {
		aW = aV
		a6 = dA
		goto T
	}
	goto j
a3:
	aV = int64(uint64(w)>>43) & 255
	dA = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto a4
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = o
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hM
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	a7 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.I64_extend_i32_u(aC) & 255
	if 1 < uint32((aC+-1)&255) {
		goto a5
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	dD = float64(0)
	if base.F64_gt(a7, dD)|base.F64_lt(a7, dD) != 1 {
		a0 = cC
		goto v
	}
	cE = cC
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = o
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hQ
	l7 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = l7
	bo = base.I32_wrap_i64(cE)
	if bo != 72 {
		goto a7
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if hR != 1 {
		goto w
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.F64_gt(X, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(X, float64(4.294967296e+09)) == 0 {
		goto U
	}
	q = base.I32_trunc_sat_f64_u(X)
a8:
	if 2147483646 < uint32(q) {
		goto V
	}
	if base.F64_ne(X, base.F64_convert_i32_u(q)) != 0 {
		goto V
	}
	l8 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	bq = base.I32_trunc_sat_f64_u(l8)
	aD = c + bq
	eJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(eJ) <= uint32(q) {
		goto x
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(eK) <= uint32(q) {
		goto x
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	x = *(*int64)(unsafe.Add(a, uint32(c+eL+q<<3)))
	if x == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(x) {
		goto a9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
y:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aX
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = h6
	if base.I32_wrap_i64(aX) != 0 {
		cH = aX
		goto ba
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(bq)
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cG
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h7
	Fn9424(m, b+2272, b+1344, q)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	cH = h8
ba:
	ma = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	aY = cH
	a8 = ma
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = a8
	br = 2
	Fn9120(m, b+2256, br)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	bs = base.I32_trunc_sat_f64_u(Y)
	G = c + bs
	eQ = 195
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(eQ)
	*(*uint8)(unsafe.Add(a, uint32(G)+17)) = uint8(aY)
	*(*float64)(unsafe.Add(a, uint32(G)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = 4683538553546735616
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(br)
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if bt != 0 {
		goto bc
	}
	eR = Fn10115(m, 740472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(eR)
	cI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cI
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ib
	Fn9394(m, b+4528, b+1328, 2489280, b+1312)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
bd:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = id
	K = b + 2000
	aj = b + 1296
	eT = m.G0
	j = eT - 48
	m.G0 = j
	bu = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if bu == 6 {
		goto be
	}
	if bu != 33 {
		goto bf
	}
	ie = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ig
	Fn8721(m, j+32, j+16)
	a = m.M
	ih = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = ii
	Fn8779(m, K, j)
	a = m.M
W:
	m.G0 = j + 48
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(cJ+-1) {
		goto bg
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) == 1 {
		goto X
	}
Y:
	Fn10017(m, 42, 243456)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	if cB == 0 {
		goto b
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hI
	eH = Fn10003(m, b+1472)
	a = m.M
	if eH == 0 {
		goto b
	}
	goto Q
Z:
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2376)))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if e9 != 1 {
		goto bh
	}
	aF = base.I32_wrap_i64(cT)
	if aF == 72 {
		goto bi
	}
	if aF == 81 {
		goto bj
	}
	if aF != 0 {
		goto bk
	}
	Fn10017(m, 42, 96824)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bv = base.I32_wrap_i64(a0)
	if bv != 72 {
		goto bl
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if iu != 1 {
		goto z
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.F64_gt(Z, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	r = base.I32_trunc_sat_f64_u(Z)
bm:
	if 2147483646 < uint32(r) {
		goto ab
	}
	if base.F64_ne(Z, base.F64_convert_i32_u(r)) != 0 {
		goto ab
	}
	mc = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	bx = base.I32_trunc_sat_f64_u(mc)
	aE = c + bx
	e2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(e2) <= uint32(r) {
		goto A
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(e3) <= uint32(r) {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+e4+r<<3)))
	if y == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(y) {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = y
B:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cR
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = iM
	if base.I32_wrap_i64(cR) != 0 {
		goto bo
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1976)) = base.F64_convert_i32_u(bx)
	cS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cS
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iN
	Fn9424(m, b+4528, b+1072, r)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = iP
bo:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iR
C:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = iT
	goto Z
a5:
	if aC&255 == 0 {
		hN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
		a0 = hN
		goto v
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hP
	eI = Fn10003(m, b+1456)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if eI == 0 {
		a0 = cD
		goto v
	}
	cE = cD
	goto a6
x:
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cF
	goto y
D:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	l9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	aY = h5
	a8 = l9
	goto bb
w:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h4
	Fn9878(m, b+4528, b+1408, b+1392)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto D
a7:
	if bo&-129 != 67 {
		goto w
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if hW != 1 {
		goto w
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = h0
	Fn9060(m, b+4528, b+1440, b+1424)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto D
U:
	if base.F64_gt(X, float64(0)) != 0 {
		goto bp
	}
	bp = 0
bq:
	q = bp
	goto a8
bp:
	bp = -1
	goto bq
V:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hV
	Fn9878(m, b+4528, b+1376, b+1360)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto D
a9:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto y
bc:
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(bt)
	goto bd
be:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	eU = *(*int32)(unsafe.Add(a, _consts[2]))
	mb = *(*float64)(unsafe.Add(a, uint32(aj)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+base.I32_trunc_sat_f64_u(mb))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(int32(uint32(eW)>>4) & 1)
	goto W
bf:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	goto W
X:
	Fn9120(m, b+2240, 4)
	a = m.M
	il = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = im
	Fn10157(m, b+2224, b+1264, 376, 5515080)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iq
	Fn9306(m, b+4528, b+1248, b+1232)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	cL = cK + -1
	if 3 < uint64(cL) {
		goto E
	}
	switch base.I32_wrap_i64(cL) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto br
	}
	cM = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(cM) {
		goto bs
	}
	cN = cM
bt:
	aZ = cN
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aZ
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cP
	is = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cP
	Fn9895(m, b+2320, b+1216, b+1200, b+1184, 1, b+1992)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto Z
bg:
	if cJ == 0 {
		goto Y
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ik
	eX = Fn10003(m, b+1280)
	a = m.M
	if eX == 0 {
		goto Y
	}
	goto X
E:
	aZ = cK<<43 | base.I64_extend_i32_u(bs) | -2251799813685248
	goto ac
br:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto E
	}
bu:
	ir = Fn9997(m, Y)
	a = m.M
	aZ = ir
	goto ac
bs:
	cN = 9221120237041090560
	goto bt
A:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cQ
	goto B
z:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iJ
	Fn9878(m, b+4528, b+1136, b+1120)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iL
	goto C
bl:
	if bv&-129 != 67 {
		goto z
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if iz != 1 {
		goto z
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iD
	Fn9060(m, b+4528, b+1168, b+1152)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iF
	goto C
aa:
	if base.F64_gt(Z, float64(0)) != 0 {
		goto bv
	}
	bw = 0
bw:
	r = bw
	goto bm
bv:
	bw = -1
	goto bw
ab:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iy
	Fn9878(m, b+2304, b+1104, b+1088)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto C
bn:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto B
bh:
	if cT == 0 {
		goto aP
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ju
	Fn9292(m, b+2208, b+1056, b+1040, b+1024)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jw
	goto b
F:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jo
	goto b
bk:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jk
	Fn9292(m, b+4528, b+912, b+896, b+880)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jm
	goto F
bj:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if i4 != 1 {
		goto bx
	}
	mg = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	C = mg
by:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.F64_gt(ab, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	al = base.I32_trunc_sat_f64_u(ab)
bz:
	if base.F64_ne(ab, base.F64_convert_i32_u(al)) != 0 {
		goto ae
	}
	mi = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	bA = c + base.I32_trunc_sat_f64_u(mi)
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB != -1 {
		bI = bB
		goto bA
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ja
	aG = b + 992
	fe = 0
	ff = m.G0
	L = ff - 16
	m.G0 = L
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	mj = *(*float64)(unsafe.Add(a, uint32(aG)))
	bD = bC + base.I32_trunc_sat_f64_u(mj)
	fg = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(fg-fh+bC)))
	if fi&2147483647 == 2147483646 {
		bH = fe
		goto bB
	}
	jb = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(L))) = jc
	bE = Fn9061(m, L)
	a = m.M
	bF = 0
	if bF < bE {
		goto bC
	}
	bG = bF
bD:
	bH = bG
bB:
	m.G0 = L + 16
	bI = bH
bA:
	if uint32(bI) <= uint32(al) {
		goto ae
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto bE
	}
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
bF:
	*(*uint8)(unsafe.Add(a, uint32(c+fj+al)+4)) = uint8(bK)
ae:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = je
	goto F
bi:
	md = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.F64_gt(aa, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) == 0 {
		goto af
	}
	ak = base.I32_trunc_sat_f64_u(aa)
bG:
	if 2147483646 < uint32(ak) {
		goto ag
	}
	if base.F64_ne(aa, base.F64_convert_i32_u(ak)) != 0 {
		goto ag
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iV
	Fn10112(m, base.I32_trunc_sat_f64_u(md), ak, b+928)
	a = m.M
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	me = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	cU = iW
	dG = me
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = dG
	goto F
af:
	if base.F64_gt(aa, float64(0)) != 0 {
		goto bI
	}
	by = 0
bJ:
	ak = by
	goto bG
bI:
	by = -1
	goto bJ
ag:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i2
	Fn9292(m, b+4528, b+976, b+960, b+944)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	mf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	cU = i3
	dG = mf
	goto bH
bx:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if fc != 1 {
		goto bK
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = i6
bL:
	mh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	C = mh
	goto by
bK:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i8
	Fn9062(m, b+4528, b+1008)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto bL
ad:
	if base.F64_gt(ab, float64(0)) != 0 {
		goto bM
	}
	bz = 0
bN:
	al = bz
	goto bz
bM:
	bz = -1
	goto bN
bC:
	bG = bE
	goto bD
bE:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		bJ = 0
		goto bO
	}
	dH = float64(4.294967296e+09)
	a9 = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), dH)), C)
	if base.F64_lt(a9, float64(0)) != 0 {
		goto bP
	}
	dI = a9
bQ:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dI))
bO:
	bK = bJ
	goto bF
bP:
	dI = base.F64_add(a9, dH)
	goto bQ
ay:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[2]))
	fy = *(*int32)(unsafe.Add(a, _consts[14]))
	fz = *(*int32)(unsafe.Add(a, uint32(fx+fy+am*24)+8))
	bO = fz + 8
	dK = du
	aH = fv
	ao = N
	O = am
	goto az
p:
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cY
	goto q
aB:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	if fE&4 == 0 {
		goto c
	}
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cX == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cX
	fF = *(*int32)(unsafe.Add(a, uint32(s+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(fF)
	goto aD
aC:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto q
f:
	jM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jO
	S = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = o
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	l = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	ba = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.I64_extend_i32_u(aL) & 255
	if 1 < uint32((aL+-1)&255) {
		goto bR
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	dN = float64(0)
	if base.F64_gt(ba, dN)|base.F64_lt(ba, dN) != 1 {
		a4 = c0
		goto G
	}
	c2 = c0
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = o
	jS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jS
	ml = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ml
	aM = base.I32_wrap_i64(c2)
	if aM == 72 {
		goto bT
	}
	if aM != 7 {
		goto bU
	}
	mm = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if ao != base.I32_trunc_sat_f64_u(mm) {
		goto d
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+6)))
	if O != fL {
		goto d
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	if fM&1 != 0 {
		goto d
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jU
	fN = m.G0
	g = fN - 48
	m.G0 = g
	bP = *(*int32)(unsafe.Add(a, _consts[2]))
	mn = *(*float64)(unsafe.Add(a, uint32(b+624)))
	bQ = bP + base.I32_trunc_sat_f64_u(mn)
	fO = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aN = bP + fO
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(bQ)+6)))
	if fP != 0 {
		goto bV
	}
	bR = aN + i*20
	dO = *(*float64)(unsafe.Add(a, uint32(bR)+8))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(bR)+17)))
	if T != 58 {
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = T
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = dO
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = T
	c3 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = c3
	*(*int64)(unsafe.Add(a, uint32(g))) = c3
	Fn10127(m, g+32, g)
	a = m.M
	jV = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jW
ah:
	m.G0 = g + 48
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c4
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jY
	mp = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	c9 = c4
	dP = mp
bX:
	bV = 2
	Fn9120(m, b+4528, bV)
	a = m.M
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kg
	ac = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	bW = base.I32_trunc_sat_f64_u(ac)
	H = c + bW
	fX = 195
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(fX)
	*(*uint8)(unsafe.Add(a, uint32(H)+17)) = uint8(c9)
	*(*float64)(unsafe.Add(a, uint32(H)+32)) = dP
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = 4683538553546735616
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(bV)
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if bX != 0 {
		goto bY
	}
	fY = Fn10115(m, 740504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = base.F64_convert_i32_u(fY)
	da = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = da
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kj
	Fn9394(m, b+4528, b+544, 2489352, b+528)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
bZ:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kl
	P = b + 1912
	ap = b + 512
	f0 = m.G0
	k = f0 - 48
	m.G0 = k
	bY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bY == 6 {
		goto b0
	}
	if bY != 33 {
		goto b1
	}
	km = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = kn
	Fn8721(m, k+32, k+16)
	a = m.M
	ko = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k))) = kp
	Fn8779(m, P, k)
	a = m.M
ai:
	m.G0 = k + 48
	db = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	if 1 < uint64(db+-1) {
		goto b2
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1912))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) == 1 {
		goto aj
	}
ak:
	Fn10017(m, 42, 243456)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if cZ == 0 {
		goto c
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jL
	fJ = Fn10003(m, b+704)
	a = m.M
	if fJ == 0 {
		goto c
	}
	goto f
al:
	do = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2408)))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if gl != 1 {
		goto b3
	}
	aS = base.I32_wrap_i64(do)
	if aS == 72 {
		goto b4
	}
	if aS == 81 {
		goto b5
	}
	if aS != 0 {
		goto b6
	}
	Fn10017(m, 42, 96824)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aP = base.I32_wrap_i64(a4)
	if aP == 72 {
		goto b7
	}
	if aP != 7 {
		goto b8
	}
	mu = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if ao != base.I32_trunc_sat_f64_u(mu) {
		goto e
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+6)))
	if O != f9 {
		goto e
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	if ga&1 != 0 {
		goto e
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kE
	gb = m.G0
	h = gb - 48
	m.G0 = h
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	mv = *(*float64)(unsafe.Add(a, uint32(b+336)))
	b1 = b0 + base.I32_trunc_sat_f64_u(mv)
	gc = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aQ = b0 + gc
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+6)))
	if gd != 0 {
		goto b9
	}
	b2 = aQ + i*20
	dS = *(*float64)(unsafe.Add(a, uint32(b2)+8))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(b2)+17)))
	if U != 58 {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = U
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = dS
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = U
	dk = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = dk
	*(*int64)(unsafe.Add(a, uint32(h))) = dk
	Fn10127(m, h+32, h)
	a = m.M
	kF = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kG
am:
	m.G0 = h + 48
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = kJ
cb:
	la = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = lb
	goto al
bR:
	if aL&255 == 0 {
		jP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
		a4 = jP
		goto G
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jR
	fK = Fn10003(m, b+688)
	a = m.M
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if fK == 0 {
		a4 = c1
		goto G
	}
	c2 = c1
	goto bS
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = bb
	c9 = a2
	dP = bb
	goto bX
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a1
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = kc
	if base.I32_wrap_i64(a1) != 0 {
		c8 = a1
		goto cc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = base.F64_convert_i32_u(bU)
	c6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c6
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kd
	Fn9424(m, b+4528, b+640, t)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c7
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ke
	c8 = c7
cc:
	ms = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	a2 = c8
	bb = ms
	goto an
H:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c5
	goto k
I:
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	mr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	a2 = kb
	bb = mr
	goto an
d:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ka
	Fn9878(m, b+4528, b+608, b+592)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto I
bU:
	if aM&-129 != 67 {
		goto d
	}
	if S != 1 {
		goto d
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j6
	Fn9060(m, b+4528, b+576, b+560)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto I
bT:
	if S != 1 {
		goto d
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto ao
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto ao
	}
	t = base.I32_trunc_sat_f64_u(l)
cd:
	if 2147483646 < uint32(t) {
		goto ap
	}
	if base.F64_ne(l, base.F64_convert_i32_u(t)) != 0 {
		goto ap
	}
	mq = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	bU = base.I32_trunc_sat_f64_u(mq)
	aO = c + bU
	fQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(fQ) <= uint32(t) {
		goto H
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if uint32(fR) <= uint32(t) {
		goto H
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	A = *(*int64)(unsafe.Add(a, uint32(c+fS+t<<3)))
	if A == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(A) {
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = A
	goto k
bV:
	bS = i << 3
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(aN+i+bS&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jX
	mo = *(*float64)(unsafe.Add(a, uint32(aN+bS+i&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mo
	goto ah
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dO
	goto ah
ao:
	if base.F64_gt(l, float64(0)) != 0 {
		goto cf
	}
	bT = 0
cg:
	t = bT
	goto cd
cf:
	bT = -1
	goto cg
ap:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j2
	Fn9878(m, b+4528, b+672, b+656)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto I
ce:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto k
bY:
	*(*uint16)(unsafe.Add(a, uint32(H)+6)) = uint16(bX)
	goto bZ
b0:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	f1 = *(*int32)(unsafe.Add(a, _consts[2]))
	mt = *(*float64)(unsafe.Add(a, uint32(ap)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+base.I32_trunc_sat_f64_u(mt))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_convert_i32_u(int32(uint32(f3)>>4) & 1)
	goto ai
b1:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	goto ai
aj:
	bZ = b + 4528
	Fn9120(m, bZ, 4)
	a = m.M
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kv
	Fn10157(m, bZ, b+480, 376, 5515152)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dd
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dc
	Fn9306(m, b+4528, b+464, b+448)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	df = de + -1
	if 3 < uint64(df) {
		goto J
	}
	switch base.I32_wrap_i64(df) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto ch
	}
	dg = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(dg) {
		goto ci
	}
	dh = dg
cj:
	a3 = dh
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a3
	di = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dj
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dj
	Fn9895(m, b+4528, b+432, b+416, b+400, 1, b+1904)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kC
	goto al
b2:
	if db == 0 {
		goto ak
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kr
	f4 = Fn10003(m, b+496)
	a = m.M
	if f4 == 0 {
		goto ak
	}
	goto aj
J:
	a3 = de<<43 | base.I64_extend_i32_u(bW) | -2251799813685248
	goto aq
ch:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto ck
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto J
	}
ck:
	ky = Fn9997(m, ac)
	a = m.M
	a3 = ky
	goto aq
ci:
	dh = 9221120237041090560
	goto cj
l:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = k9
	goto cb
m:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dm
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = k2
	if base.I32_wrap_i64(dm) != 0 {
		goto cl
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(b5)
	dn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dn
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k3
	Fn9424(m, b+4528, b+352, u)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = k5
cl:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = k7
	goto l
K:
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dl
	goto m
e:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kZ
	Fn9878(m, b+4528, b+320, b+304)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = k1
	goto l
b8:
	if aP&-129 != 67 {
		goto e
	}
	if S != 1 {
		goto e
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kT
	Fn9060(m, b+4528, b+288, b+272)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kV
	goto l
b7:
	if S != 1 {
		goto e
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto ar
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto ar
	}
	u = base.I32_trunc_sat_f64_u(l)
cm:
	if 2147483646 < uint32(u) {
		goto as
	}
	if base.F64_ne(l, base.F64_convert_i32_u(u)) != 0 {
		goto as
	}
	mx = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	b5 = base.I32_trunc_sat_f64_u(mx)
	aR = c + b5
	ge = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(ge) <= uint32(u) {
		goto K
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(gf) <= uint32(u) {
		goto K
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	B = *(*int64)(unsafe.Add(a, uint32(c+gg+u<<3)))
	if B == 0 {
		goto K
	}
	if 18444492273895866367 < uint64(B) {
		goto cn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = B
	goto m
b9:
	b3 = i << 3
	kH = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+i+b3&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kH
	mw = *(*float64)(unsafe.Add(a, uint32(aQ+b3+i&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mw
	goto am
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dS
	goto am
ar:
	if base.F64_gt(l, float64(0)) != 0 {
		goto co
	}
	b4 = 0
cp:
	u = b4
	goto cm
co:
	b4 = -1
	goto cp
as:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kN
	Fn9878(m, b+4528, b+384, b+368)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kP
	goto l
cn:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto m
b3:
	if do == 0 {
		goto aG
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lQ
	Fn9292(m, b+4528, b+256, b+240, b+224)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dp
	goto c
L:
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = lK
	goto c
b6:
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lG
	Fn9292(m, b+4528, b+112, b+96, b+80)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lI
	goto L
b5:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if lq != 1 {
		goto cq
	}
	mz = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	D = mz
cr:
	ae = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_gt(ae, float64(-1)) == 0 {
		goto at
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) == 0 {
		goto at
	}
	ar = base.I32_trunc_sat_f64_u(ae)
cs:
	if base.F64_ne(ae, base.F64_convert_i32_u(ar)) != 0 {
		goto au
	}
	mB = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	b8 = c + base.I32_trunc_sat_f64_u(mB)
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 != -1 {
		cg = b9
		goto ct
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lw
	aT = b + 192
	gr = 0
	gs = m.G0
	Q = gs - 16
	m.G0 = Q
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
	mC = *(*float64)(unsafe.Add(a, uint32(aT)))
	cb = ca + base.I32_trunc_sat_f64_u(mC)
	gt = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(gt-gu+ca)))
	if gv&2147483647 == 2147483646 {
		cf = gr
		goto cu
	}
	lx = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = ly
	cc = Fn9061(m, Q)
	a = m.M
	cd = 0
	if cd < cc {
		goto cv
	}
	ce = cd
cw:
	cf = ce
cu:
	m.G0 = Q + 16
	cg = cf
ct:
	if uint32(cg) <= uint32(ar) {
		goto au
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto cx
	}
	ci = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
cy:
	*(*uint8)(unsafe.Add(a, uint32(c+gw+ar)+4)) = uint8(ci)
au:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lA
	goto L
b4:
	my = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_gt(ad, float64(-1)) == 0 {
		goto av
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) == 0 {
		goto av
	}
	aq = base.I32_trunc_sat_f64_u(ad)
cz:
	if 2147483646 < uint32(aq) {
		goto aw
	}
	if base.F64_ne(ad, base.F64_convert_i32_u(aq)) != 0 {
		goto aw
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ld
	Fn10112(m, base.I32_trunc_sat_f64_u(my), aq, b+128)
	a = m.M
	le = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = lf
cA:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lp
	goto L
av:
	if base.F64_gt(ad, float64(0)) != 0 {
		goto cB
	}
	b6 = 0
cC:
	aq = b6
	goto cz
cB:
	b6 = -1
	goto cC
aw:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ll
	Fn9292(m, b+4528, b+176, b+160, b+144)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ln
	goto cA
cq:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if gp != 1 {
		goto cD
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ls
cE:
	mA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	D = mA
	goto cr
cD:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lu
	Fn9062(m, b+4528, b+208)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto cE
at:
	if base.F64_gt(ae, float64(0)) != 0 {
		goto cF
	}
	b7 = 0
cG:
	ar = b7
	goto cs
cF:
	b7 = -1
	goto cG
cv:
	ce = cc
	goto cw
cx:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		ch = 0
		goto cH
	}
	dT = float64(4.294967296e+09)
	bc = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), dT)), D)
	if base.F64_lt(bc, float64(0)) != 0 {
		goto cI
	}
	dU = bc
cJ:
	ch = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dU))
cH:
	ci = ch
	goto cy
cI:
	dU = base.F64_add(bc, dT)
	goto cJ
}
func Fn4470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cZ, b, c0, c1, af, c, e, c2, f, E, c3, ag, ah, ai, c4, c5 int32
	var c6, aj, g, c7, h, F, c8, ak, al, am, c9, da, an, i, db, j int32
	var G, dc, ao, ap, aq, dd, de, df, dg, dh, di, dj, ar, k, dk, l int32
	var H, dl, as, at, au, dm, dn, do, av, n, dp, o, I, dq, aw, ax int32
	var ay, dr, ds, dt, du, az, p, dv, q, J, dw, aA, aB, aC, dx, dy int32
	var dz, dA, aD, dB, dC, dD, aE, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, aF, r, dR, s, K, dS, aG, aH, aI, dT, dU, dV int32
	var aJ, t, dW, u, L, dX, aK, aL, aM, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, aN, v, d6, w, N, d7, aO, aP, aQ, d8, d9, ea, aR, x, eb int32
	var y, O, ec, aS, aT, aU, ed, ee, aV, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, aW, aX, ev, ew, z, ex, ey int32
	var aY, ez, eA, eB, eC, eD, eE, aZ, A, eF, a0, eG, eH, eI, eJ, P int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, a1, eT, eU, eV, eW, eX, eY int32
	var a2, B, eZ, a3, e0, e1, e2, e3, Q, e4, e5, e6, e7, e8, e9, fa int32
	var d, fb, fc, fd, fe, a4, a5, ff, fg, a6, fh, fi, fj, fk, fl, fm int64
	var R, S, fn, fo, fp, fq, fr, fs, a7, a8, ft, fu, fv, fw, fx, fy int64
	var a9, fz, fA, ba, bb, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int64
	var fM, fN, fO, bc, bd, fP, fQ, be, fR, fS, fT, fU, fV, fW, bf, bg int64
	var fX, fY, bh, fZ, f0, bi, bj, f1, f2, f3, f4, f5, f6, bk, bl, f7 int64
	var f8, bm, f9, ga, bn, bo, gb, gc, T, bp, bq, gd, ge, gf, gg, gh int64
	var gi, C, gj, gk, gl, gm, gn, gp, gq, gr, br, gs, gt, bs, bt, gu int64
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, D, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, bu, bv, gU, gV, gW, gX int64
	var gY, gZ, bw, bx, g0, g1, by, g2, g3, g4, g5, g6, g7, bz, bA, g8 int64
	var g9, bB, bC, ha, hb, bD, bE, hc, hd, he, hf, bF, bG, hg, hh, hi int64
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, bH, bI, hs, ht, bJ, hu, hv int64
	var hw, hx, hy, hz, U, hA, hB, hC, hD, hE, hF, hG, V, hH, hI, hJ int64
	var bK, bL, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, W, hU, hV, hW int64
	var bM, bN, hX, hY, bO, bP, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8 int64
	var h9, ia, ib, ic, id, ie, ig, ih, bQ, ii, ij, ik, il, im, in, bR int64
	var io, ip, bS, bT, iq, ir, is, it, iu, iv, bU, iw, ix, iy, iz, iA int64
	var iB, iC, iD, iE, X, iF, iG, iH, iI, iJ, Y, Z, iK, iL, bV, iM int64
	var iN, iO, bW, iP, iQ, iR, iS, bX, iT, iU, bY, iV, iW, iX, iY, iZ int64
	var i0, i1, i2, i3, i4, bZ, b0, i5, i6, b1, i7, i8, i9, ja, jb, jc int64
	var jd, je, b2, jf, jg, b3, b4, b5, jh, ji, jj, jk, b6, b7, b8, b9 int64
	var jl, jm, aa, jn, jo, jp, jq, jr, ab, ac, js, jt, ca, ju, jv, jw int64
	var cb, jx, jy, jz, jA, cc, jB, jC, cd, jD, jE, ad, jF, jG, jH, ce int64
	var cf, jI, jJ, cg, ch, jK, jL, ci, cj, jM, jN, jO, jP, jQ, jR, jS int64
	var jT, jU, jV, jW, jX, ck, cl, jY, jZ int64
	var j0, j1, cm, cn, j2, j3, j4, j5, co, cp, j6, j7, cq, cr, j8, j9 float64
	var cs, ct, ka, kb, cu, cv, kc, cw, cx, kd, ke, cy, cz, kf, kg, kh float64
	var ki, cA, cB, kj, kk, kl, cC, cD, cE, cF, cG, cH, cI, cJ, ae, cK float64
	var cL, cM, km, cN, cO, kn, cP, cQ, cR, cS, ko, cT, cU, kp, cV, cW float64
	var cX, cY float64
	cZ = m.G0
	b = cZ - 5328
	m.G0 = b
	if 33030144 <= uint32(b+3280) {
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c0-(b+3280)) < 131073 {
		goto k
	}
	Fn8678(m, b+3280)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	af = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	j0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fb == 7 {
		goto Y
	}
	e = af
Z:
	if e == 0 {
		f = af
		goto aa
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = c2
aa:
	if f == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[21])))
	if int32(uint32(E)>>16) != f {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ag = c + c3
	ah = E & 65535
	ai = ah << 3
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fc
	j1 = *(*float64)(unsafe.Add(a, uint32(ag+ai+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = j1
ab:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a4
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fg
	Fn9881(m, b+3056, b+2512, b+2496)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if 1 < uint64(a6+-1) {
		goto ac
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto m
	}
n:
	ar = 0
	j6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fL == 7 {
		goto ad
	}
	k = ar
ae:
	if k == 0 {
		l = ar
		goto af
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = dk
af:
	if l == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[22])))
	if int32(uint32(H)>>16) != l {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	as = c + dl
	at = H & 65535
	au = at << 3
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fM
	j7 = *(*float64)(unsafe.Add(a, uint32(as+au+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = j7
ag:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bc
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fQ
	Fn9881(m, b+3024, b+2240, b+2224)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(be+-1) {
		goto ah
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto p
	}
q:
	aF = 0
	kd = *(*float64)(unsafe.Add(a, uint32(l2)))
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gW == 7 {
		goto ai
	}
	r = aF
aj:
	if r == 0 {
		s = aF
		goto ak
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = dR
ak:
	if s == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[23])))
	if int32(uint32(K)>>16) != s {
		goto r
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aG = c + dS
	aH = K & 65535
	aI = aH << 3
	gX = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gX
	ke = *(*float64)(unsafe.Add(a, uint32(aG+aI+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = ke
al:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bw
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = g1
	Fn9881(m, b+2880, b+1600, b+1584)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if 1 < uint64(by+-1) {
		goto am
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto s
	}
t:
	aN = 0
	kh = *(*float64)(unsafe.Add(a, uint32(l2)))
	ho = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ho == 7 {
		goto an
	}
	v = aN
ao:
	if v == 0 {
		w = aN
		goto ap
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = d6
ap:
	if w == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[24])))
	if int32(uint32(N)>>16) != w {
		goto u
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aO = c + d7
	aP = N & 65535
	aQ = aP << 3
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hp
	ki = *(*float64)(unsafe.Add(a, uint32(aO+aQ+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = ki
aq:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bH
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ht
	Fn9881(m, b+2832, b+1344, b+1328)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(bJ+-1) {
		goto ar
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto v
	}
w:
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ic
	Fn10155(m, b+3264, b+1008, 105616, 4148664, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ih
	Fn9881(m, b+2784, b+992, b+976)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(bQ+-1) {
		goto as
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto x
	}
y:
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i4
	Fn10155(m, b+3072, b+576, 98880, 4149096, 1)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bZ
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i6
	Fn9881(m, b+2688, b+560, b+544)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if 1 < uint64(b1+-1) {
		goto at
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) == 1 {
		goto z
	}
A:
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fa == 0 {
		goto au
	}
	ck = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ck
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	jY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jZ
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 5328
	return
a:
	return
Y:
	e = base.I32_trunc_sat_f64_u(j0)
	goto Z
l:
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fe
	Fn9162(m, b+3072, b+2528, 104176, 4147152)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto ab
m:
	aj = 0
	j2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fj == 7 {
		goto av
	}
	g = aj
aw:
	if g == 0 {
		h = aj
		goto ax
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = c7
ax:
	if h == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[25])))
	if int32(uint32(F)>>16) != h {
		goto B
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ak = c + c8
	al = F & 65535
	am = al << 3
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fk
	j3 = *(*float64)(unsafe.Add(a, uint32(ak+am+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = j3
ay:
	R = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = R
	Fn10157(m, b+3200, b+2448, 433120, 4147296)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = fo
	an = 0
	j4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fp == 7 {
		goto az
	}
	i = an
aA:
	if i == 0 {
		j = an
		goto aB
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = db
aB:
	if j == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[26])))
	if int32(uint32(G)>>16) != j {
		goto C
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ao = c + dc
	ap = G & 65535
	aq = ap << 3
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fq
	j5 = *(*float64)(unsafe.Add(a, uint32(ao+aq+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = j5
aC:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = a7
	Fn10157(m, b+3152, b+2416, 368, 4147440)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fy
	Fn9870(m, b+3248, b+2400, b+2384, b+2368)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if 1 < uint64(a9+-1) {
		goto aD
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) != 1 {
		goto c
	}
aE:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fE
	Fn10157(m, b+3232, b+2336, 431160, 4147512)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dj == 0 {
		goto aF
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fI
	Fn10004(m, l0, b+2320, b+2304)
	a = m.M
	goto b
ac:
	if a6 == 0 {
		goto n
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fi
	c6 = Fn10003(m, b+2480)
	a = m.M
	if c6 == 0 {
		goto n
	}
	goto m
av:
	g = base.I32_trunc_sat_f64_u(j2)
	goto aw
B:
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fm
	Fn9162(m, b+3072, b+2464, 268120, 4147224)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ay
az:
	i = base.I32_trunc_sat_f64_u(j4)
	goto aA
C:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fs
	Fn9162(m, b+3072, b+2432, 214592, 4147368)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto aC
c:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dh == 0 {
		goto aG
	}
	ba = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ba
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ba
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fC
	Fn10004(m, l0, b+2288, b+2272)
	a = m.M
	goto b
aD:
	if a9 == 0 {
		goto c
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fA
	dg = Fn10003(m, b+2352)
	a = m.M
	if dg != 0 {
		goto aE
	}
	goto c
aG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aF:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fK
	goto b
ad:
	k = base.I32_trunc_sat_f64_u(j6)
	goto ae
o:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fO
	Fn9162(m, b+3072, b+2256, 105560, 4147584)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto ag
p:
	av = 0
	j8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fT == 7 {
		goto aH
	}
	n = av
aI:
	if n == 0 {
		o = av
		goto aJ
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = dp
aJ:
	if o == 0 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[27])))
	if int32(uint32(I)>>16) != o {
		goto D
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aw = c + dq
	ax = I & 65535
	ay = ax << 3
	fU = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fU
	j9 = *(*float64)(unsafe.Add(a, uint32(aw+ay+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = j9
aK:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bf
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fY
	Fn9881(m, b+3008, b+2176, b+2160)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if 1 < uint64(bh+-1) {
		goto aL
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto E
	}
F:
	az = 0
	ka = *(*float64)(unsafe.Add(a, uint32(l2)))
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f3 == 7 {
		goto aM
	}
	p = az
aN:
	if p == 0 {
		q = az
		goto aO
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = dv
aO:
	if q == 0 {
		goto G
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[28])))
	if int32(uint32(J)>>16) != q {
		goto G
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aA = c + dw
	aB = J & 65535
	aC = aB << 3
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = f4
	kb = *(*float64)(unsafe.Add(a, uint32(aA+aC+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = kb
aP:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bk
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f8
	Fn9881(m, b+2976, b+2080, b+2064)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(bm+-1) {
		goto aQ
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto H
	}
I:
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dQ == 0 {
		goto aR
	}
	bu = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bu
	bv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bu
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gV
	Fn10004(m, l0, b+1648, b+1632)
	a = m.M
	goto b
ah:
	if be == 0 {
		goto q
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fS
	do = Fn10003(m, b+2208)
	a = m.M
	if do == 0 {
		goto q
	}
	goto p
aH:
	n = base.I32_trunc_sat_f64_u(j8)
	goto aI
D:
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fW
	Fn9162(m, b+3072, b+2192, 106912, 4147656)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aK
E:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if du == 0 {
		goto aS
	}
	bi = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bi
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bi
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f2
	Fn10004(m, l0, b+2128, b+2112)
	a = m.M
	goto b
aL:
	if bh == 0 {
		goto F
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f0
	dt = Fn10003(m, b+2144)
	a = m.M
	if dt == 0 {
		goto F
	}
	goto E
aS:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aM:
	p = base.I32_trunc_sat_f64_u(ka)
	goto aN
G:
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f6
	Fn9162(m, b+3072, b+2096, 110752, 4147728)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aP
H:
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bn
	bo = 4683471483337441280
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bo
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bn
	Fn9900(m, b+3216, b+2032, b+2016)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if T == 0 {
		goto J
	}
	kc = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	aD = base.I32_trunc_sat_f64_u(kc)
	if T != 7 {
		goto aT
	}
	if aD == 0 {
		goto J
	}
aT:
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	dD = Fn10113(m, dC+3631, dB)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(dD)
	aE = base.I32_wrap_i64(T)
	if aE == 81 {
		goto aU
	}
	if aE != 72 {
		goto aV
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+aD)+12))
	if dE == 0 {
		goto aW
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bp
	Fn10157(m, b+3136, b+1856, 269488, 4147872)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gi
	Fn9870(m, b+3168, b+1840, b+1824, b+1808)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
aX:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = gp
K:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dP == 0 {
		goto aY
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gR
	Fn10004(m, l0, b+1680, b+1664)
	a = m.M
	goto b
aQ:
	if bm == 0 {
		goto I
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ga
	dz = Fn10003(m, b+2048)
	a = m.M
	if dz == 0 {
		goto I
	}
	goto H
L:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = gN
	goto K
d:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = D
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = D
	Fn9051(m, b+3168, b+1904, b+1888, b+1872)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto L
J:
	Fn10017(m, 42, 97192)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gB
	Fn10157(m, b+3104, b+1744, 269488, 6234648)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gH
	Fn9870(m, b+3184, b+1728, b+1712, b+1696)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto K
aU:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gr
	Fn8778(m, b+2928, b+2000)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(br+-1) {
		goto aZ
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) == 1 {
		goto M
	}
	goto d
aW:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = C
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = C
	Fn9187(m, b+3168, b+1792, b+1776, b+1760)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto aX
M:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bs
	Fn10157(m, b+3136, b+1968, 269488, 4147944)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gz
	Fn9870(m, b+3168, b+1952, b+1936, b+1920)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto L
aZ:
	if br == 0 {
		goto d
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gt
	dI = Fn10003(m, b+1984)
	a = m.M
	if dI == 0 {
		goto d
	}
	goto M
aY:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gT
	goto b
aR:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
ai:
	r = base.I32_trunc_sat_f64_u(kd)
	goto aj
r:
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gZ
	Fn9162(m, b+3072, b+1616, 111176, 4148016)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto al
s:
	aJ = 0
	kf = *(*float64)(unsafe.Add(a, uint32(l2)))
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g4 == 7 {
		goto a0
	}
	t = aJ
a1:
	if t == 0 {
		u = aJ
		goto a2
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = dW
a2:
	if u == 0 {
		goto N
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[29])))
	if int32(uint32(L)>>16) != u {
		goto N
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aK = c + dX
	aL = L & 65535
	aM = aL << 3
	g5 = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = g5
	kg = *(*float64)(unsafe.Add(a, uint32(aK+aM+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = kg
a3:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bz
	Fn10157(m, b+3216, b+1536, 131160, 4148160)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g9
	d0 = Fn10129(m, b+1520, 123936, 4)
	a = m.M
	if d0 != 0 {
		goto a4
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d1 == 0 {
		goto a5
	}
	bB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bB
	ha = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hb
	Fn10004(m, l0, b+1392, b+1376)
	a = m.M
	goto b
am:
	if by == 0 {
		goto t
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = g3
	dV = Fn10003(m, b+1568)
	a = m.M
	if dV == 0 {
		goto t
	}
	goto s
a0:
	t = base.I32_trunc_sat_f64_u(kf)
	goto a1
N:
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g7
	Fn9162(m, b+3072, b+1552, 214592, 4148088)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto a3
a4:
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bD
	bE = 4684092157651320832
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bE
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bD
	Fn9900(m, b+3232, b+1504, b+1488)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hf
	Fn10157(m, b+3072, b+1472, 461912, 4148232)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bF
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hh
	Fn9881(m, b+3200, b+1456, b+1440)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d5 == 0 {
		goto a6
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hl
	Fn10004(m, l0, b+1424, b+1408)
	a = m.M
	goto b
a5:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
a6:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hn
	goto b
an:
	v = base.I32_trunc_sat_f64_u(kh)
	goto ao
u:
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hr
	Fn9162(m, b+3072, b+1360, 98144, 4148304)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto aq
v:
	aR = 0
	kj = *(*float64)(unsafe.Add(a, uint32(l2)))
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hw == 7 {
		goto a7
	}
	x = aR
a8:
	if x == 0 {
		y = aR
		goto a9
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = eb
a9:
	if y == 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[30])))
	if int32(uint32(O)>>16) != y {
		goto O
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aS = c + ec
	aT = O & 65535
	aU = aT << 3
	hx = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hx
	kk = *(*float64)(unsafe.Add(a, uint32(aS+aU+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = kk
ba:
	U = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = U
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = hA
	if U == 0 {
		goto P
	}
	if U != 7 {
		goto bb
	}
	kl = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.I32_trunc_sat_f64_u(kl) == 0 {
		goto P
	}
bb:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hC
	Fn10157(m, b+3216, b+1280, 131160, 4148448)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hE
	aV = Fn10129(m, b+1264, 123896, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 2
	if aV != 0 {
		goto bc
	}
	cC = float64(1)
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = cC
	if aV != 0 {
		goto be
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hG
	ef = Fn10129(m, b+1248, 123904, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 2
	if ef != 0 {
		goto bf
	}
	cD = float64(1)
bg:
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = cD
be:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = V
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hH
	if 1 < uint64(V+-1) {
		goto bh
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) == 1 {
		goto Q
	}
e:
	W = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = W
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hU
	if 1 < uint64(W+-1) {
		goto bi
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto R
	}
f:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eo == 0 {
		goto bj
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h8
	Fn10004(m, l0, b+1040, b+1024)
	a = m.M
	goto b
ar:
	if bJ == 0 {
		goto w
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hv
	ea = Fn10003(m, b+1312)
	a = m.M
	if ea == 0 {
		goto w
	}
	goto v
a7:
	x = base.I32_trunc_sat_f64_u(kj)
	goto a8
O:
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hz
	Fn9162(m, b+3072, b+1296, 214592, 4148376)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto ba
P:
	Fn10017(m, 42, 96968)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	cC = float64(0)
	goto bd
bf:
	cD = float64(0)
	goto bg
Q:
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bK
	bL = 4683474781872324608
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bL
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bK
	Fn9900(m, b+3200, b+1216, b+1200)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hN
	Fn10157(m, b+3184, b+1184, 461912, 4148520)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hR
	Fn9881(m, b+3072, b+1168, b+1152)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hT
	goto e
bh:
	if V == 0 {
		goto e
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hJ
	eg = Fn10003(m, b+1232)
	a = m.M
	if eg == 0 {
		goto e
	}
	goto Q
R:
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bM
	bN = 4683747185878106112
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bN
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hX
	Fn9900(m, b+3072, b+1120, b+1104)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bO
	Fn10157(m, b+3168, b+1088, 461912, 4148592)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h2
	Fn9881(m, b+3072, b+1072, b+1056)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = h4
	goto f
bi:
	if W == 0 {
		goto f
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hW
	ek = Fn10003(m, b+1136)
	a = m.M
	if ek == 0 {
		goto f
	}
	goto R
bj:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ia
	goto b
x:
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = il
	Fn10155(m, b+3232, b+944, 214592, 4148736, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = in
	Fn10157(m, b+3216, b+928, 130528, 4148808)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if 1 < uint64(bR+-1) {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 2
	ae = float64(0)
	cK = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	aW = base.F64_gt(cK, ae) | base.F64_lt(cK, ae)
	if aW != 0 {
		goto bl
	}
	cL = float64(1)
bm:
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = cL
	if aW == 0 {
		goto g
	}
S:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = X
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = iF
	if 1 < uint64(X+-1) {
		goto bn
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto T
	}
h:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eK == 0 {
		goto bo
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i0
	Fn10004(m, l0, b+608, b+592)
	a = m.M
	goto b
as:
	if bQ == 0 {
		goto y
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ij
	es = Fn10003(m, b+960)
	a = m.M
	if es == 0 {
		goto y
	}
	goto x
g:
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bS
	bT = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bT
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bS
	Fn9900(m, b+3184, b+896, b+880)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = it
	Fn10157(m, b+3168, b+864, 104176, 4148880)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iv
	Fn9120(m, b+3136, 2)
	a = m.M
	km = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	z = c + base.I32_trunc_sat_f64_u(km)
	ex = 195
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(ex)
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 4676876062838226944
	ey = 1
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(ey)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if aY != 0 {
		goto bp
	}
	ez = Fn10115(m, 461936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(ez)
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bU
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iy
	Fn9394(m, b+3072, b+848, 2276520, b+832)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
bq:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iE
	Fn9870(m, b+3200, b+816, b+800, b+784)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto S
bk:
	if bR != 0 {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = 4607182418800017408
	goto g
bl:
	cL = ae
	goto bm
br:
	io = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ip
	aX = Fn10003(m, b+912)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 2
	if aX != 0 {
		goto bs
	}
	cM = float64(1)
bt:
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = cM
	if aX != 0 {
		goto S
	}
	goto g
bs:
	cM = float64(0)
	goto bt
bp:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(aY)
	goto bq
T:
	iI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iJ
	Fn10155(m, b+3072, b+752, 268120, 4148952, 1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Y
	Fn10157(m, b+3072, b+736, 433872, 4149024)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iL
	aZ = 2
	Fn9120(m, b+3104, aZ)
	a = m.M
	kn = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	A = c + base.I32_trunc_sat_f64_u(kn)
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 4607182418800017408
	eF = 1
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(eF)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if a0 != 0 {
		goto bu
	}
	eG = Fn10115(m, 461960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(eG)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bV
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iO
	Fn9394(m, b+3072, b+720, 2276592, b+704)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
bv:
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bW
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iS
	bX = 4676876062838226944
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bW
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iU
	Fn9876(m, b+2720, b+688, b+672, b+656, b+640)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(bY+-1) {
		goto bw
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	cQ = float64(0)
	P = base.F64_gt(cP, cQ) | base.F64_lt(cP, cQ) ^ 1
U:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(P)
	goto h
bn:
	if X == 0 {
		goto h
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iH
	eC = Fn10003(m, b+768)
	a = m.M
	if eC == 0 {
		goto h
	}
	goto T
bu:
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(a0)
	goto bv
bw:
	if base.B2i32(bY == 0) != 0 {
		P = 1
		goto U
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iW
	eJ = Fn10003(m, b+624)
	a = m.M
	P = base.B2i32(eJ == 0)
	goto U
bo:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i2
	goto b
z:
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ja
	Fn10155(m, b+3232, b+512, 214592, 4149168, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jc
	Fn10157(m, b+3216, b+496, 124488, 4149240)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+3224))
	if eQ != 72 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 1
	ko = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	eR = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ko))))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(eR)
by:
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b2
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jg
	b3 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b2
	a1 = Fn10154(m, b+464, b+448)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_s(a1)
	if a1 == 0 {
		goto bz
	}
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b4
	b5 = 4683614969604866048
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = b5
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b4
	Fn9900(m, b+3168, b+432, b+416)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jk
	Fn10157(m, b+3152, b+400, 217848, 4149312)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	b6 = 4691208746662100992
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b8
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jm
	Fn9870(m, b+3184, b+384, b+368, b+352)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
bz:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aa
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jn
	if 1 < uint64(aa+-1) {
		goto bA
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) == 1 {
		goto V
	}
i:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ad
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jF
	if 1 < uint64(ad+-1) {
		goto bB
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto W
	}
j:
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e9 == 0 {
		goto bC
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jV
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
at:
	if b1 == 0 {
		goto A
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i8
	eN = Fn10003(m, b+528)
	a = m.M
	if eN == 0 {
		goto A
	}
	goto z
bx:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = je
	Fn9872(m, b+3200, b+480)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto by
V:
	jq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jr
	Fn10155(m, b+3072, b+320, 268120, 4149384, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	Fn10157(m, b+3120, b+304, 433872, 4149456)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jt
	a2 = 2
	Fn9120(m, b+3088, a2)
	a = m.M
	kp = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	B = c + base.I32_trunc_sat_f64_u(kp)
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 4607182418800017408
	eZ = 1
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(eZ)
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if a3 != 0 {
		goto bD
	}
	e0 = Fn10115(m, 461984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(e0)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jw
	Fn9394(m, b+3072, b+288, 2276664, b+272)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
bE:
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cb
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jA
	cc = 4676876062838226944
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cb
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jC
	Fn9876(m, b+2608, b+256, b+240, b+224, b+208)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(cd+-1) {
		goto bF
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	cW = float64(0)
	Q = base.F64_gt(cV, cW) | base.F64_lt(cV, cW) ^ 1
X:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(Q)
	goto i
bA:
	if aa == 0 {
		goto i
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jp
	eW = Fn10003(m, b+336)
	a = m.M
	if eW == 0 {
		goto i
	}
	goto V
bD:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(a3)
	goto bE
bF:
	if base.B2i32(cd == 0) != 0 {
		Q = 1
		goto X
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jE
	e3 = Fn10003(m, b+192)
	a = m.M
	Q = base.B2i32(e3 == 0)
	goto X
W:
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ce
	cf = 4683291163430486016
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cf
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	Fn9900(m, b+3136, b+160, b+144)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cg
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jL
	Fn9878(m, b+3072, b+128, b+112)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	Fn10157(m, b+3104, b+96, 107440, 4149528)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jP
	Fn9881(m, b+3072, b+80, b+64)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jR
	goto j
bB:
	if ad == 0 {
		goto j
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jH
	e4 = Fn10003(m, b+176)
	a = m.M
	if e4 == 0 {
		goto j
	}
	goto W
bC:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jX
	goto b
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn5592(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dt, b, du, dv, aJ, c, g, dw, h, Z, dx, aK, aL, aM, dy, dz int32
	var aN, i, dA, j, aa, dB, aO, aP, aQ, dC, dD, dE, dF, dG, dH, dI int32
	var aR, k, dJ, l, ab, dK, aS, aT, aU, dL, aV, n, dM, o, ac, dN int32
	var aW, aX, aY, dO, dP, dQ, aZ, dR, dS, dT, ad, dU, a0, p, dV, q int32
	var ae, dW, a1, a2, a3, a4, r, dX, s, af, dY, a5, a6, a7, dZ, d0 int32
	var a8, t, d1, u, ag, d2, a9, ba, bb, d3, d4, bc, ah, d5, d6, bd int32
	var v, d7, w, ai, d8, be, bf, bg, d9, bh, x, ea, y, aj, eb, bi int32
	var bj, bk, ec, ed, ee, ef, bl, z, eg, A, ak, eh, bm, bn, bo, ei int32
	var B, ej, bp, ek, el, bq, C, em, D, al, en, br, bs, bt, eo, ep int32
	var eq, er, bu, E, es, F, am, et, bv, bw, bx, eu, ev, ew, by, G int32
	var ex, H, an, ey, bz, bA, bB, ez, eA, bC, I, eB, J, ao, eC, bD int32
	var bE, bF, eD, eE, eF, bG, K, eG, L, ap, eH, bH, bI, bJ, eI, eJ int32
	var eK, eL, bK, eM, eN, eO, bL, N, eP, O, aq, eQ, bM, bN, bO, eR int32
	var eS, eT, bP, eU, eV, eW, eX, eY, eZ, bQ, P, e0, Q, ar, e1, bR int32
	var bS, bT, e2, bU, R, e3, S, as, e4, bV, bW, bX, e5, e6, e7, e8 int32
	var bY, T, e9, U, at, fa, bZ, b0, b1, fb, fc, fd, b2, V, fe, W int32
	var au, ff, b3, b4, b5, fg, fh, b6, X, fi, Y, av, fj, b7, b8, b9 int32
	var fk, fl, fm, fn, ca, fo, fp, fq, fr, fs, ft, cb, fu, fv, fw, fx int32
	var fy int32
	var d, fz, fA, fB, fC, cc, cd, fD, fE, fF, fG, fH, fI, ce, cf, cg int64
	var ch, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, ci, cj, f1, f2, f3, f4, f5, f6, f7, f8, e, f9, ga int64
	var gb, gc, gd, ge, ck, cl, cm, cn, gf, gg, gh, gi, co, cp, cq, cr int64
	var gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz int64
	var gA, gB, cs, ct, cu, cv, gC, gD, gE, gF, aw, gG, cw, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, cx int64
	var cy, ax, cz, cA, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha int64
	var hb, cB, cC, cD, cE, hc, hd, he, hf, ay, hg, cF, hh, hi, hj, hk int64
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, cG, cH int64
	var hz, hA, az, hB, cI, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int64
	var hN, hO, hP, hQ, hR, hS, hT, cJ, cK, cL, cM, hU, hV, hW, hX, cN int64
	var cO, cP, hY, hZ, h0, h1, h2, h3, cQ, cR, h4, h5, aA, cS, h6, h7 int64
	var cT, cU, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im int64
	var in, io, aB, aC, cV, cW, ip, iq, cX, ir, is, it, cY, cZ, iu, iv int64
	var iw, ix, iy, iz, iA, iB, iC, iD, c0, iE, iF, c1, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, c2, c3, c4, c5, iS, iT, iU, iV int64
	var aD, iW, c6, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var ja, jb, jc, jd, je, jf, jg, aE, aF, c7, c8, jh, ji, aG, jj, c9 int64
	var jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz int64
	var jA, jB, da, db, dc, dd, jC, jD, jE, jF, de, df, dg, dh, aH, di int64
	var jG, jH, dj, dk, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT int64
	var jU, jV, jW, jX, dl, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int64
	var j9, ka, kb, kc int64
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, aI, ko, f, kp, kq float64
	var kr, ks, kt, ku, dm, dn, kv, kw, kx, ky, kz, kA, kB, kC, do, kD float64
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, dp, dq, kP, kQ, kR float64
	var kS, kT, kU, kV, dr, ds, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5 float64
	var k6, k7, k8, k9, la, lb, lc float64
	_ = dU
	dt = m.G0
	b = dt - 4320
	m.G0 = b
	if 33030144 <= uint32(b+2256) {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(du-(b+2256)) < 131073 {
		goto n
	}
	Fn8678(m, b+2256)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
n:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	aJ = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	kd = *(*float64)(unsafe.Add(a, uint32(l2)))
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fz == 7 {
		goto Z
	}
	g = aJ
aa:
	if g == 0 {
		h = aJ
		goto ab
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = dw
ab:
	if h == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[34])))
	if int32(uint32(Z)>>16) != h {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aK = c + dx
	aL = Z & 65535
	aM = aL << 3
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fA
	ke = *(*float64)(unsafe.Add(a, uint32(aK+aM+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ke
ac:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cc
	Fn10157(m, b+2192, b+1824, 125312, 3247368)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fE
g:
	aN = 0
	kf = *(*float64)(unsafe.Add(a, uint32(l2)))
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fF == 7 {
		goto ad
	}
	i = aN
ae:
	if i == 0 {
		j = aN
		goto af
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = dA
af:
	if j == 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+3247440+j<<2&28)))
	if int32(uint32(aa)>>16) != j {
		goto p
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aO = c + dB
	aP = aa & 65535
	aQ = aP << 3
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fG
	kg = *(*float64)(unsafe.Add(a, uint32(aO+aQ+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kg
ag:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ce
	Fn10157(m, b+4304, b+1792, 125312, 3247512)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cg
	dE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dE != 72 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	kh = *(*float64)(unsafe.Add(a, uint32(l2)))
	dF = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kh))))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(dF)
ai:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if fL != 1 {
		goto q
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if fM != 1 {
		goto q
	}
	ki = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	kj = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if base.F64_ge(ki, kj) == 0 {
		goto r
	}
aj:
	jS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jV
	Fn10155(m, b+2128, b+1728, 245448, 3247584, 1)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jX
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	ft = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	cb = c + ft
	lc = *(*float64)(unsafe.Add(a, uint32(cb)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = lc
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+1008)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dl
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jY
	Fn10157(m, b+2048, b+1712, 288776, 3247656)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = j0
	Fn10155(m, b+2016, b+1696, 245536, 3247728, 1)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = j2
	Fn10157(m, b+2000, b+1680, 262944, 3247800)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = j5
	Fn9876(m, b+1968, b+1664, b+1648, b+1632, b+1616)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kc
	Fn10015(m, b+1600)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
Z:
	g = base.I32_trunc_sat_f64_u(kd)
	goto aa
o:
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fC
	Fn9162(m, b+4304, b+1840, 245536, 3247296)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto ac
s:
	Fn10017(m, 42, 96824)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	i = base.I32_trunc_sat_f64_u(kf)
	goto ae
p:
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fI
	Fn9162(m, b+4304, b+1808, 245536, 3247440)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto ag
ah:
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fK
	Fn9872(m, b+2160, b+1776)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto ai
r:
	aR = 0
	kk = *(*float64)(unsafe.Add(a, uint32(l2)))
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fR == 7 {
		goto ak
	}
	k = aR
al:
	if k == 0 {
		l = aR
		goto am
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = dJ
am:
	if l == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+3247872+l<<2&28)))
	if int32(uint32(ab)>>16) != l {
		goto t
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aS = c + dK
	aT = ab & 65535
	aU = aT << 3
	fS = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fS
	kl = *(*float64)(unsafe.Add(a, uint32(aS+aU+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kl
an:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fW
	aV = 0
	km = *(*float64)(unsafe.Add(a, uint32(l2)))
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fX == 7 {
		goto ao
	}
	n = aV
ap:
	if n == 0 {
		o = aV
		goto aq
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = dM
aq:
	if o == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+3247944+o<<2&28)))
	if int32(uint32(ac)>>16) != o {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aW = c + dN
	aX = ac & 65535
	aY = aX << 3
	fY = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fY
	kn = *(*float64)(unsafe.Add(a, uint32(aW+aY+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kn
ar:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ci
	Fn10157(m, b+2176, b+1552, 125312, 3248016)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+2216))
	if dQ != 195 {
		goto d
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if f1 != 1 {
		goto d
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_ge(aI, float64(0)) == 0 {
		goto d
	}
	ko = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	aZ = c + base.I32_trunc_sat_f64_u(ko)
	dR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if base.F64_lt(aI, base.F64_convert_i32_s(dR)) == 0 {
		goto d
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(aI))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(dS)
as:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f8
	e = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e
	f = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if e != 1 {
		goto at
	}
	if base.F64_eq(f, float64(60)) != 0 {
		goto e
	}
	if base.F64_eq(f, float64(123)) != 0 {
		goto e
	}
	if base.F64_eq(f, float64(38)) != 0 {
		goto v
	}
w:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iF
	Fn5584(m, b+4304, b+1504)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if 1 < uint64(c1+-1) {
		goto au
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) == 1 {
		goto x
	}
y:
	b6 = 0
	k8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jC == 7 {
		goto av
	}
	X = b6
aw:
	if X == 0 {
		Y = b6
		goto ax
	}
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = fi
ax:
	if Y == 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+3250032+Y<<2&28)))
	if int32(uint32(av)>>16) != Y {
		goto z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	b7 = c + fj
	b8 = av & 65535
	b9 = b8 << 3
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(b7+b8+b9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = jD
	k9 = *(*float64)(unsafe.Add(a, uint32(b7+b9+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = k9
ay:
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = de
	Fn10157(m, b+4304, b+1136, 125312, 3250104)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dg
	Fn9067(m, b+4304, b+1120)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aH
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = di
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aH
	if base.I32_wrap_i64(aH) != 4 {
		goto az
	}
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dj
	dk = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dj
	Fn9085(m, b+2128, b+1104)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	ca = base.B2i32(jI == 1)
aA:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if jJ != 1 {
		goto A
	}
	if ca == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 1
	la = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	lb = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_add(la, lb)
aB:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if fp == 0 {
		goto s
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jR
	Fn9166(m, b+2096, b+1056, 125312, b+1040, 3250176, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto g
q:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fQ
	dH = Fn10149(m, b+1760, b+1744)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if uint32(dH) <= 1 {
		goto aj
	}
	goto r
ak:
	k = base.I32_trunc_sat_f64_u(kk)
	goto al
t:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fU
	Fn9162(m, b+4304, b+1584, 45304, 3247872)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto an
ao:
	n = base.I32_trunc_sat_f64_u(km)
	goto ap
u:
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f0
	Fn9162(m, b+4304, b+1568, 245536, 3247944)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto ar
d:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f5
	Fn9869(m, b+4304, b+1536, b+1520)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = f7
	goto as
h:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	m.G0 = b + 4320
	return
f:
	if e != 1 {
		goto aC
	}
	if base.F64_eq(f, float64(60)) != 0 {
		goto B
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(l1)
	bP = c + l1
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(bP)+16)))
	kV = *(*float64)(unsafe.Add(a, uint32(bP)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cX
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ir
	Fn10157(m, b+2096, b+352, 376, 3248808)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = it
	Fn8763(m, b+1920, b+336)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cY
	cZ = 4688296415238029312
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cY
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ix
	Fn9218(m, b+2080, b+320, b+304, b+288)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iB = *(*int64)(unsafe.Add(a, uint32(l2)))
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iA
	Fn9870(m, b+4304, b+272, b+256, b+240)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto h
C:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g7
	bq = 0
	kD = *(*float64)(unsafe.Add(a, uint32(l2)))
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g8 == 7 {
		goto aD
	}
	C = bq
aE:
	if C == 0 {
		D = bq
		goto aF
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = em
aF:
	if D == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+3249240+D<<2&28)))
	if int32(uint32(al)>>16) != D {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	br = c + en
	bs = al & 65535
	bt = bs << 3
	g9 = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g9
	kE = *(*float64)(unsafe.Add(a, uint32(br+bt+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kE
aG:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cB
	Fn10157(m, b+4304, b+992, 125312, 3249312)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cE
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cD
	Fn9874(m, b+4304, b+976, b+960, b+944)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ay
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hg
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if cF&4294967167 != 67 {
		goto aH
	}
	if ay&4294967167 != 67 {
		goto i
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hk
	Fn10122(m, b+4304, b+896, b+880)
	a = m.M
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hm
E:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hu
	bu = 0
	kH = *(*float64)(unsafe.Add(a, uint32(l2)))
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hv == 7 {
		goto aI
	}
	E = bu
aJ:
	if E == 0 {
		F = bu
		goto aK
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = es
aK:
	if F == 0 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+3249384+F<<2&28)))
	if int32(uint32(am)>>16) != F {
		goto F
	}
	et = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bv = c + et
	bw = am & 65535
	bx = bw << 3
	hw = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hw
	kI = *(*float64)(unsafe.Add(a, uint32(bv+bx+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kI
aL:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cG
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hA
	Fn9881(m, b+4304, b+848, b+832)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = az
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hB
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if cI&4294967167 != 67 {
		goto aM
	}
	if az&4294967167 != 67 {
		goto j
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hF
	Fn10122(m, b+4304, b+784, b+768)
	a = m.M
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hH
G:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hP
	by = 0
	kL = *(*float64)(unsafe.Add(a, uint32(l2)))
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hQ == 7 {
		goto aN
	}
	G = by
aO:
	if G == 0 {
		H = by
		goto aP
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = ex
aP:
	if H == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+3249456+H<<2&28)))
	if int32(uint32(an)>>16) != H {
		goto H
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bz = c + ey
	bA = an & 65535
	bB = bA << 3
	hR = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hR
	kM = *(*float64)(unsafe.Add(a, uint32(bz+bB+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kM
aQ:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cJ
	Fn10157(m, b+4304, b+736, 125312, 3249528)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cL
	goto g
I:
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g5
	Fn9162(m, b+4304, b+1024, 45304, 3249168)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto C
e:
	a4 = 0
	kr = *(*float64)(unsafe.Add(a, uint32(l2)))
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gb == 7 {
		goto aR
	}
	r = a4
aS:
	if r == 0 {
		s = a4
		goto aT
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = dX
aT:
	if s == 0 {
		goto J
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[37])))
	if int32(uint32(af)>>16) != s {
		goto J
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	a5 = c + dY
	a6 = af & 65535
	a7 = a6 << 3
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gc
	ks = *(*float64)(unsafe.Add(a, uint32(a5+a7+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ks
aU:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ck
	Fn10157(m, b+4304, b+704, 125312, 3248160)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cm
	a8 = 0
	kt = *(*float64)(unsafe.Add(a, uint32(l2)))
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gf == 7 {
		goto aV
	}
	t = a8
aW:
	if t == 0 {
		u = a8
		goto aX
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = d1
aX:
	if u == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[38])))
	if int32(uint32(ag)>>16) != u {
		goto K
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	a9 = c + d2
	ba = ag & 65535
	bb = ba << 3
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gg
	ku = *(*float64)(unsafe.Add(a, uint32(a9+bb+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ku
aY:
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = co
	Fn10157(m, b+2144, b+672, 128016, 3248304)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	dn = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if cr != 1 {
		goto aZ
	}
	if cq != 1 {
		goto c
	}
	if base.F64_eq(dm, dn) != 0 {
		goto f
	}
c:
	bd = 0
	kv = *(*float64)(unsafe.Add(a, uint32(l2)))
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gs == 7 {
		goto a0
	}
	v = bd
a1:
	if v == 0 {
		w = bd
		goto a2
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = d7
a2:
	if w == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[39])))
	if int32(uint32(ai)>>16) != w {
		goto L
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	be = c + d8
	bf = ai & 65535
	bg = bf << 3
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gt
	kw = *(*float64)(unsafe.Add(a, uint32(be+bg+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kw
a3:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gx
	bh = 0
	kx = *(*float64)(unsafe.Add(a, uint32(l2)))
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gy == 7 {
		goto a4
	}
	x = bh
a5:
	if x == 0 {
		y = bh
		goto a6
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = ea
a6:
	if y == 0 {
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[40])))
	if int32(uint32(aj)>>16) != y {
		goto M
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bi = c + eb
	bj = aj & 65535
	bk = bj << 3
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gz
	ky = *(*float64)(unsafe.Add(a, uint32(bi+bk+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ky
a7:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	Fn10157(m, b+4304, b+192, 125312, 3249024)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cv
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	Fn9874(m, b+4304, b+176, b+160, b+144)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aw
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gG
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if cw&4294967167 != 67 {
		goto a8
	}
	if aw&4294967167 != 67 {
		goto k
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gK
	Fn10122(m, b+4304, b+96, b+80)
	a = m.M
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gM
N:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gU
	bl = 0
	kB = *(*float64)(unsafe.Add(a, uint32(l2)))
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gV == 7 {
		goto a9
	}
	z = bl
ba:
	if z == 0 {
		A = bl
		goto bb
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = eg
bb:
	if A == 0 {
		goto O
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[41])))
	if int32(uint32(ak)>>16) != A {
		goto O
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bm = c + eh
	bn = ak & 65535
	bo = bn << 3
	gW = int64(*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gW
	kC = *(*float64)(unsafe.Add(a, uint32(bm+bo+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kC
bc:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cx
	do = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if ax&-129 != 67 {
		goto bd
	}
	B = -32
be:
	ej = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	if ej != base.I32_trunc_sat_f64_u(do) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43]))) = 0
bf:
	bp = B + 4
	if bp != 0 {
		B = bp
		goto be
	}
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = do
	cz = 4639235381772943360
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cz
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cA
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b))) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g1
	Fn9876(m, b+4304, b+48, b+32, b+16, b)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto h
v:
	a0 = 0
	kp = *(*float64)(unsafe.Add(a, uint32(l2)))
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f9 == 7 {
		goto bg
	}
	p = a0
bh:
	if p == 0 {
		q = a0
		goto bi
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = dV
bi:
	if q == 0 {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+3249168+q<<2&28)))
	if int32(uint32(ae)>>16) != q {
		goto I
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	a1 = c + dW
	a2 = ae & 65535
	a3 = a2 << 3
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ga
	kq = *(*float64)(unsafe.Add(a, uint32(a1+a3+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kq
	goto C
at:
	ad = base.I32_trunc_sat_f64_u(f)
	dU = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto bj
	}
	if ad == 60 {
		goto e
	}
bj:
	if base.I32_wrap_i64(e) != 1 {
		goto bk
	}
	if ad == 123 {
		goto e
	}
bk:
	if base.I32_wrap_i64(e) != 1 {
		goto w
	}
	if ad != 38 {
		goto w
	}
	goto v
bg:
	p = base.I32_trunc_sat_f64_u(kp)
	goto bh
aR:
	r = base.I32_trunc_sat_f64_u(kr)
	goto aS
J:
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ge
	Fn9162(m, b+4304, b+720, 245536, 3248088)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aU
aV:
	t = base.I32_trunc_sat_f64_u(kt)
	goto aW
K:
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gi
	Fn9162(m, b+4304, b+688, 245536, 3248232)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aY
aZ:
	bc = base.I32_wrap_i64(cq)
	ah = base.I32_wrap_i64(cr)
	if ah&-129 != 67 {
		goto bl
	}
	if bc&-129 == 67 {
		goto bm
	}
bl:
	if ah != bc {
		goto c
	}
	if ah != 4 {
		goto bn
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gm
	d5 = Fn10146(m, b+656, b+640)
	a = m.M
	if d5 == 0 {
		goto f
	}
	goto c
bn:
	if base.I32_trunc_sat_f64_u(dm) == base.I32_trunc_sat_f64_u(dn) {
		goto f
	}
	goto c
bm:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gr
	d6 = Fn10130(m, b+624, b+608)
	a = m.M
	if d6 == 0 {
		goto c
	}
	goto f
a0:
	v = base.I32_trunc_sat_f64_u(kv)
	goto a1
L:
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gv
	Fn9162(m, b+4304, b+224, 45304, 3248880)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto a3
a4:
	x = base.I32_trunc_sat_f64_u(kx)
	goto a5
M:
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gB
	Fn9162(m, b+4304, b+208, 245536, 3248952)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto a7
k:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gQ
	Fn9559(m, b+4304, b+128, b+112)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gS
	goto N
a8:
	if cw != 1 {
		goto k
	}
	if aw != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	kz = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	kA = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_add(kz, kA)
	goto N
a9:
	z = base.I32_trunc_sat_f64_u(kB)
	goto ba
O:
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gY
	Fn9162(m, b+4304, b+64, 264992, 3249096)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto bc
aD:
	C = base.I32_trunc_sat_f64_u(kD)
	goto aE
D:
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hb
	Fn9162(m, b+4304, b+1008, 245536, 3249240)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto aG
i:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hq
	Fn9559(m, b+4304, b+928, b+912)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hs
	goto E
aH:
	if cF != 1 {
		goto i
	}
	if ay != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	kF = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	kG = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_add(kF, kG)
	goto E
aI:
	E = base.I32_trunc_sat_f64_u(kH)
	goto aJ
F:
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hy
	Fn9162(m, b+4304, b+864, 288936, 3249384)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto aL
j:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hL
	Fn9559(m, b+4304, b+816, b+800)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hN
	goto G
aM:
	if cI != 1 {
		goto j
	}
	if az != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	kK = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_add(kJ, kK)
	goto G
aN:
	G = base.I32_trunc_sat_f64_u(kL)
	goto aO
H:
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hT
	Fn9162(m, b+4304, b+752, 245536, 3249456)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto aQ
B:
	bC = 0
	kN = *(*float64)(unsafe.Add(a, uint32(l2)))
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hU == 7 {
		goto bo
	}
	I = bC
bp:
	if I == 0 {
		J = bC
		goto bq
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = eB
bq:
	if J == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[44])))
	if int32(uint32(ao)>>16) != J {
		goto P
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bD = c + eC
	bE = ao & 65535
	bF = bE << 3
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(bD+bE+bF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hV
	kO = *(*float64)(unsafe.Add(a, uint32(bD+bF+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kO
br:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cN
	Fn10157(m, b+2112, b+576, 263568, 3248448)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(cP+-1) {
		goto bs
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) != 1 {
		goto b
	}
bt:
	bG = 0
	kP = *(*float64)(unsafe.Add(a, uint32(l2)))
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h0 == 7 {
		goto bu
	}
	K = bG
bv:
	if K == 0 {
		L = bG
		goto bw
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = eG
bw:
	if L == 0 {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[45])))
	if int32(uint32(ap)>>16) != L {
		goto Q
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bH = c + eH
	bI = ap & 65535
	bJ = bI << 3
	h1 = int64(*(*uint8)(unsafe.Add(a, uint32(bH+bI+bJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h1
	kQ = *(*float64)(unsafe.Add(a, uint32(bH+bJ+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kQ
bx:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cQ
	Fn10157(m, b+2096, b+528, 125312, 3248592)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h5
	Fn9067(m, b+4304, b+512)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aA
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cS
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aA
	if base.I32_wrap_i64(aA) != 4 {
		goto by
	}
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cT
	cU = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cT
	Fn9085(m, b+2048, b+496)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	bK = base.B2i32(h8 == 1)
bz:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if h9 != 1 {
		goto R
	}
	if bK == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	kR = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	kS = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_add(kR, kS)
bA:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+2088))
	if eN == 0 {
		goto bB
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ii
	Fn9166(m, b+2016, b+448, 125312, b+432, 3248664, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ik
	bL = 0
	kT = *(*float64)(unsafe.Add(a, uint32(l2)))
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if il == 7 {
		goto bC
	}
	N = bL
bD:
	if N == 0 {
		O = bL
		goto bE
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = eP
bE:
	if O == 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[46])))
	if int32(uint32(aq)>>16) != O {
		goto S
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bM = c + eQ
	bN = aq & 65535
	bO = bN << 3
	im = int64(*(*uint8)(unsafe.Add(a, uint32(bM+bN+bO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = im
	kU = *(*float64)(unsafe.Add(a, uint32(bM+bO+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kU
bF:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aB
	cV = 4639270566145032192
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cV
	cW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cV
	Fn9870(m, b+4304, b+400, b+384, b+368)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto h
aC:
	if base.I32_wrap_i64(e) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 60 {
		goto b
	}
	goto B
bo:
	I = base.I32_trunc_sat_f64_u(kN)
	goto bp
P:
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hX
	Fn9162(m, b+4304, b+592, 245536, 3248376)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto br
bs:
	if cP == 0 {
		goto b
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hZ
	eF = Fn10003(m, b+560)
	a = m.M
	if eF == 0 {
		goto b
	}
	goto bt
bu:
	K = base.I32_trunc_sat_f64_u(kP)
	goto bv
Q:
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h3
	Fn9162(m, b+4304, b+544, 245536, 3248520)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto bx
by:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4607182418800017408
	bK = 1
	goto bz
R:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = id
	Fn9558(m, b+2032, b+480, b+464)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto bA
bB:
	Fn10017(m, 42, 96824)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	N = base.I32_trunc_sat_f64_u(kT)
	goto bD
S:
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = io
	Fn9162(m, b+4304, b+416, 264992, 3248736)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto bF
x:
	bQ = 0
	kW = *(*float64)(unsafe.Add(a, uint32(l2)))
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iI == 7 {
		goto bG
	}
	P = bQ
bH:
	if P == 0 {
		Q = bQ
		goto bI
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = e0
bI:
	if Q == 0 {
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+3249600+Q<<2&28)))
	if int32(uint32(ar)>>16) != Q {
		goto T
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bR = c + e1
	bS = ar & 65535
	bT = bS << 3
	iJ = int64(*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = iJ
	kX = *(*float64)(unsafe.Add(a, uint32(bR+bT+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kX
bJ:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iN
	bU = 0
	kY = *(*float64)(unsafe.Add(a, uint32(l2)))
	iO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iO == 7 {
		goto bK
	}
	R = bU
bL:
	if R == 0 {
		S = bU
		goto bM
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = e3
bM:
	if S == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+3249672+S<<2&28)))
	if int32(uint32(as)>>16) != S {
		goto U
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	bV = c + e4
	bW = as & 65535
	bX = bW << 3
	iP = int64(*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = iP
	kZ = *(*float64)(unsafe.Add(a, uint32(bV+bX+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kZ
bN:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c2
	Fn10157(m, b+4304, b+1440, 125312, 3249744)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c5
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c4
	Fn9874(m, b+4304, b+1424, b+1408, b+1392)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aD
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iW
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if c6&4294967167 != 67 {
		goto bO
	}
	if aD&4294967167 != 67 {
		goto l
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = i0
	Fn10122(m, b+4304, b+1344, b+1328)
	a = m.M
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = i2
V:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jc
	bY = 0
	k2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jd == 7 {
		goto bP
	}
	T = bY
bQ:
	if T == 0 {
		U = bY
		goto bR
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = e9
bR:
	if U == 0 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+3249816+U<<2&28)))
	if int32(uint32(at)>>16) != U {
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	bZ = c + fa
	b0 = at & 65535
	b1 = b0 << 3
	je = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = je
	k3 = *(*float64)(unsafe.Add(a, uint32(bZ+b1+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = k3
bS:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aE
	c7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c7
	c8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aF
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jh
	Fn9870(m, b+4304, b+1296, b+1280, b+1264)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aG
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jj
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if c9&4294967167 != 67 {
		goto bT
	}
	if aG&4294967167 != 67 {
		goto m
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jn
	Fn10122(m, b+4304, b+1216, b+1200)
	a = m.M
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jp
X:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jx
	b2 = 0
	k6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	jy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jy == 7 {
		goto bU
	}
	V = b2
bV:
	if V == 0 {
		W = b2
		goto bW
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = fe
bW:
	if W == 0 {
		goto Y
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+3249888+W<<2&28)))
	if int32(uint32(au)>>16) != W {
		goto Y
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	b3 = c + ff
	b4 = au & 65535
	b5 = b4 << 3
	jz = int64(*(*uint8)(unsafe.Add(a, uint32(b3+b4+b5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = jz
	k7 = *(*float64)(unsafe.Add(a, uint32(b3+b5+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = k7
bX:
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = da
	Fn10157(m, b+4304, b+1168, 125312, 3249960)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dc
	goto g
au:
	if c1 == 0 {
		goto y
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iH
	eZ = Fn10003(m, b+1488)
	a = m.M
	if eZ == 0 {
		goto y
	}
	goto x
bG:
	P = base.I32_trunc_sat_f64_u(kW)
	goto bH
T:
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iL
	Fn9162(m, b+4304, b+1472, 45304, 3249600)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto bJ
bK:
	R = base.I32_trunc_sat_f64_u(kY)
	goto bL
U:
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iR
	Fn9162(m, b+4304, b+1456, 245536, 3249672)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto bN
l:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = i6
	Fn9559(m, b+4304, b+1376, b+1360)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = i8
	goto V
bO:
	if c6 != 1 {
		goto l
	}
	if aD != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	k0 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	k1 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_add(k0, k1)
	goto V
bP:
	T = base.I32_trunc_sat_f64_u(k2)
	goto bQ
W:
	jf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jg
	Fn9162(m, b+4304, b+1312, 288960, 3249816)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto bS
m:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jt
	Fn9559(m, b+4304, b+1248, b+1232)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jv
	goto X
bT:
	if c9 != 1 {
		goto m
	}
	if aG != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	k4 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_add(k4, k5)
	goto X
bU:
	V = base.I32_trunc_sat_f64_u(k6)
	goto bV
Y:
	jA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jB
	Fn9162(m, b+4304, b+1184, 245536, 3249888)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto bX
av:
	X = base.I32_trunc_sat_f64_u(k8)
	goto aw
z:
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jF
	Fn9162(m, b+4304, b+1152, 245536, 3250032)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto ay
az:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 4607182418800017408
	ca = 1
	goto aA
A:
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jN
	Fn9558(m, b+2112, b+1088, b+1072)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto aB
	goto s
}
func Fn6984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aX, b, aY, aZ, D, E, a0, a1, a2, j, a3, a4, a5, a6, a7, a8 int32
	var a9, F, ba, bb, bc, bd, be, bf, bg, l, bh, G, bi, o, H, d int32
	var bj, I, bk, bl, bm, k, bn, bo, bp, bq, br, bs, bt, J, h, K int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, p, bE, bF, bG, bH, bI int32
	var bJ, L, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4 int32
	var c, b5, b6, b7, b8, b9, ca, cb, cc, q, cd, ce, cf, cg, f, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, N, O, cr, cs, ct, cu, cv int64
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, r, cF, P, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, s, cS, cT, cU, cV, cW, cX, cY int64
	var e, cZ, c0, c1, c2, c3, c4, c5, Q, c6, c7, c8, c9, da, db, dc int64
	var dd, t, de, R, df, dg, dh, di, dj, dk, dl, dm, dn, n, do, dp int64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, S, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, u, dI, T, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, U, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, V, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, et, W, eu, ev, ew, ex, X, ey, ez, eA int64
	var eB, eC, Y, Z, aa, eD, eE, eF, eG, eH, eI, eJ, eK, ab, eL, eM int64
	var eN, eO, eP, ac, ad, ae, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, af, e8, ag, ah, e9, fa, fb, fc int64
	var fd, fe, ai, aj, ff, fg, v, fh, ak, fi, fj, fk, fl, fm, fn, fo int64
	var fp, fq, fr, fs, ft, al, fu, fv, fw, fx, fy, am, an, ao, fz, fA int64
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, w, fM, ap, fN, fO int64
	var fP, fQ, fR, aq, ar, as, fS, fT, fU, fV, fW, fX, fY, fZ, at, f0 int64
	var f1, f2, f3, f4, au, av, aw, f5, f6, f7, f8, f9, ga, ax, ay, gb int64
	var gc, gd, ge, gf, gg, x, y, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var gr, z, gs, az, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int64
	var aA, aB, gF, gG, aC, aD, gH, gI, aE, aF, gJ, gK, aG, aH, gL, gM int64
	var aI, gN, gO, gP, gQ, gR, aJ, aK, aL, gS, gT, gU, gV, gW, aM, gX int64
	var aN, gY int64
	var gZ, g, g0, g1, g2, g3, A, g4, i, aO, aP, g5, g6, B, aQ, g7 float64
	var g8, g9, ha, hb, hc, hd, aR, aS, he, hf, hg, hh, hi, hj, hk, hl float64
	var hm, C, hn, aT, aU, aV, ho, hp, hq, hr, aW, hs, ht float64
	_, _, _ = a9, bm, bn
	aX = m.G0
	b = aX - 4160
	m.G0 = b
	if 33030144 <= uint32(b+2096) {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+2096)) < 131073 {
		goto q
	}
	Fn8678(m, b+2096)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
q:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cc
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if q == c {
		goto r
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = base.I32_trunc_sat_f64_u(gZ)
	if q != 7 {
		goto I
	}
	if D == 0 {
		goto r
	}
I:
	if base.I32_wrap_i64(q) != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = *(*int32)(unsafe.Add(a, uint32(E+D)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(a0)
	j = E
K:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cg
	f = 7
	g = float64(0)
b:
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ch != 1 {
		goto s
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if ci != 1 {
		goto s
	}
	g0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.F64_ge(g0, g1) != 0 {
		goto t
	}
L:
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	a9 = base.B2i32(s != 195)
	if s != 195 {
		goto e
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cS != 1 {
		goto e
	}
	A = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ge(A, float64(0)) == 0 {
		goto e
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = j + base.I32_trunc_sat_f64_u(g4)
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(A, base.F64_convert_i32_s(ba)) == 0 {
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(A))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(bb)
M:
	i = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	e = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c5
	Fn6985(m, b+4144, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if 1 < uint64(Q+-1) {
		goto N
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto u
	}
v:
	bm = base.B2i32(e != 1)
	if e != 1 {
		goto O
	}
	if base.F64_eq(i, float64(92)) != 0 {
		goto w
	}
	if base.F64_eq(i, float64(8232)) != 0 {
		goto f
	}
	if base.F64_eq(i, float64(8233)) != 0 {
		goto f
	}
	if base.F64_eq(i, float64(10)) != 0 {
		goto g
	}
	if base.F64_eq(i, float64(13)) != 0 {
		goto g
	}
x:
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if aI == 1 {
		aJ = aI
		goto P
	}
	gN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gO
	Fn9067(m, b+4144, b+1104)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = gQ
	gR = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	aJ = gR
P:
	if base.I32_wrap_i64(aJ) != 4 {
		goto Q
	}
	aK = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aL
	Fn9085(m, b+1680, b+1088)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gV
	Fn9070(m, b+4144, 0, b+1072, b+1056)
	a = m.M
	b3 = m.ExcPending
	if b3 == 0 {
		gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = gW
		aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
		*(*int64)(unsafe.Add(a, uint32(l4))) = aM
		*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aM
		gX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gX
		goto b
	}
a:
	return
r:
	Fn10017(m, 42, 96968)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ce
	Fn9872(m, b+1984, b+1632)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	j = a2
	goto K
c:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dn
	n = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = n
	do = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dp
	B = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if n&-129 != 67 {
		goto R
	}
	l = -32
S:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	if bh != base.I32_trunc_sat_f64_u(B) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43]))) = 0
T:
	G = l + 4
	if G != 0 {
		l = G
		goto S
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = g
	dq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = g
	if 1 < uint64(f+-1) {
		goto U
	}
	aQ = float64(0)
	o = base.F64_gt(g, aQ) | base.F64_lt(g, aQ)
y:
	H = 6
	Fn9120(m, l0, H)
	a = m.M
	g7 = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = j + base.I32_trunc_sat_f64_u(g7)
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = g8
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = B
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(dw)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(f)
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = g9
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dx)
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = ha
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(dy)
	bj = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = base.F64_convert_i32_s(o)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	if I != 0 {
		goto V
	}
	bk = Fn10115(m, 266424)
	a = m.M
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(bk)
	dz = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	Fn9394(m, b+4144, b+1136, 2212872, b+1120)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
W:
	m.G0 = b + 4160
	return
t:
	cn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cq
	Fn10157(m, b+1968, b+1584, 125824, 3059448)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = N
	cr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l7)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cr
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cy
	Fn9933(m, b+4144, b+1568, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cE
	Fn9874(m, b+4144, b+1488, b+1472, b+1456)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = r
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cF
	P = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if P&4294967167 != 67 {
		goto X
	}
	if r&4294967167 != 67 {
		goto j
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cJ
	Fn10122(m, b+4144, b+1408, b+1392)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cL
	goto c
s:
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cm
	a3 = Fn10149(m, b+1616, b+1600)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 1 < uint32(a3) {
		goto L
	}
	goto t
j:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cP
	Fn9559(m, b+4144, b+1440, b+1424)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cR
	goto c
X:
	if P != 1 {
		goto j
	}
	if r != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_add(g2, g3)
	goto c
e:
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cW
	Fn9869(m, b+4144, b+1376, b+1360)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cY
	goto M
u:
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dd
	Fn9874(m, b+4144, b+1264, b+1248, b+1232)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = t
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = de
	R = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if R&4294967167 != 67 {
		goto Y
	}
	if t&4294967167 != 67 {
		goto k
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = di
	Fn10122(m, b+1968, b+1184, b+1168)
	a = m.M
	goto c
N:
	if Q == 0 {
		goto v
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c7
	be = Fn10003(m, b+1280)
	a = m.M
	if be == 0 {
		goto v
	}
	goto u
k:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dm
	Fn9559(m, b+1968, b+1216, b+1200)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
Y:
	if R != 1 {
		goto k
	}
	if t != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_add(g5, g6)
	goto c
U:
	if base.B2i32(f == 0) != 0 {
		o = 0
		goto y
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dv
	bi = Fn10003(m, b+1152)
	a = m.M
	o = bi
	goto y
V:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(I)
	goto W
z:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if aB == 0 {
		goto A
	}
	if aB != 7 {
		goto Z
	}
	hs = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(hs) == 0 {
		goto A
	}
Z:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gG
	Fn10157(m, b+4144, b+32, 125312, 3060096)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aD
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l4))) = aD
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gI
	Fn10157(m, b+4144, b+16, 125880, 3060168)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aF
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l5))) = aF
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gK
	Fn10157(m, b+4144, b, 125896, 3060240)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aH
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l6))) = aH
	gL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gM
	f = aA
	g = aW
	goto b
h:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gr
	Fn10157(m, b+4144, b+144, 125872, 3060024)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = z
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gs
	az = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if az&4294967167 != 67 {
		goto aa
	}
	if z&4294967167 != 67 {
		goto l
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gw
	Fn10122(m, b+1952, b+96, b+80)
	a = m.M
B:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gE
	aA = f
	aW = g
	goto z
g:
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e1
	bC = Fn10129(m, b+1040, 125840, 8)
	a = m.M
	if bC == 0 {
		goto ab
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e7
	Fn9874(m, b+4144, b+1024, b+1008, b+992)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = af
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e8
	p = base.I32_wrap_i64(af)
	if p < 6 {
		goto m
	}
	hj = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hj) == 0) != 0 {
		goto m
	}
	if p|128 == 195 {
		goto m
	}
	ag = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ah
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ah
	Fn9293(m, b+4144, b+976, b+960)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fc
ac:
	ai = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aj
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	Fn9233(m, b+4144, b+944, b+928)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = v
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fh
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if ak&4294967167 != 67 {
		goto ad
	}
	if v&4294967167 != 67 {
		goto n
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fl
	Fn10122(m, b+1920, b+880, b+864)
	a = m.M
C:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ft
	al = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if al == 1 {
		am = al
		goto ae
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fv
	Fn9067(m, b+4144, b+848)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fx
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	am = fy
ae:
	if base.I32_wrap_i64(am) != 4 {
		goto af
	}
	an = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ao
	Fn9085(m, b+1776, b+832)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fC
	Fn9070(m, b+4144, 0, b+816, b+800)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fE
ag:
	fF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fG
	if e != 1 {
		goto ah
	}
	if base.F64_eq(i, float64(13)) != 0 {
		goto D
	}
d:
	at = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if at == 1 {
		au = at
		goto ai
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f1
	Fn9067(m, b+4144, b+688)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = f3
	f4 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	au = f4
ai:
	if base.I32_wrap_i64(au) != 4 {
		goto aj
	}
	av = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aw
	Fn9085(m, b+1712, b+672)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f8
	Fn9070(m, b+4144, 0, b+656, b+640)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = ga
ak:
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ay
	gb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ay
	goto b
E:
	if base.I32_wrap_i64(e) != 1 {
		goto al
	}
	if k == 10 {
		goto g
	}
al:
	if base.I32_wrap_i64(e) != 1 {
		goto x
	}
	if k != 13 {
		goto x
	}
	goto g
f:
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if X == 1 {
		Y = X
		goto am
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ez
	Fn9067(m, b+4144, b+528)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = eB
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	Y = eC
am:
	if base.I32_wrap_i64(Y) != 4 {
		goto an
	}
	Z = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	Fn9085(m, b+1872, b+512)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eG
	Fn9070(m, b+4144, 0, b+496, b+480)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = eI
ao:
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eK
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if ab == 1 {
		ac = ab
		goto ap
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eM
	Fn9067(m, b+4144, b+464)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = eO
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	ac = eP
ap:
	if base.I32_wrap_i64(ac) != 4 {
		goto aq
	}
	ad = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	Fn9085(m, b+1840, b+448)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eT
	Fn9070(m, b+4144, 0, b+432, b+416)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = eV
ar:
	eW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eZ
	goto b
F:
	if base.I32_wrap_i64(e) != 1 {
		goto as
	}
	if k == 8232 {
		goto f
	}
as:
	if base.I32_wrap_i64(e) != 1 {
		goto E
	}
	if k != 8233 {
		goto E
	}
	goto f
w:
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dH
	Fn9874(m, b+4144, b+400, b+384, b+368)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = u
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dI
	T = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if T&4294967167 != 67 {
		goto at
	}
	if u&4294967167 != 67 {
		goto o
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dM
	Fn10122(m, b+1968, b+320, b+304)
	a = m.M
G:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d4
	bq = Fn10129(m, b+288, 125840, 8)
	a = m.M
	U = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(bq)
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	ee = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ef
	Fn6986(m, b+1936, l1, b+272, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eh
	Fn10157(m, b+4144, b+176, 125872, 3059952)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = V
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ei
	if base.I32_wrap_i64(V) != 7 {
		goto h
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.I32_trunc_sat_f64_u(hd) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = f
	if 1 < uint64(f+-1) {
		goto au
	}
	aR = float64(0)
	if base.F64_gt(g, aR)|base.F64_lt(g, aR) != 1 {
		goto p
	}
	goto h
O:
	k = base.I32_trunc_sat_f64_u(i)
	bn = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto F
	}
	if k != 92 {
		goto F
	}
	goto w
o:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dQ
	Fn9559(m, b+4144, b+352, b+336)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dS
	goto G
at:
	if T != 1 {
		goto o
	}
	if u != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	hb = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	hc = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_add(hb, hc)
	goto G
p:
	el = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eq
	J = 3
	Fn9120(m, b+1904, J)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	h = j + base.I32_trunc_sat_f64_u(aS)
	he = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = he
	er = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(er)
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = hf
	es = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(es)
	hg = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = hg
	et = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(et)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	if K != 0 {
		goto av
	}
	bu = Fn10115(m, 266384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(bu)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ew
	Fn9394(m, b+4144, b+64, 2212800, b+48)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
aw:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	aA = ex
	aW = aS
	goto z
au:
	if f == 0 {
		goto p
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ek
	bt = Fn10003(m, b+160)
	a = m.M
	if bt != 0 {
		goto h
	}
	goto p
av:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(K)
	goto aw
an:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	hh = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(hh, float64(1))
	goto ao
aq:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	hi = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(hi, float64(1))
	goto ar
ab:
	gd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gg
	Fn10157(m, b+4144, b+624, 125824, 3060312)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	gh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gp
	Fn9933(m, b+4144, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
m:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fe
	goto ac
n:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fp
	Fn9559(m, b+4144, b+912, b+896)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fr
	goto C
ad:
	if ak != 1 {
		goto n
	}
	if v != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	hk = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	hl = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_add(hk, hl)
	goto C
af:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	hm = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(hm, float64(1))
	goto ag
D:
	if s != 195 {
		goto i
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if fH != 1 {
		goto i
	}
	C = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ge(C, float64(0)) == 0 {
		goto i
	}
	hn = *(*float64)(unsafe.Add(a, uint32(l3)))
	L = j + base.I32_trunc_sat_f64_u(hn)
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(C, base.F64_convert_i32_s(bK)) == 0 {
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(C))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	aT = base.F64_convert_i32_u(bL)
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = aT
	aV = aT
ax:
	if base.F64_eq(aV, float64(10)) != 0 {
		goto H
	}
	goto d
ah:
	if base.I32_wrap_i64(e) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(i) != 13 {
		goto d
	}
	goto D
H:
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if ap == 1 {
		aq = ap
		goto ay
	}
	fN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fO
	Fn9067(m, b+4144, b+752)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fQ
	fR = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	aq = fR
ay:
	if base.I32_wrap_i64(aq) != 4 {
		goto az
	}
	ar = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = as
	Fn9085(m, b+1744, b+736)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fV
	Fn9070(m, b+4144, 0, b+720, b+704)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fX
aA:
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fZ
	goto d
aB:
	if base.I32_wrap_i64(w) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aU) != 10 {
		goto d
	}
	goto H
i:
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fL
	Fn9869(m, b+4144, b+784, b+768)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = w
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fM
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if w != 1 {
		goto aB
	}
	aV = aU
	goto ax
az:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	ho = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(ho, float64(1))
	goto aA
aj:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	hp = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(hp, float64(1))
	goto ak
l:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gA
	Fn9559(m, b+4144, b+128, b+112)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gC
	goto B
aa:
	if az != 1 {
		goto l
	}
	if z != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	hq = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	hr = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_add(hq, hr)
	goto B
A:
	Fn10017(m, 42, 96968)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ht = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(ht, float64(1))
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aN
	gY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gY
	goto b
}
func Fn10185(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	c = *(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(l1))+4))
	Fn8966(m, l0, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}

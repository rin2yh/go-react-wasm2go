package p25

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p24"
	"math"
	"unsafe"
)

func Fn57(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var az, b, aA, aB, aC, g, D, E, u, k, aD, aE, aF, aG, h, aH int32
	var F, l, G, aI, aJ, H, aK, I, J, v, n, aL, aM, aN, aO, o int32
	var aP, aQ, p, K, L, N, c, aR, O, aS, P, aT, aU, e, aV, i int32
	var w, Q, x, aW, aX, aY, y, z, A, aZ, a0, R, S, a1, a2, a3 int32
	var a4, a5, a6, T, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, U, V int32
	var W, B, q, bh, bi, bj, j, r, X, bk, Y, bl, C, Z, aa, bm int32
	var bn, ab, bo, bp, bq, br, ac, bs, bt, bu, bv int32
	var s, bw, bx, by, bz, bA, bB, bC, bD, f, bE, bF, bG, bH, ad, ae int64
	var bI, af, bJ, bK, bL, bM, bN, bO, bP, ag, bQ, bR, bS, bT, bU, ah int64
	var bV, bW, bX, bY, bZ, b0, b1, ai, aj, b2, b3, ak, b4, b5, b6, b7 int64
	var b8, al, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, am, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var an, ao, ap, aq, ar, t, as, at, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, au, cT, cU, av, aw, cV, cW int64
	var cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, d, ax float64
	var ay float64
	az = m.G0
	b = az - 2704
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(aA-(b+640)) < 131073 {
		goto c
	}
	Fn390(m, b+640)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	aC = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[2]))))
	u = D * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if uint32(aD) <= uint32(k) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = k + E
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = 72
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(k)>>4)))) = uint8(aF)
	h = k
i:
	aH = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	l = F + h
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	G = h + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	base.MemoryFill(m, F+G, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(g+h))) = 0
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bA
	Fn50(m, b+2688)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	Fn50(m, b+592)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	H = b + 560
	aK = 16
	I = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[2]))))
	v = I * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if uint32(aL) <= uint32(n) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = n + J
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	aN = 7
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(n)>>4)))) = uint8(aN)
	o = n
k:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_convert_i32_u(o)
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aQ + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(aK)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aP)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	K = o + 16
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto l
	}
	N = L
m:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = N
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	c = g + base.I32_trunc_sat_f64_u(c1)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -4616189618054758400
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16908545
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bw)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = f
	aR = 328
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(aR)
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = c2
	bE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(bF)
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = c3
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(bE)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = c0
	O = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(bB)
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = c4
	bG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(bG)
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = c5
	bH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = f
	aS = 14
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aS)
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if P != 0 {
		goto n
	}
	aT = 0
	aU = m.G0
	e = aU - 32
	m.G0 = e
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[9])))
	w = Fn1828(m, i, i)
	a = m.M
	Q = i << 3
	if Q == aT {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+aW, x+97104, Q)
o:
	if i < 1 {
		goto p
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	y = 97104
	z = aX
	A = aY
q:
	ad = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if ad&-8796093022208 != -1618481116086272 {
		R = A
		goto r
	}
	aZ = Fn1837(m, base.I32_wrap_i64(ad))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aZ)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ae
	bI = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bI
	Fn1834(m, w, z, e)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	R = a0
r:
	S = z + 1
	if i != S {
		y = y + 8
		z = S
		A = R
		goto q
	}
p:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(w)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	Fn721(m, b+2688, b+464, 1059312, b+448)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
s:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bN
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 != 7 {
		goto t
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(c6) == 0 {
		goto d
	}
t:
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	Fn1867(m, b+2688, b+432, 83048, 1200576)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = c7
	if base.I32_wrap_i64(ag) != 1 {
		goto u
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bR
v:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(c8, float64(1))
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bU
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ah
	if base.I32_wrap_i64(ah) == 0 {
		goto w
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	Fn529(m, b+2688, b+400, 83048, b+384, 1200648, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	Fn1867(m, b+624, b+368, 83144, 1200720)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l5))) = b1
	ai = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ai
	c9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	T = base.I32_trunc_sat_f64_u(c9)
	aj = ai & 4294967295
	if aj != 7 {
		goto x
	}
	if T == 0 {
		goto e
	}
x:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b3
	Fn1867(m, b+2688, b+352, 83192, 1200792)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = da
	if base.I32_wrap_i64(ak) != 1 {
		goto y
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b5
z:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	db = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_add(db, float64(1))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b8
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = al
	if base.I32_wrap_i64(al) == 0 {
		goto A
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cc
	Fn529(m, b+2688, b+320, 83192, b+304, 1200864, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cg
	Fn1867(m, b+592, b+288, 83048, 1059384)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if bb != 1 {
		goto B
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ci
C:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_add(dc, float64(1))
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	Fn529(m, b+2688, b+256, 83048, b+240, 1059456, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if aj != 72 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(g+T)+12))
	if be == 0 {
		goto E
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cr
	Fn1867(m, b+544, b+160, 68168, 1200936)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	Fn1159(m, b+2688, b+144, b+128, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cz
F:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cI
e:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	Fn1867(m, b+2688, b+48, 83120, 1201008)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	au = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = au
	*(*float64)(unsafe.Add(a, uint32(l2))) = ax
	if base.I32_wrap_i64(au) == 7 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4607182418800017408
H:
	cT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	Fn1867(m, b+2688, b+32, 83160, 1059528)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cW
	Fn51(m, b+592, l1, b+16, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
d:
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cY
	m.G0 = b + 2704
	return
a:
	return
h:
	aG = Fn1760(m, E, 72)
	a = m.M
	h = aG
	goto i
j:
	aO = Fn1760(m, J, 7)
	a = m.M
	o = aO
	goto k
l:
	N = K
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(P)
	goto s
A:
	Fn1758(m, 42, 67216)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1758(m, 42, 67216)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	Fn477(m, b+496, b+416)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto v
y:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b7
	Fn477(m, b+496, b+336)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto z
B:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ck
	Fn477(m, b+2688, b+272)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto C
D:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cK
	Fn1867(m, b+528, b+224, 68168, 1281864)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	Fn1159(m, b+576, b+208, b+192, b+176)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto e
E:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	V = 72
	W = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[2]))))
	B = U * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if uint32(bh) <= uint32(q) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3]))) = q + W
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(q)>>4)))) = uint8(V)
	j = q
J:
	r = g + j
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	X = b + 96
	d = *(*float64)(unsafe.Add(a, uint32(X)))
	an = *(*int64)(unsafe.Add(a, uint32(X)+8))
	ao = an + -1
	if 3 < uint64(ao) {
		goto b
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto K
	}
	ap = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ap) {
		goto L
	}
	aq = ap
M:
	t = aq
f:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bn + j
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	if t == 0 {
		goto N
	}
	as = t
O:
	*(*int64)(unsafe.Add(a, uint32(ab+bm)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(j)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	cC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	Fn804(m, b+2688, b+80, b+64)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cG
	goto F
I:
	bj = Fn1760(m, W, V)
	a = m.M
	j = bj
	goto J
b:
	t = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
K:
	if base.F64_ge(d, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
P:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	aa = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
Q:
	t = base.I64_extend_i32_u(aa) | -2212217395085312
	goto f
L:
	aq = 9221120237041090560
	goto M
g:
	bk = 0
	Y = Fn1738(m, bk, 4)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	C = Y + bl
	ar = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(d, float64(0))
	if uint64(ar) < 4294967296 {
		goto R
	}
	Z = 2
S:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Z
	aa = Y
	goto Q
R:
	Z = 1
	goto S
N:
	as = -2243003720663040
	goto O
G:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	ac = base.I32_trunc_sat_f64_u(ax)
	if ac != 0 {
		goto T
	}
	ay = float64(0)
U:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ay
	if ac == 0 {
		goto d
	}
	goto H
T:
	ay = float64(1)
	goto U
}
func Fn80(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, a8, b, ab, k, j, l, ac, a9, ba, bb, ad, q, bc, bd, c int32
	var ae, C, be, bf, bg, af, ag, ah, ai, D, bh, E, F, bi, bj, v int32
	var bk, bl, bm, r, s, bn, bo, bp, G, bq, br, aj, ak, bs, bt, al int32
	var H, I, w, am, bu, bv, an, bw, ao, bx, ap, aq, f, g, h, ar int32
	var by, bz, J, bA, bB, bC, A, bD, as, bE, at, bF, bG, bH, bI, bJ int32
	var K, bK, t, bL, d, au, L, bM, bN, bO, av, aw, ax, ay, N, bP int32
	var O, P, bQ, bR, bS, bT, bU, bV, x, bW, az, u, bX, bY, e, aA int32
	var Q, bZ, b0, b1, aB, aC, aD, aE, R, b2, S, T, b3, b4, y, b5 int32
	var b6, aF, aG, U, aH, aI, b7, V, b8, b9, ca, cb int32
	var i, cc, cd, ce, cf, aJ, n, aK, aL, cg, ch, ci, cj, ck, aM, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, aN, cw, cx, cy, cz, cA int64
	var cB, aO, cC, aP, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, aQ, cR, cS, W, cT, cU, B, aR, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, X, c3, c4, aS, o, aT, aU, c5, c6, c7, c8, c9, aV, da int64
	var db, dc, dd, aW, p, aX, aY, de, df, dg, dh, di, aZ, dj, dk, dl int64
	var dm, dn, do, dp int64
	var dq, dr, ds, a0, a1, Y, dt, a2, a3, a4, a5, Z, du, dv, dw, dx float64
	var dy, aa, dz, dA, dB, dC, a6, a7 float64
	_, _, _, _, _ = br, bt, bu, bG, bI
	z = 0
	a8 = m.G0
	b = a8 - 2704
	m.G0 = b
	ab = -1
	k = z
	j = z
	l = z
	ac = z
t:
	if ab == 1 {
		f = k
		g = j
		h = l
		ar = ac
		goto k
	}
	if 33030144 <= uint32(b+640) {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(a9-(b+640)) < 131073 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = l
	Fn390(m, b+640)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
l:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = l
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cd
	Fn1867(m, b+624, b+376, 92984, 1170696)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if ad != 33 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = l
	ce = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cf
	q = b + 512
	bc = 0
	bd = m.G0
	c = bd - 48
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = *(*float64)(unsafe.Add(a, uint32(b+360)))
	C = ae + base.I32_trunc_sat_f64_u(dq)
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if be == bc {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bf != 0 {
		goto w
	}
v:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aJ
c:
	aL = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL
	cg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cg
	af = base.I32_wrap_i64(aL)
	if af == 33 {
		goto x
	}
	if af != 6 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665131079630323712
m:
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = l
	cj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ck
	ag = b + 344
	ah = 7648
	ai = 8
	aM = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if aM&-129 == 67 {
		goto z
	}
	v = 0
d:
	a1 = base.F64_convert_i32_s(v)
A:
	if base.F64_eq(a1, float64(0)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = l
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	Fn1867(m, b+608, b+328, 93432, 1170768)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if bl != 1 {
		goto B
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cs
C:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	Y = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_add(Y, float64(1))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cv
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aN
	r = b + 600
	s = b + 584
	if base.I32_wrap_i64(aN) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = s
	Fn1758(m, 42, 67216)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = b + 2704
	return
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto n
e:
	goto F
a:
	b6 = int32(m.ExcTag)
	dp = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b6 == 0 {
		goto G
	}
	m.ExcPending = 1
H:
	return
k:
	if ar != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	Fn1867(m, b+592, b+120, 92984, 1170984)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	cL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	Fn1159(m, b+560, b+104, b+88, b+72)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(aQ+-1) {
		goto J
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto o
	}
b:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c1
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bH + -1
	goto n
u:
	if ad == 6 {
		goto K
	}
	a0 = float64(0)
L:
	a1 = a0
	goto A
w:
	bg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = *(*int64)(unsafe.Add(a, uint32(ae+bg)))
	if n == 0 {
		aK = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aK
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aK
		goto c
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto c
	}
	if n&4398046511104 != 0 {
		Fn1739(m, c+32, n)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665148671816368128
	goto m
x:
	ch = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ci
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	dr = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dr))
	goto m
z:
	ds = *(*float64)(unsafe.Add(a, uint32(ag)))
	D = base.I32_trunc_sat_f64_u(ds)
	if ah == D {
		v = 1
		goto d
	}
	bh = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + D
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if bi != ai {
		goto M
	}
	if aM == 195 {
		goto N
	}
	bj = Fn1848(m, ah, D, ai)
	a = m.M
	v = bj
	goto d
M:
	v = bh
	goto d
N:
	cl = *(*int64)(unsafe.Add(a, uint32(F+4)))
	cm = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	cn = *(*int64)(unsafe.Add(a, uint32(F+4)))
	co = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	v = base.B2i32(cl == cm) & base.B2i32(cn == co)
	goto d
K:
	a0 = float64(1)
	goto L
B:
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = l
	ct = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	Fn477(m, b+496, b+312)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = s
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	Fn529(m, b+480, b+296, 93432, b+280, 1170840, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = s
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cB
	Fn1867(m, b+464, b+264, 84384, 1170912)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aO
	cC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = Y
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	G = b + 616
	if aO != aP {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	dt = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_add(Y, dt)
P:
	br = 0
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = aj + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = ak
	bs = *(*int32)(unsafe.Add(a, _consts[13]))
	if aj < bs {
		ao = ak
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = s
	bt = 0
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	H = *(*int32)(unsafe.Add(a, _consts[13]))
	if al <= H {
		am = H
		goto Q
	}
	I = H
R:
	if I != 0 {
		goto S
	}
	w = 8
T:
	if w < al {
		I = w
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = w
	am = w
Q:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[14]))
	an = Fn386(m, bv, am*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[14])) = an
	if an != 0 {
		goto U
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = s
	cD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	Fn1037(m, l2, b+248, b+232)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto P
p:
	bx = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = bx + ao*164 + -164
	aq = b + 396
	if aq == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	f = r
	g = G
	h = s
	ar = 0
	goto k
U:
	bw = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = bw
	goto p
S:
	w = I << 1
	goto T
V:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bJ + -1
	c2 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c2
	X = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	K = base.I32_wrap_i64(X)
	if K != 33 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	c3 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c3
	bK = 0
	c4 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c4
	t = b + 416
	bL = m.G0
	d = bL - 48
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = *(*float64)(unsafe.Add(a, uint32(b+216)))
	L = au + base.I32_trunc_sat_f64_u(dw)
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if bM == bK {
		goto X
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bN != 0 {
		goto Y
	}
X:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aS
f:
	aU = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c5
	av = base.I32_wrap_i64(aU)
	if av == 33 {
		goto Z
	}
	if av != 6 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665131079630323712
q:
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c9
	aw = b + 200
	ax = 7664
	ay = 6
	aV = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if aV&-129 == 67 {
		goto ab
	}
	x = 0
g:
	aa = base.F64_convert_i32_s(x)
ac:
	*(*int64)(unsafe.Add(a, uint32(g))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aa
	if base.F64_eq(aa, float64(0)) != 0 {
		goto e
	}
	if X&4294967295 != 7 {
		goto ad
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(dz) == 0 {
		goto e
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	da = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = db
	Fn1867(m, b+592, b+184, 31320, 1171128)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az != 33 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	dc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	u = b + 400
	bX = 0
	bY = m.G0
	e = bY - 48
	m.G0 = e
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	dA = *(*float64)(unsafe.Add(a, uint32(b+168)))
	Q = aA + base.I32_trunc_sat_f64_u(dA)
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bZ == bX {
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if b0 != 0 {
		goto ag
	}
af:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aW
h:
	aY = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aY
	de = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = de
	aB = base.I32_wrap_i64(aY)
	if aB == 33 {
		goto ah
	}
	if aB != 6 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665131079630323712
r:
	m.G0 = e + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	dh = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = di
	aC = b + 152
	aD = 7648
	aE = 8
	aZ = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if aZ&-129 == 67 {
		goto aj
	}
	y = 0
i:
	a7 = base.F64_convert_i32_s(y)
ak:
	if base.F64_eq(a7, float64(0)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	dn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	Fn1756(m, b+136)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto E
o:
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	cT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	Fn1867(m, b+448, b+40, 80024, 1171056)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	if B == 0 {
		goto b
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(g))) = 2
	as = base.B2i32(B != 7) | base.B2i32(base.I32_trunc_sat_f64_u(du) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(as)
	if as != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bE + l1
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(at)+208)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cV
	dv = *(*float64)(unsafe.Add(a, uint32(at)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	cW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	Fn1183(m, b+432, b+24, b+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
J:
	if aQ == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	cR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	J = b + 56
	W = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if W != 1 {
		goto al
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(J)))
	a5 = float64(0)
	A = base.F64_gt(a4, a5) | base.F64_lt(a4, a5)
j:
	if A == 0 {
		goto b
	}
	goto o
al:
	Z = *(*float64)(unsafe.Add(a, uint32(J)))
	if W&-129 == 67 {
		bA = 0
		bB = *(*int32)(unsafe.Add(a, _consts[0]))
		bC = *(*int32)(unsafe.Add(a, uint32(bB+base.I32_trunc_sat_f64_u(Z))))
		A = base.B2i32(bC != bA)
		goto j
	}
	if W == 4 {
		A = base.F64_ne(Z, float64(0))
		goto j
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	goto j
W:
	aa = base.F64_convert_i32_u(base.B2i32(2 < uint32(K&-5)) & base.B2i32(K&-129 != 67))
	goto ac
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o = *(*int64)(unsafe.Add(a, uint32(au+bO)))
	if o == 0 {
		aT = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aT
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aT
		goto f
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
		goto f
	}
	if o&4398046511104 != 0 {
		Fn1739(m, d+32, o)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
aa:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665148671816368128
	goto q
Z:
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c7
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	dx = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dx))
	goto q
ab:
	dy = *(*float64)(unsafe.Add(a, uint32(aw)))
	N = base.I32_trunc_sat_f64_u(dy)
	if ax == N {
		x = 1
		goto g
	}
	bP = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = O + N
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if bQ != ay {
		goto am
	}
	if aV == 195 {
		goto an
	}
	bR = Fn1848(m, ax, N, ay)
	a = m.M
	x = bR
	goto g
am:
	x = bP
	goto g
an:
	bS = *(*int32)(unsafe.Add(a, uint32(P+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[17])))
	bU = *(*int32)(unsafe.Add(a, uint32(P+6)))
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[18])))
	x = base.B2i32(bS == bT) & base.B2i32(bU == bV)
	goto g
ae:
	if az == 6 {
		goto ao
	}
	a6 = float64(0)
ap:
	a7 = a6
	goto ak
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aA+b1)))
	if p == 0 {
		aX = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = aX
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aX
		goto h
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
		goto h
	}
	if p&4398046511104 != 0 {
		Fn1739(m, e+32, p)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto h
ai:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665148671816368128
	goto r
ah:
	df = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dg
	Fn732(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	dB = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dB))
	goto r
aj:
	dC = *(*float64)(unsafe.Add(a, uint32(aC)))
	R = base.I32_trunc_sat_f64_u(dC)
	if aD == R {
		y = 1
		goto i
	}
	b2 = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = S + R
	b3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b3 != aE {
		goto aq
	}
	if aZ == 195 {
		goto ar
	}
	b4 = Fn1848(m, aD, R, aE)
	a = m.M
	y = b4
	goto i
aq:
	y = b2
	goto i
ar:
	dj = *(*int64)(unsafe.Add(a, uint32(T+4)))
	dk = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	dl = *(*int64)(unsafe.Add(a, uint32(T+4)))
	dm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	y = base.B2i32(dj == dk) & base.B2i32(dl == dm)
	goto i
ao:
	a6 = float64(1)
	goto ap
G:
	aF = int32(dp)
	m.G0 = b
	aG = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = b + 396
	aI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aI == 0 {
		goto s
	}
	if aH == 0 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b7 == aH {
		goto as
	}
	V = 0
at:
	if V != 0 {
		b8 = *(*int32)(unsafe.Add(a, uint32(b)+2700))
		b9 = *(*int32)(unsafe.Add(a, uint32(b)+2696))
		ca = *(*int32)(unsafe.Add(a, uint32(b)+2692))
		ab = V
		k = b9
		j = ca
		l = b8
		ac = aG
		goto t
	}
	Fn22(m, U, aG)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	V = aI
	goto at
}
func Fn96(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a0, b, a1, a2, J, c, a3, a4, K, h, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, L, N, bl, bm, O, bn int32
	var P, Q, bo, bp, i, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, j, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, w, bZ, b0, b1, p, b2, e int32
	var R, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, q, k, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, S, T, x, r, cC, cD, cE, cF, n, U int32
	var cG, s, V, cH, W, cI, y, X, Y, cJ, cK, Z, aa, ab, cL, ac int32
	var cM, z, ad, ae, cN, af, cO, cP, A, cQ, cR, cS, ag, cT, ah, ai int32
	var cU, cV, cW, cX, cY, B, C, D, cZ int32
	var d, aj, c0, ak, c1, c2, c3, c4, c5, c6, c7, al, am, c8, c9, an int64
	var ao, da, db, E, dc, dd, ap, de, df, dg, dh, di, dj, o, dk, dl int64
	var F, aq, ar, dm, dn, as, do, dp, at, au, dq, dr, av, ds, aw, ax int64
	var ay, az, aA, t, aB, aC, dt, aD, aE, aF, aG, aH, u, aI, aJ, l int64
	var du, dv, dw, aK, dx, dy, aL, dz, dA, aM, aN, dB, dC, aO, dD, dE int64
	var dF, aP, aQ, aR, aS, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR int64
	var dS, dT, aT, G, aU, dU, aV, aW, v, aX, aY, aZ, H, dV, dW, I float64
	var dX, f, dY, g, dZ, d0, d1, d2, d3 float64
	a0 = m.G0
	b = a0 - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(a1-(b+848)) < 131073 {
		goto k
	}
	Fn390(m, b+848)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	c = J + l1
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c0
	Fn1867(m, b+2896, b+512, 92984, 1150680)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dT
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c5
	Fn1159(m, b+2896, b+496, b+480, b+464)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(l4))) = c7
	aT = *(*float64)(unsafe.Add(a, uint32(c)+24))
	G = base.F64_convert_i32_u(l1)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if K&127 != 67 {
		goto v
	}
	h = base.I32_trunc_sat_f64_u(aT)
	a5 = *(*int32)(unsafe.Add(a, _consts[19]))
	if a5 != h {
		goto w
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = a6
w:
	a7 = *(*int32)(unsafe.Add(a, _consts[21]))
	if a7 != h {
		goto x
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = a8
x:
	a9 = *(*int32)(unsafe.Add(a, _consts[23]))
	if a9 != h {
		goto y
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = ba
y:
	bb = *(*int32)(unsafe.Add(a, _consts[25]))
	if bb != h {
		goto z
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = bc
z:
	bd = *(*int32)(unsafe.Add(a, _consts[27]))
	if bd != h {
		goto A
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = be
A:
	bf = *(*int32)(unsafe.Add(a, _consts[29]))
	if bf != h {
		goto B
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = bg
B:
	bh = *(*int32)(unsafe.Add(a, _consts[31]))
	if bh != h {
		goto C
	}
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = bi
C:
	bj = *(*int32)(unsafe.Add(a, _consts[33]))
	if bj != h {
		goto l
	}
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = bk
l:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4607182418800017408
D:
	dU = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dU
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = base.I64_extend_i32_u(N)
	if N&127 != 67 {
		goto E
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = am
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	Fn1843(m, b+2896, b+416, b+400)
	a = m.M
F:
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	E = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aV
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto c
	}
	bm = 0
	O = *(*int32)(unsafe.Add(a, _consts[35]))
	if O == bm {
		goto c
	}
	if uint32(l1) < uint32(O) {
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, _consts[36]))
	P = int32(uint32(l1) >> 5)
	Q = bn + P&134217472 + P&224
	dc = *(*int64)(unsafe.Add(a, uint32(Q)))
	dd = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if dc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(dd^-1) == 0 {
		goto c
	}
G:
	bo = *(*int32)(unsafe.Add(a, _consts[37]))
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(l1)>>9)))) = uint8(bp)
c:
	if E&-129 != 67 {
		goto m
	}
	i = base.I32_trunc_sat_f64_u(aV)
	bq = *(*int32)(unsafe.Add(a, _consts[19]))
	if bq != i {
		goto H
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = br
H:
	bs = *(*int32)(unsafe.Add(a, _consts[21]))
	if bs != i {
		goto I
	}
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = bt
I:
	bu = *(*int32)(unsafe.Add(a, _consts[23]))
	if bu != i {
		goto J
	}
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bv
J:
	bw = *(*int32)(unsafe.Add(a, _consts[25]))
	if bw != i {
		goto K
	}
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = bx
K:
	by = *(*int32)(unsafe.Add(a, _consts[27]))
	if by != i {
		goto L
	}
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = bz
L:
	bA = *(*int32)(unsafe.Add(a, _consts[29]))
	if bA != i {
		goto M
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = bB
M:
	bC = *(*int32)(unsafe.Add(a, _consts[31]))
	if bC != i {
		goto N
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = bD
N:
	bE = *(*int32)(unsafe.Add(a, _consts[33]))
	if bE != i {
		goto m
	}
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = bF
m:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = G
	aW = *(*float64)(unsafe.Add(a, uint32(c)+24))
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ap&127 != 67 {
		goto n
	}
	j = base.I32_trunc_sat_f64_u(aW)
	bG = *(*int32)(unsafe.Add(a, _consts[19]))
	if bG != j {
		goto O
	}
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = bH
O:
	bI = *(*int32)(unsafe.Add(a, _consts[21]))
	if bI != j {
		goto P
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = bJ
P:
	bK = *(*int32)(unsafe.Add(a, _consts[23]))
	if bK != j {
		goto Q
	}
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bL
Q:
	bM = *(*int32)(unsafe.Add(a, _consts[25]))
	if bM != j {
		goto R
	}
	bN = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = bN
R:
	bO = *(*int32)(unsafe.Add(a, _consts[27]))
	if bO != j {
		goto S
	}
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = bP
S:
	bQ = *(*int32)(unsafe.Add(a, _consts[29]))
	if bQ != j {
		goto T
	}
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = bR
T:
	bS = *(*int32)(unsafe.Add(a, _consts[31]))
	if bS != j {
		goto U
	}
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = bT
U:
	bU = *(*int32)(unsafe.Add(a, _consts[33]))
	if bU != j {
		goto n
	}
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = bV
n:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aW
	bW = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bW == 0 {
		goto V
	}
	de = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dh
	Fn529(m, b+768, b+384, 80048, b+368, 1150752, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
W:
	di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dj
	Fn1867(m, b+2896, b+352, 80024, 1150824)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = v
	if 1 < uint64(o+-1) {
		goto X
	}
	aX = float64(0)
	if base.F64_gt(v, aX)|base.F64_lt(v, aX) == 1 {
		goto o
	}
d:
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cY == 0 {
		goto Y
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dN
	B = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C < 6 {
		goto p
	}
	if C&2147483519 == 67 {
		goto p
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(d3) != 0) != 0 {
		D = B
		goto Z
	}
p:
	D = b
Z:
	dO = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dP
aa:
	m.G0 = b + 2912
	return
a:
	return
V:
	Fn1758(m, 42, 67216)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	L = base.I32_trunc_sat_f64_u(aT)
	if L != 0 {
		goto ac
	}
	aU = float64(0)
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aU
	if L == 0 {
		goto W
	}
	goto D
v:
	if K == 0 {
		goto ab
	}
	goto l
ac:
	aU = float64(1)
	goto ad
E:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ao
	da = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	Fn845(m, b+2896, b+448, b+432)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto F
o:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if b2 != 7 {
		goto b
	}
	dV = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.I32_trunc_sat_f64_u(dV) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = G
	dW = *(*float64)(unsafe.Add(a, uint32(c)+24))
	e = base.I32_trunc_sat_f64_u(dW)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if R&127 != 67 {
		goto ae
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if b3 != e {
		goto af
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = b4
af:
	b5 = *(*int32)(unsafe.Add(a, _consts[21]))
	if b5 != e {
		goto ag
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = b6
ag:
	b7 = *(*int32)(unsafe.Add(a, _consts[23]))
	if b7 != e {
		goto ah
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = b8
ah:
	b9 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b9 != e {
		goto ai
	}
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = ca
ai:
	cb = *(*int32)(unsafe.Add(a, _consts[27]))
	if cb != e {
		goto aj
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = cc
aj:
	cd = *(*int32)(unsafe.Add(a, _consts[29]))
	if cd != e {
		goto ak
	}
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = ce
ak:
	cf = *(*int32)(unsafe.Add(a, _consts[31]))
	if cf != e {
		goto al
	}
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = cg
al:
	ch = *(*int32)(unsafe.Add(a, _consts[33]))
	if ch != e {
		goto e
	}
	ci = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ci
e:
	I = *(*float64)(unsafe.Add(a, uint32(c)+24))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aq = base.I64_extend_i32_u(q)
	if aq&127 != 67 {
		goto q
	}
	k = base.I32_trunc_sat_f64_u(I)
	cj = *(*int32)(unsafe.Add(a, _consts[19]))
	if cj != k {
		goto am
	}
	ck = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = ck
am:
	cl = *(*int32)(unsafe.Add(a, _consts[21]))
	if cl != k {
		goto an
	}
	cm = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = cm
an:
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
	if cn != k {
		goto ao
	}
	co = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = co
ao:
	cp = *(*int32)(unsafe.Add(a, _consts[25]))
	if cp != k {
		goto ap
	}
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = cq
ap:
	cr = *(*int32)(unsafe.Add(a, _consts[27]))
	if cr != k {
		goto aq
	}
	cs = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = cs
aq:
	ct = *(*int32)(unsafe.Add(a, _consts[29]))
	if ct != k {
		goto ar
	}
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = cu
ar:
	cv = *(*int32)(unsafe.Add(a, _consts[31]))
	if cv != k {
		goto as
	}
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = cw
as:
	cx = *(*int32)(unsafe.Add(a, _consts[33]))
	if cx != k {
		goto q
	}
	cy = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = cy
q:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = I
	if uint32(q) < 6 {
		goto f
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(I) == 0)&base.B2i32(q == 7) != 0 {
		goto f
	}
	if q|128 == 195 {
		goto f
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	dm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dn
	as = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	Fn795(m, b+752, b+160, b+144)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
at:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	au = 4679599003384414208
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	dq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dr
	Fn740(m, b+800, b+128, b+112)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
au:
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = d0
	aO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < 3 {
		goto b
	}
	cS = 0
	ag = *(*int32)(unsafe.Add(a, _consts[35]))
	if ag == cS {
		goto b
	}
	if uint32(l1) < uint32(ag) {
		goto av
	}
	cT = *(*int32)(unsafe.Add(a, _consts[36]))
	ah = int32(uint32(l1) >> 5)
	ai = cT + ah&134217472 + ah&224
	dD = *(*int64)(unsafe.Add(a, uint32(ai)))
	dE = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if dD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(dE^-1) == 0 {
		goto b
	}
av:
	cU = *(*int32)(unsafe.Add(a, _consts[37]))
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(l1)>>9)))) = uint8(cV)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	dF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dF
	Fn1867(m, b+2896, b+96, 93056, 1150896)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aP
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d1
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	d2 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = d2
	aR = 4681132272349347840
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aQ
	dG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	dH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dJ
	Fn1166(m, b+2896, b+80, b+64, b+48, b+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto d
X:
	if o == 0 {
		goto d
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dl
	w = b + 336
	F = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if F != 1 {
		goto aw
	}
	aY = *(*float64)(unsafe.Add(a, uint32(w)))
	aZ = float64(0)
	p = base.F64_gt(aY, aZ) | base.F64_lt(aY, aZ)
g:
	if p == 0 {
		goto d
	}
	goto o
aw:
	H = *(*float64)(unsafe.Add(a, uint32(w)))
	if F&-129 == 67 {
		bZ = 0
		b0 = *(*int32)(unsafe.Add(a, _consts[0]))
		b1 = *(*int32)(unsafe.Add(a, uint32(b0+base.I32_trunc_sat_f64_u(H))))
		p = base.B2i32(b1 != bZ)
		goto g
	}
	if F == 4 {
		p = base.F64_ne(H, float64(0))
		goto g
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto g
ax:
	cB = 3
	S = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[2]))))
	x = S * 12
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(cC) <= uint32(r) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = r + T
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
	cE = 72
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(r)>>4)))) = uint8(cE)
	n = r
az:
	U = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	s = cG + n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	dX = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = dX
	av = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	ds = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ds
	V = b + 320
	f = *(*float64)(unsafe.Add(a, uint32(V)))
	aw = *(*int64)(unsafe.Add(a, uint32(V)+8))
	ax = aw + -1
	if 3 < uint64(ax) {
		goto h
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aA
	}
	ay = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ay) {
		goto aB
	}
	az = ay
aC:
	t = az
r:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = cK + n
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	if t == 0 {
		goto aD
	}
	aB = t
aE:
	*(*int64)(unsafe.Add(a, uint32(Z+cJ)+16)) = aB
	aa = J + n
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = -2190227162529792
	*(*int32)(unsafe.Add(a, uint32(aa))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	dY = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = dY
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	dt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	ab = b + 304
	g = *(*float64)(unsafe.Add(a, uint32(ab)))
	aD = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto i
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aF
	}
	aF = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aF) {
		goto aG
	}
	aG = aF
aH:
	u = aG
s:
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	af = cN + n
	*(*int32)(unsafe.Add(a, uint32(af))) = 3
	if u == 0 {
		goto aI
	}
	aI = u
aJ:
	*(*int64)(unsafe.Add(a, uint32(af+16)+16)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(n)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aJ
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	du = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = du
	Fn835(m, b+736, b+288, b+272, b+256)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dw
	Fn79(m, b+720, b+240, float64(0))
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if A < 6 {
		goto j
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dZ) == 0) != 0 {
		goto j
	}
	if A|128 == 195 {
		goto j
	}
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	dx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dy
	aL = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	Fn795(m, b+704, b+224, b+208)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
aK:
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aM
	aN = 4681130623081906176
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	dB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dC
	Fn740(m, b+800, b+192, b+176)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto au
ae:
	if R != 0 {
		goto e
	}
	if e == 0 {
		goto ax
	}
	goto e
f:
	do = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dp
	goto at
ay:
	cF = Fn1760(m, T, 72)
	a = m.M
	n = cF
	goto az
h:
	t = aw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
aA:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto h
	}
aL:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	Y = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aM:
	t = base.I64_extend_i32_u(Y) | -2212217395085312
	goto r
aB:
	az = 9221120237041090560
	goto aC
t:
	cH = 0
	W = Fn1738(m, cH, 4)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	y = W + cI
	aA = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(y))) = base.F64_lt(f, float64(0))
	if uint64(aA) < 4294967296 {
		goto aN
	}
	X = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = X
	Y = W
	goto aM
aN:
	X = 1
	goto aO
aD:
	aB = -2243003720663040
	goto aE
i:
	u = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto s
aF:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto i
	}
aP:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	ae = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aQ:
	u = base.I64_extend_i32_u(ae) | -2212217395085312
	goto s
aG:
	aG = 9221120237041090560
	goto aH
u:
	cL = 0
	ac = Fn1738(m, cL, 4)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	z = ac + cM
	aH = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(g, float64(0))
	if uint64(aH) < 4294967296 {
		goto aR
	}
	ad = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ad
	ae = ac
	goto aQ
aR:
	ad = 1
	goto aS
aI:
	aI = -2243003720663040
	goto aJ
j:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dA
	goto aK
Y:
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dR
	goto aa
}
func Fn106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aH, b, aI, aJ, aK, aL, aM, aN, C, aO, aP, aQ, D, E, F, w int32
	var k, aR, aS, aT, h, l, G, aU, H, aV, x, I, J, aW, aX, K int32
	var aY, aZ, a0, a1, a2, a3, L, a4, N, O, y, n, a5, a6, a7, a8 int32
	var f, P, a9, o, ba, bb, bc, bd, Q, R, z, p, be, bf, bg, bh int32
	var i, bi, S, q, T, bj, bk, bl, bm, bn, bo, U, bp, bq, br, V int32
	var bs, bt, bu, W, X, Y, A, r, bv, bw, bx, j, s, Z, by, aa int32
	var bz, B, ab, ac, bA, bB, ad, bC, bD, bE, bF int32
	var c, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ae, af, ag int64
	var ah, ai, t, aj, ak, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, al, am, b5, b6, an, ao, b7, b8, b9, ca, ap, aq, cb, cc int64
	var cd, ce, u, cf, ar, as, cg, ch, ci, cj, ck, at, au, cl, cm, g int64
	var cn, co, cp, cq, cr, cs, ct, cu, av, aw, cv, cw, ax, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, cH, ay, az, aA, aB, aC, v, aD, aE int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, aF int64
	var cV, cW, d, cX, aG, cY, e float64
	aH = m.G0
	b = aH - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(aI-(b+1088)) < 131073 {
		goto e
	}
	Fn390(m, b+1088)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aK != 7 {
		goto f
	}
	cV = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(cV) != 0 {
		goto f
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	Fn1867(m, b+1072, b+176, 84000, 1108488)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if aM != 72 {
		goto l
	}
	aN = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aO = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(cW))+12))
	if aO == aN {
		goto m
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	Fn1867(m, b+1024, b+96, 68168, 1108560)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	Fn1159(m, b+1040, b+80, b+64, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF == 0 {
		goto n
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cU
o:
	m.G0 = b + 3136
	return
a:
	return
f:
	b3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b4
	Fn1867(m, b+1072, b+736, 83984, 1108632)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = am
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b6
	Fn1157(m, b+992, b+720, b+704)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if a3 == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 0
g:
	av = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
	cv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	Fn1160(m, b+784, b+384, b+368)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ax
	cx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cx
	if base.I32_wrap_i64(ax) != 72 {
		goto q
	}
	br = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bs = *(*int32)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(cY))+12))
	if bs == br {
		goto r
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	Fn1867(m, b+1024, b+288, 68168, 1108704)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cF
	Fn1159(m, b+1040, b+272, b+256, b+240)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
l:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	Fn1867(m, b+960, b+160, 68168, 1259976)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	Fn1159(m, b+1056, b+144, b+128, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
m:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	E = 72
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[2]))))
	w = D * 12
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if uint32(aR) <= uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = k + F
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(k)>>4)))) = uint8(E)
	h = k
t:
	l = C + h
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	G = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(G)))
	ae = *(*int64)(unsafe.Add(a, uint32(G)+8))
	af = ae + -1
	if 3 < uint64(af) {
		goto c
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	ag = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ag) {
		goto v
	}
	ah = ag
w:
	t = ah
h:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aX + h
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	if t == 0 {
		goto x
	}
	aj = t
y:
	*(*int64)(unsafe.Add(a, uint32(K+aW)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(h)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	Fn804(m, b+1040, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
s:
	aT = Fn1760(m, F, E)
	a = m.M
	h = aT
	goto t
c:
	t = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
u:
	if base.F64_ge(d, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
z:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
A:
	t = base.I64_extend_i32_u(J) | -2212217395085312
	goto h
v:
	ah = 9221120237041090560
	goto w
i:
	aU = 0
	H = Fn1738(m, aU, 4)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	x = H + aV
	ai = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(d, float64(0))
	if uint64(ai) < 4294967296 {
		goto B
	}
	I = 2
C:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = I
	J = H
	goto A
B:
	I = 1
	goto C
x:
	aj = -2243003720663040
	goto y
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	cX = *(*float64)(unsafe.Add(a, uint32(b)+992))
	L = base.I32_trunc_sat_f64_u(cX)
	if L != 0 {
		goto D
	}
	aG = float64(1)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aG
	if L != 0 {
		goto g
	}
	a4 = 4
	N = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[2]))))
	y = N * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if uint32(a5) <= uint32(n) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))) = n + O
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = 72
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(n)>>4)))) = uint8(a7)
	f = n
G:
	P = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	o = a9 + f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = an
	ao = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ao
	b7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = an
	Fn1160(m, b+928, b+688, b+672)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ca
	Fn1834(m, f, 0, b+656)
	a = m.M
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	aq = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aq
	cb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	Fn1160(m, b+896, b+640, b+624)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ce
	Fn1834(m, f, 1, b+608)
	a = m.M
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[2]))))
	z = Q * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	be = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if uint32(be) <= uint32(p) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = p + R
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	bg = 72
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(p)>>4)))) = uint8(bg)
	i = p
I:
	bi = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	q = S + i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	T = i + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	base.MemoryFill(m, S+T, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(bd+i))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(i)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cf
	Fn1834(m, f, 2, b+592)
	a = m.M
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ar
	Fn1834(m, f, 3, b+576)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(f)
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l6)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	Fn1164(m, b+976, b+560, b+544, b+528)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = au
	cl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cl
	Fn1160(m, b+1056, b+512, b+496)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[39]))
	bn = Fn1738(m, bl, 6)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	U = bn + bo
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(U))) = bm + 307
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	cn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cu
	Fn106(m, b+784, b+480, l2, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto g
D:
	aG = float64(0)
	goto E
F:
	a8 = Fn1760(m, O, 72)
	a = m.M
	f = a8
	goto G
H:
	bh = Fn1760(m, R, 72)
	a = m.M
	i = bh
	goto I
q:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cM
	Fn1867(m, b+960, b+352, 68168, 1260048)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cS
	Fn1159(m, b+784, b+336, b+320, b+304)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
r:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	X = 72
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[2]))))
	A = W * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	bv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if uint32(bv) <= uint32(r) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))) = r + Y
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(r)>>4)))) = uint8(X)
	j = r
K:
	s = V + j
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	cG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cH
	Z = b + 224
	e = *(*float64)(unsafe.Add(a, uint32(Z)))
	ay = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto d
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto L
	}
	aA = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aA) {
		goto M
	}
	aB = aA
N:
	v = aB
j:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = bB + j
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	if v == 0 {
		goto O
	}
	aD = v
P:
	*(*int64)(unsafe.Add(a, uint32(ad+bA)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(j)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cK
	Fn804(m, b+1040, b+208, b+192)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
J:
	bx = Fn1760(m, Y, X)
	a = m.M
	j = bx
	goto K
d:
	v = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
L:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
Q:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	ac = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
R:
	v = base.I64_extend_i32_u(ac) | -2212217395085312
	goto j
M:
	aB = 9221120237041090560
	goto N
k:
	by = 0
	aa = Fn1738(m, by, 4)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aa + bz
	aC = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(e, float64(0))
	if uint64(aC) < 4294967296 {
		goto S
	}
	ab = 2
T:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ab
	ac = aa
	goto R
S:
	ab = 1
	goto T
O:
	aD = -2243003720663040
	goto P
n:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto o
}
func Fn133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) {
	a := m.M
	var aQ, b, aR, aS, h, J, K, v, l, aT, aU, aV, aW, d, aX, n int32
	var L, N, aY, O, aZ, P, Q, a0, o, a1, R, a2, S, T, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, U int32
	var V, bk, W, bl, X, bm, Y, Z, bn, aa, ab, w, p, bo, bp, bq int32
	var br, q, bs, bt, r, ac, ad, ae, i, bu, bv, af, bw, bx, f, by int32
	var j, x, ag, y, bz, bA, bB, z, A, B, bC, bD, ah, ai, bE, aj int32
	var bF, ak, al, C, s, bG, bH, bI, bJ, t, bK, bL, u, am, an, ao int32
	var c, bM, bN, ap, bO, bP, g, bQ, k, D, aq, E, bR, bS, bT, F int32
	var G, H, bU, bV, ar, as, bW, bX, at, bY, au, av, bZ, b0, b1, b2 int32
	var b3, b4, b5 int32
	var e, aw, ax, b6, b7, b8, b9, ay, ca, cb, cc, cd, ce, az, cf, cg int64
	var ch, ci, aA, cj, ck, cl, cm, cn, co, cp, aB, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, aC, cB, cC, cD, cE, aD, cF, cG, aE, cH int64
	var cI, cJ, cK, cL, cM, aF, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, aG, aH, cY, aI, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, aJ, aK, de, aL, df, dg, dh, di, I, dj, dk, dl int64
	var dm, dn, do int64
	var dp, dq, dr, aM, ds, dt, aN, du, dv, aO, aP, dw, dx, dy, dz, dA float64
	var dB, dC, dD, dE, dF, dG, dH, dI float64
	aQ = m.G0
	b = aQ - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(aR-(b+480)) < 131073 {
		goto d
	}
	Fn390(m, b+480)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[2]))))
	v = J * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if uint32(aT) <= uint32(l) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = l + K
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	aV = 37
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l)>>4)))) = uint8(aV)
	d = l
g:
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aX+d))) = l1
	n = d + 32
	L = 0
h:
	N = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aY + n
	*(*uint8)(unsafe.Add(a, uint32(O+-16))) = uint8(N)
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(O+-24))) = aw
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aZ + n
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(P+-8))) = aw
	Q = L + 2
	if 2 != Q {
		n = n + 32
		L = Q
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a0+d)+4)) = 2
	o = h + d
	dp = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = dp
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto b
	}
	a1 = 0
	R = *(*int32)(unsafe.Add(a, _consts[35]))
	if R == a1 {
		goto b
	}
	if uint32(d) < uint32(R) {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[36]))
	S = int32(uint32(d) >> 5)
	T = a2 + S&134217472 + S&224
	b6 = *(*int64)(unsafe.Add(a, uint32(T)))
	b7 = *(*int64)(unsafe.Add(a, uint32(T)+16))
	if b6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b7^-1) == 0 {
		goto b
	}
i:
	a3 = *(*int32)(unsafe.Add(a, _consts[37]))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(d)>>9)))) = uint8(a4)
b:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	Fn1867(m, b+2528, b+336, 83192, 1154208)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = dq
	if base.I32_wrap_i64(ay) != 1 {
		goto j
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
k:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	dr = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_add(dr, float64(1))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	if base.I32_wrap_i64(az) == 0 {
		goto l
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ci
	Fn529(m, b+432, b+304, 83192, b+288, 1154280, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l6)))
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if aA != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aM) != 0 {
		goto e
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ck
	Fn1867(m, b+464, b+208, 82296, 1154352)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if a9 != 1 {
		goto m
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cm
n:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	ds = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_add(ds, float64(1))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cp
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	if base.I32_wrap_i64(aB) == 0 {
		goto o
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ct
	Fn529(m, b+416, b+176, 82296, b+160, 1154424, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
p:
	aN = *(*float64)(unsafe.Add(a, uint32(l15)))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(l15)+8)))
	if aD != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto r
	}
q:
	cF = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	Fn1867(m, b+2528, b+144, 83048, 1154640)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cH
	if base.I32_wrap_i64(aE) != 1 {
		goto s
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cJ
t:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	du = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_add(du, float64(1))
	cM = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cM
	aF = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	if base.I32_wrap_i64(aF) == 0 {
		goto u
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	Fn529(m, b+2528, b+112, 83048, b+96, 1154712, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cS
r:
	cT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dv = *(*float64)(unsafe.Add(a, uint32(l4)))
	bj = 0
	U = *(*int32)(unsafe.Add(a, _consts[39]))
	V = Fn1738(m, bj, 6)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	W = V + bk
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(W))) = U + 248
	bl = 0
	X = Fn1738(m, bl, 6)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = X + bm
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Y))) = U + 249
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 6
	aO = base.F64_convert_i32_u(X)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aO
	Z = b + 2528
	bn = 2
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[2]))))
	w = aa * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if uint32(bo) <= uint32(p) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = p + ab
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	bq = 7
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(p)>>4)))) = uint8(bq)
	q = p
w:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(q)
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bt + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bn)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bs)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ac = q + 16
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto x
	}
	ae = ad
y:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ae
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cX
	aP = *(*float64)(unsafe.Add(a, uint32(b)+416))
	i = h + base.I32_trunc_sat_f64_u(aP)
	bu = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(bu)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = aO
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(V)
	bv = 2
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bv)
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	if af != 0 {
		goto z
	}
	bw = 0
	bx = m.G0
	f = bx - 32
	m.G0 = f
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[41])))
	x = Fn1828(m, j, j)
	a = m.M
	ag = j << 3
	if ag == bw {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+bz, y+98384, ag)
A:
	if j < 1 {
		goto B
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 98384
	A = bA
	B = bB
C:
	aG = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if aG&-8796093022208 != -1618481116086272 {
		ah = B
		goto D
	}
	bC = Fn1837(m, base.I32_wrap_i64(aG))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bC)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aH
	cY = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cY
	Fn1834(m, x, A, f)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = bD
D:
	ai = A + 1
	if j != ai {
		z = z + 8
		A = ai
		B = ah
		goto C
	}
B:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(x)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	Fn721(m, b+2528, b+80, 1060968, b+64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
E:
	dw = *(*float64)(unsafe.Add(a, uint32(l3)))
	dx = *(*float64)(unsafe.Add(a, uint32(l16)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	c5 = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	dy = *(*float64)(unsafe.Add(a, uint32(l14)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	dz = *(*float64)(unsafe.Add(a, uint32(l13)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	dA = *(*float64)(unsafe.Add(a, uint32(l12)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	dB = *(*float64)(unsafe.Add(a, uint32(l11)))
	c9 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	dC = *(*float64)(unsafe.Add(a, uint32(l10)))
	da = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	dD = *(*float64)(unsafe.Add(a, uint32(l9)))
	db = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	dE = *(*float64)(unsafe.Add(a, uint32(l8)))
	dF = *(*float64)(unsafe.Add(a, uint32(l7)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aj = b + 400
	bF = 16
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[2]))))
	C = ak * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(bG) <= uint32(s) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = s + al
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	bI = 7
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(s)>>4)))) = uint8(bI)
	t = s
G:
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(t)
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bL + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bF)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bK)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	am = t + 16
	an = 2147483647
	if uint32(am) < uint32(an) {
		goto H
	}
	ao = an
I:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ao
	dG = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c = h + base.I32_trunc_sat_f64_u(dG)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = dv
	bM = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bM)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(cV)
	dH = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = dH
	dd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aP
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(dd)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aM
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(dc)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = dF
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = dE
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(db)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = dD
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(da)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = dC
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(c9)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = dB
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(c8)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = dA
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(c7)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = dz
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(c6)
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = dy
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(c)+94)) = uint8(c3)
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(c2)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = aN
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = dx
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = dw
	bN = 16
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bN)
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	if ap != 0 {
		goto J
	}
	bO = 0
	bP = m.G0
	g = bP - 32
	m.G0 = g
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[43])))
	D = Fn1828(m, k, k)
	a = m.M
	aq = k << 3
	if aq == bO {
		goto K
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bR, E+98416, aq)
K:
	if k < 1 {
		goto L
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	F = 98416
	G = bS
	H = bT
M:
	aJ = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if aJ&-8796093022208 != -1618481116086272 {
		ar = H
		goto N
	}
	bU = Fn1837(m, base.I32_wrap_i64(aJ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bU)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aK
	de = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = de
	Fn1834(m, D, G, g)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = bV
N:
	as = G + 1
	if k != as {
		F = F + 8
		G = as
		H = ar
		goto M
	}
L:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(D)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	df = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dh
	Fn721(m, b+2528, b+48, 1061040, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
O:
	di = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	I = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*uint8)(unsafe.Add(a, uint32(o)+32)) = uint8(I)
	dI = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = dI
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto c
	}
	bX = 0
	at = *(*int32)(unsafe.Add(a, _consts[35]))
	if at == bX {
		goto c
	}
	if uint32(d) < uint32(at) {
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, _consts[36]))
	au = int32(uint32(d) >> 5)
	av = bY + au&134217472 + au&224
	dj = *(*int64)(unsafe.Add(a, uint32(av)))
	dk = *(*int64)(unsafe.Add(a, uint32(av)+16))
	if dj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(dk^-1) == 0 {
		goto c
	}
P:
	bZ = *(*int32)(unsafe.Add(a, _consts[37]))
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>9)))) = uint8(b0)
c:
	dl = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	Fn1179(m, b+2528, b+16, b)
	a = m.M
	b1 = m.ExcPending
	if b1 == 0 {
		m.G0 = b + 2544
		return
	}
a:
	return
f:
	aW = Fn1760(m, K, 37)
	a = m.M
	d = aW
	goto g
j:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cd
	Fn477(m, b+384, b+320)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto k
u:
	Fn1758(m, 42, 67216)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1758(m, 42, 67216)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1758(m, 42, 67216)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1758(m, 42, 67216)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	Fn1867(m, b+464, b+272, 83048, 1154496)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bd != 1 {
		goto R
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cx
S:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	dt = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_add(dt, float64(1))
	cA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cA
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	if base.I32_wrap_i64(aC) == 0 {
		goto Q
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cE
	Fn529(m, b+416, b+240, 83048, b+224, 1154568, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto p
m:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = co
	Fn477(m, b+2528, b+192)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto n
R:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cz
	Fn477(m, b+2528, b+256)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto S
s:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	Fn477(m, b+2528, b+128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto t
v:
	br = Fn1760(m, ab, 7)
	a = m.M
	q = br
	goto w
x:
	ae = ac
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(af)
	goto E
F:
	bJ = Fn1760(m, al, 7)
	a = m.M
	t = bJ
	goto G
H:
	ao = am
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ap)
	goto O
}
func Fn157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bf, b, bg, bh, x, bi, bj, bk, o, bl, bm, bn, bo, bp, ai, aj int32
	var ak, y, bq, z, A, br, bs, bt, bu, bv, bw, i, al, am, an, B int32
	var bx, C, D, by, bz, h, ao, p, bA, ap, bB, bC, E, bD, bE, F int32
	var aq, ar, as, G, bF, H, I, bG, bH, bI, bJ, bK, bL, j, J, at int32
	var bM, bN, bO, bP, au, bQ, av, aw, K, q, bR, bS, bT, bU, r, bV int32
	var bW, s, ax, ay, az, e, bX, aA, bY, bZ, f, b0, k, L, aB, N int32
	var b1, b2, b3, O, P, Q, b4, b5, aC, aD, b6, b7, aE, aF, aG, R int32
	var b8, S, T, b9, ca, cb, cc, cd, ce, l, U, aH, cf, cg, ch, ci int32
	var aI, cj, aJ, aK, V, t, ck, cl, cm, cn, u, co, cp, v, aL, aM int32
	var aN, d, cq, aO, cr, cs, g, ct, n, W, aP, X, cu, cv, cw, Y int32
	var Z, aa, cx, cy, aQ, aR, cz, cA, cB int32
	var c, cC, aS, cD, cE, ab, cF, cG, cH, cI, cJ, cK, cL, cM, ac, cN int64
	var cO, aT, cP, cQ, aU, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, aV, c5, c6, c7, aW, aX, c8, c9, da, db, dc, dd, de int64
	var df, dg, aY, aZ, a0, dh, a1, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, a2, a3, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, ad, a4, a5, dG, a6, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, a7 int64
	var a8, a9, ba, bb, ae, dU, bc, dV, dW, bd, w, dX, af, dY, ag, dZ float64
	var d0, d1, be, d2, d3, d4, d5, ah, d6 float64
	bf = m.G0
	b = bf - 4832
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bg-(b+720)) < 131073 {
		goto h
	}
	Fn390(m, b+720)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cC&4294967167 != 67 {
		goto b
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aS+-1) {
		goto l
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto i
	}
b:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cB == 0 {
		goto m
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dT
n:
	m.G0 = b + 4832
	return
a:
	return
i:
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cG
	Fn1867(m, b+2784, b+496, 71240, 1079328)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if cH&4294967167 != 67 {
		goto b
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cJ
	Fn1867(m, b+2784, b+480, 71240, 1079400)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cK
	dU = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = dU
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cM
	Fn1867(m, b+2784, b+464, 71168, 1079472)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = bc
	if 33030144 <= uint32(b+2784) {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bo-(b+2784)) < 131073 {
		goto j
	}
	Fn390(m, b+2784)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
j:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cO
	ai = b + 448
	aj = 71248
	ak = 4
	aT = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if aT&-129 == 67 {
		goto o
	}
	i = 0
c:
	if i == 0 {
		goto p
	}
	p = 195
	w = float64(0)
k:
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cW
	Fn1867(m, b+2784, b+416, 71256, 1079544)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ap = 0
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if cX&4294967167 != 67 {
		af = float64(0)
		E = ap
		goto q
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cZ
	Fn1867(m, b+688, b+400, 71256, 1079616)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+696)))
	dX = *(*float64)(unsafe.Add(a, uint32(b)+688))
	af = dX
	E = bC
q:
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c1
	Fn1867(m, b+2784, b+384, 71272, 1079688)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if c2&4294967167 != 67 {
		ag = float64(0)
		F = ap
		goto r
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c4
	Fn1867(m, b+2784, b+368, 71272, 1079760)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aV
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c5
	dY = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ag = dY
	F = base.I32_wrap_i64(aV)
r:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c7
	aq = b + 352
	ar = 71296
	as = 5
	aW = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if aW&-129 == 67 {
		goto s
	}
	j = 0
d:
	if j == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	at = J + l1
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(at)+112)))
	d0 = *(*float64)(unsafe.Add(a, uint32(at)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c8
	Fn1867(m, b+672, b+336, 70752, 1079832)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = da
	Fn1867(m, b+640, b+320, 67512, 1079904)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	Fn1867(m, b+608, b+304, 71312, 1079976)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if dd&4294967167 == 67 {
		goto u
	}
	aY = 0
	be = float64(0)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = be
	au = b + 576
	bQ = 3
	av = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[2]))))
	K = av * 12
	q = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	bR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	if uint32(bR) <= uint32(q) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))) = q + aw
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	bT = 7
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(q)>>4)))) = uint8(bT)
	r = q
x:
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_convert_i32_u(r)
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	s = bW + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bQ)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bV)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	ax = r + 16
	ay = 2147483647
	if uint32(ax) < uint32(ay) {
		goto y
	}
	az = ay
z:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = az
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	e = J + base.I32_trunc_sat_f64_u(d2)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = w
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = af
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ag
	bX = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bX)
	aA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	if aA != 0 {
		goto A
	}
	bY = 0
	bZ = m.G0
	f = bZ - 32
	m.G0 = f
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[45])))
	L = Fn1828(m, k, k)
	a = m.M
	aB = k << 3
	if aB == bY {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*int32)(unsafe.Add(a, uint32(N+L)+4))
	base.MemoryCopy(m, N+b1, N+71344, aB)
B:
	if k < 1 {
		goto C
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = 71344
	P = b2
	Q = b3
D:
	aZ = *(*int64)(unsafe.Add(a, uint32(Q+O)))
	if aZ&-8796093022208 != -1618481116086272 {
		aC = Q
		goto E
	}
	b4 = Fn1837(m, base.I32_wrap_i64(aZ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(b4)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0
	dh = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = dh
	Fn1834(m, L, P, f)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = b5
E:
	aD = P + 1
	if k != aD {
		O = O + 8
		P = aD
		Q = aC
		goto D
	}
C:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(L)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	di = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dk
	Fn721(m, b+2784, b+272, 1054344, b+256)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
F:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(l4)))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dp
	dt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = du
	Fn1696(m, b+2784, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
l:
	if aS == 0 {
		goto b
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cE
	x = b + 512
	ab = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if ab != 1 {
		goto G
	}
	ba = *(*float64)(unsafe.Add(a, uint32(x)))
	bb = float64(0)
	o = base.F64_gt(ba, bb) | base.F64_lt(ba, bb)
g:
	if o == 0 {
		goto b
	}
	goto i
G:
	ae = *(*float64)(unsafe.Add(a, uint32(x)))
	if ab&-129 == 67 {
		bi = 0
		bj = *(*int32)(unsafe.Add(a, _consts[0]))
		bk = *(*int32)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(ae))))
		o = base.B2i32(bk != bi)
		goto g
	}
	if ab == 4 {
		o = base.F64_ne(ae, float64(0))
		goto g
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0)
	goto g
p:
	if ac&4294967167 == 67 {
		goto H
	}
	p = 0
	w = float64(0)
	goto k
o:
	dV = *(*float64)(unsafe.Add(a, uint32(ai)))
	y = base.I32_trunc_sat_f64_u(dV)
	if aj == y {
		i = 1
		goto c
	}
	bq = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + y
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if br != ak {
		goto I
	}
	if aT == 195 {
		goto J
	}
	bs = Fn1848(m, aj, y, ak)
	a = m.M
	i = bs
	goto c
I:
	i = bq
	goto c
J:
	bt = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
	bv = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
	i = base.B2i32(bt == bu) & base.B2i32(bv == bw)
	goto c
H:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cQ
	al = b + 432
	am = 71184
	an = 15
	aU = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if aU&-129 == 67 {
		goto K
	}
	h = 0
e:
	if h != 0 {
		goto L
	}
	ao = -61
M:
	if h != 0 {
		goto N
	}
	bd = float64(0)
O:
	p = ao
	w = bd
	goto k
K:
	dW = *(*float64)(unsafe.Add(a, uint32(al)))
	B = base.I32_trunc_sat_f64_u(dW)
	if am == B {
		h = 1
		goto e
	}
	bx = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + B
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if by != an {
		goto P
	}
	if aU == 195 {
		goto Q
	}
	bz = Fn1848(m, am, B, an)
	a = m.M
	h = bz
	goto e
P:
	h = bx
	goto e
Q:
	cR = *(*int64)(unsafe.Add(a, uint32(D+4)))
	cS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[47])))
	cT = *(*int64)(unsafe.Add(a, uint32(D+11)))
	cU = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[48])))
	h = base.B2i32(cR == cS) & base.B2i32(cT == cU)
	goto e
L:
	ao = base.I32_wrap_i64(ac)
	goto M
N:
	bd = bc
	goto O
t:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dw
	aE = b + 160
	aF = 71368
	aG = 6
	a2 = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	if a2&-129 == 67 {
		goto R
	}
	l = 0
f:
	if l == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l1)
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = U + l1
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+112)))
	d4 = *(*float64)(unsafe.Add(a, uint32(aH)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	dx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dx
	Fn1867(m, b+656, b+144, 70752, 1080120)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dz
	Fn1867(m, b+624, b+128, 70648, 1080192)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dB
	Fn1867(m, b+2784, b+112, 71384, 1080264)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if dC&4294967167 == 67 {
		goto S
	}
	ad = 0
	ah = float64(0)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ah
	aI = b + 560
	cj = 4
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[2]))))
	V = aJ * 12
	t = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	ck = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if uint32(ck) <= uint32(t) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = t + aK
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	cm = 7
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(t)>>4)))) = uint8(cm)
	u = t
V:
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_convert_i32_u(u)
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	v = cp + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(cj)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(co)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	aL = u + 16
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto W
	}
	aN = aM
X:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aN
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = U + base.I32_trunc_sat_f64_u(d6)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = af
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = w
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ag
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = ah
	cq = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cq)
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[50])))
	if aO != 0 {
		goto Y
	}
	cr = 0
	cs = m.G0
	g = cs - 32
	m.G0 = g
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[51])))
	W = Fn1828(m, n, n)
	a = m.M
	aP = n << 3
	if aP == cr {
		goto Z
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = *(*int32)(unsafe.Add(a, uint32(X+W)+4))
	base.MemoryCopy(m, X+cu, X+71416, aP)
Z:
	if n < 1 {
		goto aa
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = 71416
	Z = cv
	aa = cw
ab:
	a4 = *(*int64)(unsafe.Add(a, uint32(aa+Y)))
	if a4&-8796093022208 != -1618481116086272 {
		aQ = aa
		goto ac
	}
	cx = Fn1837(m, base.I32_wrap_i64(a4))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(cx)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a5
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a5
	dG = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = dG
	Fn1834(m, W, Z, g)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = cy
ac:
	aR = Z + 1
	if n != aR {
		Y = Y + 8
		Z = aR
		aa = aQ
		goto ab
	}
aa:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(W)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	dH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	Fn721(m, b+2784, b+80, 1054416, b+64)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
ad:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dP = *(*int64)(unsafe.Add(a, uint32(l4)))
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	Fn1166(m, b+2784, b+48, b+32, b+16, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto b
s:
	dZ = *(*float64)(unsafe.Add(a, uint32(aq)))
	G = base.I32_trunc_sat_f64_u(dZ)
	if ar == G {
		j = 1
		goto d
	}
	bF = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = H + G
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if bG != as {
		goto ae
	}
	if aW == 195 {
		goto af
	}
	bH = Fn1848(m, ar, G, as)
	a = m.M
	j = bH
	goto d
ae:
	j = bF
	goto d
af:
	bI = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	bK = *(*int32)(unsafe.Add(a, uint32(I+5)))
	bL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	j = base.B2i32(bI == bJ) & base.B2i32(bK == bL)
	goto d
u:
	de = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = df
	Fn1867(m, b+592, b+288, 71312, 1080048)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aY = dg
	be = d1
	goto v
w:
	bU = Fn1760(m, aw, 7)
	a = m.M
	r = bU
	goto x
y:
	az = ax
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aA)
	goto F
R:
	d3 = *(*float64)(unsafe.Add(a, uint32(aE)))
	R = base.I32_trunc_sat_f64_u(d3)
	if aF == R {
		l = 1
		goto f
	}
	b8 = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = S + R
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b9 != aG {
		goto ag
	}
	if a2 == 195 {
		goto ah
	}
	ca = Fn1848(m, aF, R, aG)
	a = m.M
	l = ca
	goto f
ag:
	l = b8
	goto f
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(T+4)))
	cc = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[54])))
	cd = *(*int32)(unsafe.Add(a, uint32(T+6)))
	ce = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[55])))
	l = base.B2i32(cb == cc) & base.B2i32(cd == ce)
	goto f
S:
	dD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dE
	Fn1867(m, b+576, b+96, 71384, 1080336)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ad = dF
	ah = d5
	goto T
U:
	cn = Fn1760(m, aK, 7)
	a = m.M
	u = cn
	goto V
W:
	aN = aL
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aO)
	goto ad
m:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto n
}
func Fn159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aW, b, aX, aY, q, h, aZ, a0, c, L, r, a1, a2, a3, N, O int32
	var P, Q, s, a4, t, u, a5, a6, a7, a8, a9, ba, j, bb, bc, bd int32
	var be, bf, R, S, T, v, bg, w, x, bh, bi, bj, bk, bl, bm, k int32
	var U, V, W, y, bn, z, A, bo, bp, i, X, B, bq, C, Y, br int32
	var bs, bt, bu, bv, Z, bw, bx, by, aa, bz, ab, bA, bB, ac, bC, bD int32
	var bE, ad, bF, ae, bG, bH, af, bI, bJ, bK, ag, bL, ah, bM, bN, ai int32
	var bO, bP, bQ, aj, ak, bR, al, am, D, n, bS, bT, bU, bV, o, bW int32
	var bX, p, an, ao, ap, d, bY, aq, bZ, b0, f, b1, l, E, ar, F int32
	var b2, b3, b4, G, H, I, b5, b6, as, at, b7, b8, b9 int32
	var e, ca, au, cb, cc, av, g, aw, ax, cd, ce, cf, cg, ch, ay, ci int64
	var cj, ck, cl, cm, cn, co, cp, J, cq, cr, az, cs, ct, aA, cu, cv int64
	var cw, cx, aB, cy, aC, aD, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, aE, aF, dh, aG, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, dv, dw, aH int64
	var dx, dy, dz, aI, dA, dB, aJ, dC, dD, aK, K, dE, dF, aL, aM, dG float64
	var aN, dH, aO, aP, dI, aQ, dJ, aR, aS, dK, aT, dL, aU, dM, aV, dN float64
	aW = m.G0
	b = aW - 4768
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(aX-(b+656)) < 131073 {
		goto g
	}
	Fn390(m, b+656)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ca&4294967167 != 67 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	q = base.I32_wrap_i64(au)
	if q != 33 {
		goto k
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cc
	h = b + 544
	aZ = 0
	a0 = m.G0
	c = a0 - 48
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	dx = *(*float64)(unsafe.Add(a, uint32(b+496)))
	r = L + base.I32_trunc_sat_f64_u(dx)
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a1 == aZ {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if a2 != 0 {
		goto m
	}
l:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
c:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	cd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cd
	N = base.I32_wrap_i64(ax)
	if N == 33 {
		goto n
	}
	if N != 6 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
h:
	m.G0 = c + 48
	cg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ch
	O = b + 480
	P = 7664
	Q = 6
	ay = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if ay&-129 == 67 {
		goto p
	}
	j = 0
d:
	aI = base.F64_convert_i32_s(j)
q:
	if base.F64_eq(aI, float64(0)) != 0 {
		goto b
	}
	if au&4294967295 != 7 {
		goto r
	}
	dA = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(dA) == 0 {
		goto b
	}
r:
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	Fn1867(m, b+2720, b+464, 71240, 1081560)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if ck&4294967167 != 67 {
		goto b
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	Fn1867(m, b+2720, b+448, 71240, 1081632)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cn
	dB = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = dB
	co = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	Fn1867(m, b+2720, b+432, 71168, 1081704)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	J = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = aJ
	if 33030144 <= uint32(b+2720) {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(be-(b+2720)) < 131073 {
		goto i
	}
	Fn390(m, b+2720)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
i:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	R = b + 416
	S = 71248
	T = 4
	az = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if az&-129 == 67 {
		goto s
	}
	k = 0
e:
	if k == 0 {
		goto t
	}
	B = 195
	K = float64(0)
j:
	bq = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = C + l1
	dE = *(*float64)(unsafe.Add(a, uint32(Y)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = dE
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	cy = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cy
	Fn1867(m, b+608, b+384, 70752, 1081776)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	Fn1867(m, b+592, b+368, 70632, 1081848)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cE
	Fn1867(m, b+528, b+352, 71256, 1081920)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if cF&4294967167 != 67 {
		Z = 0
		aL = float64(0)
		goto u
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cH
	Fn1867(m, b+528, b+336, 71256, 1081992)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Z = bv
	aL = dF
u:
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cJ
	Fn1867(m, b+528, b+320, 71384, 1082064)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aM = float64(0)
	cK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if cK&4294967167 != 67 {
		aa = bq
		aN = aM
		goto v
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cM
	Fn1867(m, b+528, b+304, 71384, 1082136)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dG = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aa = by
	aN = dG
v:
	cN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	Fn1867(m, b+528, b+288, 68104, 1082208)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ab = 0
	cP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if cP&4294967167 != 67 {
		aO = aM
		ac = ab
		goto w
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	Fn1867(m, b+528, b+272, 68104, 1082280)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aO = dH
	ac = bB
w:
	cS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cT
	Fn1867(m, b+528, b+256, 71272, 1082352)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aP = float64(0)
	cU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if cU&4294967167 != 67 {
		ad = ab
		aQ = aP
		goto x
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cW
	Fn1867(m, b+528, b+240, 71272, 1082424)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dI = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ad = bE
	aQ = dI
x:
	cX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cY
	Fn1867(m, b+528, b+224, 71536, 1082496)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ae = 0
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if cZ&4294967167 != 67 {
		aR = aP
		af = ae
		goto y
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c1
	Fn1867(m, b+528, b+208, 71536, 1082568)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aR = dJ
	af = bH
y:
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	Fn1867(m, b+528, b+192, 71560, 1082640)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aS = float64(0)
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if c4&4294967167 != 67 {
		ag = ae
		aT = aS
		goto z
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c6
	Fn1867(m, b+528, b+176, 71560, 1082712)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dK = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ag = bK
	aT = dK
z:
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	Fn1867(m, b+528, b+160, 71576, 1082784)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ah = 0
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if c9&4294967167 != 67 {
		aU = aS
		ai = ah
		goto A
	}
	da = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = db
	Fn1867(m, b+528, b+144, 71576, 1082856)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aU = dL
	ai = bN
A:
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dd
	Fn1867(m, b+528, b+128, 71592, 1082928)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if de&4294967167 != 67 {
		aj = ah
		aV = float64(0)
		goto B
	}
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dg
	Fn1867(m, b+528, b+112, 71592, 1083000)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aj = bQ
	aV = dM
B:
	ak = b + 560
	bR = 16
	al = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[2]))))
	D = al * 12
	n = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	if uint32(bS) <= uint32(n) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3]))) = n + am
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	bU = 7
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(n)>>4)))) = uint8(bU)
	o = n
D:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(o)
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	p = bX + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(bR)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bW)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	an = o + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto E
	}
	ap = ao
F:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	dN = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = C + base.I32_trunc_sat_f64_u(dN)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aL
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aN
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aO
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = aR
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = aT
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = aU
	*(*float64)(unsafe.Add(a, uint32(d)+96)) = aV
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(aj)
	bY = 9
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bY)
	aq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	if aq != 0 {
		goto G
	}
	bZ = 0
	b0 = m.G0
	f = b0 - 32
	m.G0 = f
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[57])))
	E = Fn1828(m, l, l)
	a = m.M
	ar = l << 3
	if ar == bZ {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, uint32(F+E)+4))
	base.MemoryCopy(m, F+b2, F+71624, ar)
H:
	if l < 1 {
		goto I
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = 71624
	H = b3
	I = b4
J:
	aE = *(*int64)(unsafe.Add(a, uint32(I+G)))
	if aE&-8796093022208 != -1618481116086272 {
		as = I
		goto K
	}
	b5 = Fn1837(m, base.I32_wrap_i64(aE))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(b5)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aF
	dh = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = dh
	Fn1834(m, E, H, f)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	as = b6
K:
	at = H + 1
	if l != at {
		G = G + 8
		H = at
		I = as
		goto J
	}
I:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(E)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	di = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dk
	Fn721(m, b+528, b+96, 1054560, b+80)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
L:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = du
	Fn1696(m, b+528, b+64, b+48, b+32, b+16, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 0 {
		goto M
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dw
N:
	m.G0 = b + 4768
	return
a:
	return
k:
	aI = base.F64_convert_i32_u(base.B2i32(2 < uint32(q&-5)) & base.B2i32(q&-129 != 67))
	goto q
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(L+a3)))
	if g == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aw
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn1739(m, c+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto h
n:
	ce = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cf
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	dy = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dy))
	goto h
p:
	dz = *(*float64)(unsafe.Add(a, uint32(O)))
	s = base.I32_trunc_sat_f64_u(dz)
	if P == s {
		j = 1
		goto d
	}
	a4 = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + s
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a5 != Q {
		goto O
	}
	if ay == 195 {
		goto P
	}
	a6 = Fn1848(m, P, s, Q)
	a = m.M
	j = a6
	goto d
O:
	j = a4
	goto d
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	a9 = *(*int32)(unsafe.Add(a, uint32(u+6)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	j = base.B2i32(a7 == a8) & base.B2i32(a9 == ba)
	goto d
t:
	if J&4294967167 == 67 {
		goto Q
	}
	B = 0
	K = float64(0)
	goto j
s:
	dC = *(*float64)(unsafe.Add(a, uint32(R)))
	v = base.I32_trunc_sat_f64_u(dC)
	if S == v {
		k = 1
		goto e
	}
	bg = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = w + v
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if bh != T {
		goto R
	}
	if az == 195 {
		goto S
	}
	bi = Fn1848(m, S, v, T)
	a = m.M
	k = bi
	goto e
R:
	k = bg
	goto e
S:
	bj = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	bl = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	k = base.B2i32(bj == bk) & base.B2i32(bl == bm)
	goto e
Q:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ct
	U = b + 400
	V = 71184
	W = 15
	aA = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if aA&-129 == 67 {
		goto T
	}
	i = 0
f:
	if i != 0 {
		goto U
	}
	X = -61
V:
	if i != 0 {
		goto W
	}
	aK = float64(0)
X:
	B = X
	K = aK
	goto j
T:
	dD = *(*float64)(unsafe.Add(a, uint32(U)))
	y = base.I32_trunc_sat_f64_u(dD)
	if V == y {
		i = 1
		goto f
	}
	bn = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + y
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if bo != W {
		goto Y
	}
	if aA == 195 {
		goto Z
	}
	bp = Fn1848(m, V, y, W)
	a = m.M
	i = bp
	goto f
Y:
	i = bn
	goto f
Z:
	cu = *(*int64)(unsafe.Add(a, uint32(A+4)))
	cv = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[47])))
	cw = *(*int64)(unsafe.Add(a, uint32(A+11)))
	cx = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	i = base.B2i32(cu == cv) & base.B2i32(cw == cx)
	goto f
U:
	X = base.I32_wrap_i64(J)
	goto V
W:
	aK = aJ
	goto X
C:
	bV = Fn1760(m, am, 7)
	a = m.M
	o = bV
	goto D
E:
	ap = an
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aq)
	goto L
M:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto N
}
func Fn256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a7, b, a8, a9, ba, y, bb, bc, bd, k, N, be, bf, O, bg, bh int32
	var bi, P, Q, R, z, l, bj, bk, bl, g, n, S, bm, T, bn, A int32
	var U, V, bo, bp, W, bq, br, bs, bt, X, o, B, bu, bv, bw, bx int32
	var h, C, by, bz, bA, p, bB, bC, Y, bD, bE, bF, Z, aa, ab, D int32
	var q, bG, bH, bI, i, r, ac, bJ, ad, bK, E, ae, af, bL, bM, ag int32
	var bN, bO, bP, ah, bQ, bR, ai, bS, bT, bU, aj, ak, al, F, s, bV int32
	var bW, bX, j, t, am, bY, an, bZ, G, ao, ap, b0, b1, aq, b2, b3 int32
	var b4, b5 int32
	var c, b6, b7, ar, b8, b9, H, I, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, as, at, au, av, aw, u, ax, ay, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, az, cz, cA, aA, cB, cC, J int64
	var cD, cE, cF, cG, aB, aC, cH, cI, cJ, cK, aD, aE, aF, aG, aH, aI int64
	var aJ, v, aK, aL, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aM, aN, aO int64
	var aP, cU, cV, w, cW, cX, cY, cZ, c0, c1, c2, aQ, aR, c3, c4, c5 int64
	var c6, c7, c8, c9, da, aS, aT, aU, aV, aW, x, aX, aY, db, dc, dd int64
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var aZ, a0, a1, a2, K, ds, d, dt, a3, a4, a5, a6, L, du, e, dv float64
	var f float64
	a7 = m.G0
	b = a7 - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(a8-(b+880)) < 131073 {
		goto i
	}
	Fn390(m, b+880)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b7
	Fn1867(m, b+864, b+608, 84056, 1231104)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(ar+-1) {
		goto w
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto j
	}
k:
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cy
	X = b + 384
	o = 0
	az = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if az&-129 == 67 {
		goto x
	}
	h = 0
b:
	if h == 0 {
		goto y
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cA
z:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dr
A:
	m.G0 = b + 2928
	return
a:
	return
l:
	Fn1758(m, 42, 68032)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto m
	}
	ds = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = base.I32_trunc_sat_f64_u(ds)
	if I != 7 {
		goto B
	}
	if N == 0 {
		goto m
	}
B:
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cb
	Fn252(m, b+848, l1, b+576)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if base.I32_wrap_i64(I) != 72 {
		goto C
	}
	bf = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*int32)(unsafe.Add(a, uint32(O+N)+12))
	if bg == bf {
		goto D
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	Fn1867(m, b+784, b+496, 68168, 1231176)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cg
	Fn1159(m, b+816, b+480, b+464, b+448)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto A
w:
	if ar == 0 {
		goto k
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b9
	y = b + 592
	H = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if H != 1 {
		goto E
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(y)))
	a2 = float64(0)
	k = base.F64_gt(a1, a2) | base.F64_lt(a1, a2)
d:
	if k == 0 {
		goto k
	}
	goto j
E:
	K = *(*float64)(unsafe.Add(a, uint32(y)))
	if H&-129 == 67 {
		bb = 0
		bc = *(*int32)(unsafe.Add(a, _consts[0]))
		bd = *(*int32)(unsafe.Add(a, uint32(bc+base.I32_trunc_sat_f64_u(K))))
		k = base.B2i32(bd != bb)
		goto d
	}
	if H == 4 {
		k = base.F64_ne(K, float64(0))
		goto d
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(K) != 0)
	goto d
m:
	Fn1758(m, 42, 68032)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cq
	Fn1867(m, b+752, b+560, 68168, 1283160)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ct
	Fn1159(m, b+832, b+544, b+528, b+512)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto n
D:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	Q = 72
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[2]))))
	z = P * 12
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	bj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if uint32(bj) <= uint32(l) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = l + R
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(l)>>4)))) = uint8(Q)
	g = l
G:
	n = O + g
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cl
	S = b + 432
	d = *(*float64)(unsafe.Add(a, uint32(S)))
	as = *(*int64)(unsafe.Add(a, uint32(S)+8))
	at = as + -1
	if 3 < uint64(at) {
		goto e
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	au = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(au) {
		goto I
	}
	av = au
J:
	u = av
o:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	W = bp + g
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	if u == 0 {
		goto K
	}
	ax = u
L:
	*(*int64)(unsafe.Add(a, uint32(W+bo)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(g)
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	co = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cm
	Fn804(m, b+816, b+416, b+400)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto n
F:
	bl = Fn1760(m, R, Q)
	a = m.M
	g = bl
	goto G
e:
	u = as<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto o
H:
	if base.F64_ge(d, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
M:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	V = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
N:
	u = base.I64_extend_i32_u(V) | -2212217395085312
	goto o
I:
	av = 9221120237041090560
	goto J
p:
	bm = 0
	T = Fn1738(m, bm, 4)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	A = T + bn
	aw = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(d, float64(0))
	if uint64(aw) < 4294967296 {
		goto O
	}
	U = 2
P:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = U
	V = T
	goto N
O:
	U = 1
	goto P
K:
	ax = -2243003720663040
	goto L
y:
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aA+-1) {
		goto Q
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto q
	}
c:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cW
	if w == 0 {
		goto l
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ah = base.I32_trunc_sat_f64_u(dv)
	if w != 7 {
		goto R
	}
	if ah == 0 {
		goto l
	}
R:
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cY
	Fn252(m, b+640, l1, b+176)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c0
	if base.I32_wrap_i64(w) != 72 {
		goto S
	}
	bR = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*int32)(unsafe.Add(a, uint32(ai+ah)+12))
	if bS == bR {
		goto T
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c2
	Fn1867(m, b+768, b+96, 68168, 1231320)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	Fn1159(m, b+640, b+80, b+64, b+48)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c8
r:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4607182418800017408
	goto z
x:
	dt = *(*float64)(unsafe.Add(a, uint32(X)))
	B = base.I32_trunc_sat_f64_u(dt)
	if o == B {
		h = 1
		goto b
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+B)))
	if bw != o {
		goto U
	}
	if az == 195 {
		goto V
	}
	bx = Fn1848(m, o, B, o)
	a = m.M
	h = bx
	goto b
U:
	h = bu
	goto b
V:
	h = 1
	goto b
q:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bB != 72 {
		goto W
	}
	bC = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(du))+12))
	if bD == bC {
		goto X
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cG
	Fn1867(m, b+800, b+288, 68168, 1231248)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aB
	aC = 4681347226872578048
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aC
	cH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cJ
	Fn1159(m, b+832, b+272, b+256, b+240)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
Y:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cP
	goto c
Q:
	if aA == 0 {
		goto c
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cC
	C = b + 368
	J = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if J != 1 {
		goto Z
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(C)))
	a6 = float64(0)
	p = base.F64_gt(a5, a6) | base.F64_lt(a5, a6)
f:
	if p == 0 {
		goto c
	}
	goto q
Z:
	L = *(*float64)(unsafe.Add(a, uint32(C)))
	if J&-129 == 67 {
		by = 0
		bz = *(*int32)(unsafe.Add(a, _consts[0]))
		bA = *(*int32)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(L))))
		p = base.B2i32(bA != by)
		goto f
	}
	if J == 4 {
		p = base.F64_ne(L, float64(0))
		goto f
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto f
W:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cT
	Fn1867(m, b+752, b+352, 68168, 1283232)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aM = 4681347226872578048
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cU
	Fn1159(m, b+848, b+336, b+320, b+304)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto c
X:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	aa = 72
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[2]))))
	D = Z * 12
	q = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	bG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	if uint32(bG) <= uint32(q) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3]))) = q + ab
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(q)>>4)))) = uint8(aa)
	i = q
ab:
	r = Y + i
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	aD = 4681347226872578048
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	ac = b + 224
	e = *(*float64)(unsafe.Add(a, uint32(ac)))
	aF = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	aG = aF + -1
	if 3 < uint64(aG) {
		goto g
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ac
	}
	aH = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aH) {
		goto ad
	}
	aI = aH
ae:
	v = aI
s:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = bM + i
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	if v == 0 {
		goto af
	}
	aK = v
ag:
	*(*int64)(unsafe.Add(a, uint32(ag+bL)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(i)
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	cN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cL
	Fn804(m, b+832, b+208, b+192)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto Y
aa:
	bI = Fn1760(m, ab, aa)
	a = m.M
	i = bI
	goto ab
g:
	v = aF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto s
ac:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto g
	}
ah:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	af = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ai:
	v = base.I64_extend_i32_u(af) | -2212217395085312
	goto s
ad:
	aI = 9221120237041090560
	goto ae
t:
	bJ = 0
	ad = Fn1738(m, bJ, 4)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	E = ad + bK
	aJ = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(e, float64(0))
	if uint64(aJ) < 4294967296 {
		goto aj
	}
	ae = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ae
	af = ad
	goto ai
aj:
	ae = 1
	goto ak
af:
	aK = -2243003720663040
	goto ag
S:
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dj
	Fn1867(m, b+736, b+160, 68168, 1283304)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	do = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dm
	Fn1159(m, b+816, b+144, b+128, b+112)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto r
T:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	ak = 72
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[2]))))
	F = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	bV = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	if uint32(bV) <= uint32(s) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3]))) = s + al
	bW = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(s)>>4)))) = uint8(ak)
	j = s
am:
	t = ai + j
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = da
	am = b + 32
	f = *(*float64)(unsafe.Add(a, uint32(am)))
	aS = *(*int64)(unsafe.Add(a, uint32(am)+8))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto h
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto an
	}
	aU = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aU) {
		goto ao
	}
	aV = aU
ap:
	x = aV
u:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = b1 + j
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	if x == 0 {
		goto aq
	}
	aX = x
ar:
	*(*int64)(unsafe.Add(a, uint32(aq+b0)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(j)
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	Fn804(m, b+640, b+16, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = df
	goto r
al:
	bX = Fn1760(m, al, ak)
	a = m.M
	j = bX
	goto am
h:
	x = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto u
an:
	if base.F64_ge(f, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto h
	}
as:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ap = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
at:
	x = base.I64_extend_i32_u(ap) | -2212217395085312
	goto u
ao:
	aV = 9221120237041090560
	goto ap
v:
	bY = 0
	an = Fn1738(m, bY, 4)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	G = an + bZ
	aW = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(f, float64(0))
	if uint64(aW) < 4294967296 {
		goto au
	}
	ao = 2
av:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ao
	ap = an
	goto at
au:
	ao = 1
	goto av
aq:
	aX = -2243003720663040
	goto ar
}
func Fn422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn390(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn954(m, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2160
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, X, bf, bg, Y, Z, bh, aa, ab, bi, bj, bk, bl, bm, bn, ac int64
	var bo, bp, bq, i, br, bs, j, ad, ae, bt, bu, B, bv, af, k, ag int64
	var bw, bx, by, bz, ah, bA, bB, bC, ai, l, aj, ak, bD, bE, bF, bG int64
	var al, am, bH, bI, bJ, bK, bL, bM, an, ao, bN, bO, bP, bQ, ap, bR int64
	var bS, aq, ar, as, at, n, au, av, aw, bT, bU, bV, bW, bX, bY, ax int64
	var bZ, b0, C, ay, az, b1, b2, b3, b4, b5, b6 int64
	var b7, b, b8, aA, aB, D, s, b9, ca, cb, cc, o, cd, aC, t, aD int32
	var aE, aF, E, u, ce, cf, cg, ch, p, ci, aG, v, aH, aI, w, F int32
	var q, cj, ck, cl, cm, cn, co, aJ, e, aK, aL, aM, g, x, aN, aO int32
	var aP, cp, aQ, aR, cq, aS, aT, cr, cs, ct, aU, cu, cv, G, cw, cx int32
	var cy, H, cz, cA, aV, cB, cC, cD, cE, I, cF, cG, aW, f, aX, cH int32
	var cI, J, K, h, aY, cJ, cK, aZ, cL, cM, cN, cO, a0, L, cP, cQ int32
	var cR, y, cS, cT, d, a1, N, cU, cV, cW, cX, cY, z, r, O, a2 int32
	var P, cZ, c0, c1, a3, c2, c3, c4, c5, c6, Q, c7, c8, c9, a4, da int32
	var db, R, dc, dd, de, A, df, S, a5, dg int32
	var T, U, a6, dh, di, dj, dk, a7, a8, a9, ba, V, dl, dm, dn, bb float64
	var bc, bd, be, W, do, dp float64
	_, _, _ = cF, cS, cX
	c = 0
	b7 = m.G0
	b = b7 - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b8 == 0 {
		goto z
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[2]))))
	D = aA * 12
	s = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	if uint32(b9) <= uint32(s) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3]))) = s + aB
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	cb = 72
	*(*uint8)(unsafe.Add(a, uint32(ca+int32(uint32(s)>>4)))) = uint8(cb)
	o = s
B:
	cd = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	t = aC + o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	aD = o + 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	base.MemoryFill(m, aC+aD, int32(0), int32(32))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[2]))))
	E = aE * 12
	u = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	ce = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if uint32(ce) <= uint32(u) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = u + aF
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	cg = 72
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(u)>>4)))) = uint8(cg)
	p = u
D:
	ci = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	v = aG + p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	aH = p + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	base.MemoryFill(m, aG+aH, int32(0), int32(32))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[2]))))
	F = aI * 12
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	if uint32(cj) <= uint32(q) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3]))) = q + w
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
	cl = -2
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(q)>>4)))) = uint8(cl)
	if w == 0 {
		aJ = q
		goto s
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cn+q, cm, w)
	e = q
F:
	if -1 < o {
		aM = o
		goto G
	}
	T = base.F64_convert_i32_u(o)
	if base.F64_lt(T, float64(0)) != 0 {
		goto H
	}
	aK = 2147483647
I:
	if base.F64_ne(T, T) != 0 {
		goto J
	}
	aL = aK
K:
	aM = aL
G:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	x = g + e
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if -1 < p {
		aP = p
		goto L
	}
	U = base.F64_convert_i32_u(p)
	if base.F64_lt(U, float64(0)) != 0 {
		goto M
	}
	aN = 2147483647
N:
	if base.F64_ne(U, U) != 0 {
		goto O
	}
	aO = aN
P:
	aP = aO
L:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aP
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 31
	a6 = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a6
	if e == 0 {
		goto b
	}
	cp = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[35]))
	if aQ == cp {
		goto b
	}
	aR = int32(uint32(e) >> 4)
	if uint32(e) < uint32(aQ) {
		goto Q
	}
	cq = *(*int32)(unsafe.Add(a, _consts[36]))
	aS = int32(uint32(e) >> 5)
	aT = cq + aS&134217472 + aS&224
	bf = *(*int64)(unsafe.Add(a, uint32(aT)))
	bg = *(*int64)(unsafe.Add(a, uint32(aT)+16))
	if bf&(int64(1)<<(uint(base.I64_extend_i32_u(aR))%64))&(bg^-1) == 0 {
		goto R
	}
Q:
	cr = *(*int32)(unsafe.Add(a, _consts[37]))
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(cr+int32(uint32(e)>>9)))) = uint8(cs)
R:
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ct+aR))))
	if aU == 31 {
		goto b
	}
	if aU == 246 {
		goto b
	}
	cu = 31
	cv = *(*int32)(unsafe.Add(a, _consts[59]))
	G = int32(uint32(e) >> 13)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+G))))
	switch cw + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
b:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Y == 0 {
		goto d
	}
	if Y != 7 {
		goto U
	}
	dh = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dh) == 0 {
		goto d
	}
U:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	ab = Z & 4294967295
	if ab == 72 {
		goto V
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	Fn469(m, b+496, b+320)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	I = b + 304
	cF = 0
	cG = m.G0
	aW = 48
	f = cG - aW
	m.G0 = f
	di = *(*float64)(unsafe.Add(a, uint32(I)))
	bm = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bn
	aX = base.I32_trunc_sat_f64_u(di)
	Fn1834(m, aX, 4, f+16)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, _consts[11]))
	cI = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(cH - cI)
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ac
	bo = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = bo
	Fn1834(m, aX, 5, f)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, _consts[60])) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, _consts[61])) = bq
	m.G0 = f + aW
V:
	dj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	J = g + base.I32_trunc_sat_f64_u(dj)
	dk = *(*float64)(unsafe.Add(a, uint32(l0)))
	K = g + base.I32_trunc_sat_f64_u(dk)
	h = 0
W:
	if ab != 72 {
		goto X
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if aY <= h {
		goto g
	}
	if uint32(aY) <= uint32(h) {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cJ) <= uint32(h) {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+cK+h<<3)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
i:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	z = h + 1
j:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bC
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	r = base.I32_wrap_i64(ai)
	if r&-129 == 67 {
		goto k
	}
	if r < 6 {
		goto k
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+480))
	O = base.I32_trunc_sat_f64_u(dn)
	if base.B2i32(r == 7)&base.B2i32(O == 0) != 0 {
		goto k
	}
	a2 = r + -67
	switch a2 {
	case 0:
		goto t
	case 1, 2, 3, 4:
		goto Z
	case 5:
		goto aa
	default:
	}
	if r == 195 {
		goto t
	}
Z:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	bD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn789(m, b+560, b+208, b+192)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bG
ab:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	switch a2 {
	case 0:
		goto u
	case 1, 2, 3, 4:
		goto ac
	case 5:
		goto v
	default:
	}
	if r == 195 {
		goto u
	}
ac:
	an = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	bN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn789(m, b+560, b+144, b+128)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
w:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	Fn484(m, b+560, b+112, b+96, b+80)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	h = z
	goto W
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 31
	*(*float64)(unsafe.Add(a, uint32(l0))) = a6
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ax+-1) {
		goto ad
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto x
	}
c:
	m.G0 = b + 576
	return
z:
	Fn1758(m, 42, 4032)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cc = Fn1760(m, aB, 72)
	a = m.M
	o = cc
	goto B
C:
	ch = Fn1760(m, aF, 72)
	a = m.M
	p = ch
	goto D
s:
	e = aJ
	goto F
E:
	co = Fn1760(m, w, 0)
	a = m.M
	aJ = co
	goto s
H:
	aK = -2147483648
	goto I
J:
	aL = 0
	goto K
M:
	aN = -2147483648
	goto N
O:
	aO = 0
	goto P
y:
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(e)>>4)))) = uint8(cu)
	goto b
T:
	if e&8191 != 0 {
		goto b
	}
	goto y
S:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[63]))
	H = cy + G*12
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if cz&8 == cx {
		aV = G
		goto ae
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aV = cA
ae:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	cC = base.I32_rem_u_s(e-aV<<13, cB)
	if cC == 0 {
		goto y
	}
	goto b
a:
	return
h:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ah
	goto i
g:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if bv != 0 {
		goto af
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(dl) == 0 {
		goto d
	}
af:
	cS = 0
	cT = m.G0
	d = cT - 16
	m.G0 = d
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = *(*float64)(unsafe.Add(a, _consts[61]))
	N = a1 + base.I32_trunc_sat_f64_u(dm)
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(cU) < 5 {
		goto ag
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if 4 < uint32(cV) {
		goto ah
	}
ag:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(d))) = af
e:
	cX = 0
	bw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[60])) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[61])) = bx
	m.G0 = d + 16
	by = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	Fn839(m, b+560, b+256)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto d
X:
	br = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bs
	Fn613(m, b+464, b+288)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cM) < 3 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(cN) <= 2 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+cO)+16))
	if j == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(j) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
m:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(ae+-1) {
		goto aj
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		z = h
		goto j
	}
	goto g
Y:
	if i&4398046511104 != 0 {
		aZ = b + 560
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
l:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	goto m
ai:
	if j&4398046511104 != 0 {
		a0 = b + 400
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto m
aj:
	if ae == 0 {
		z = h
		goto j
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bu
	L = b + 272
	B = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if B != 1 {
		goto ak
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(L)))
	ba = float64(0)
	y = base.F64_gt(a9, ba) | base.F64_lt(a9, ba)
n:
	if y == 0 {
		z = h
		goto j
	}
	goto g
ak:
	V = *(*float64)(unsafe.Add(a, uint32(L)))
	if B&-129 == 67 {
		cP = 0
		cQ = *(*int32)(unsafe.Add(a, _consts[0]))
		cR = *(*int32)(unsafe.Add(a, uint32(cQ+base.I32_trunc_sat_f64_u(V))))
		y = base.B2i32(cR != cP)
		goto n
	}
	if B == 4 {
		y = base.F64_ne(V, float64(0))
		goto n
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(V) != 0)
	goto n
ah:
	cW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k = *(*int64)(unsafe.Add(a, uint32(a1+cW)+32))
	if k == 0 {
		ag = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = ag
		*(*int64)(unsafe.Add(a, uint32(d))) = ag
		goto e
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = k
		goto e
	}
	if k&4398046511104 != 0 {
		Fn1739(m, d, k)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
v:
	Q = g + O
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(c7) < 2 {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(c8) <= 1 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	n = *(*int64)(unsafe.Add(a, uint32(g+c9)+8))
	if n == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(n) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
p:
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	goto w
f:
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	goto v
q:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ar
	goto f
t:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	bH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	Fn584(m, b+560, b+240, b+224)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	goto ab
k:
	Fn1758(m, 42, 4456)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	P = g + O
	cZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if cZ == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if c0 == 0 {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+c1)))
	if l == 0 {
		goto q
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
		goto f
	}
	if l&4398046511104 != 0 {
		a3 = b + 560
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
u:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	bR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	aq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	Fn584(m, b+432, b+176, b+160)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto w
o:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	goto p
al:
	if n&4398046511104 != 0 {
		a4 = b + 560
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto p
x:
	do = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(do) == 57368 {
		goto c
	}
	ay = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = az
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn807(m, b+560, b+48, b+32, 132808088)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if S&-129 == 67 {
		goto c
	}
	if S < 6 {
		goto c
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+560))
	a5 = 0
	if base.B2i32(S != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dp) != a5) == a5 {
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	Fn816(m, b+528, b+16, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto c
ad:
	if ax == 0 {
		goto c
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	R = b + 64
	C = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if C != 1 {
		goto am
	}
	bd = *(*float64)(unsafe.Add(a, uint32(R)))
	be = float64(0)
	A = base.F64_gt(bd, be) | base.F64_lt(bd, be)
r:
	if A == 0 {
		goto c
	}
	goto x
am:
	W = *(*float64)(unsafe.Add(a, uint32(R)))
	if C&-129 == 67 {
		dc = 0
		dd = *(*int32)(unsafe.Add(a, _consts[0]))
		de = *(*int32)(unsafe.Add(a, uint32(dd+base.I32_trunc_sat_f64_u(W))))
		A = base.B2i32(de != dc)
		goto r
	}
	if C == 4 {
		A = base.F64_ne(W, float64(0))
		goto r
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(W) != 0)
	goto r
}
func Fn495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, am, b, d, A, B, g, c, C, an, i, D, ao, ap, E, aq int32
	var ar, as, h, F, G, at, o, H, au, I, J, av, aw, ax, K, L int32
	var ay, az, N, s, t, j, O, aA, aB, P, aC, Q, aD, R, S, e int32
	var f, T, aE, U, aF, u, p, v, aG, aH, aI, aJ, aK, V, W, w int32
	var X, Y, aL, x, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var q, aU, aV, y, Z, aa, aW, aX, aY, k, aZ, a0, a1, a2, ab, ac int64
	var a3, a4, a5, a6, a7, a8, ad, ae, a9, ba, bb, bc, bd, be, bf, bg int64
	var af, ag, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ah, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, z, bT, r, ai, aj, bU, ak, al, bV, l float64
	_, _, _, _, _ = ax, az, aA, aQ, aS
	n = 0
	am = m.G0
	b = am - 576
	m.G0 = b
	d = l1 + 8
	A = -1
	B = n
	g = n
	c = n
	C = n
q:
	if A == 1 {
		e = B
		f = g
		T = C
		goto g
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	an = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if an != 0 {
		goto r
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aV
r:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i&-129 == 67 {
		goto h
	}
	if i < 6 {
		goto h
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = 0
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bS) == D) == D {
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	Fn1758(m, 42, 38232)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 576
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = aT + -1
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = aR + -1
	goto b
a:
	aK = int32(m.ExcTag)
	bR = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aK == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
g:
	if T != 0 {
		goto t
	}
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE != 1 {
		goto w
	}
	U = base.I32_wrap_i64(ah)
	if U == 72 {
		goto x
	}
	if U != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	Fn1758(m, 42, 42928)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto i
s:
	if i != 33 {
		goto z
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(y) != 7 {
		r = z
		k = y
		goto j
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		r = z
		k = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Z
	aa = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	Fn795(m, b+512, b+264, b+248)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	r = bT
	k = aY
j:
	E = base.I32_wrap_i64(k)
	if E != 5 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = r
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	Fn800(m, l0, b+216, b+200, b+184, b+168)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
z:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = l2 + 8
	ai = *(*float64)(unsafe.Add(a, uint32(l4)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ae != 1 {
		goto B
	}
	o = base.B2i32(ad != 1) | base.F64_ne(ai, aj)
e:
	H = 1
	if base.B2i32(uint32(i+-80) < 12)&base.B2i32(as == H)&o != H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	Fn617(m, b+448, b+392, b+376)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(bU, float64(0)) != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = r
	if E&-129 == 67 {
		aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = aZ
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = a0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	Fn694(m, b+464, b+232)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto k
B:
	F = base.I32_wrap_i64(ad)
	G = base.I32_wrap_i64(ae)
	if G&-129 != 67 {
		goto C
	}
	if F&-129 == 67 {
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
		a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
		bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
		at = Fn1850(m, b+424, b+408)
		a = m.M
		o = base.B2i32(at == 0)
		goto e
	}
C:
	if G != F {
		o = 1
		goto e
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(ai) != base.I32_trunc_sat_f64_u(aj))
	goto e
l:
	ak = *(*float64)(unsafe.Add(a, uint32(l4)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ag != 1 {
		goto D
	}
	if af != 1 {
		goto c
	}
	if base.F64_eq(ak, al) != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bs
	Fn500(m, l0, b+328, b+312, b+296, b+280)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
f:
	ax = 0
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = L
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	if K < ay {
		Q = L
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	az = 0
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	if N <= s {
		O = s
		goto E
	}
	t = s
F:
	if t != 0 {
		goto G
	}
	j = 8
H:
	if j < N {
		t = j
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = j
	O = j
E:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[14]))
	P = Fn386(m, aB, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[14])) = P
	if P != 0 {
		goto I
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	I = base.I32_wrap_i64(af)
	J = base.I32_wrap_i64(ag)
	if J&-129 != 67 {
		goto J
	}
	if I&-129 == 67 {
		goto K
	}
J:
	if J != I {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ak) != base.I32_trunc_sat_f64_u(al) {
		goto c
	}
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	av = Fn1850(m, b+360, b+344)
	a = m.M
	if av != 0 {
		goto f
	}
	goto c
m:
	aD = *(*int32)(unsafe.Add(a, _consts[14]))
	R = aD + Q*164 + -164
	S = b + 444
	if S == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	e = d
	f = h
	T = 0
	goto g
I:
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = aC
	goto m
G:
	j = t << 1
	goto H
L:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if ah != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	Fn1758(m, 42, 42928)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	Fn794(m, b+496, b+40, b+24, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
x:
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto n
	}
	p = base.I32_trunc_sat_f64_u(l)
	v = c
N:
	if 2147483646 < uint32(p) {
		goto o
	}
	if base.F64_ne(l, base.F64_convert_i32_u(p)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	Fn1834(m, base.I32_trunc_sat_f64_u(bV), p, b+56)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bw
O:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	if base.F64_gt(l, float64(0)) != 0 {
		goto P
	}
	u = 0
Q:
	p = u
	v = u
	goto N
P:
	u = -1
	goto Q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	Fn794(m, b+480, b+104, b+88, b+72)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto O
M:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	Fn794(m, b+496, b+152, b+136, b+120)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
u:
	V = int32(bR)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 444
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Y == 0 {
		goto p
	}
	if X == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if aL == X {
		goto R
	}
	x = 0
S:
	if x != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(b)+572))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+568))
		aO = *(*int32)(unsafe.Add(a, uint32(b)+564))
		A = x
		B = aM
		g = aN
		c = aO
		C = W
		goto q
	}
	Fn22(m, w, W)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	x = Y
	goto S
}
func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b8, b9, b, q, ca, cb, aG, O, cc, cd, ce, r, cf, P, aH, cg int32
	var ch, aI, aJ, aK, aL, ci, aM, s, cj, t, u, aN, l, aO, aP, n int32
	var Q, ck, R, S, cl, aQ, aR, T, cm, cn, co, v, cp, U, aS, cq int32
	var w, aT, d, e, aU, aV, cr, aW, aX, V, x, cs, ct, cu, cv, f int32
	var aY, aZ, W, X, y, z, A, cw, a0, cx, a1, cy, cz, Y, Z, a2 int32
	var aa, ab, a3, cA, a4, ac, cB, cC, cD, B, cE, ad, a5, cF, a6, a7 int32
	var g, a8, cG, h, o, cH, cI, cJ, ae, cK, a9, af, C, cL, cM, ba int32
	var cN, cO, cP, cQ, bb, bc, ag, D, cR, cS, cT, bd, cU, i, p, cV int32
	var cW, cX, ah, cY, be, ai, E, cZ, c0, bf, c1, c2, c3, c4, F, aj int32
	var c5, c6, c7, G, c8, ak, bg, c9 int32
	var al, H, da, am, an, bh, j, bi, db, I, bj, dc, dd, bk, de, df int64
	var dg, ao, bl, dh, di, ap, bm, bn, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, aq, dv, dw, dx, bo, dy, dz, ar, bp, bq, dA, dB int64
	var dC, dD, dE, dF, dG, dH, br, dI, dJ, as, bs, bt, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, bu, at, dS, dT, bv, bw, au, bx, av, by, bz, J int64
	var bA, bB, bC, dU, dV, dW, bD, aw, dX, dY, bE, bF, ax, bG, ay, bH int64
	var bI, K, bJ, bK, bL, dZ, bM, d0, d1, az, bN, bO, d2, d3, d4, d5 int64
	var d6, d7 int64
	var d8, d9, ea, eb, aA, bP, bQ, bR, bS, aB, ec, ed, ee, ef, aC, L float64
	var eg, N, c, bT, k, bU, bV, bW, bX, aD, eh, ei, ej, bY, bZ, b0 float64
	var b1, b2, aE, ek, el, b3, b4, b5, b6, b7, aF, em, en float64
	_, _, _, _, _, _ = cI, cN, cQ, cW, c1, c4
	b8 = 0
	al = 0
	b9 = m.G0
	b = b9 - 576
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ca = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(d8))))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(ca)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	da = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = da
	cb = Fn1861(m, b+432, b+416)
	a = m.M
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if cb != 1 {
		goto H
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if am != 0 {
		goto n
	}
	if an&4294967295 != 5 {
		goto n
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bh
	j = *(*int64)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(d9))))
	if 18444492273895866367 < uint64(j) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
o:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bi
	db = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = db
	if base.I32_wrap_i64(bi) != 0 {
		goto p
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(ea) != 0 {
		goto p
	}
	ao = 195
	aA = float64(5088)
J:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bl+-1) {
		goto K
	}
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*float64)(unsafe.Add(a, uint32(l0))) = aA
g:
	m.G0 = b + 576
	return
r:
	if uint32(g) < 8193 {
		goto L
	}
	a8 = 67
	cG = m.G0
	h = cG - 32
	m.G0 = h
	o = g
s:
	cH = *(*int32)(unsafe.Add(a, _consts[35]))
	if cH != 0 {
		goto M
	}
	Fn1762(m)
	a = m.M
	goto s
t:
	if base.F64_lt(k, float64(0)) != 0 {
		goto N
	}
	a6 = 2147483647
O:
	if base.F64_ne(k, k) != 0 {
		goto P
	}
	a7 = a6
Q:
	g = a7
	goto r
u:
	aT = b + 560
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+w)))
	aU = e << 1
	aV = aU + 6
	if uint32(aV) < 8193 {
		goto R
	}
	cr = Fn1760(m, aV, 67)
	a = m.M
	f = cr
v:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto w
	}
	aY = e & 3
	if uint32(e) < 4 {
		Z = 0
		goto S
	}
	aZ = 0
	W = f
	X = w
T:
	y = d + W
	z = 4
	A = d + X
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(cw)
	a0 = 6
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	*(*uint16)(unsafe.Add(a, uint32(y+a0))) = uint16(cx)
	a1 = 8
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(A+a0))))
	*(*uint16)(unsafe.Add(a, uint32(y+a1))) = uint16(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(A+7))))
	*(*uint16)(unsafe.Add(a, uint32(y+10))) = uint16(cz)
	Y = aZ + z
	if e&-4 != Y {
		aZ = Y
		W = W + a1
		X = X + z
		goto T
	}
	if aY == 0 {
		goto w
	}
	Z = Y
S:
	a2 = 4
	aa = Z + w + d + a2
	ab = f + Z<<1 + d + a2
	a3 = aY
U:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(cA)
	a4 = a3 + -1
	if a4 != 0 {
		aa = aa + 1
		ab = ab + 2
		a3 = a4
		goto U
	}
w:
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_convert_i32_u(f)
	ej = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bY = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ej))
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(br+-1) {
		goto V
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto x
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*float64)(unsafe.Add(a, uint32(l0))) = bY
	goto g
y:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bo+-1) {
		goto W
	}
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto z
	}
d:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dH
	goto g
H:
	if am != 0 {
		w = b8
		goto u
	}
	goto y
n:
	if an&4294967167 != 67 {
		goto X
	}
	ee = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = an
	aC = ee
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aC
	if am == 0 {
		goto y
	}
	aI = base.I32_trunc_sat_f64_u(aC)
	if base.I32_wrap_i64(aq) == 195 {
		w = aI
		goto u
	}
	aJ = q + aI
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK != -1 {
		aR = aK
		goto Z
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dw
	aL = b + 384
	L = float64(0)
	ci = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	eg = *(*float64)(unsafe.Add(a, uint32(aL)))
	s = aM + base.I32_trunc_sat_f64_u(eg)
	cj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(aM+(cj-t)+-4)))
	if u < ci {
		c = L
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if -1 < aN {
		S = aN
		goto A
	}
	dx = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	l = base.I32_wrap_i64(dx)
	if 83 <= l {
		goto aa
	}
	n = 1
h:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < Q {
		goto ab
	}
	if u < t {
		c = L
		goto f
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(n)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto B
	}
	R = base.I32_trunc_sat_f64_s(N)
ac:
	if R < 0 {
		c = L
		goto f
	}
	S = R
A:
	c = base.F64_convert_i32_u(S)
f:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto C
	}
	aQ = base.I32_trunc_sat_f64_s(c)
ad:
	aR = aQ
Z:
	bT = base.F64_convert_i32_s(aR)
	k = base.F64_add(base.F64_add(bT, bT), float64(4))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto t
	}
	g = base.I32_trunc_sat_f64_s(k)
	goto r
I:
	if j&4398046511104 != 0 {
		aG = b + 528
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
p:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I
	bj = 4662333922049261568
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	dc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dd
	Fn739(m, b+544, b+128, b+112)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	bk = 4662351514235305984
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	de = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	Fn739(m, b+448, b+96, b+80)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+456))
	eb = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ao = dg
	aA = eb
	goto J
q:
	ec = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ec) == 57328 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aA
	bm = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bn
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	Fn807(m, b+560, b+48, b+32, 132808088)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if P&-129 == 67 {
		goto b
	}
	if P < 6 {
		goto b
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aH = 0
	if base.B2i32(P != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ed) != aH) == aH {
		goto b
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	Fn816(m, b+528, b+16, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
K:
	if bl == 0 {
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	O = b + 64
	ap = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if ap != 1 {
		goto ae
	}
	bR = *(*float64)(unsafe.Add(a, uint32(O)))
	bS = float64(0)
	r = base.F64_gt(bR, bS) | base.F64_lt(bR, bS)
i:
	if r == 0 {
		goto b
	}
	goto q
ae:
	aB = *(*float64)(unsafe.Add(a, uint32(O)))
	if ap&-129 == 67 {
		cc = 0
		cd = *(*int32)(unsafe.Add(a, _consts[0]))
		ce = *(*int32)(unsafe.Add(a, uint32(cd+base.I32_trunc_sat_f64_u(aB))))
		r = base.B2i32(ce != cc)
		goto i
	}
	if ap == 4 {
		r = base.F64_ne(aB, float64(0))
		goto i
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0)
	goto i
a:
	return
X:
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dp&4294967167 != 67 {
		goto af
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dr
ag:
	du = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aq = du
	aC = ef
	goto Y
af:
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dt
	Fn694(m, b+560, b+400)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto ag
aa:
	if !(85 <= uint32(l)) {
		n = 2
		goto h
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto h
	}
	if l == 90 {
		goto ah
	}
	aO = 8
ai:
	if l == 89 {
		goto aj
	}
	aP = aO
ak:
	n = aP
	goto h
ah:
	aO = 4
	goto ai
aj:
	aP = 2
	goto ak
B:
	ck = Fn1747(m, N)
	a = m.M
	R = ck
	goto ac
ab:
	if Q*n+t <= u {
		S = Q
		goto A
	}
	c = L
	goto f
C:
	cl = Fn1747(m, c)
	a = m.M
	aQ = cl
	goto ad
z:
	eh = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eh) == 57328 {
		goto d
	}
	bp = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	Fn807(m, b+560, b+192, b+176, 132808088)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if U&-129 == 67 {
		goto d
	}
	if U < 6 {
		goto d
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aS = 0
	if base.B2i32(U != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ei) != aS) == aS {
		goto d
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dF
	Fn816(m, b+528, b+160, b+144)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto d
W:
	if bo == 0 {
		goto d
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dz
	T = b + 208
	ar = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if ar != 1 {
		goto al
	}
	bW = *(*float64)(unsafe.Add(a, uint32(T)))
	bX = float64(0)
	v = base.F64_gt(bW, bX) | base.F64_lt(bW, bX)
j:
	if v == 0 {
		goto d
	}
	goto z
al:
	aD = *(*float64)(unsafe.Add(a, uint32(T)))
	if ar&-129 == 67 {
		cm = 0
		cn = *(*int32)(unsafe.Add(a, _consts[0]))
		co = *(*int32)(unsafe.Add(a, uint32(cn+base.I32_trunc_sat_f64_u(aD))))
		v = base.B2i32(co != cm)
		goto j
	}
	if ar == 4 {
		v = base.F64_ne(aD, float64(0))
		goto j
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto j
R:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU+13)>>3))+uint32(_consts[64]))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[2]))))
	V = aW * 12
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cs = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if !(uint32(cs) <= uint32(x)) {
		*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = x + aX
		ct = *(*int32)(unsafe.Add(a, _consts[5]))
		cu = 67
		*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(x)>>4)))) = uint8(cu)
		f = x
		goto v
	}
	cv = Fn1760(m, aX, 67)
	a = m.M
	f = cv
	goto v
x:
	ek = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ek) == 57328 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 36
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bY
	bs = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bt
	Fn807(m, b+560, b+272, b+256, 132808088)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ad&-129 == 67 {
		goto c
	}
	if ad < 6 {
		goto c
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+560))
	a5 = 0
	if base.B2i32(ad != 7)|base.B2i32(base.I32_trunc_sat_f64_u(el) != a5) == a5 {
		goto c
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dP
	Fn816(m, b+528, b+240, b+224)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
V:
	if br == 0 {
		goto c
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dJ
	ac = b + 288
	as = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if as != 1 {
		goto am
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(ac)))
	b2 = float64(0)
	B = base.F64_gt(b1, b2) | base.F64_lt(b1, b2)
k:
	if B == 0 {
		goto c
	}
	goto x
am:
	aE = *(*float64)(unsafe.Add(a, uint32(ac)))
	if as&-129 == 67 {
		cB = 0
		cC = *(*int32)(unsafe.Add(a, _consts[0]))
		cD = *(*int32)(unsafe.Add(a, uint32(cC+base.I32_trunc_sat_f64_u(aE))))
		B = base.B2i32(cD != cB)
		goto k
	}
	if as == 4 {
		B = base.F64_ne(aE, float64(0))
		goto k
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto k
N:
	a6 = -2147483648
	goto O
P:
	a7 = 0
	goto Q
l:
	if g == 0 {
		goto an
	}
	base.MemoryCopy(m, q+F, aJ, g)
an:
	b3 = base.F64_convert_i32_u(F)
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bM+-1) {
		goto ao
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto D
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*float64)(unsafe.Add(a, uint32(l0))) = b3
	goto g
L:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[64]))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[2]))))
	ag = bb * 12
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	cR = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	if uint32(cR) <= uint32(D) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3]))) = D + bc
	cS = *(*int32)(unsafe.Add(a, _consts[5]))
	cT = 67
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(D)>>4)))) = uint8(cT)
	F = D
	goto l
aq:
	F = ba
	goto l
ar:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = cO
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	dU = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(dU) >> 20)
	cP = *(*int32)(unsafe.Add(a, _consts[67]))
	cQ = Fn1732(m, cP, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = h + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = C + a9
	cM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cM+int32(uint32(C)>>4)))) = uint8(a8)
	ba = C
	goto E
M:
	cI = 0
	dQ = *(*int64)(unsafe.Add(a, _consts[68]))
	dR = *(*int64)(unsafe.Add(a, _consts[69]))
	bu = dQ + dR
	at = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	dS = *(*int64)(unsafe.Add(a, _consts[71]))
	if dS < 51 {
		av = at
		goto at
	}
	dT = *(*int64)(unsafe.Add(a, _consts[72]))
	bv = dT << 1
	bw = 134217728
	if bv < bw {
		goto au
	}
	au = bw
av:
	if at < au {
		goto aw
	}
	bx = at
ax:
	av = bx
at:
	by = 134217728
	bz = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(bz) < uint64(by) {
		goto ay
	}
	J = 0
az:
	bA = 1048576
	if uint64(bA) < uint64(J) {
		goto aA
	}
	bB = bA
aB:
	if uint64(J) < uint64(av) {
		goto aC
	}
	bC = av
aD:
	if bu < bC {
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn1781(m, bu)
	a = m.M
aE:
	if uint32(o) < 8193 {
		goto aF
	}
	cJ = Fn1782(m, o, a8)
	a = m.M
	ba = cJ
	goto E
au:
	au = bv
	goto av
aw:
	bx = au
	goto ax
ay:
	J = int64(uint64(by-bz) >> 2)
	goto az
aA:
	bB = J
	goto aB
aC:
	bC = bB
	goto aD
aF:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[64]))))
	cK = Fn1780(m, ae)
	a = m.M
	if cK == 0 {
		goto ar
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[2]))))
	af = ae * 12
	C = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	cL = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(cL) <= uint32(C) {
		o = a9
		goto s
	}
	goto as
ap:
	bd = 67
	cU = m.G0
	i = cU - 32
	m.G0 = i
	p = bc
F:
	cV = *(*int32)(unsafe.Add(a, _consts[35]))
	if cV != 0 {
		goto aG
	}
	Fn1762(m)
	a = m.M
	goto F
aH:
	F = bf
	goto l
aI:
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = c2
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	dZ = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(dZ) >> 20)
	c3 = *(*int32)(unsafe.Add(a, _consts[67]))
	c4 = Fn1732(m, c3, 33561946, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = i + 32
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3]))) = E + be
	c0 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(c0+int32(uint32(E)>>4)))) = uint8(bd)
	bf = E
	goto G
aG:
	cW = 0
	dV = *(*int64)(unsafe.Add(a, _consts[68]))
	dW = *(*int64)(unsafe.Add(a, _consts[69]))
	bD = dV + dW
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	dX = *(*int64)(unsafe.Add(a, _consts[71]))
	if dX < 51 {
		ay = aw
		goto aK
	}
	dY = *(*int64)(unsafe.Add(a, _consts[72]))
	bE = dY << 1
	bF = 134217728
	if bE < bF {
		goto aL
	}
	ax = bF
aM:
	if aw < ax {
		goto aN
	}
	bG = aw
aO:
	ay = bG
aK:
	bH = 134217728
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(bI) < uint64(bH) {
		goto aP
	}
	K = 0
aQ:
	bJ = 1048576
	if uint64(bJ) < uint64(K) {
		goto aR
	}
	bK = bJ
aS:
	if uint64(K) < uint64(ay) {
		goto aT
	}
	bL = ay
aU:
	if bD < bL {
		goto aV
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn1781(m, bD)
	a = m.M
aV:
	if uint32(p) < 8193 {
		goto aW
	}
	cX = Fn1782(m, p, bd)
	a = m.M
	bf = cX
	goto G
aL:
	ax = bE
	goto aM
aN:
	bG = ax
	goto aO
aP:
	K = int64(uint64(bH-bI) >> 2)
	goto aQ
aR:
	bK = K
	goto aS
aT:
	bL = bK
	goto aU
aW:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[64]))))
	cY = Fn1780(m, ah)
	a = m.M
	if cY == 0 {
		goto aI
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[2]))))
	ai = ah * 12
	E = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	if uint32(cZ) <= uint32(E) {
		p = be
		goto F
	}
	goto aJ
D:
	em = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(em) == 57328 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 36
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b3
	bN = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bN
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bO
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bO
	Fn807(m, b+560, b+352, b+336, 132808088)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ak&-129 == 67 {
		goto e
	}
	if ak < 6 {
		goto e
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bg = 0
	if base.B2i32(ak != 7)|base.B2i32(base.I32_trunc_sat_f64_u(en) != bg) == bg {
		goto e
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d7
	Fn816(m, b+528, b+320, b+304)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto e
ao:
	if bM == 0 {
		goto e
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d1
	aj = b + 368
	az = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if az != 1 {
		goto aX
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(aj)))
	b7 = float64(0)
	G = base.F64_gt(b6, b7) | base.F64_lt(b6, b7)
m:
	if G == 0 {
		goto e
	}
	goto D
aX:
	aF = *(*float64)(unsafe.Add(a, uint32(aj)))
	if az&-129 == 67 {
		c5 = 0
		c6 = *(*int32)(unsafe.Add(a, _consts[0]))
		c7 = *(*int32)(unsafe.Add(a, uint32(c6+base.I32_trunc_sat_f64_u(aF))))
		G = base.B2i32(c7 != c5)
		goto m
	}
	if az == 4 {
		G = base.F64_ne(aF, float64(0))
		goto m
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aF) != 0)
	goto m
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, F, x, e, ap, aq, ar, as, at, G, au, av, aw, H, I, ax int64
	var ay, J, az, aA, K, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, L, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, i, N, aY int64
	var aZ, a0, O, a1, a2, a3, q, a4, P, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, Q, bk, bl, R, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, S int64
	var bv, b, bw, y, bx, T, by, bz, bA, U, V, bB, W, r, bC, s int32
	var t, X, n, Y, Z, o, z, bD, A, B, bE, aa, ab, bF, bG, bH int32
	var ac, bI, bJ, bK, bL, bM, bN, ad, bO, C, j, f, bP, bQ, bR, ae int32
	var k, bS, bT, bU, af, bV, bW, bX, bY, bZ, b0, b1, ag, D int32
	var b2, ah, u, b3, v, g, ai, b4, l, E, aj, ak, w, al, am, d float64
	var p, b5, an, b6, h, b7, b8, ao float64
	c = 0
	bv = m.G0
	b = bv - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw != 0 {
		goto q
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l3))) = F
q:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto i
	}
	if x != 7 {
		goto r
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b2) == 0 {
		goto i
	}
r:
	y = base.I32_wrap_i64(x)
	if uint32(y+-1) < 2 {
		goto j
	}
	if y == 195 {
		goto j
	}
	if y != 67 {
		goto s
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	Fn896(m, b+736, b+528, b+512, b+496)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
t:
	at = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = at
	G = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	ah = *(*float64)(unsafe.Add(a, uint32(b)+720))
	T = base.I32_wrap_i64(G)
	if T != 72 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*int32)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(ah))))
	d = base.F64_convert_i32_u(bz)
b:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bH != 6 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if ac == 72 {
		goto w
	}
	if base.F64_gt(d, float64(0)) == 0 {
		goto d
	}
	p = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = p
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	aB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	aD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	Fn791(m, b+768, b+416, b+400)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_eq(b5, float64(0)) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = p
	if base.B2i32(ac|128 == 195) == 0 {
		goto z
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	Fn584(m, b+624, b+384, b+368)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
A:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = p
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	aV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	Fn1696(m, b+672, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
y:
	an = base.F64_add(p, float64(1))
	if base.F64_lt(an, d) != 0 {
		p = an
		goto x
	}
d:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 784
	return
w:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ad = base.I32_trunc_sat_f64_u(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(ad)
	if base.F64_gt(d, float64(0)) == 0 {
		goto d
	}
	bO = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	j = C + ad
	f = bO
	h = float64(0)
B:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bP) <= uint32(f) {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bQ) <= uint32(f) {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int64)(unsafe.Add(a, uint32(C+bR+f<<3)))
	if aX == 0 {
		goto e
	}
	if -1 < f {
		k = f
		goto C
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto D
	}
	ae = 0
E:
	k = ae
C:
	if 2147483646 < uint32(k) {
		goto k
	}
	if base.F64_ne(h, base.F64_convert_i32_u(k)) != 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bS) <= uint32(k) {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bT) <= uint32(k) {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i = *(*int64)(unsafe.Add(a, uint32(C+bU+k<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
g:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bl
G:
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = h
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bu
	Fn1696(m, b+688, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
l:
	ag = f + 1
	if ag < f {
		goto H
	}
	D = ag
I:
	ao = base.F64_convert_i32_s(D)
	if base.F64_gt(d, ao) != 0 {
		f = D
		h = ao
		goto B
	}
	goto d
v:
	Fn1758(m, 42, 36696)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1758(m, 42, 5200)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = as
	goto t
a:
	return
u:
	if 11 < uint32(T+-80) {
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, uint32(bA+base.I32_trunc_sat_f64_u(ah))))
	if U != -1 {
		ab = U
		goto K
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	V = b + 432
	u = float64(0)
	bB = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*float64)(unsafe.Add(a, uint32(V)))
	r = W + base.I32_trunc_sat_f64_u(b3)
	bC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(W+(bC-s)+-4)))
	if t < bB {
		g = u
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < X {
		B = X
		goto m
	}
	aw = *(*int64)(unsafe.Add(a, uint32(V)+8))
	n = base.I32_wrap_i64(aw)
	if 83 <= n {
		goto L
	}
	o = 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < z {
		goto M
	}
	if t < s {
		g = u
		goto c
	}
	v = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(o)))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto n
	}
	A = base.I32_trunc_sat_f64_s(v)
N:
	if A < 0 {
		g = u
		goto c
	}
	B = A
m:
	g = base.F64_convert_i32_u(B)
c:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aa = base.I32_trunc_sat_f64_s(g)
O:
	ab = aa
K:
	d = base.F64_convert_i32_s(ab)
	goto b
J:
	H = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	ax = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	Fn789(m, b+768, b+480, b+464)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+768))
	J = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ai
	if base.I32_wrap_i64(J) == 1 {
		l = ai
		goto P
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	Fn477(m, b+768, b+448)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	l = b4
P:
	E = float64(0)
	if base.F64_gt(l, E)|base.F64_lt(l, E) != 1 {
		d = E
		goto b
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		w = l
		goto Q
	}
	aj = float64(0)
	ak = base.F64_trunc(l)
	if base.F64_eq(ak, aj) != 0 {
		d = aj
		goto b
	}
	w = ak
Q:
	al = float64(0)
	if base.F64_le(w, al) != 0 {
		d = al
		goto b
	}
	am = float64(9.007199254740991e+15)
	if base.F64_gt(w, am) != 0 {
		d = am
		goto b
	}
	d = w
	goto b
L:
	if !(85 <= uint32(n)) {
		o = 2
		goto h
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto h
	}
	if n == 90 {
		goto R
	}
	Y = 8
S:
	if n == 89 {
		goto T
	}
	Z = Y
U:
	o = Z
	goto h
R:
	Y = 4
	goto S
T:
	Z = 2
	goto U
n:
	bD = Fn1747(m, v)
	a = m.M
	A = bD
	goto N
M:
	if z*o+s <= t {
		B = z
		goto m
	}
	g = u
	goto c
o:
	bE = Fn1747(m, g)
	a = m.M
	aa = bE
	goto O
z:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	Fn789(m, b+768, b+352, b+336)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aN
	goto A
f:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = h
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	Fn791(m, b+768, b+128, b+112)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_eq(b7, float64(0)) != 0 {
		goto l
	}
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a4
	if q == 0 {
		goto p
	}
	if q != 7 {
		goto V
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		goto p
	}
V:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = h
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	Fn789(m, b+768, b+96, b+80)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = h
	if base.I32_wrap_i64(q) != 6 {
		goto W
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn1696(m, b+624, b+64, b+48, b+32, b+16, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto l
D:
	ae = -1
	goto E
k:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = h
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	aY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	Fn789(m, b+656, b+240, b+224)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto G
F:
	if i&4398046511104 != 0 {
		af = b + 768
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
W:
	Fn1758(m, 42, 36728)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1758(m, 42, 36800)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	D = 2147483647
	goto I
}
func Fn586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, Q, E, g, aM, aN, aO, aP, aQ, R, aR, aS, aT, S, T, aU int64
	var aV, U, aW, aX, aY, aZ, V, W, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, X, bd, be, bf, bg, F, bh, i, bi, bj, bk int64
	var bl, Y, bm, bn, bo, Z, bp, bq, br, aa, bs, bt, bu, bv, ab, bw int64
	var bx, ac, by, bz, bA, bB int64
	var bC, b, bD, G, bE, ad, bF, bG, bH, ae, af, bI, ag, v, bJ, w int32
	var x, ah, r, ai, aj, s, H, bK, I, J, bL, ak, al, bM, bN, bO int32
	var bP, am, an, bQ, bR, bS, ao, bT, bU, ap, K, l, aq, t, bV, ar int32
	var as, y, bW, bX, bY, at, n, bZ, b0, b1, au, b2, b3, b4, av, b5 int32
	var aw, b6 int32
	var b7, ax, z, b8, A, h, ay, b9, o, L, az, aA, B, aB, aC, d float64
	var u, ca, cb, p, N, aD, aE, O, C, D, aF, q, aG, j, cc, aH float64
	var aI, cd, P, c, ce, aJ, aK, aL, f, k float64
	_ = bV
	e = 0
	bC = m.G0
	b = bC - 560
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD != 0 {
		goto v
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
v:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto l
	}
	if E != 7 {
		goto w
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		goto l
	}
w:
	G = base.I32_wrap_i64(E)
	if uint32(G+-1) < 2 {
		goto m
	}
	if G == 195 {
		goto m
	}
	if G != 67 {
		goto x
	}
m:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	Fn896(m, b+512, b+400, b+384, b+368)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
y:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	R = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	ax = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ad = base.I32_wrap_i64(R)
	if ad != 72 {
		goto z
	}
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+base.I32_trunc_sat_f64_u(ax))))
	d = base.F64_convert_i32_u(bG)
d:
	u = float64(-1)
	if base.F64_eq(d, float64(0)) != 0 {
		k = u
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bO != 1 {
		goto A
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = ca
B:
	N = float64(0)
	if base.F64_gt(p, N)|base.F64_lt(p, N) != 1 {
		C = N
		goto n
	}
	if base.F64_eq(base.F64_abs(p), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		O = p
		goto C
	}
	aD = float64(0)
	aE = base.F64_trunc(p)
	if base.F64_eq(aE, aD) != 0 {
		C = aD
		goto n
	}
	O = aE
C:
	if base.F64_eq(O, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		k = u
		goto e
	}
	C = O
n:
	if base.F64_eq(C, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto D
	}
	D = C
E:
	if base.F64_lt(D, float64(0)) == 0 {
		q = D
		goto o
	}
	aF = base.F64_add(d, D)
	if base.F64_lt(aF, float64(0)) == 0 {
		q = aF
		goto o
	}
	q = float64(0)
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if am == 72 {
		goto F
	}
	if base.F64_lt(q, d) == 0 {
		k = u
		goto e
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	an = base.I32_wrap_i64(V)
	j = q
G:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = j
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	Fn791(m, b+544, b+272, b+256)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(cc, float64(0)) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = j
	if base.B2i32(am|128 == 195) == 0 {
		goto H
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	Fn584(m, b+432, b+240, b+224)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
I:
	aH = *(*float64)(unsafe.Add(a, uint32(b)+432))
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if X != 1 {
		goto J
	}
	if V != 1 {
		goto f
	}
	if base.F64_ne(aH, aG) != 0 {
		goto f
	}
	f = j
c:
	k = f
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 560
	return
F:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	cd = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ap = base.I32_trunc_sat_f64_u(cd)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ap)
	if base.F64_lt(q, d) == 0 {
		k = u
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	l = K + ap
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = base.I32_trunc_sat_f64_u(P)
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = base.I32_wrap_i64(F)
	bV = base.B2i32(t&-129 == 67)
	c = q
K:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto p
	}
	y = base.I32_trunc_sat_f64_s(c)
L:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bW) <= uint32(y) {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(bX) <= uint32(y) {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bh = *(*int64)(unsafe.Add(a, uint32(K+bY+y<<3)))
	if bh == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto q
	}
	n = base.I32_trunc_sat_f64_u(c)
M:
	if 2147483646 < uint32(n) {
		goto r
	}
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bZ) <= uint32(n) {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(b0) <= uint32(n) {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = *(*int64)(unsafe.Add(a, uint32(K+b1+n<<3)))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
j:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bx
O:
	aK = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if ac != 1 {
		goto P
	}
	if F != 1 {
		goto a
	}
	if base.F64_ne(aK, P) != 0 {
		goto a
	}
	f = c
	goto c
l:
	Fn1758(m, 42, 5200)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	goto y
b:
	return
z:
	if 11 < uint32(ad+-80) {
		goto Q
	}
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(bH+base.I32_trunc_sat_f64_u(ax))))
	if ae != -1 {
		al = ae
		goto R
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	af = b + 304
	z = float64(0)
	bI = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = *(*float64)(unsafe.Add(a, uint32(af)))
	v = ag + base.I32_trunc_sat_f64_u(b8)
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(ag+(bJ-w)+-4)))
	if x < bI {
		h = z
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < ah {
		J = ah
		goto s
	}
	aT = *(*int64)(unsafe.Add(a, uint32(af)+8))
	r = base.I32_wrap_i64(aT)
	if 83 <= r {
		goto S
	}
	s = 1
k:
	H = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < H {
		goto T
	}
	if x < w {
		h = z
		goto g
	}
	A = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(s)))
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto t
	}
	I = base.I32_trunc_sat_f64_s(A)
U:
	if I < 0 {
		h = z
		goto g
	}
	J = I
s:
	h = base.F64_convert_i32_u(J)
g:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto u
	}
	ak = base.I32_trunc_sat_f64_s(h)
V:
	al = ak
R:
	d = base.F64_convert_i32_s(al)
	goto d
Q:
	S = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	Fn789(m, b+544, b+352, b+336)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+544))
	U = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ay
	if base.I32_wrap_i64(U) == 1 {
		o = ay
		goto W
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	Fn477(m, b+544, b+320)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	o = b9
W:
	L = float64(0)
	if base.F64_gt(o, L)|base.F64_lt(o, L) != 1 {
		d = L
		goto d
	}
	if base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		B = o
		goto X
	}
	az = float64(0)
	aA = base.F64_trunc(o)
	if base.F64_eq(aA, az) != 0 {
		d = az
		goto d
	}
	B = aA
X:
	aB = float64(0)
	if base.F64_le(B, aB) != 0 {
		d = aB
		goto d
	}
	aC = float64(9.007199254740991e+15)
	if base.F64_gt(B, aC) != 0 {
		d = aC
		goto d
	}
	d = B
	goto d
S:
	if !(85 <= uint32(r)) {
		s = 2
		goto k
	}
	if !(87 <= uint32(r)) {
		s = 4
		goto k
	}
	if r == 90 {
		goto Y
	}
	ai = 8
Z:
	if r == 89 {
		goto aa
	}
	aj = ai
ab:
	s = aj
	goto k
Y:
	ai = 4
	goto Z
aa:
	aj = 2
	goto ab
t:
	bK = Fn1747(m, A)
	a = m.M
	I = bK
	goto U
T:
	if H*s+w <= x {
		J = H
		goto s
	}
	h = z
	goto g
u:
	bL = Fn1747(m, h)
	a = m.M
	ak = bL
	goto V
A:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	Fn477(m, b+544, b+288)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+544))
	p = cb
	goto B
D:
	D = float64(0)
	goto E
f:
	aI = base.F64_add(j, float64(1))
	if base.F64_lt(aI, d) != 0 {
		j = aI
		goto G
	}
	k = u
	goto e
H:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	Fn789(m, b+544, b+208, b+192)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	goto I
J:
	ao = base.I32_wrap_i64(X)
	if ao&-129 != 67 {
		goto ac
	}
	if an&-129 == 67 {
		goto ad
	}
ac:
	if ao != an {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aH) != base.I32_trunc_sat_f64_u(aG) {
		goto f
	}
	f = j
	goto c
ad:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	bT = Fn1850(m, b+176, b+160)
	a = m.M
	if bT != 0 {
		f = j
		goto c
	}
	goto f
ae:
	k = float64(-1)
	goto e
p:
	if base.F64_lt(c, float64(0)) != 0 {
		goto af
	}
	ar = 2147483647
ag:
	if base.F64_ne(c, c) != 0 {
		goto ah
	}
	as = ar
ai:
	y = as
	goto L
af:
	ar = -2147483648
	goto ag
ah:
	as = 0
	goto ai
a:
	aL = base.F64_add(c, float64(1))
	if base.F64_lt(aL, d) != 0 {
		c = aL
		goto K
	}
	goto ae
i:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ab
	goto j
h:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = c
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	bm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	bo = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	Fn791(m, b+544, b+80, b+64)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(ce, float64(0)) != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	bp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	br = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	Fn789(m, b+416, b+48, b+32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if aa != 1 {
		goto aj
	}
	if F != 1 {
		goto a
	}
	if base.F64_ne(aJ, P) != 0 {
		goto a
	}
	f = c
	goto c
q:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ak
	}
	at = 0
al:
	n = at
	goto M
ak:
	at = -1
	goto al
r:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	Fn789(m, b+448, b+144, b+128)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	goto O
N:
	if i&4398046511104 != 0 {
		au = b + 544
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
aj:
	av = base.I32_wrap_i64(aa)
	if av&-129 != 67 {
		goto am
	}
	if t&-129 == 67 {
		goto an
	}
am:
	if av != t {
		goto a
	}
	if base.I32_trunc_sat_f64_u(aJ) != aq {
		goto a
	}
	f = c
	goto c
an:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	b5 = Fn1850(m, b+16, b)
	a = m.M
	if b5 != 0 {
		f = c
		goto c
	}
	goto a
P:
	aw = base.I32_wrap_i64(ac)
	if aw&-129 != 67 {
		goto ao
	}
	if t&-129 == 67 {
		goto ap
	}
ao:
	if aw != t {
		goto a
	}
	if base.I32_trunc_sat_f64_u(aK) != aq {
		goto a
	}
	f = c
	goto c
ap:
	by = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	b6 = Fn1850(m, b+112, b+96)
	a = m.M
	if b6 != 0 {
		f = c
		goto c
	}
	goto a
	goto a
}
func Fn592(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, aO, aP, aQ, aR, aS, P, i, Q, aT, aU, aV, aW, aX, aY, B int64
	var f, aZ, a0, a1, a2, a3, R, a4, a5, a6, S, T, a7, a8, U, a9 int64
	var ba, V, W, bb, bc, X, Y, bd, be, Z, aa, bf, bg, bh, bi, bj int64
	var ab, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ac, bx int64
	var by, bz, ad, bA, bB, bC, bD, bE int64
	var bF, b, bG, s, d, g, o, bH, bI, ae, af, ag, bJ, j, bK, bL int32
	var ah, ai, C, t, bM, bN, bO, aj, ak, k, al, am, an, ao, bP, ap int32
	var aq, bQ, ar, as, bR, bS, bT, at, bU, bV, D, bW, bX, bY, E, bZ int32
	var b0, au, b1, b2, b3, u, F, G, H, av, aw, b4, b5, I, J, b6 int32
	var ax, b7, b8, b9, ay, az, ca, aA, v, cb, w, x, aB, p, aC, aD int32
	var q, K, cc, L, N, cd, aE, aF, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co int32
	var cp, cq, l, cr, aG, y, cs, z, h, aH, ct, n, O, aI, aJ, A float64
	var aK, aL, e, r, cu, aM, aN float64
	c = 0
	bF = m.G0
	b = bF - 608
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bG != 72 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(cp)
	g = s + d
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o < 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(d)
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bH < o {
		goto d
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	Fn802(m, b+592, b+400)
	a = m.M
	cq = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(cq, float64(0)) != 0 {
		goto s
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	Fn823(m, b+592, b+384)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ag = base.I32_trunc_sat_f64_s(l)
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	j = 0
u:
	if uint32(j) < uint32(bJ) {
		goto v
	}
	t = 0
g:
	if t&ag == 0 {
		goto d
	}
s:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if bM == 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bN != 0 {
		goto x
	}
w:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = P
e:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aU
	ak = Fn1833(m, d, o)
	a = m.M
	k = o + -1
	al = k << 3
	if al == 0 {
		goto y
	}
	am = 2147483647
	if uint32(ak) < uint32(am) {
		goto z
	}
	an = am
A:
	ao = s + an
	base.MemoryCopy(m, ao, ao+8, al)
y:
	if d == 0 {
		goto b
	}
	bP = 0
	ap = *(*int32)(unsafe.Add(a, _consts[35]))
	if ap == bP {
		goto b
	}
	aq = int32(uint32(d) >> 4)
	if uint32(d) < uint32(ap) {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[36]))
	ar = int32(uint32(d) >> 5)
	as = bQ + ar&134217472 + ar&224
	aV = *(*int64)(unsafe.Add(a, uint32(as)))
	aW = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if aV&(int64(1)<<(uint(base.I64_extend_i32_u(aq))%64))&(aW^-1) == 0 {
		goto C
	}
B:
	bR = *(*int32)(unsafe.Add(a, _consts[37]))
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(d)>>9)))) = uint8(bS)
C:
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bT+aq))))
	if at == 72 {
		goto b
	}
	if at == 246 {
		goto b
	}
	bU = 72
	bV = *(*int32)(unsafe.Add(a, _consts[59]))
	D = int32(uint32(d) >> 13)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+D))))
	switch bW + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
b:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	F = u + d
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(G) <= uint32(k) {
		I = u
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(H) <= uint32(k) {
		I = u
		goto j
	}
	if uint32(G) < uint32(H) {
		goto F
	}
	av = H
G:
	aw = (av - k) << 3
	if aw == 0 {
		goto H
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	base.MemoryFill(m, u+b4+k<<3, int32(0), aw)
H:
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	I = b5
j:
	*(*int32)(unsafe.Add(a, uint32(I+d))) = k
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
k:
	m.G0 = b + 608
	return
l:
	Fn1758(m, 42, 5200)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto l
	}
	if B != 7 {
		goto I
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cr) == 0 {
		goto l
	}
I:
	J = base.I32_wrap_i64(B)
	if uint32(J+-1) < 2 {
		goto m
	}
	if J == 195 {
		goto m
	}
	if J != 67 {
		goto J
	}
m:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	Fn896(m, b+560, b+368, b+352, b+336)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
K:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	R = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	aG = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ax = base.I32_wrap_i64(R)
	if ax != 72 {
		goto L
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+base.I32_trunc_sat_f64_u(aG))))
	e = base.F64_convert_i32_u(b8)
c:
	if base.F64_ne(e, float64(0)) != 0 {
		goto M
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn991(m, b+592, b+16, b)
	a = m.M
	cg = m.ExcPending
	if cg == 0 {
		X = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
		goto k
	}
a:
	return
i:
	if base.F64_lt(l, float64(0)) != 0 {
		goto N
	}
	ae = 2147483647
O:
	if base.F64_ne(l, l) != 0 {
		goto P
	}
	af = ae
Q:
	ag = af
	goto t
N:
	ae = -2147483648
	goto O
P:
	af = 0
	goto Q
R:
	t = ah
	goto g
v:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(uint32(j) < uint32(bK)) {
		t = 0
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int64)(unsafe.Add(a, uint32(s+bL+j<<3)))
	if base.B2i32(aS == 0) != 0 {
		t = 0
		goto g
	}
	ah = 1
	ai = j + ah
	if ai < j {
		goto S
	}
	C = ai
T:
	if C < o {
		j = C
		goto u
	}
	goto R
S:
	C = 2147483647
	goto T
x:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int64)(unsafe.Add(a, uint32(s+bO)))
	if i == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = Q
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		aj = b + 592
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
z:
	an = ak
	goto A
n:
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(d)>>4)))) = uint8(bU)
	goto b
E:
	if d&8191 != 0 {
		goto b
	}
	goto n
D:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[63]))
	E = bY + D*12
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bZ&8 == bX {
		au = D
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	au = b0
U:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	b2 = base.I32_rem_u_s(d-au<<13, b1)
	if b2 == 0 {
		goto n
	}
	goto b
F:
	av = G
	goto G
J:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	goto K
L:
	if 11 < uint32(ax+-80) {
		goto V
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(b9+base.I32_trunc_sat_f64_u(aG))))
	if ay != -1 {
		aF = ay
		goto W
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	az = b + 272
	y = float64(0)
	ca = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = *(*float64)(unsafe.Add(a, uint32(az)))
	v = aA + base.I32_trunc_sat_f64_u(cs)
	cb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(aA+(cb-w)+-4)))
	if x < ca {
		h = y
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < aB {
		N = aB
		goto o
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	p = base.I32_wrap_i64(a6)
	if 83 <= p {
		goto X
	}
	q = 1
h:
	K = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < K {
		goto Y
	}
	if x < w {
		h = y
		goto f
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(q)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto p
	}
	L = base.I32_trunc_sat_f64_s(z)
Z:
	if L < 0 {
		h = y
		goto f
	}
	N = L
o:
	h = base.F64_convert_i32_u(N)
f:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aE = base.I32_trunc_sat_f64_s(h)
aa:
	aF = aE
W:
	e = base.F64_convert_i32_s(aF)
	goto c
V:
	S = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	Fn789(m, b+592, b+320, b+304)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+592))
	U = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aH
	if base.I32_wrap_i64(U) == 1 {
		n = aH
		goto ab
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	Fn477(m, b+592, b+288)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+592))
	n = ct
ab:
	O = float64(0)
	if base.F64_gt(n, O)|base.F64_lt(n, O) != 1 {
		e = O
		goto c
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		A = n
		goto ac
	}
	aI = float64(0)
	aJ = base.F64_trunc(n)
	if base.F64_eq(aJ, aI) != 0 {
		e = aI
		goto c
	}
	A = aJ
ac:
	aK = float64(0)
	if base.F64_le(A, aK) != 0 {
		e = aK
		goto c
	}
	aL = float64(9.007199254740991e+15)
	if base.F64_gt(A, aL) != 0 {
		e = aL
		goto c
	}
	e = A
	goto c
X:
	if !(85 <= uint32(p)) {
		q = 2
		goto h
	}
	if !(87 <= uint32(p)) {
		q = 4
		goto h
	}
	if p == 90 {
		goto ad
	}
	aC = 8
ae:
	if p == 89 {
		goto af
	}
	aD = aC
ag:
	q = aD
	goto h
ad:
	aC = 4
	goto ae
af:
	aD = 2
	goto ag
p:
	cc = Fn1747(m, z)
	a = m.M
	L = cc
	goto Z
Y:
	if K*q+w <= x {
		N = K
		goto o
	}
	h = y
	goto f
q:
	cd = Fn1747(m, h)
	a = m.M
	aE = cd
	goto aa
M:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	Fn792(m, b+512, b+256, b+240)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if base.F64_gt(e, float64(1)) == 0 {
		goto ah
	}
	r = float64(1)
ai:
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	bf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = r
	bh = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	Fn791(m, b+592, b+224, b+208)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_add(r, float64(-1))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	cu = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(cu, float64(0)) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = r
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ab
	bk = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	bm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	Fn792(m, b+448, b+160, b+144)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	Fn805(m, b+592, b+128, b+112, b+96)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
r:
	aM = base.F64_add(r, float64(1))
	if base.F64_lt(aM, e) != 0 {
		r = aM
		goto ai
	}
ah:
	aN = base.F64_add(e, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aN
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	bz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	Fn510(m, b+592, b+80, b+64)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aN
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	bA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	Fn991(m, b+592, b+48, b+32)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	goto k
aj:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	Fn510(m, b+592, b+192, b+176)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, O, A, e, aH, aI, aJ, aK, aL, P, aM, aN, aO, Q, R, aP int64
	var aQ, S, aR, aS, T, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, U, a6, a7, a8, a9, ba, bb, bc, bd, be, V, bf, bg, B int64
	var bh, h, W, bi, bj, bk, X, bl, bm, bn, Y, bo, bp, bq, Z, br int64
	var bs, bt, bu, aa, bv, bw, bx, by, bz, bA, bB, bC, bD, C, bE, q int64
	var bF int64
	var bG, b, bH, D, bI, ab, bJ, bK, bL, ac, ad, bM, ae, r, bN, s int32
	var t, af, n, ag, ah, o, E, bO, F, G, bP, ai, aj, bQ, bR, bS int32
	var ak, bT, bU, bV, bW, H, bX, bY, bZ, u, b0, b1, al, b2, I, j int32
	var f, b3, b4, b5, am, k, b6, b7, b8, an, b9, ca, cb, cc, cd, ce int32
	var cf, v, ao, J int32
	var cg, ap, w, ch, x, g, aq, ci, l, K, ar, as, y, at, au, d float64
	var av, p, cj, aw, ax, ay, az, L, aA, ck, aB, i, cl, aC, aD, aE float64
	var aF, N, aG, z float64
	c = 0
	bG = m.G0
	b = bG - 736
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH != 0 {
		goto u
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l3))) = O
u:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto n
	}
	if A != 7 {
		goto v
	}
	cg = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cg) == 0 {
		goto n
	}
v:
	D = base.I32_wrap_i64(A)
	if uint32(D+-1) < 2 {
		goto o
	}
	if D == 195 {
		goto o
	}
	if D != 67 {
		goto w
	}
o:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aI
	Fn896(m, b+688, b+480, b+464, b+448)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
x:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aL
	P = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	ap = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ab = base.I32_wrap_i64(P)
	if ab != 72 {
		goto y
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+base.I32_trunc_sat_f64_u(ap))))
	d = base.F64_convert_i32_u(bK)
b:
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bS != 6 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if ak == 72 {
		goto A
	}
	av = float64(0)
	if base.F64_gt(d, av) == 0 {
		z = av
		goto f
	}
	p = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = p
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	aT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	Fn791(m, b+720, b+368, b+352)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(cj, float64(0)) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = p
	if base.B2i32(ak|128 == 195) == 0 {
		goto C
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	Fn584(m, b+576, b+336, b+320)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
D:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = p
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	Fn1696(m, b+608, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(V+-1) {
		goto E
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		goto c
	}
g:
	z = float64(1)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 736
	return
p:
	z = float64(0)
	goto f
A:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 72
	ck = *(*float64)(unsafe.Add(a, uint32(b)+672))
	al = base.I32_trunc_sat_f64_u(ck)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(al)
	aB = float64(0)
	if base.F64_gt(d, aB) == 0 {
		z = aB
		goto f
	}
	b2 = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	j = I + al
	f = b2
	i = float64(0)
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(b3) <= uint32(f) {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(b4) <= uint32(f) {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int64)(unsafe.Add(a, uint32(I+b5+f<<3)))
	if bh == 0 {
		goto h
	}
	if -1 < f {
		k = f
		goto G
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto H
	}
	am = 0
I:
	k = am
G:
	if 2147483646 < uint32(k) {
		goto q
	}
	if base.F64_ne(i, base.F64_convert_i32_u(k)) != 0 {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(b6) <= uint32(k) {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(b7) <= uint32(k) {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = *(*int64)(unsafe.Add(a, uint32(I+b8+k<<3)))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
j:
	br = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bs
K:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bu
L:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = i
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	bC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	Fn1696(m, b+720, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bE
	if 1 < uint64(C+-1) {
		goto M
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto d
	}
	goto g
n:
	Fn1758(m, 42, 5200)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aK
	goto x
a:
	return
y:
	if 11 < uint32(ab+-80) {
		goto N
	}
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(bL+base.I32_trunc_sat_f64_u(ap))))
	if ac != -1 {
		aj = ac
		goto O
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	ad = b + 384
	w = float64(0)
	bM = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = *(*float64)(unsafe.Add(a, uint32(ad)))
	r = ae + base.I32_trunc_sat_f64_u(ch)
	bN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(ae+(bN-s)+-4)))
	if t < bM {
		g = w
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < af {
		G = af
		goto r
	}
	aO = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	n = base.I32_wrap_i64(aO)
	if 83 <= n {
		goto P
	}
	o = 1
k:
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < E {
		goto Q
	}
	if t < s {
		g = w
		goto e
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(o)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto s
	}
	F = base.I32_trunc_sat_f64_s(x)
R:
	if F < 0 {
		g = w
		goto e
	}
	G = F
r:
	g = base.F64_convert_i32_u(G)
e:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto t
	}
	ai = base.I32_trunc_sat_f64_s(g)
S:
	aj = ai
O:
	d = base.F64_convert_i32_s(aj)
	goto b
N:
	Q = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = R
	aP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	Fn789(m, b+720, b+432, b+416)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+720))
	S = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aq
	if base.I32_wrap_i64(S) == 1 {
		l = aq
		goto T
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	Fn477(m, b+720, b+400)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+720))
	l = ci
T:
	K = float64(0)
	if base.F64_gt(l, K)|base.F64_lt(l, K) != 1 {
		d = K
		goto b
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		y = l
		goto U
	}
	ar = float64(0)
	as = base.F64_trunc(l)
	if base.F64_eq(as, ar) != 0 {
		d = ar
		goto b
	}
	y = as
U:
	at = float64(0)
	if base.F64_le(y, at) != 0 {
		d = at
		goto b
	}
	au = float64(9.007199254740991e+15)
	if base.F64_gt(y, au) != 0 {
		d = au
		goto b
	}
	d = y
	goto b
P:
	if !(85 <= uint32(n)) {
		o = 2
		goto k
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto k
	}
	if n == 90 {
		goto V
	}
	ag = 8
W:
	if n == 89 {
		goto X
	}
	ah = ag
Y:
	o = ah
	goto k
V:
	ag = 4
	goto W
X:
	ah = 2
	goto Y
s:
	bO = Fn1747(m, x)
	a = m.M
	F = bO
	goto R
Q:
	if E*o+s <= t {
		G = E
		goto r
	}
	g = w
	goto e
t:
	bP = Fn1747(m, g)
	a = m.M
	ai = bP
	goto S
z:
	Fn1758(m, 42, 5800)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = base.F64_add(p, float64(1))
	if base.F64_lt(aA, d) != 0 {
		p = aA
		goto B
	}
	goto p
C:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	Fn789(m, b+720, b+304, b+288)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a5
	goto D
E:
	if V == 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	H = b + 192
	B = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if B != 1 {
		goto Z
	}
	ay = *(*float64)(unsafe.Add(a, uint32(H)))
	az = float64(0)
	u = base.F64_gt(ay, az) | base.F64_lt(ay, az)
l:
	if u != 0 {
		goto g
	}
	goto c
Z:
	L = *(*float64)(unsafe.Add(a, uint32(H)))
	if B&-129 == 67 {
		bX = 0
		bY = *(*int32)(unsafe.Add(a, _consts[0]))
		bZ = *(*int32)(unsafe.Add(a, uint32(bY+base.I32_trunc_sat_f64_u(L))))
		u = base.B2i32(bZ != bX)
		goto l
	}
	if B == 4 {
		u = base.F64_ne(L, float64(0))
		goto l
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto l
d:
	ao = f + 1
	if ao < f {
		goto aa
	}
	J = ao
ab:
	aG = base.F64_convert_i32_s(J)
	if base.F64_gt(d, aG) == 0 {
		goto p
	}
	f = J
	i = aG
	goto F
i:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Z
	goto j
h:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = i
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	Fn791(m, b+720, b+144, b+128)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(cl, float64(0)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = i
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	bq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	Fn789(m, b+640, b+112, b+96)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto L
H:
	am = -1
	goto I
q:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = i
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	bk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	Fn789(m, b+624, b+176, b+160)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto K
J:
	if h&4398046511104 != 0 {
		an = b + 720
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
M:
	if C == 0 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	bF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	if q != 1 {
		goto ac
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)))
	aF = float64(0)
	v = base.F64_gt(aE, aF) | base.F64_lt(aE, aF)
m:
	if v != 0 {
		goto g
	}
	goto d
ac:
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	if q&-129 == 67 {
		cd = 0
		ce = *(*int32)(unsafe.Add(a, _consts[0]))
		cf = *(*int32)(unsafe.Add(a, uint32(ce+base.I32_trunc_sat_f64_u(N))))
		v = base.B2i32(cf != cd)
		goto m
	}
	if q == 4 {
		v = base.F64_ne(N, float64(0))
		goto m
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto m
aa:
	J = 2147483647
	goto ab
}
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, Q, aZ, a0, a1, a2, a3, R, S, a4, a5, T, U, a6, a7, V int64
	var a8, a9, z, W, X, ba, bb, bc, bd, Y, Z, be, bf, aa, bg, bh int64
	var A, ab, ac, bi, bj, ad, ae, bk, bl, af, ag, bm, bn, bo, bp, ah int64
	var ai, bq, br, aj, bs, bt, B, ak, al, bu, bv, am, an, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, b, bP, ao, bQ, ap, q, bR, r, s, aq, l, ar, as, n, C int32
	var bS, D, E, bT, at, bU, bV, au, av, aw, F, bW, bX, bY, t, G int32
	var bZ, b0, ax, ay, az, H, b1, b2, b3, u, I, b4, aA, aB, aC, b5 int32
	var aD, aE, aF, b6, b7, aG, aH, aI, J, b8, b9, ca, v, K, cb, cc int32
	var aJ, cd, aK, w, ce, cf int32
	var L, cg, e, aL, aM, d, ch, x, f, g, aN, aO, aP, aQ, N, h float64
	var aR, aS, aT, aU, O, i, j, k, aV, aW, aX, aY, P, y, ci, o float64
	var cj, c float64
	p = 0
	bO = m.G0
	b = bO - 736
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(Q) != 1 {
		c = float64(0)
		goto b
	}
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	if Q == 1 {
		e = L
		goto w
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	Fn489(m, b+720, b+496)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+720))
	e = cg
w:
	aL = float64(0)
	if base.F64_gt(e, aL) == 0 {
		goto i
	}
	if base.F64_le(e, float64(2.147483647e+09)) == 0 {
		goto i
	}
	aM = float64(0)
	if base.F64_eq(base.F64_sub(e, base.F64_trunc(e)), aM) != 0 {
		goto d
	}
	if base.F64_eq(e, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(e))) != 0 {
		goto d
	}
	c = aM
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 736
	return
a:
	return
d:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	d = float64(0)
	ao = b + 480
	bQ = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = *(*float64)(unsafe.Add(a, uint32(ao)))
	q = ap + base.I32_trunc_sat_f64_u(ch)
	bR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = *(*int32)(unsafe.Add(a, uint32(ap+(bR-r)+-4)))
	if s < bQ {
		f = d
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if -1 < aq {
		E = aq
		goto j
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	l = base.I32_wrap_i64(a3)
	if 83 <= l {
		goto x
	}
	n = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if -1 < C {
		goto y
	}
	if s < r {
		f = d
		goto c
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(s-r), base.F64_convert_i32_u(n)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto k
	}
	D = base.I32_trunc_sat_f64_s(x)
z:
	if D < 0 {
		f = d
		goto c
	}
	E = D
j:
	f = base.F64_convert_i32_u(E)
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto l
	}
	at = base.I32_trunc_sat_f64_s(f)
A:
	if base.F64_ge(L, float64(0)) == 0 {
		c = d
		goto b
	}
	if base.F64_lt(L, base.F64_convert_i32_s(at)) == 0 {
		c = d
		goto b
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = R
	S = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = S
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	Fn807(m, b+704, b+464, b+448, 378559351)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	U = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = U
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	Fn616(m, b+720, b+432, b+416)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aw = base.I32_trunc_sat_f64_s(g)
B:
	V = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(V+-1) {
		goto C
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aO = float64(0)
	G = base.F64_gt(aN, aO) | base.F64_lt(aN, aO) ^ 1
n:
	if G == 0 {
		goto D
	}
	if aw&1 != 0 {
		c = d
		goto b
	}
D:
	W = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	Fn807(m, b+720, b+384, b+368, -2091850227)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
	Y = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	Fn616(m, b+720, b+352, b+336)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto o
	}
	az = base.I32_trunc_sat_f64_s(h)
E:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(aa+-1) {
		goto F
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aS = float64(0)
	I = base.F64_gt(aR, aS) | base.F64_lt(aR, aS) ^ 1
p:
	if I == 0 {
		goto G
	}
	if az&1 != 0 {
		c = d
		goto b
	}
G:
	ab = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	Fn616(m, b+720, b+304, b+288)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aC = base.I32_trunc_sat_f64_s(i)
H:
	ad = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	Fn616(m, b+592, b+272, b+256)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto r
	}
	aF = base.I32_trunc_sat_f64_s(j)
I:
	if aF|aC != 0 {
		c = d
		goto b
	}
	af = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	Fn807(m, b+720, b+240, b+224, 1217607948)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bp
	ah = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	Fn616(m, b+720, b+208, b+192)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aI = base.I32_trunc_sat_f64_s(k)
J:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(aj+-1) {
		goto K
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aW = float64(0)
	K = base.F64_gt(aV, aW) | base.F64_lt(aV, aW) ^ 1
t:
	if K == 0 {
		goto L
	}
	if aI&1 != 0 {
		c = d
		goto b
	}
L:
	ak = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	Fn616(m, b+720, b+160, b+144)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	y = float64(1)
	ci = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(ci, float64(0)) != 0 {
		c = y
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = am
	an = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = an
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bx
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	Fn807(m, b+688, b+128, b+112, 344506837)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if aJ == 72 {
		goto M
	}
	if aJ != 0 {
		goto N
	}
	Fn1758(m, 42, 42480)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if base.F64_ne(base.F64_sub(e, base.F64_trunc(e)), float64(0)) != 0 {
		c = aL
		goto b
	}
	goto d
x:
	if !(85 <= uint32(l)) {
		n = 2
		goto e
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto e
	}
	if l == 90 {
		goto O
	}
	ar = 8
P:
	if l == 89 {
		goto Q
	}
	as = ar
R:
	n = as
	goto e
O:
	ar = 4
	goto P
Q:
	as = 2
	goto R
k:
	bS = Fn1747(m, x)
	a = m.M
	D = bS
	goto z
y:
	if C*n+r <= s {
		E = C
		goto j
	}
	f = d
	goto c
l:
	bT = Fn1747(m, f)
	a = m.M
	at = bT
	goto A
m:
	if base.F64_lt(g, float64(0)) != 0 {
		goto S
	}
	au = 2147483647
T:
	if base.F64_ne(g, g) != 0 {
		goto U
	}
	av = au
V:
	aw = av
	goto B
S:
	au = -2147483648
	goto T
U:
	av = 0
	goto V
C:
	if base.B2i32(V == 0) != 0 {
		G = 1
		goto n
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	F = b + 400
	z = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if z != 1 {
		goto W
	}
	aP = *(*float64)(unsafe.Add(a, uint32(F)))
	aQ = float64(0)
	t = base.F64_gt(aP, aQ) | base.F64_lt(aP, aQ)
f:
	G = base.B2i32(t == 0)
	goto n
W:
	N = *(*float64)(unsafe.Add(a, uint32(F)))
	if z&-129 == 67 {
		bW = 0
		bX = *(*int32)(unsafe.Add(a, _consts[0]))
		bY = *(*int32)(unsafe.Add(a, uint32(bX+base.I32_trunc_sat_f64_u(N))))
		t = base.B2i32(bY != bW)
		goto f
	}
	if z == 4 {
		t = base.F64_ne(N, float64(0))
		goto f
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto f
o:
	if base.F64_lt(h, float64(0)) != 0 {
		goto X
	}
	ax = 2147483647
Y:
	if base.F64_ne(h, h) != 0 {
		goto Z
	}
	ay = ax
aa:
	az = ay
	goto E
X:
	ax = -2147483648
	goto Y
Z:
	ay = 0
	goto aa
F:
	if base.B2i32(aa == 0) != 0 {
		I = 1
		goto p
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	H = b + 320
	A = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if A != 1 {
		goto ab
	}
	aT = *(*float64)(unsafe.Add(a, uint32(H)))
	aU = float64(0)
	u = base.F64_gt(aT, aU) | base.F64_lt(aT, aU)
g:
	I = base.B2i32(u == 0)
	goto p
ab:
	O = *(*float64)(unsafe.Add(a, uint32(H)))
	if A&-129 == 67 {
		b1 = 0
		b2 = *(*int32)(unsafe.Add(a, _consts[0]))
		b3 = *(*int32)(unsafe.Add(a, uint32(b2+base.I32_trunc_sat_f64_u(O))))
		u = base.B2i32(b3 != b1)
		goto g
	}
	if A == 4 {
		u = base.F64_ne(O, float64(0))
		goto g
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto g
q:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ac
	}
	aA = 2147483647
ad:
	if base.F64_ne(i, i) != 0 {
		goto ae
	}
	aB = aA
af:
	aC = aB
	goto H
ac:
	aA = -2147483648
	goto ad
ae:
	aB = 0
	goto af
r:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ag
	}
	aD = 2147483647
ah:
	if base.F64_ne(j, j) != 0 {
		goto ai
	}
	aE = aD
aj:
	aF = aE
	goto I
ag:
	aD = -2147483648
	goto ah
ai:
	aE = 0
	goto aj
s:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ak
	}
	aG = 2147483647
al:
	if base.F64_ne(k, k) != 0 {
		goto am
	}
	aH = aG
an:
	aI = aH
	goto J
ak:
	aG = -2147483648
	goto al
am:
	aH = 0
	goto an
K:
	if base.B2i32(aj == 0) != 0 {
		K = 1
		goto t
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	J = b + 176
	B = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if B != 1 {
		goto ao
	}
	aX = *(*float64)(unsafe.Add(a, uint32(J)))
	aY = float64(0)
	v = base.F64_gt(aX, aY) | base.F64_lt(aX, aY)
h:
	K = base.B2i32(v == 0)
	goto t
ao:
	P = *(*float64)(unsafe.Add(a, uint32(J)))
	if B&-129 == 67 {
		b8 = 0
		b9 = *(*int32)(unsafe.Add(a, _consts[0]))
		ca = *(*int32)(unsafe.Add(a, uint32(b9+base.I32_trunc_sat_f64_u(P))))
		v = base.B2i32(ca != b8)
		goto h
	}
	if B == 4 {
		v = base.F64_ne(P, float64(0))
		goto h
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto h
N:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	Fn794(m, b+720, b+32, b+16, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	c = y
	goto b
M:
	cj = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_gt(o, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto u
	}
	w = base.I32_trunc_sat_f64_u(o)
ap:
	if 2147483646 < uint32(w) {
		goto v
	}
	if base.F64_ne(o, base.F64_convert_i32_u(w)) != 0 {
		goto v
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	Fn1834(m, base.I32_trunc_sat_f64_u(cj), w, b+48)
	a = m.M
	c = y
	goto b
u:
	if base.F64_gt(o, float64(0)) != 0 {
		goto aq
	}
	aK = 0
ar:
	w = aK
	goto ap
aq:
	aK = -1
	goto ar
v:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	Fn794(m, b+720, b+96, b+80, b+64)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	c = y
	goto b
}
func Fn675(m *base.Module) int32 {
	b := m.M
	var S, a, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE int32
	var c, d, e, f, g, aF, aG, aH, aI, h, i, aJ, aK, aL, aM, j int64
	var k, aN, aO, aP, aQ, l, n, aR, aS, aT, aU, o, p, aV, aW, aX int64
	var aY, q, r, aZ, a0, a1, a2, s, t, a3, a4, a5, a6, u, v, a7 int64
	var a8, a9, ba, w, x, bb, bc, bd, be, y, z, bf, bg, bh, bi, A int64
	var B, bj, bk, bl, bm, C, D, bn, bo, bp, bq, E, F, br, bs, bt int64
	var bu, G, H, bv, bw, bx, by, I, J, bz, bA, bB, bC, K, L, bD int64
	var bE, bF, bG, N, O, P, Q, bH, bI, R, bJ, bK, bL, bM, bN int64
	S = m.G0
	a = S - 1248
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	T = *(*int32)(unsafe.Add(b, _consts[73]))
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[73])) = 1
	d = 4678113013419474944
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e
	Fn797(m, a+1232, a+864)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = f
	g = 4676377984070844416
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = f
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aG
	V = 0
	aH = *(*int64)(unsafe.Add(b, _consts[74]))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aH
	aI = *(*int64)(unsafe.Add(b, _consts[75]))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aI
	Fn498(m, a+1184, a+848, a+832, a+816, V)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 4676381282605727744
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = i
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aK
	X = 0
	aL = *(*int64)(unsafe.Add(b, _consts[76]))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aL
	aM = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aM
	Fn498(m, a+1184, a+800, a+784, a+768, X)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = 4676383481628983296
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = k
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aO
	Z = 0
	aP = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aP
	aQ = *(*int64)(unsafe.Add(b, _consts[79]))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aQ
	Fn498(m, a+1184, a+752, a+736, a+720, Z)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 4676386780163866624
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = n
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aS
	ab = 0
	aT = *(*int64)(unsafe.Add(b, _consts[80]))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aT
	aU = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aU
	Fn498(m, a+1184, a+704, a+688, a+672, ab)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = 4676239445605744640
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = p
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aW
	ad = 0
	aX = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aX
	aY = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aY
	Fn498(m, a+1184, a+656, a+640, a+624, ad)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 4676392277722005504
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = r
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a0
	af = 0
	a1 = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a1
	a2 = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a2
	Fn498(m, a+1184, a+608, a+592, a+576, af)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = 4676249341210394624
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a4
	ah = 0
	a5 = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a5
	a6 = *(*int64)(unsafe.Add(b, _consts[87]))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a6
	Fn498(m, a+1184, a+560, a+544, a+528, ah)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = 4676397775280144384
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a8
	aj = 0
	a9 = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a9
	ba = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ba
	Fn498(m, a+1184, a+512, a+496, a+480, aj)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = 4676399974303399936
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bc
	al = 0
	bd = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bd
	be = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = be
	Fn498(m, a+1184, a+464, a+448, a+432, al)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = 4676251540233650176
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = z
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bg
	an = 0
	bh = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bh
	bi = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bi
	Fn498(m, a+1184, a+416, a+400, a+384, an)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = 4676402173326655488
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = B
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bk
	ap = 0
	bl = *(*int64)(unsafe.Add(b, _consts[94]))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bl
	bm = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bm
	Fn498(m, a+1184, a+368, a+352, a+336, ap)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 4676404372349911040
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = D
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bo
	ar = 0
	bp = *(*int64)(unsafe.Add(b, _consts[96]))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bp
	bq = *(*int64)(unsafe.Add(b, _consts[97]))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bq
	Fn498(m, a+1184, a+320, a+304, a+288, ar)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 4676406571373166592
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = F
	br = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bs
	at = 0
	bt = *(*int64)(unsafe.Add(b, _consts[98]))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bt
	bu = *(*int64)(unsafe.Add(b, _consts[99]))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bu
	Fn498(m, a+1184, a+272, a+256, a+240, at)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = 4676412068931305472
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bw
	av = 0
	bx = *(*int64)(unsafe.Add(b, _consts[100]))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bx
	by = *(*int64)(unsafe.Add(b, _consts[101]))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = by
	Fn498(m, a+1184, a+224, a+208, a+192, av)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 4676417566489444352
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bA
	ax = 0
	bB = *(*int64)(unsafe.Add(b, _consts[102]))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bB
	bC = *(*int64)(unsafe.Add(b, _consts[103]))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bC
	Fn498(m, a+1184, a+176, a+160, a+144, ax)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	K = 4676423064047583232
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bE
	az = 0
	bF = *(*int64)(unsafe.Add(b, _consts[104]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bF
	bG = *(*int64)(unsafe.Add(b, _consts[105]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bG
	Fn498(m, a+1184, a+128, a+112, a+96, az)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = 4676425263070838784
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = O
	P = 4678874974977523712
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bI
	Fn498(m, a+1184, a+80, a+64, a+48, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4644477853214179328
	aC = Fn676(m)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(aC)
	R = 7
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a))) = bN
	Fn498(m, a+1184, a+32, a+16, a, 0)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	m.G0 = a + 1248
	return 57336
a:
	return 0
}
func Fn757(m *base.Module, l0 int32) int32 {
	a := m.M
	var jF, b, c, c2, c3, jG, jH, c4, bp, jI, c5, h, jJ, c6, aK, bq int32
	var C, jK, jL, jM, jN, jO, jP, jQ, Z, c7, br, jR, jS, c8, c9, jT int32
	var jU, aL, jV, bs, da, db, dc, jW, jX, bt, dd, de, df, dg, aM, bu int32
	var jY, aN, jZ, dh, aO, bv, bw, di, dj, dk, j0, j1, dl, dm, dn, do int32
	var dp, j2, j3, dq, bx, dr, ds, by, j4, j5, j6, dt, du, dv, dw, j7 int32
	var j8, dx, dy, bz, dz, dA, dB, j9, ka, dC, bA, kb, dD, i, kc, dE int32
	var aP, bB, D, kd, ke, kf, kg, kh, ki, kj, aa, dF, bC, kk, kl, dG int32
	var dH, km, kn, j, ko, dI, dJ, dK, kp, dL, dM, dN, bD, kq, dO, k int32
	var kr, dP, aQ, bE, E, ks, kt, ku, kv, kw, kx, ky, ab, dQ, bF, kz int32
	var kA, dR, dS, kB, kC, kD, dT, dU, dV, kE, dW, dX, dY, bG, kF, dZ int32
	var l, kG, d0, aR, bH, F, kH, kI, kJ, kK, kL, kM, kN, ac, d1, bI int32
	var kO, kP, d2, d3, kQ, kR, kS, d4, d5, d6, kT, d7, d8, d9, bJ, kU int32
	var ea, n, kV, eb, aS, bK, G, kW, kX, kY, kZ, k0, k1, k2, ad, ec int32
	var bL, k3, k4, ed, ee, k5, k6, k7, ef, eg, eh, k8, k9, ei, ej, ek int32
	var la, lb, el, bM, lc, em, o, ld, en, aT, bN, H, le, lf, lg, lh int32
	var li, lj, lk, ae, eo, bO, ll, lm, ep, eq, ln, lo, lp, er, es, et int32
	var lq, eu, ev, ew, bP, lr, ex, p, ls, ey, aU, bQ, I, lt, lu, lv int32
	var lw, lx, ly, lz, af, ez, bR, lA, lB, eA, eB, lC, lD, lE, eC, eD int32
	var eE, lF, lG, J, eF, lH, bS, bT, eG, K, bU, eH, lI, eI, ag, eJ int32
	var eK, eL, eM, eN, eO, eP, lJ, eQ, eR, bV, eS, eT, eU, eV, eW, bW int32
	var lK, aV, aW, eX, aX, L, eY, bX, bY, eZ, e0, e1, lL, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, aY, fa, bZ, b0, b1, lM, lN, aZ, b2, lO, fb int32
	var a0, b3, b4, fc, fd, fe, lP, lQ, ff, fg, fh, fi, fj, lR, lS, fk int32
	var a1, fl, fm, b5, a2, b6, lT, lU, lV, fn, fo, fp, fq, lW, lX, fr int32
	var fs, b7, ft, fu, fv, fw, lY, lZ, fx, b8, l1, fy, q, l2, fz, a3 int32
	var b9, N, l3, l4, l5, l6, l7, l8, l9, ah, fA, ca, ma, mb, fB, fC int32
	var mc, md, d, me, fD, fE, fF, mf, fG, fH, fI, cb, mg, fJ, r, mh int32
	var fK, a4, cc, O, mi, mj, mk, ml, mm, mn, mo, ai, fL, cd, mp, mq int32
	var fM, fN, mr, ms, mt, fO, fP, fQ, mu, fR, fS, fT, ce, mv, fU, s int32
	var mw, fV, a5, cf, P, mx, my, mz, mA, mB, mC, mD, aj, fW, cg, mE int32
	var mF, fX, fY, mG, mH, mI, fZ, f0, f1, mJ, f2, f3, f4, ch, mK, f5 int32
	var t, mL, f6, a6, ci, Q, mM, mN, mO, mP, mQ, mR, mS, ak, f7, cj int32
	var mT, mU, f8, f9, mV, mW, mX, ga, gb, gc, mY, gd, ge, gf, ck, mZ int32
	var gg, u, m0, gh, a7, cl, R, m1, m2, m3, m4, m5, m6, m7, al, gi int32
	var cm, m8, m9, gj, gk, na, nb, nc, gl, gm, gn, nd, gp, gq, gr, cn int32
	var ne, gs, v, nf, gt, a8, co, S, ng, nh, ni, nj, nk, nl, nm, am int32
	var gu, cp, nn, no, gv, gw, np, nq, nr, gx, gy, gz, ns, gA, gB, gC int32
	var cq, nt, gD, w, nu, gE, a9, cr, T, nv, nw, nx, ny, nz, nA, nB int32
	var an, gF, cs, nC, nD, gG, gH, nE, nF, nG, gI, gJ, gK, nH, gL, gM int32
	var gN, ct, nI, gO, x, nJ, gP, ba, cu, U, nK, nL, nM, nN, nO, nP int32
	var nQ, ao, gQ, cv, nR, nS, gR, gS, nT, nU, nV, gT, gU, gV, nW, gW int32
	var gX, gY, cw, nX, gZ, y, nY, g0, bb, cx, V, nZ, n0, n1, n2, n3 int32
	var n4, n5, ap, g1, cy, n6, n7, g2, g3, n8, n9, oa, g4, g5, g6, ob int32
	var g7, g8, g9, cz, oc, ha, z, od, hb, bc, cA, W, oe, of, og, oh int32
	var oi, oj, ok, aq, hc, cB, ol, om, hd, he, on, oo, op, hf, hg, hh int32
	var oq, or, hi, os, cC, cD, hj, X, cE, hk, ot, hl, ar, hm, hn, ho int32
	var hp, hq, hr, hs, ou, ht, hu, cF, hv, hw, hx, hy, hz, cG, ov, bd int32
	var be, hA, bf, Y, hB, cH, cI, hC, hD, hE, ow, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, as, hN, cJ, cK, ox, oy, bg, cL, oz, hO, bh, cM, cN int32
	var hP, hQ, hR, oA, oB, hS, hT, hU, hV, hW, oC, oD, hX, bi, hY, hZ int32
	var cO, bj, cP, oE, oF, oG, h0, h1, h2, h3, oH, oI, h4, h5, cQ, h6 int32
	var h7, h8, h9, oJ, oK, oL, bk, oM, oN, oO, oP, oQ, oR, oS, oT, ia int32
	var ib, oU, oV, ic, oW, oX, bl, oY, oZ, o0, o1, o2, o3, o4, o5, id int32
	var ie, o6, o7, ig, A, ih, B, o8, f, ii, ij, ik, il, cR, im, in int32
	var o9, pa, pb, g, pc, pd, bm, io, ip, bn, iq, pe, bo, cS, cT, ir int32
	var is, it, pf, pg, iu, iv, iw, ix, iy, ph, pi, iz, cU, iA, cV, iB int32
	var iC, pj, pk, iD, iE, iF, iG, iH, pl, pm, iI, iJ, iK, cW, iL, iM int32
	var iN, e, pn, po, pp int32
	var at, iO, pq, pr, cX, iP, iQ, ps, pt, au, iR, pu, av, iS, pv, aw float64
	var iT, pw, ax, iU, px, ay, iV, py, az, iW, pz, pA, pB, pC, cY, iX float64
	var iY, pD, pE, aA, iZ, pF, aB, i0, pG, aC, i1, pH, aD, i2, pI, aE float64
	var i3, pJ, aF, i4, pK, aG, i5, pL, aH, i6, pM, aI, i7, pN, aJ, i8 float64
	var pO, pP, pQ, pR, cZ, i9, ja, pS, pT, pU, pV, pW, pX, pY, pZ, p0 float64
	var p1, p2, p3, p4, p5, p6, c0, jb, c1, p7 float64
	var jc, p8, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int64
	var jr, js, jt, ju, p9, qa, qb, qc, qd, qe, jv, jw, jx, jy, jz, jA int64
	var jB, jC, jD, jE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jG, jT, jU, jW, j0, j2, j4, j7, j9, km, kn, kp, kB, kC, kE, kQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kR, kT, k5, k6, la, ln, lo, lq, lC, lD, lF, lH, lK, lP, lR, lT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lW, lY, mc, md, mf, mr, ms, mu, mG, mH, mJ, mV, mW, mY, na, nb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nd, np, nq, ns, nE, nF, nH, nT, nU, nW, n8, n9, ob, on, oo, oq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = os, ov, oA, oC, oE, oH, oL, oO, oR, oU, oX, o0, o3, o6, pf, ph
	_, _ = pj, pl
	jF = m.G0
	b = jF - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[106]))
	if l0|32 != 100 {
		goto as
	}
	c2 = 1
	c3 = b + 144
	jG = 0
	jH = *(*int32)(unsafe.Add(a, _consts[106]))
	c4 = (jH + c2) << 3
	bp = *(*int32)(unsafe.Add(a, _consts[107]))
	if c4 <= bp {
		goto at
	}
	if bp != 0 {
		goto au
	}
	at = float64(4096)
av:
	if base.F64_gt(at, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(at, float64(2.147483648e+09)) == 0 {
		goto u
	}
	c5 = base.I32_trunc_sat_f64_s(at)
aw:
	h = c5
ax:
	if h < c4 {
		h = h << 1
		goto ax
	}
	if uint32(h) < 8193 {
		goto ay
	}
	jJ = Fn1760(m, h, 0)
	a = m.M
	Z = jJ
d:
	c7 = 2147483647
	if uint32(Z) < uint32(c7) {
		goto az
	}
	br = c7
aA:
	iO = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(iO, float64(0)) != 0 {
		goto v
	}
	jR = 0
	jS = *(*int32)(unsafe.Add(a, _consts[106]))
	c8 = jS << 3
	if c8 == jR {
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, c9+br, c9+base.I32_trunc_sat_f64_u(iO), c8)
v:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	jT = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(br)
	*(*int32)(unsafe.Add(a, _consts[107])) = h
at:
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = jc
	*(*int64)(unsafe.Add(a, uint32(c3))) = jc
	jU = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	jV = *(*int32)(unsafe.Add(a, _consts[106]))
	pq = *(*float64)(unsafe.Add(a, _consts[108]))
	bs = base.I32_trunc_sat_f64_u(pq)
	da = jV<<3 + bs
	db = 2147483647
	if uint32(da) < uint32(db) {
		goto aB
	}
	dc = db
aC:
	*(*int64)(unsafe.Add(a, uint32(aL+dc))) = 244813135920
	jW = 0
	jX = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = jX + 1
	if l0 != 68 {
		e = c2
		goto a
	}
	bt = c << 3
	dd = bt + bs
	de = 2147483647
	if uint32(dd) < uint32(de) {
		goto aD
	}
	df = de
aE:
	p8 = *(*int64)(unsafe.Add(a, uint32(aL+bs+bt)))
	*(*int64)(unsafe.Add(a, uint32(aL+df))) = p8
	dg = 1
	aM = c + dg
	*(*int32)(unsafe.Add(a, _consts[106])) = aM
	bu = 1114111
	jY = m.G0
	aN = jY - 16
	m.G0 = aN
	jZ = 0
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	pr = *(*float64)(unsafe.Add(a, _consts[108]))
	aO = dh + c<<3
	bv = c + 1
	bw = jZ
	di = aM
	cX = pr
aF:
	dj = base.I32_trunc_sat_f64_u(cX)
	dk = *(*int32)(unsafe.Add(a, uint32(aO+dj)))
	if dk <= bw {
		bx = di
		iQ = cX
		dr = dj
		goto aG
	}
	Fn861(m, aN, 1)
	a = m.M
	j0 = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[106]))
	iP = *(*float64)(unsafe.Add(a, _consts[108]))
	dl = base.I32_trunc_sat_f64_u(iP)
	dm = j1<<3 + dl
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto aH
	}
	do = dn
aI:
	dp = dh + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dk + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = bw
	j2 = 0
	j3 = *(*int32)(unsafe.Add(a, _consts[106]))
	dq = j3 + 1
	*(*int32)(unsafe.Add(a, _consts[106])) = dq
	bx = dq
	iQ = iP
	dr = dl
aG:
	ds = *(*int32)(unsafe.Add(a, uint32(aO+dr+4)))
	by = ds + 1
	if bu <= ds {
		goto aJ
	}
	if bv < dg+c {
		aO = aO + 8
		bv = bv + 1
		bw = by
		di = bx
		cX = iQ
		goto aF
	}
aJ:
	if bu < by {
		dy = bx
		goto aK
	}
	Fn861(m, aN, 1)
	a = m.M
	j4 = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[0]))
	j6 = *(*int32)(unsafe.Add(a, _consts[106]))
	ps = *(*float64)(unsafe.Add(a, _consts[108]))
	dt = j6<<3 + base.I32_trunc_sat_f64_u(ps)
	du = 2147483647
	if uint32(dt) < uint32(du) {
		goto aL
	}
	dv = du
aM:
	dw = j5 + dv
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(dw))) = by
	j7 = 0
	j8 = *(*int32)(unsafe.Add(a, _consts[106]))
	dx = j8 + 1
	*(*int32)(unsafe.Add(a, _consts[106])) = dx
	dy = dx
aK:
	m.G0 = aN + 16
	bz = dy - aM
	dz = bz << 3
	if dz == 0 {
		goto aN
	}
	pt = *(*float64)(unsafe.Add(a, _consts[108]))
	dA = aL + base.I32_trunc_sat_f64_u(pt)
	base.MemoryCopy(m, dA+bt, dA+aM<<3, dz)
aN:
	*(*int32)(unsafe.Add(a, _consts[106])) = bz + c
	e = bz
a:
	m.G0 = b + 160
	return e
aO:
	jD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jD
	jE = 4672757292280578048
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jE
	*(*int64)(unsafe.Add(a, uint32(b))) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jD
	Fn749(m, b, b)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jB
	jC = 4672746297164300288
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jB
	Fn749(m, b, b+48)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jz
	jA = 4665553292095389696
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jz
	Fn749(m, b, b+64)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	switch base.I32_rotl(l0+-83, int32(30)) {
	case 0, 8:
		goto aP
	case 1, 9:
		goto aQ
	default:
	}
	h9 = -1
	if l0|32 != 112 {
		e = h9
		goto a
	}
	oJ = 0
	oK = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if oK&144 == oJ {
		e = h9
		goto a
	}
	oL = 0
	bk = *(*int32)(unsafe.Add(a, _consts[111]))
	oM = *(*int32)(unsafe.Add(a, _consts[112]))
	if oM <= bk {
		goto x
	}
	oN = *(*int32)(unsafe.Add(a, _consts[112]))
	if oN <= bk {
		ia = -1
		goto y
	}
	pU = *(*float64)(unsafe.Add(a, _consts[113]))
	if base.F64_eq(pU, float64(0)) != 0 {
		goto aR
	}
	oO = 0
	oP = *(*int32)(unsafe.Add(a, _consts[0]))
	pV = *(*float64)(unsafe.Add(a, _consts[114]))
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(oP+base.I32_trunc_sat_f64_u(pV)+bk<<1)+4)))
	ib = oQ
aS:
	if ib != 123 {
		goto x
	}
	oU = 0
	oV = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = oV + 1
	ic = Fn758(m)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto c
	}
	oX = 0
	bl = *(*int32)(unsafe.Add(a, _consts[111]))
	oY = *(*int32)(unsafe.Add(a, _consts[112]))
	if oY <= bl {
		goto w
	}
	oZ = *(*int32)(unsafe.Add(a, _consts[112]))
	if oZ <= bl {
		id = -1
		goto z
	}
	pX = *(*float64)(unsafe.Add(a, _consts[113]))
	if base.F64_eq(pX, float64(0)) != 0 {
		goto aT
	}
	o0 = 0
	o1 = *(*int32)(unsafe.Add(a, _consts[0]))
	pY = *(*float64)(unsafe.Add(a, _consts[114]))
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1+base.I32_trunc_sat_f64_u(pY)+bl<<1)+4)))
	ie = o2
aU:
	if ie != 125 {
		goto w
	}
	o6 = 0
	o7 = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = o7 + 1
	if l0 != 80 {
		e = ic
		goto a
	}
	jt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jt
	ju = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jt
	p9 = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p9
	qa = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = qa
	ig = 32
	A = b + ig
	ih = 16
	B = b + ih
	o8 = m.G0
	f = o8 - ig
	m.G0 = f
	qb = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = qe
	ii = Fn1863(m, f+ih, f)
	a = m.M
	if ii != 2 {
		g = ii
		goto b
	}
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(A)+8)))
	if jv != 2 {
		jw = jv
		goto aV
	}
	p0 = *(*float64)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(p0))
	jw = 1
aV:
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(B)+8)))
	if jx != 2 {
		jy = jx
		goto aW
	}
	p1 = *(*float64)(unsafe.Add(a, uint32(B)))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(p1))
	jy = 1
aW:
	ij = base.I32_wrap_i64(jy)
	ik = base.I32_wrap_i64(jw)
	if ik&-129 != 67 {
		goto A
	}
	if ij != 1 {
		goto A
	}
	p2 = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_eq(p2, float64(0)) != 0 {
		goto aX
	}
	g = 0
b:
	m.G0 = f + 32
	if g == 0 {
		goto aO
	}
	pc = 0
	pd = m.G0
	bm = pd - 16
	m.G0 = bm
	io = Fn754(m, c, ic)
	a = m.M
	ip = io + c
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	iq = *(*int32)(unsafe.Add(a, _consts[106]))
	if io < 1 {
		iC = pc
		goto B
	}
	pe = 0
	p6 = *(*float64)(unsafe.Add(a, _consts[108]))
	bo = bn + c<<3
	cS = pe
	cT = c + 1
	c0 = p6
	ir = iq
aY:
	is = base.I32_trunc_sat_f64_u(c0)
	it = *(*int32)(unsafe.Add(a, uint32(bo+is)))
	if it <= cS {
		c1 = c0
		cU = ir
		iA = is
		goto aZ
	}
	Fn861(m, bm, 1)
	a = m.M
	pf = 0
	pg = *(*int32)(unsafe.Add(a, _consts[106]))
	jb = *(*float64)(unsafe.Add(a, _consts[108]))
	iu = base.I32_trunc_sat_f64_u(jb)
	iv = pg<<3 + iu
	iw = 2147483647
	if uint32(iv) < uint32(iw) {
		goto a0
	}
	ix = iw
a1:
	iy = bn + ix
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = it + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = cS
	ph = 0
	pi = *(*int32)(unsafe.Add(a, _consts[106]))
	iz = pi + 1
	*(*int32)(unsafe.Add(a, _consts[106])) = iz
	c1 = jb
	cU = iz
	iA = iu
aZ:
	cV = *(*int32)(unsafe.Add(a, uint32(bo+iA+4)))
	iB = cV + 1
	if 1114110 < cV {
		goto a2
	}
	if cT < ip {
		bo = bo + 8
		cS = iB
		cT = cT + 1
		c0 = c1
		ir = cU
		goto aY
	}
a2:
	if cV < 1114111 {
		iC = iB
		goto B
	}
	iJ = base.I32_trunc_sat_f64_u(c1)
	iK = cU
a3:
	cW = iK - iq
	iL = cW << 3
	if iL == 0 {
		goto a4
	}
	iM = bn + iJ
	iN = 3
	base.MemoryCopy(m, iM+c<<(uint(iN)%32), iM+ip<<(uint(iN)%32), iL)
a4:
	*(*int32)(unsafe.Add(a, _consts[106])) = cW + c
	m.G0 = bm + 16
	e = cW
	goto a
u:
	jI = Fn1747(m, at)
	a = m.M
	c5 = jI
	goto aw
au:
	at = base.F64_convert_i32_s(bp)
	goto av
ay:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[64]))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[2]))))
	bq = c6 * 12
	C = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3])))
	jK = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[4])))
	if uint32(jK) <= uint32(C) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3]))) = C + aK
	jL = 0
	jM = *(*int32)(unsafe.Add(a, _consts[5]))
	jN = 254
	*(*uint8)(unsafe.Add(a, uint32(jM+int32(uint32(C)>>4)))) = uint8(jN)
	if aK == jL {
		Z = C
		goto d
	}
	jO = 0
	jP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, jP+C, jO, aK)
	Z = C
	goto d
a5:
	jQ = Fn1760(m, aK, 0)
	a = m.M
	Z = jQ
	goto d
az:
	br = Z
	goto aA
aB:
	dc = da
	goto aC
aD:
	df = dd
	goto aE
aH:
	do = dm
	goto aI
aL:
	dv = dt
	goto aM
aP:
	fw = b + 144
	lY = 0
	lZ = *(*int32)(unsafe.Add(a, _consts[106]))
	fx = (lZ + 1) << 3
	b8 = *(*int32)(unsafe.Add(a, _consts[107]))
	if fx <= b8 {
		goto a6
	}
	if b8 != 0 {
		goto a7
	}
	aA = float64(4096)
a8:
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto C
	}
	fy = base.I32_trunc_sat_f64_s(aA)
a9:
	q = fy
ba:
	if q < fx {
		q = q << 1
		goto ba
	}
	if uint32(q) < 8193 {
		goto bb
	}
	l2 = Fn1760(m, q, 0)
	a = m.M
	ah = l2
e:
	fA = 2147483647
	if uint32(ah) < uint32(fA) {
		goto bc
	}
	ca = fA
bd:
	iZ = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(iZ, float64(0)) != 0 {
		goto D
	}
	ma = 0
	mb = *(*int32)(unsafe.Add(a, _consts[106]))
	fB = mb << 3
	if fB == ma {
		goto D
	}
	fC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fC+ca, fC+base.I32_trunc_sat_f64_u(iZ), fB)
D:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	mc = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(ca)
	*(*int32)(unsafe.Add(a, _consts[107])) = q
a6:
	jj = 0
	*(*int64)(unsafe.Add(a, uint32(fw)+8)) = jj
	*(*int64)(unsafe.Add(a, uint32(fw))) = jj
	md = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	me = *(*int32)(unsafe.Add(a, _consts[106]))
	pF = *(*float64)(unsafe.Add(a, _consts[108]))
	fD = me<<3 + base.I32_trunc_sat_f64_u(pF)
	fE = 2147483647
	if uint32(fD) < uint32(fE) {
		goto be
	}
	fF = fE
bf:
	*(*int64)(unsafe.Add(a, uint32(d+fF))) = 55834574857
	mf = 0
	fG = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = fG + 1
	fH = b + 144
	fI = (fG + 2) << 3
	cb = *(*int32)(unsafe.Add(a, _consts[107]))
	if fI <= cb {
		goto bg
	}
	if cb != 0 {
		goto bh
	}
	aB = float64(4096)
bi:
	if base.F64_gt(aB, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(aB, float64(2.147483648e+09)) == 0 {
		goto E
	}
	fJ = base.I32_trunc_sat_f64_s(aB)
bj:
	r = fJ
bk:
	if r < fI {
		r = r << 1
		goto bk
	}
	if uint32(r) < 8193 {
		goto bl
	}
	mh = Fn1760(m, r, 0)
	a = m.M
	ai = mh
f:
	fL = 2147483647
	if uint32(ai) < uint32(fL) {
		goto bm
	}
	cd = fL
bn:
	i0 = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(i0, float64(0)) != 0 {
		goto F
	}
	mp = 0
	mq = *(*int32)(unsafe.Add(a, _consts[106]))
	fM = mq << 3
	if fM == mp {
		goto F
	}
	fN = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fN+cd, fN+base.I32_trunc_sat_f64_u(i0), fM)
F:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	mr = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(cd)
	*(*int32)(unsafe.Add(a, _consts[107])) = r
bg:
	jk = 0
	*(*int64)(unsafe.Add(a, uint32(fH)+8)) = jk
	*(*int64)(unsafe.Add(a, uint32(fH))) = jk
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[106]))
	pG = *(*float64)(unsafe.Add(a, _consts[108]))
	fO = mt<<3 + base.I32_trunc_sat_f64_u(pG)
	fP = 2147483647
	if uint32(fO) < uint32(fP) {
		goto bo
	}
	fQ = fP
bp:
	*(*int64)(unsafe.Add(a, uint32(d+fQ))) = 137438953504
	mu = 0
	fR = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = fR + 1
	fS = b + 144
	fT = (fR + 2) << 3
	ce = *(*int32)(unsafe.Add(a, _consts[107]))
	if fT <= ce {
		goto bq
	}
	if ce != 0 {
		goto br
	}
	aC = float64(4096)
bs:
	if base.F64_gt(aC, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(aC, float64(2.147483648e+09)) == 0 {
		goto G
	}
	fU = base.I32_trunc_sat_f64_s(aC)
bt:
	s = fU
bu:
	if s < fT {
		s = s << 1
		goto bu
	}
	if uint32(s) < 8193 {
		goto bv
	}
	mw = Fn1760(m, s, 0)
	a = m.M
	aj = mw
g:
	fW = 2147483647
	if uint32(aj) < uint32(fW) {
		goto bw
	}
	cg = fW
bx:
	i1 = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(i1, float64(0)) != 0 {
		goto H
	}
	mE = 0
	mF = *(*int32)(unsafe.Add(a, _consts[106]))
	fX = mF << 3
	if fX == mE {
		goto H
	}
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fY+cg, fY+base.I32_trunc_sat_f64_u(i1), fX)
H:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	mG = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(cg)
	*(*int32)(unsafe.Add(a, _consts[107])) = s
bq:
	jl = 0
	*(*int64)(unsafe.Add(a, uint32(fS)+8)) = jl
	*(*int64)(unsafe.Add(a, uint32(fS))) = jl
	mH = 0
	mI = *(*int32)(unsafe.Add(a, _consts[106]))
	pH = *(*float64)(unsafe.Add(a, _consts[108]))
	fZ = mI<<3 + base.I32_trunc_sat_f64_u(pH)
	f0 = 2147483647
	if uint32(fZ) < uint32(f0) {
		goto by
	}
	f1 = f0
bz:
	*(*int64)(unsafe.Add(a, uint32(d+f1))) = 687194767520
	mJ = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = f2 + 1
	f3 = b + 144
	f4 = (f2 + 2) << 3
	ch = *(*int32)(unsafe.Add(a, _consts[107]))
	if f4 <= ch {
		goto bA
	}
	if ch != 0 {
		goto bB
	}
	aD = float64(4096)
bC:
	if base.F64_gt(aD, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(aD, float64(2.147483648e+09)) == 0 {
		goto I
	}
	f5 = base.I32_trunc_sat_f64_s(aD)
bD:
	t = f5
bE:
	if t < f4 {
		t = t << 1
		goto bE
	}
	if uint32(t) < 8193 {
		goto bF
	}
	mL = Fn1760(m, t, 0)
	a = m.M
	ak = mL
h:
	f7 = 2147483647
	if uint32(ak) < uint32(f7) {
		goto bG
	}
	cj = f7
bH:
	i2 = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(i2, float64(0)) != 0 {
		goto J
	}
	mT = 0
	mU = *(*int32)(unsafe.Add(a, _consts[106]))
	f8 = mU << 3
	if f8 == mT {
		goto J
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, f9+cj, f9+base.I32_trunc_sat_f64_u(i2), f8)
J:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	mV = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(cj)
	*(*int32)(unsafe.Add(a, _consts[107])) = t
bA:
	jm = 0
	*(*int64)(unsafe.Add(a, uint32(f3)+8)) = jm
	*(*int64)(unsafe.Add(a, uint32(f3))) = jm
	mW = 0
	mX = *(*int32)(unsafe.Add(a, _consts[106]))
	pI = *(*float64)(unsafe.Add(a, _consts[108]))
	ga = mX<<3 + base.I32_trunc_sat_f64_u(pI)
	gb = 2147483647
	if uint32(ga) < uint32(gb) {
		goto bI
	}
	gc = gb
bJ:
	*(*int64)(unsafe.Add(a, uint32(d+gc))) = 24739011630720
	mY = 0
	gd = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = gd + 1
	ge = b + 144
	gf = (gd + 2) << 3
	ck = *(*int32)(unsafe.Add(a, _consts[107]))
	if gf <= ck {
		goto bK
	}
	if ck != 0 {
		goto bL
	}
	aE = float64(4096)
bM:
	if base.F64_gt(aE, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(aE, float64(2.147483648e+09)) == 0 {
		goto K
	}
	gg = base.I32_trunc_sat_f64_s(aE)
bN:
	u = gg
bO:
	if u < gf {
		u = u << 1
		goto bO
	}
	if uint32(u) < 8193 {
		goto bP
	}
	m0 = Fn1760(m, u, 0)
	a = m.M
	al = m0
i:
	gi = 2147483647
	if uint32(al) < uint32(gi) {
		goto bQ
	}
	cm = gi
bR:
	i3 = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(i3, float64(0)) != 0 {
		goto L
	}
	m8 = 0
	m9 = *(*int32)(unsafe.Add(a, _consts[106]))
	gj = m9 << 3
	if gj == m8 {
		goto L
	}
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gk+cm, gk+base.I32_trunc_sat_f64_u(i3), gj)
L:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	na = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(cm)
	*(*int32)(unsafe.Add(a, _consts[107])) = u
bK:
	jn = 0
	*(*int64)(unsafe.Add(a, uint32(ge)+8)) = jn
	*(*int64)(unsafe.Add(a, uint32(ge))) = jn
	nb = 0
	nc = *(*int32)(unsafe.Add(a, _consts[106]))
	pJ = *(*float64)(unsafe.Add(a, _consts[108]))
	gl = nc<<3 + base.I32_trunc_sat_f64_u(pJ)
	gm = 2147483647
	if uint32(gl) < uint32(gm) {
		goto bS
	}
	gn = gm
bT:
	*(*int64)(unsafe.Add(a, uint32(d+gn))) = 35227321769984
	nd = 0
	gp = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = gp + 1
	gq = b + 144
	gr = (gp + 2) << 3
	cn = *(*int32)(unsafe.Add(a, _consts[107]))
	if gr <= cn {
		goto bU
	}
	if cn != 0 {
		goto bV
	}
	aF = float64(4096)
bW:
	if base.F64_gt(aF, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(aF, float64(2.147483648e+09)) == 0 {
		goto M
	}
	gs = base.I32_trunc_sat_f64_s(aF)
bX:
	v = gs
bY:
	if v < gr {
		v = v << 1
		goto bY
	}
	if uint32(v) < 8193 {
		goto bZ
	}
	nf = Fn1760(m, v, 0)
	a = m.M
	am = nf
j:
	gu = 2147483647
	if uint32(am) < uint32(gu) {
		goto b0
	}
	cp = gu
b1:
	i4 = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(i4, float64(0)) != 0 {
		goto N
	}
	nn = 0
	no = *(*int32)(unsafe.Add(a, _consts[106]))
	gv = no << 3
	if gv == nn {
		goto N
	}
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gw+cp, gw+base.I32_trunc_sat_f64_u(i4), gv)
N:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	np = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(cp)
	*(*int32)(unsafe.Add(a, _consts[107])) = v
bU:
	jo = 0
	*(*int64)(unsafe.Add(a, uint32(gq)+8)) = jo
	*(*int64)(unsafe.Add(a, uint32(gq))) = jo
	nq = 0
	nr = *(*int32)(unsafe.Add(a, _consts[106]))
	pK = *(*float64)(unsafe.Add(a, _consts[108]))
	gx = nr<<3 + base.I32_trunc_sat_f64_u(pK)
	gy = 2147483647
	if uint32(gx) < uint32(gy) {
		goto b2
	}
	gz = gy
b3:
	*(*int64)(unsafe.Add(a, uint32(d+gz))) = 35360465756200
	ns = 0
	gA = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = gA + 1
	gB = b + 144
	gC = (gA + 2) << 3
	cq = *(*int32)(unsafe.Add(a, _consts[107]))
	if gC <= cq {
		goto b4
	}
	if cq != 0 {
		goto b5
	}
	aG = float64(4096)
b6:
	if base.F64_gt(aG, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(aG, float64(2.147483648e+09)) == 0 {
		goto O
	}
	gD = base.I32_trunc_sat_f64_s(aG)
b7:
	w = gD
b8:
	if w < gC {
		w = w << 1
		goto b8
	}
	if uint32(w) < 8193 {
		goto b9
	}
	nu = Fn1760(m, w, 0)
	a = m.M
	an = nu
k:
	gF = 2147483647
	if uint32(an) < uint32(gF) {
		goto ca
	}
	cs = gF
cb:
	i5 = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(i5, float64(0)) != 0 {
		goto P
	}
	nC = 0
	nD = *(*int32)(unsafe.Add(a, _consts[106]))
	gG = nD << 3
	if gG == nC {
		goto P
	}
	gH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gH+cs, gH+base.I32_trunc_sat_f64_u(i5), gG)
P:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	nE = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(cs)
	*(*int32)(unsafe.Add(a, _consts[107])) = w
b4:
	jp = 0
	*(*int64)(unsafe.Add(a, uint32(gB)+8)) = jp
	*(*int64)(unsafe.Add(a, uint32(gB))) = jp
	nF = 0
	nG = *(*int32)(unsafe.Add(a, _consts[106]))
	pL = *(*float64)(unsafe.Add(a, _consts[108]))
	gI = nG<<3 + base.I32_trunc_sat_f64_u(pL)
	gJ = 2147483647
	if uint32(gI) < uint32(gJ) {
		goto cc
	}
	gK = gJ
cd:
	*(*int64)(unsafe.Add(a, uint32(d+gK))) = 35386235559983
	nH = 0
	gL = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = gL + 1
	gM = b + 144
	gN = (gL + 2) << 3
	ct = *(*int32)(unsafe.Add(a, _consts[107]))
	if gN <= ct {
		goto ce
	}
	if ct != 0 {
		goto cf
	}
	aH = float64(4096)
cg:
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	gO = base.I32_trunc_sat_f64_s(aH)
ch:
	x = gO
ci:
	if x < gN {
		x = x << 1
		goto ci
	}
	if uint32(x) < 8193 {
		goto cj
	}
	nJ = Fn1760(m, x, 0)
	a = m.M
	ao = nJ
l:
	gQ = 2147483647
	if uint32(ao) < uint32(gQ) {
		goto ck
	}
	cv = gQ
cl:
	i6 = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(i6, float64(0)) != 0 {
		goto R
	}
	nR = 0
	nS = *(*int32)(unsafe.Add(a, _consts[106]))
	gR = nS << 3
	if gR == nR {
		goto R
	}
	gS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gS+cv, gS+base.I32_trunc_sat_f64_u(i6), gR)
R:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	nT = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(cv)
	*(*int32)(unsafe.Add(a, _consts[107])) = x
ce:
	jq = 0
	*(*int64)(unsafe.Add(a, uint32(gM)+8)) = jq
	*(*int64)(unsafe.Add(a, uint32(gM))) = jq
	nU = 0
	nV = *(*int32)(unsafe.Add(a, _consts[106]))
	pM = *(*float64)(unsafe.Add(a, _consts[108]))
	gT = nV<<3 + base.I32_trunc_sat_f64_u(pM)
	gU = 2147483647
	if uint32(gT) < uint32(gU) {
		goto cm
	}
	gV = gU
cn:
	*(*int64)(unsafe.Add(a, uint32(d+gV))) = 35592393990239
	nW = 0
	gW = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = gW + 1
	gX = b + 144
	gY = (gW + 2) << 3
	cw = *(*int32)(unsafe.Add(a, _consts[107]))
	if gY <= cw {
		goto co
	}
	if cw != 0 {
		goto cp
	}
	aI = float64(4096)
cq:
	if base.F64_gt(aI, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(aI, float64(2.147483648e+09)) == 0 {
		goto S
	}
	gZ = base.I32_trunc_sat_f64_s(aI)
cr:
	y = gZ
cs:
	if y < gY {
		y = y << 1
		goto cs
	}
	if uint32(y) < 8193 {
		goto ct
	}
	nY = Fn1760(m, y, 0)
	a = m.M
	ap = nY
m:
	g1 = 2147483647
	if uint32(ap) < uint32(g1) {
		goto cu
	}
	cy = g1
cv:
	i7 = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(i7, float64(0)) != 0 {
		goto T
	}
	n6 = 0
	n7 = *(*int32)(unsafe.Add(a, _consts[106]))
	g2 = n7 << 3
	if g2 == n6 {
		goto T
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, g3+cy, g3+base.I32_trunc_sat_f64_u(i7), g2)
T:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	n8 = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(cy)
	*(*int32)(unsafe.Add(a, _consts[107])) = y
co:
	jr = 0
	*(*int64)(unsafe.Add(a, uint32(gX)+8)) = jr
	*(*int64)(unsafe.Add(a, uint32(gX))) = jr
	n9 = 0
	oa = *(*int32)(unsafe.Add(a, _consts[106]))
	pN = *(*float64)(unsafe.Add(a, _consts[108]))
	g4 = oa<<3 + base.I32_trunc_sat_f64_u(pN)
	g5 = 2147483647
	if uint32(g4) < uint32(g5) {
		goto cw
	}
	g6 = g5
cx:
	*(*int64)(unsafe.Add(a, uint32(d+g6))) = 52776558145536
	ob = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = g7 + 1
	g8 = b + 144
	g9 = (g7 + 2) << 3
	cz = *(*int32)(unsafe.Add(a, _consts[107]))
	if g9 <= cz {
		goto cy
	}
	if cz != 0 {
		goto cz
	}
	aJ = float64(4096)
cA:
	if base.F64_gt(aJ, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(aJ, float64(2.147483648e+09)) == 0 {
		goto U
	}
	ha = base.I32_trunc_sat_f64_s(aJ)
cB:
	z = ha
cC:
	if z < g9 {
		z = z << 1
		goto cC
	}
	if uint32(z) < 8193 {
		goto cD
	}
	od = Fn1760(m, z, 0)
	a = m.M
	aq = od
n:
	hc = 2147483647
	if uint32(aq) < uint32(hc) {
		goto cE
	}
	cB = hc
cF:
	i8 = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(i8, float64(0)) != 0 {
		goto V
	}
	ol = 0
	om = *(*int32)(unsafe.Add(a, _consts[106]))
	hd = om << 3
	if hd == ol {
		goto V
	}
	he = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, he+cB, he+base.I32_trunc_sat_f64_u(i8), hd)
V:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	on = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(cB)
	*(*int32)(unsafe.Add(a, _consts[107])) = z
cy:
	js = 0
	*(*int64)(unsafe.Add(a, uint32(g8)+8)) = js
	*(*int64)(unsafe.Add(a, uint32(g8))) = js
	oo = 0
	op = *(*int32)(unsafe.Add(a, _consts[106]))
	pO = *(*float64)(unsafe.Add(a, _consts[108]))
	hf = op<<3 + base.I32_trunc_sat_f64_u(pO)
	hg = 2147483647
	if uint32(hf) < uint32(hg) {
		goto cG
	}
	hh = hg
cH:
	*(*int64)(unsafe.Add(a, uint32(d+hh))) = 280371170180863
	oq = 0
	or = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = or + 1
	if l0 != 83 {
		e = 10
		goto a
	}
	hi = 10 + c
	os = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	pP = *(*float64)(unsafe.Add(a, _consts[108]))
	cD = base.I32_trunc_sat_f64_u(pP)
	hj = cC + cD
	X = c + 1
cI:
	cE = X << 3
	hk = hj + cE
	ot = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	if X <= c {
		cF = cE
		goto W
	}
	ar = cE
	hm = X + -1
cJ:
	hn = hj + ar
	ho = *(*int32)(unsafe.Add(a, uint32(hn+-8)))
	if ho <= hl {
		cF = ar
		goto W
	}
	hp = cD + ar
	hq = 2147483647
	if uint32(hp) < uint32(hq) {
		goto cK
	}
	hr = hq
cL:
	hs = cC + hr
	ou = *(*int32)(unsafe.Add(a, uint32(hn+-4)))
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = ou
	*(*int32)(unsafe.Add(a, uint32(hs))) = ho
	ht = ar + -8
	hu = hm + -1
	if c <= hu {
		ar = ht
		hm = hu
		goto cJ
	}
	cF = ht
W:
	hv = cF + cD
	hw = 2147483647
	if uint32(hv) < uint32(hw) {
		goto cM
	}
	hx = hw
cN:
	hy = cC + hx
	*(*int32)(unsafe.Add(a, uint32(hy)+4)) = ot
	*(*int32)(unsafe.Add(a, uint32(hy))) = hl
	hz = X + 1
	if hz < X {
		goto cO
	}
	cG = hz
cP:
	if cG < hi {
		X = cG
		goto cI
	}
	ov = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	pQ = *(*float64)(unsafe.Add(a, _consts[108]))
	be = base.I32_trunc_sat_f64_u(pQ)
	hA = bd + be
	bf = bd + (be + c<<3)
	Y = c
	hB = c
cQ:
	cH = Y << 3
	cI = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	hC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if Y <= c {
		goto X
	}
	hD = *(*int32)(unsafe.Add(a, uint32(hA+cH+-4)))
	if hD+1 < hC {
		goto X
	}
	if cI <= hD {
		as = Y
		goto Y
	}
	hE = cH + -8
	ow = *(*int32)(unsafe.Add(a, uint32(hA+hE)))
	hF = hE + be
	hG = 2147483647
	if uint32(hF) < uint32(hG) {
		goto cR
	}
	hH = hG
cS:
	hI = bd + hH
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(hI))) = ow
	as = Y
Y:
	hN = hB + 1
	if hN < hi {
		bf = bf + 8
		Y = as
		hB = hN
		goto cQ
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = as
	cJ = as - c
	cK = 1114111
	ox = 0
	oy = m.G0
	bg = oy - 16
	m.G0 = bg
	cL = *(*int32)(unsafe.Add(a, _consts[106]))
	if cJ < 1 {
		bj = ox
		cP = cL
		goto Z
	}
	oz = 0
	hO = *(*int32)(unsafe.Add(a, _consts[0]))
	pR = *(*float64)(unsafe.Add(a, _consts[108]))
	bh = hO + c<<3
	cM = c + 1
	cN = oz
	hP = cL
	cZ = pR
cT:
	hQ = base.I32_trunc_sat_f64_u(cZ)
	hR = *(*int32)(unsafe.Add(a, uint32(bh+hQ)))
	if hR <= cN {
		bi = hP
		ja = cZ
		hY = hQ
		goto cU
	}
	Fn861(m, bg, 1)
	a = m.M
	oA = 0
	oB = *(*int32)(unsafe.Add(a, _consts[106]))
	i9 = *(*float64)(unsafe.Add(a, _consts[108]))
	hS = base.I32_trunc_sat_f64_u(i9)
	hT = oB<<3 + hS
	hU = 2147483647
	if uint32(hT) < uint32(hU) {
		goto cV
	}
	hV = hU
cW:
	hW = hO + hV
	*(*int32)(unsafe.Add(a, uint32(hW)+4)) = hR + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = cN
	oC = 0
	oD = *(*int32)(unsafe.Add(a, _consts[106]))
	hX = oD + 1
	*(*int32)(unsafe.Add(a, _consts[106])) = hX
	bi = hX
	ja = i9
	hY = hS
cU:
	hZ = *(*int32)(unsafe.Add(a, uint32(bh+hY+4)))
	cO = hZ + 1
	if cK <= hZ {
		bj = cO
		cP = bi
		goto Z
	}
	if cM < cJ+c {
		bh = bh + 8
		cM = cM + 1
		cN = cO
		hP = bi
		cZ = ja
		goto cT
	}
	bj = cO
	cP = bi
Z:
	if cK < bj {
		h5 = cP
		goto cX
	}
	Fn861(m, bg, 1)
	a = m.M
	oE = 0
	oF = *(*int32)(unsafe.Add(a, _consts[0]))
	oG = *(*int32)(unsafe.Add(a, _consts[106]))
	pS = *(*float64)(unsafe.Add(a, _consts[108]))
	h0 = oG<<3 + base.I32_trunc_sat_f64_u(pS)
	h1 = 2147483647
	if uint32(h0) < uint32(h1) {
		goto cY
	}
	h2 = h1
cZ:
	h3 = oF + h2
	*(*int32)(unsafe.Add(a, uint32(h3)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(h3))) = bj
	oH = 0
	oI = *(*int32)(unsafe.Add(a, _consts[106]))
	h4 = oI + 1
	*(*int32)(unsafe.Add(a, _consts[106])) = h4
	h5 = h4
cX:
	m.G0 = bg + 16
	cQ = h5 - cL
	h6 = cQ << 3
	if h6 == 0 {
		goto c0
	}
	pT = *(*float64)(unsafe.Add(a, _consts[108]))
	h7 = d + base.I32_trunc_sat_f64_u(pT)
	h8 = 3
	base.MemoryCopy(m, h7+c<<(uint(h8)%32), h7+(cJ+c)<<(uint(h8)%32), h6)
c0:
	*(*int32)(unsafe.Add(a, _consts[106])) = cQ + c
	e = cQ
	goto a
aQ:
	dB = b + 144
	j9 = 0
	ka = *(*int32)(unsafe.Add(a, _consts[106]))
	dC = (ka + 1) << 3
	bA = *(*int32)(unsafe.Add(a, _consts[107]))
	if dC <= bA {
		goto c1
	}
	if bA != 0 {
		goto c2
	}
	au = float64(4096)
c3:
	if base.F64_gt(au, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(au, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	dD = base.I32_trunc_sat_f64_s(au)
c4:
	i = dD
c5:
	if i < dC {
		i = i << 1
		goto c5
	}
	if uint32(i) < 8193 {
		goto c6
	}
	kc = Fn1760(m, i, 0)
	a = m.M
	aa = kc
o:
	dF = 2147483647
	if uint32(aa) < uint32(dF) {
		goto c7
	}
	bC = dF
c8:
	iR = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(iR, float64(0)) != 0 {
		goto ab
	}
	kk = 0
	kl = *(*int32)(unsafe.Add(a, _consts[106]))
	dG = kl << 3
	if dG == kk {
		goto ab
	}
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dH+bC, dH+base.I32_trunc_sat_f64_u(iR), dG)
ab:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	km = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(bC)
	*(*int32)(unsafe.Add(a, _consts[107])) = i
c1:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = jd
	*(*int64)(unsafe.Add(a, uint32(dB))) = jd
	kn = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ko = *(*int32)(unsafe.Add(a, _consts[106]))
	pu = *(*float64)(unsafe.Add(a, _consts[108]))
	dI = ko<<3 + base.I32_trunc_sat_f64_u(pu)
	dJ = 2147483647
	if uint32(dI) < uint32(dJ) {
		goto c9
	}
	dK = dJ
da:
	*(*int64)(unsafe.Add(a, uint32(j+dK))) = 244813135920
	kp = 0
	dL = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = dL + 1
	dM = b + 144
	dN = (dL + 2) << 3
	bD = *(*int32)(unsafe.Add(a, _consts[107]))
	if dN <= bD {
		goto db
	}
	if bD != 0 {
		goto dc
	}
	av = float64(4096)
dd:
	if base.F64_gt(av, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(av, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	dO = base.I32_trunc_sat_f64_s(av)
de:
	k = dO
df:
	if k < dN {
		k = k << 1
		goto df
	}
	if uint32(k) < 8193 {
		goto dg
	}
	kr = Fn1760(m, k, 0)
	a = m.M
	ab = kr
p:
	dQ = 2147483647
	if uint32(ab) < uint32(dQ) {
		goto dh
	}
	bF = dQ
di:
	iS = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(iS, float64(0)) != 0 {
		goto ad
	}
	kz = 0
	kA = *(*int32)(unsafe.Add(a, _consts[106]))
	dR = kA << 3
	if dR == kz {
		goto ad
	}
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dS+bF, dS+base.I32_trunc_sat_f64_u(iS), dR)
ad:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	kB = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(bF)
	*(*int32)(unsafe.Add(a, _consts[107])) = k
db:
	je = 0
	*(*int64)(unsafe.Add(a, uint32(dM)+8)) = je
	*(*int64)(unsafe.Add(a, uint32(dM))) = je
	kC = 0
	kD = *(*int32)(unsafe.Add(a, _consts[106]))
	pv = *(*float64)(unsafe.Add(a, _consts[108]))
	dT = kD<<3 + base.I32_trunc_sat_f64_u(pv)
	dU = 2147483647
	if uint32(dT) < uint32(dU) {
		goto dj
	}
	dV = dU
dk:
	*(*int64)(unsafe.Add(a, uint32(j+dV))) = 386547056705
	kE = 0
	dW = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = dW + 1
	dX = b + 144
	dY = (dW + 2) << 3
	bG = *(*int32)(unsafe.Add(a, _consts[107]))
	if dY <= bG {
		goto dl
	}
	if bG != 0 {
		goto dm
	}
	aw = float64(4096)
dn:
	if base.F64_gt(aw, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(aw, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	dZ = base.I32_trunc_sat_f64_s(aw)
do:
	l = dZ
dp:
	if l < dY {
		l = l << 1
		goto dp
	}
	if uint32(l) < 8193 {
		goto dq
	}
	kG = Fn1760(m, l, 0)
	a = m.M
	ac = kG
q:
	d1 = 2147483647
	if uint32(ac) < uint32(d1) {
		goto dr
	}
	bI = d1
ds:
	iT = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(iT, float64(0)) != 0 {
		goto af
	}
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[106]))
	d2 = kP << 3
	if d2 == kO {
		goto af
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, d3+bI, d3+base.I32_trunc_sat_f64_u(iT), d2)
af:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	kQ = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(bI)
	*(*int32)(unsafe.Add(a, _consts[107])) = l
dl:
	jf = 0
	*(*int64)(unsafe.Add(a, uint32(dX)+8)) = jf
	*(*int64)(unsafe.Add(a, uint32(dX))) = jf
	kR = 0
	kS = *(*int32)(unsafe.Add(a, _consts[106]))
	pw = *(*float64)(unsafe.Add(a, _consts[108]))
	d4 = kS<<3 + base.I32_trunc_sat_f64_u(pw)
	d5 = 2147483647
	if uint32(d4) < uint32(d5) {
		goto dt
	}
	d6 = d5
du:
	*(*int64)(unsafe.Add(a, uint32(j+d6))) = 408021893215
	kT = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = d7 + 1
	d8 = b + 144
	d9 = (d7 + 2) << 3
	bJ = *(*int32)(unsafe.Add(a, _consts[107]))
	if d9 <= bJ {
		goto dv
	}
	if bJ != 0 {
		goto dw
	}
	ax = float64(4096)
dx:
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	ea = base.I32_trunc_sat_f64_s(ax)
dy:
	n = ea
dz:
	if n < d9 {
		n = n << 1
		goto dz
	}
	if uint32(n) < 8193 {
		goto dA
	}
	kV = Fn1760(m, n, 0)
	a = m.M
	ad = kV
r:
	ec = 2147483647
	if uint32(ad) < uint32(ec) {
		goto dB
	}
	bL = ec
dC:
	iU = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(iU, float64(0)) != 0 {
		goto ah
	}
	k3 = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[106]))
	ed = k4 << 3
	if ed == k3 {
		goto ah
	}
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ee+bL, ee+base.I32_trunc_sat_f64_u(iU), ed)
ah:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	k5 = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(bL)
	*(*int32)(unsafe.Add(a, _consts[107])) = n
dv:
	jg = 0
	*(*int64)(unsafe.Add(a, uint32(d8)+8)) = jg
	*(*int64)(unsafe.Add(a, uint32(d8))) = jg
	k6 = 0
	k7 = *(*int32)(unsafe.Add(a, _consts[106]))
	px = *(*float64)(unsafe.Add(a, _consts[108]))
	ef = k7<<3 + base.I32_trunc_sat_f64_u(px)
	eg = 2147483647
	if uint32(ef) < uint32(eg) {
		goto dD
	}
	eh = eg
dE:
	*(*int64)(unsafe.Add(a, uint32(j+eh))) = 523986010209
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = k9 + 1
	ei = 4
	ej = *(*int32)(unsafe.Add(a, _consts[110]))
	if ej&144 == k8 {
		J = ei
		goto ai
	}
	if ej&2 == 0 {
		J = ei
		goto ai
	}
	ek = b + 144
	la = 0
	lb = *(*int32)(unsafe.Add(a, _consts[106]))
	el = (lb + 1) << 3
	bM = *(*int32)(unsafe.Add(a, _consts[107]))
	if el <= bM {
		goto dF
	}
	if bM != 0 {
		goto dG
	}
	ay = float64(4096)
dH:
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto aj
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	em = base.I32_trunc_sat_f64_s(ay)
dI:
	o = em
dJ:
	if o < el {
		o = o << 1
		goto dJ
	}
	if uint32(o) < 8193 {
		goto dK
	}
	ld = Fn1760(m, o, 0)
	a = m.M
	ae = ld
s:
	eo = 2147483647
	if uint32(ae) < uint32(eo) {
		goto dL
	}
	bO = eo
dM:
	iV = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(iV, float64(0)) != 0 {
		goto ak
	}
	ll = 0
	lm = *(*int32)(unsafe.Add(a, _consts[106]))
	ep = lm << 3
	if ep == ll {
		goto ak
	}
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, eq+bO, eq+base.I32_trunc_sat_f64_u(iV), ep)
ak:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	ln = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(bO)
	*(*int32)(unsafe.Add(a, _consts[107])) = o
dF:
	jh = 0
	*(*int64)(unsafe.Add(a, uint32(ek)+8)) = jh
	*(*int64)(unsafe.Add(a, uint32(ek))) = jh
	lo = 0
	lp = *(*int32)(unsafe.Add(a, _consts[106]))
	py = *(*float64)(unsafe.Add(a, _consts[108]))
	er = lp<<3 + base.I32_trunc_sat_f64_u(py)
	es = 2147483647
	if uint32(er) < uint32(es) {
		goto dN
	}
	et = es
dO:
	*(*int64)(unsafe.Add(a, uint32(j+et))) = 1644972474751
	lq = 0
	eu = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = eu + 1
	ev = b + 144
	ew = (eu + 2) << 3
	bP = *(*int32)(unsafe.Add(a, _consts[107]))
	if ew <= bP {
		goto dP
	}
	if bP != 0 {
		goto dQ
	}
	az = float64(4096)
dR:
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto al
	}
	ex = base.I32_trunc_sat_f64_s(az)
dS:
	p = ex
dT:
	if p < ew {
		p = p << 1
		goto dT
	}
	if uint32(p) < 8193 {
		goto dU
	}
	ls = Fn1760(m, p, 0)
	a = m.M
	af = ls
t:
	ez = 2147483647
	if uint32(af) < uint32(ez) {
		goto dV
	}
	bR = ez
dW:
	iW = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_eq(iW, float64(0)) != 0 {
		goto am
	}
	lA = 0
	lB = *(*int32)(unsafe.Add(a, _consts[106]))
	eA = lB << 3
	if eA == lA {
		goto am
	}
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, eB+bR, eB+base.I32_trunc_sat_f64_u(iW), eA)
am:
	*(*int64)(unsafe.Add(a, _consts[109])) = 195
	lC = 0
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(bR)
	*(*int32)(unsafe.Add(a, _consts[107])) = p
dP:
	ji = 0
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = ji
	*(*int64)(unsafe.Add(a, uint32(ev))) = ji
	lD = 0
	lE = *(*int32)(unsafe.Add(a, _consts[106]))
	pz = *(*float64)(unsafe.Add(a, _consts[108]))
	eC = lE<<3 + base.I32_trunc_sat_f64_u(pz)
	eD = 2147483647
	if uint32(eC) < uint32(eD) {
		goto dX
	}
	eE = eD
dY:
	*(*int64)(unsafe.Add(a, uint32(j+eE))) = 36464272351530
	lF = 0
	lG = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = lG + 1
	J = 6
ai:
	if l0 != 87 {
		e = J
		goto a
	}
	eF = J + c
	if J < 2 {
		goto dZ
	}
	lH = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	pA = *(*float64)(unsafe.Add(a, _consts[108]))
	bT = base.I32_trunc_sat_f64_u(pA)
	eG = bS + bT
	K = c + 1
d0:
	bU = K << 3
	eH = eG + bU
	lI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if K <= c {
		bV = bU
		goto an
	}
	ag = bU
	eJ = K + -1
d1:
	eK = eG + ag
	eL = *(*int32)(unsafe.Add(a, uint32(eK+-8)))
	if eL <= eI {
		bV = ag
		goto an
	}
	eM = bT + ag
	eN = 2147483647
	if uint32(eM) < uint32(eN) {
		goto d2
	}
	eO = eN
d3:
	eP = bS + eO
	lJ = *(*int32)(unsafe.Add(a, uint32(eK+-4)))
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = lJ
	*(*int32)(unsafe.Add(a, uint32(eP))) = eL
	eQ = ag + -8
	eR = eJ + -1
	if c <= eR {
		ag = eQ
		eJ = eR
		goto d1
	}
	bV = eQ
an:
	eS = bV + bT
	eT = 2147483647
	if uint32(eS) < uint32(eT) {
		goto d4
	}
	eU = eT
d5:
	eV = bS + eU
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = lI
	*(*int32)(unsafe.Add(a, uint32(eV))) = eI
	eW = K + 1
	if eW < K {
		goto d6
	}
	bW = eW
d7:
	if bW < eF {
		K = bW
		goto d0
	}
dZ:
	if J < 1 {
		bZ = c
		goto d8
	}
	lK = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	pB = *(*float64)(unsafe.Add(a, _consts[108]))
	aW = base.I32_trunc_sat_f64_u(pB)
	eX = aV + aW
	aX = aV + (aW + c<<3)
	L = c
	eY = c
d9:
	bX = L << 3
	bY = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if L <= c {
		goto ao
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(eX+bX+-4)))
	if e0+1 < eZ {
		goto ao
	}
	if bY <= e0 {
		aY = L
		goto ap
	}
	e1 = bX + -8
	lL = *(*int32)(unsafe.Add(a, uint32(eX+e1)))
	e2 = e1 + aW
	e3 = 2147483647
	if uint32(e2) < uint32(e3) {
		goto ea
	}
	e4 = e3
eb:
	e5 = aV + e4
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e5))) = lL
	aY = L
ap:
	fa = eY + 1
	if fa < eF {
		aX = aX + 8
		L = aY
		eY = fa
		goto d9
	}
	bZ = aY
d8:
	*(*int32)(unsafe.Add(a, _consts[106])) = bZ
	b0 = bZ - c
	b1 = 1114111
	lM = 0
	lN = m.G0
	aZ = lN - 16
	m.G0 = aZ
	b2 = *(*int32)(unsafe.Add(a, _consts[106]))
	if b0 < 1 {
		a2 = lM
		b6 = b2
		goto aq
	}
	lO = 0
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	pC = *(*float64)(unsafe.Add(a, _consts[108]))
	a0 = fb + c<<3
	b3 = c + 1
	b4 = lO
	fc = b2
	cY = pC
ec:
	fd = base.I32_trunc_sat_f64_u(cY)
	fe = *(*int32)(unsafe.Add(a, uint32(a0+fd)))
	if fe <= b4 {
		a1 = fc
		iY = cY
		fl = fd
		goto ed
	}
	Fn861(m, aZ, 1)
	a = m.M
	lP = 0
	lQ = *(*int32)(unsafe.Add(a, _consts[106]))
	iX = *(*float64)(unsafe.Add(a, _consts[108]))
	ff = base.I32_trunc_sat_f64_u(iX)
	fg = lQ<<3 + ff
	fh = 2147483647
	if uint32(fg) < uint32(fh) {
		goto ee
	}
	fi = fh
ef:
	fj = fb + fi
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = fe + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = b4
	lR = 0
	lS = *(*int32)(unsafe.Add(a, _consts[106]))
	fk = lS + 1
	*(*int32)(unsafe.Add(a, _consts[106])) = fk
	a1 = fk
	iY = iX
	fl = ff
ed:
	fm = *(*int32)(unsafe.Add(a, uint32(a0+fl+4)))
	b5 = fm + 1
	if b1 <= fm {
		a2 = b5
		b6 = a1
		goto aq
	}
	if b3 < b0+c {
		a0 = a0 + 8
		b3 = b3 + 1
		b4 = b5
		fc = a1
		cY = iY
		goto ec
	}
	a2 = b5
	b6 = a1
aq:
	if b1 < a2 {
		fs = b6
		goto eg
	}
	Fn861(m, aZ, 1)
	a = m.M
	lT = 0
	lU = *(*int32)(unsafe.Add(a, _consts[0]))
	lV = *(*int32)(unsafe.Add(a, _consts[106]))
	pD = *(*float64)(unsafe.Add(a, _consts[108]))
	fn = lV<<3 + base.I32_trunc_sat_f64_u(pD)
	fo = 2147483647
	if uint32(fn) < uint32(fo) {
		goto eh
	}
	fp = fo
ei:
	fq = lU + fp
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(fq))) = a2
	lW = 0
	lX = *(*int32)(unsafe.Add(a, _consts[106]))
	fr = lX + 1
	*(*int32)(unsafe.Add(a, _consts[106])) = fr
	fs = fr
eg:
	m.G0 = aZ + 16
	b7 = fs - b2
	ft = b7 << 3
	if ft == 0 {
		goto ej
	}
	pE = *(*float64)(unsafe.Add(a, _consts[108]))
	fu = j + base.I32_trunc_sat_f64_u(pE)
	fv = 3
	base.MemoryCopy(m, fu+c<<(uint(fv)%32), fu+(b0+c)<<(uint(fv)%32), ft)
ej:
	*(*int32)(unsafe.Add(a, _consts[106])) = b7 + c
	e = b7
	goto a
aa:
	kb = Fn1747(m, au)
	a = m.M
	dD = kb
	goto c4
c2:
	au = base.F64_convert_i32_s(bA)
	goto c3
c6:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[64]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1)+uint32(_consts[2]))))
	bB = dE * 12
	D = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3])))
	kd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4])))
	if uint32(kd) <= uint32(D) {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3]))) = D + aP
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[5]))
	kg = 254
	*(*uint8)(unsafe.Add(a, uint32(kf+int32(uint32(D)>>4)))) = uint8(kg)
	if aP == ke {
		aa = D
		goto o
	}
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ki+D, kh, aP)
	aa = D
	goto o
ek:
	kj = Fn1760(m, aP, 0)
	a = m.M
	aa = kj
	goto o
c7:
	bC = aa
	goto c8
c9:
	dK = dI
	goto da
ac:
	kq = Fn1747(m, av)
	a = m.M
	dO = kq
	goto de
dc:
	av = base.F64_convert_i32_s(bD)
	goto dd
dg:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[64]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP<<1)+uint32(_consts[2]))))
	bE = dP * 12
	E = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[3])))
	ks = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4])))
	if uint32(ks) <= uint32(E) {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[3]))) = E + aQ
	kt = 0
	ku = *(*int32)(unsafe.Add(a, _consts[5]))
	kv = 254
	*(*uint8)(unsafe.Add(a, uint32(ku+int32(uint32(E)>>4)))) = uint8(kv)
	if aQ == kt {
		ab = E
		goto p
	}
	kw = 0
	kx = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kx+E, kw, aQ)
	ab = E
	goto p
el:
	ky = Fn1760(m, aQ, 0)
	a = m.M
	ab = ky
	goto p
dh:
	bF = ab
	goto di
dj:
	dV = dT
	goto dk
ae:
	kF = Fn1747(m, aw)
	a = m.M
	dZ = kF
	goto do
dm:
	aw = base.F64_convert_i32_s(bG)
	goto dn
dq:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[64]))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d0<<1)+uint32(_consts[2]))))
	bH = d0 * 12
	F = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[3])))
	kH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
	if uint32(kH) <= uint32(F) {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[3]))) = F + aR
	kI = 0
	kJ = *(*int32)(unsafe.Add(a, _consts[5]))
	kK = 254
	*(*uint8)(unsafe.Add(a, uint32(kJ+int32(uint32(F)>>4)))) = uint8(kK)
	if aR == kI {
		ac = F
		goto q
	}
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kM+F, kL, aR)
	ac = F
	goto q
em:
	kN = Fn1760(m, aR, 0)
	a = m.M
	ac = kN
	goto q
dr:
	bI = ac
	goto ds
dt:
	d6 = d4
	goto du
ag:
	kU = Fn1747(m, ax)
	a = m.M
	ea = kU
	goto dy
dw:
	ax = base.F64_convert_i32_s(bJ)
	goto dx
dA:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[64]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(eb<<1)+uint32(_consts[2]))))
	bK = eb * 12
	G = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	kW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	if uint32(kW) <= uint32(G) {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3]))) = G + aS
	kX = 0
	kY = *(*int32)(unsafe.Add(a, _consts[5]))
	kZ = 254
	*(*uint8)(unsafe.Add(a, uint32(kY+int32(uint32(G)>>4)))) = uint8(kZ)
	if aS == kX {
		ad = G
		goto r
	}
	k0 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, k1+G, k0, aS)
	ad = G
	goto r
en:
	k2 = Fn1760(m, aS, 0)
	a = m.M
	ad = k2
	goto r
dB:
	bL = ad
	goto dC
dD:
	eh = ef
	goto dE
aj:
	lc = Fn1747(m, ay)
	a = m.M
	em = lc
	goto dI
dG:
	ay = base.F64_convert_i32_s(bM)
	goto dH
dK:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[64]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(en<<1)+uint32(_consts[2]))))
	bN = en * 12
	H = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[3])))
	le = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[4])))
	if uint32(le) <= uint32(H) {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[3]))) = H + aT
	lf = 0
	lg = *(*int32)(unsafe.Add(a, _consts[5]))
	lh = 254
	*(*uint8)(unsafe.Add(a, uint32(lg+int32(uint32(H)>>4)))) = uint8(lh)
	if aT == lf {
		ae = H
		goto s
	}
	li = 0
	lj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, lj+H, li, aT)
	ae = H
	goto s
eo:
	lk = Fn1760(m, aT, 0)
	a = m.M
	ae = lk
	goto s
dL:
	bO = ae
	goto dM
dN:
	et = er
	goto dO
al:
	lr = Fn1747(m, az)
	a = m.M
	ex = lr
	goto dS
dQ:
	az = base.F64_convert_i32_s(bP)
	goto dR
dU:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[64]))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ey<<1)+uint32(_consts[2]))))
	bQ = ey * 12
	I = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3])))
	lt = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4])))
	if uint32(lt) <= uint32(I) {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3]))) = I + aU
	lu = 0
	lv = *(*int32)(unsafe.Add(a, _consts[5]))
	lw = 254
	*(*uint8)(unsafe.Add(a, uint32(lv+int32(uint32(I)>>4)))) = uint8(lw)
	if aU == lu {
		af = I
		goto t
	}
	lx = 0
	ly = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ly+I, lx, aU)
	af = I
	goto t
ep:
	lz = Fn1760(m, aU, 0)
	a = m.M
	af = lz
	goto t
dV:
	bR = af
	goto dW
dX:
	eE = eC
	goto dY
d2:
	eO = eM
	goto d3
d4:
	eU = eS
	goto d5
d6:
	bW = 2147483647
	goto d7
ao:
	e6 = bX + aW
	e7 = 2147483647
	if uint32(e6) < uint32(e7) {
		goto eq
	}
	e8 = e7
er:
	e9 = aV + e8
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e9))) = eZ
	aY = L + 1
	goto ap
ea:
	e4 = e2
	goto eb
eq:
	e8 = e6
	goto er
ee:
	fi = fg
	goto ef
eh:
	fp = fn
	goto ei
C:
	l1 = Fn1747(m, aA)
	a = m.M
	fy = l1
	goto a9
a7:
	aA = base.F64_convert_i32_s(b8)
	goto a8
bb:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[64]))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(fz<<1)+uint32(_consts[2]))))
	b9 = fz * 12
	N = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[3])))
	l3 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[4])))
	if uint32(l3) <= uint32(N) {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[3]))) = N + a3
	l4 = 0
	l5 = *(*int32)(unsafe.Add(a, _consts[5]))
	l6 = 254
	*(*uint8)(unsafe.Add(a, uint32(l5+int32(uint32(N)>>4)))) = uint8(l6)
	if a3 == l4 {
		ah = N
		goto e
	}
	l7 = 0
	l8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, l8+N, l7, a3)
	ah = N
	goto e
es:
	l9 = Fn1760(m, a3, 0)
	a = m.M
	ah = l9
	goto e
bc:
	ca = ah
	goto bd
be:
	fF = fD
	goto bf
E:
	mg = Fn1747(m, aB)
	a = m.M
	fJ = mg
	goto bj
bh:
	aB = base.F64_convert_i32_s(cb)
	goto bi
bl:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[64]))))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(fK<<1)+uint32(_consts[2]))))
	cc = fK * 12
	O = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[3])))
	mi = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[4])))
	if uint32(mi) <= uint32(O) {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[3]))) = O + a4
	mj = 0
	mk = *(*int32)(unsafe.Add(a, _consts[5]))
	ml = 254
	*(*uint8)(unsafe.Add(a, uint32(mk+int32(uint32(O)>>4)))) = uint8(ml)
	if a4 == mj {
		ai = O
		goto f
	}
	mm = 0
	mn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, mn+O, mm, a4)
	ai = O
	goto f
et:
	mo = Fn1760(m, a4, 0)
	a = m.M
	ai = mo
	goto f
bm:
	cd = ai
	goto bn
bo:
	fQ = fO
	goto bp
G:
	mv = Fn1747(m, aC)
	a = m.M
	fU = mv
	goto bt
br:
	aC = base.F64_convert_i32_s(ce)
	goto bs
bv:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[64]))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(fV<<1)+uint32(_consts[2]))))
	cf = fV * 12
	P = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[3])))
	mx = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[4])))
	if uint32(mx) <= uint32(P) {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[3]))) = P + a5
	my = 0
	mz = *(*int32)(unsafe.Add(a, _consts[5]))
	mA = 254
	*(*uint8)(unsafe.Add(a, uint32(mz+int32(uint32(P)>>4)))) = uint8(mA)
	if a5 == my {
		aj = P
		goto g
	}
	mB = 0
	mC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, mC+P, mB, a5)
	aj = P
	goto g
eu:
	mD = Fn1760(m, a5, 0)
	a = m.M
	aj = mD
	goto g
bw:
	cg = aj
	goto bx
by:
	f1 = fZ
	goto bz
I:
	mK = Fn1747(m, aD)
	a = m.M
	f5 = mK
	goto bD
bB:
	aD = base.F64_convert_i32_s(ch)
	goto bC
bF:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[64]))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(f6<<1)+uint32(_consts[2]))))
	ci = f6 * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[3])))
	mM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[4])))
	if uint32(mM) <= uint32(Q) {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[3]))) = Q + a6
	mN = 0
	mO = *(*int32)(unsafe.Add(a, _consts[5]))
	mP = 254
	*(*uint8)(unsafe.Add(a, uint32(mO+int32(uint32(Q)>>4)))) = uint8(mP)
	if a6 == mN {
		ak = Q
		goto h
	}
	mQ = 0
	mR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, mR+Q, mQ, a6)
	ak = Q
	goto h
ev:
	mS = Fn1760(m, a6, 0)
	a = m.M
	ak = mS
	goto h
bG:
	cj = ak
	goto bH
bI:
	gc = ga
	goto bJ
K:
	mZ = Fn1747(m, aE)
	a = m.M
	gg = mZ
	goto bN
bL:
	aE = base.F64_convert_i32_s(ck)
	goto bM
bP:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[64]))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(gh<<1)+uint32(_consts[2]))))
	cl = gh * 12
	R = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[3])))
	m1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[4])))
	if uint32(m1) <= uint32(R) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[3]))) = R + a7
	m2 = 0
	m3 = *(*int32)(unsafe.Add(a, _consts[5]))
	m4 = 254
	*(*uint8)(unsafe.Add(a, uint32(m3+int32(uint32(R)>>4)))) = uint8(m4)
	if a7 == m2 {
		al = R
		goto i
	}
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, m6+R, m5, a7)
	al = R
	goto i
ew:
	m7 = Fn1760(m, a7, 0)
	a = m.M
	al = m7
	goto i
bQ:
	cm = al
	goto bR
bS:
	gn = gl
	goto bT
M:
	ne = Fn1747(m, aF)
	a = m.M
	gs = ne
	goto bX
bV:
	aF = base.F64_convert_i32_s(cn)
	goto bW
bZ:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[64]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(gt<<1)+uint32(_consts[2]))))
	co = gt * 12
	S = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[3])))
	ng = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[4])))
	if uint32(ng) <= uint32(S) {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[3]))) = S + a8
	nh = 0
	ni = *(*int32)(unsafe.Add(a, _consts[5]))
	nj = 254
	*(*uint8)(unsafe.Add(a, uint32(ni+int32(uint32(S)>>4)))) = uint8(nj)
	if a8 == nh {
		am = S
		goto j
	}
	nk = 0
	nl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, nl+S, nk, a8)
	am = S
	goto j
ex:
	nm = Fn1760(m, a8, 0)
	a = m.M
	am = nm
	goto j
b0:
	cp = am
	goto b1
b2:
	gz = gx
	goto b3
O:
	nt = Fn1747(m, aG)
	a = m.M
	gD = nt
	goto b7
b5:
	aG = base.F64_convert_i32_s(cq)
	goto b6
b9:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[64]))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(gE<<1)+uint32(_consts[2]))))
	cr = gE * 12
	T = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[3])))
	nv = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4])))
	if uint32(nv) <= uint32(T) {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[3]))) = T + a9
	nw = 0
	nx = *(*int32)(unsafe.Add(a, _consts[5]))
	ny = 254
	*(*uint8)(unsafe.Add(a, uint32(nx+int32(uint32(T)>>4)))) = uint8(ny)
	if a9 == nw {
		an = T
		goto k
	}
	nz = 0
	nA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, nA+T, nz, a9)
	an = T
	goto k
ey:
	nB = Fn1760(m, a9, 0)
	a = m.M
	an = nB
	goto k
ca:
	cs = an
	goto cb
cc:
	gK = gI
	goto cd
Q:
	nI = Fn1747(m, aH)
	a = m.M
	gO = nI
	goto ch
cf:
	aH = base.F64_convert_i32_s(ct)
	goto cg
cj:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[64]))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(gP<<1)+uint32(_consts[2]))))
	cu = gP * 12
	U = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[3])))
	nK = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[4])))
	if uint32(nK) <= uint32(U) {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[3]))) = U + ba
	nL = 0
	nM = *(*int32)(unsafe.Add(a, _consts[5]))
	nN = 254
	*(*uint8)(unsafe.Add(a, uint32(nM+int32(uint32(U)>>4)))) = uint8(nN)
	if ba == nL {
		ao = U
		goto l
	}
	nO = 0
	nP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, nP+U, nO, ba)
	ao = U
	goto l
ez:
	nQ = Fn1760(m, ba, 0)
	a = m.M
	ao = nQ
	goto l
ck:
	cv = ao
	goto cl
cm:
	gV = gT
	goto cn
S:
	nX = Fn1747(m, aI)
	a = m.M
	gZ = nX
	goto cr
cp:
	aI = base.F64_convert_i32_s(cw)
	goto cq
ct:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[64]))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(g0<<1)+uint32(_consts[2]))))
	cx = g0 * 12
	V = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3])))
	nZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[4])))
	if uint32(nZ) <= uint32(V) {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3]))) = V + bb
	n0 = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[5]))
	n2 = 254
	*(*uint8)(unsafe.Add(a, uint32(n1+int32(uint32(V)>>4)))) = uint8(n2)
	if bb == n0 {
		ap = V
		goto m
	}
	n3 = 0
	n4 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, n4+V, n3, bb)
	ap = V
	goto m
eA:
	n5 = Fn1760(m, bb, 0)
	a = m.M
	ap = n5
	goto m
cu:
	cy = ap
	goto cv
cw:
	g6 = g4
	goto cx
U:
	oc = Fn1747(m, aJ)
	a = m.M
	ha = oc
	goto cB
cz:
	aJ = base.F64_convert_i32_s(cz)
	goto cA
cD:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[64]))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(hb<<1)+uint32(_consts[2]))))
	cA = hb * 12
	W = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	oe = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[4])))
	if uint32(oe) <= uint32(W) {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3]))) = W + bc
	of = 0
	og = *(*int32)(unsafe.Add(a, _consts[5]))
	oh = 254
	*(*uint8)(unsafe.Add(a, uint32(og+int32(uint32(W)>>4)))) = uint8(oh)
	if bc == of {
		aq = W
		goto n
	}
	oi = 0
	oj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, oj+W, oi, bc)
	aq = W
	goto n
eB:
	ok = Fn1760(m, bc, 0)
	a = m.M
	aq = ok
	goto n
cE:
	cB = aq
	goto cF
cG:
	hh = hf
	goto cH
cK:
	hr = hp
	goto cL
cM:
	hx = hv
	goto cN
cO:
	cG = 2147483647
	goto cP
X:
	hJ = cH + be
	hK = 2147483647
	if uint32(hJ) < uint32(hK) {
		goto eC
	}
	hL = hK
eD:
	hM = bd + hL
	*(*int32)(unsafe.Add(a, uint32(hM)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(hM))) = hC
	as = Y + 1
	goto Y
cR:
	hH = hF
	goto cS
eC:
	hL = hJ
	goto eD
cV:
	hV = hT
	goto cW
cY:
	h2 = h0
	goto cZ
y:
	ib = ia
	goto aS
aR:
	oR = 0
	oS = *(*int32)(unsafe.Add(a, _consts[0]))
	pW = *(*float64)(unsafe.Add(a, _consts[114]))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(oS+base.I32_trunc_sat_f64_u(pW)+bk)+4)))
	ia = oT
	goto y
c:
	return 0
z:
	ie = id
	goto aU
aT:
	o3 = 0
	o4 = *(*int32)(unsafe.Add(a, _consts[0]))
	pZ = *(*float64)(unsafe.Add(a, _consts[114]))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(o4+base.I32_trunc_sat_f64_u(pZ)+bl)+4)))
	id = o5
	goto z
ar:
	o9 = 0
	pa = *(*int32)(unsafe.Add(a, _consts[0]))
	pb = *(*int32)(unsafe.Add(a, uint32(pa+in)))
	g = base.B2i32(pb == o9)
	goto b
A:
	cR = 0
	if ik != 1 {
		g = cR
		goto b
	}
	if ij&-129 != 67 {
		g = cR
		goto b
	}
	p4 = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_ne(p4, float64(0)) != 0 {
		g = cR
		goto b
	}
	p5 = *(*float64)(unsafe.Add(a, uint32(B)))
	im = base.I32_trunc_sat_f64_u(p5)
	if im != 0 {
		in = im
		goto ar
	}
	g = 1
	goto b
aX:
	p3 = *(*float64)(unsafe.Add(a, uint32(A)))
	il = base.I32_trunc_sat_f64_u(p3)
	if il != 0 {
		in = il
		goto ar
	}
	g = 1
	goto b
B:
	Fn861(m, bm, 1)
	a = m.M
	pj = 0
	pk = *(*int32)(unsafe.Add(a, _consts[106]))
	p7 = *(*float64)(unsafe.Add(a, _consts[108]))
	iD = base.I32_trunc_sat_f64_u(p7)
	iE = pk<<3 + iD
	iF = 2147483647
	if uint32(iE) < uint32(iF) {
		goto eE
	}
	iG = iF
eF:
	iH = bn + iG
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(iH))) = iC
	pl = 0
	pm = *(*int32)(unsafe.Add(a, _consts[106]))
	iI = pm + 1
	*(*int32)(unsafe.Add(a, _consts[106])) = iI
	iJ = iD
	iK = iI
	goto a3
a0:
	ix = iv
	goto a1
eE:
	iG = iE
	goto eF
}
func Fn770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, ah, bn, bo, f, bp, bq, S, T, br, q, U, bs, c, V, W float64
	var bt, r, ai, bu, X, bv, d, bw, bx, by, aj float64
	var w, ak, x, al, am, bz, bA, an, Y, i, ao, bB, bC, bD, bE, j int64
	var s, ap, bF, bG, bH, Z, k, aq, bI, bJ, bK, bL, l, bM, bN, n int64
	var ar, bO, bP, bQ, as, bR, bS, bT, bU, at, au, t, av, bV, aw, ax int64
	var bW, b, y, bX, ay, az, aA, aB, bY, bZ, b0, aC, b1, b2, aD, aE int32
	var aF, u, aG, aH, aa, z, b3, b4, b5, b6, A, b7, aI, B, aJ, b8 int32
	var b9, aK, aL, ab, C, ca, cb, cc, cd, D, ce, aM, E, aN, cf, aO int32
	var aP, ac, F, cg, ch, ci, cj, G, ck, aQ, H, aR, cl, aS, aT, ad int32
	var I, cm, cn, co, cp, J, cq, aU, K, aV, cr, cs, ct, cu, cv, cw int32
	var cx, aW, aX, e, o, aY, p, aZ, g, cy, cz, a0, cA, L, cB, cC int32
	var cD, a1, cE, a2, a3, ae, a4, a5, af, N, cF, cG, cH, cI, v, cJ int32
	var a6, O, a7, a8, h, P, a9, cK, cL, ba, cM, cN, ag, cO, cP, cQ int32
	var bb, cR, bc, bd, Q, cS, cT, be, bf, cU, cV, cW, bg, bh, bi, bj int32
	var cX, bk, cY, bl, bm, cZ int32
	_, _, _ = bX, cu, cX
	R = float64(0)
	w = 0
	bW = m.G0
	b = bW - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[117])) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = base.B2i32(y == 67)
	if y == 67 {
		goto q
	}
	ah = R
r:
	*(*float64)(unsafe.Add(a, _consts[113])) = ah
	if y == 67 {
		goto s
	}
	ay = 195
t:
	*(*int32)(unsafe.Add(a, _consts[118])) = ay
	if y == 67 {
		goto u
	}
	ak = 195
v:
	*(*int64)(unsafe.Add(a, _consts[119])) = ak
	bn = *(*float64)(unsafe.Add(a, uint32(l0)))
	az = base.I32_trunc_sat_f64_u(bn)
	*(*float64)(unsafe.Add(a, _consts[114])) = base.F64_convert_i32_u(az)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	bo = *(*float64)(unsafe.Add(a, uint32(l0)))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)))
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	aA = Fn1863(m, b+240, b+224)
	a = m.M
	if aA != 2 {
		aC = aA
		goto w
	}
	if am == 2 {
		goto h
	}
	if am&4294967167 != 67 {
		goto h
	}
	aB = base.I32_trunc_sat_f64_u(bo)
	if aB == 0 {
		f = R
		goto i
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+aB)))
	aC = base.B2i32(b0 == bY)
w:
	if aC != 0 {
		f = R
		goto i
	}
h:
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+az)))
	f = base.F64_convert_i32_s(b2)
i:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aF = base.I32_trunc_sat_f64_s(f)
x:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = aF
	*(*int32)(unsafe.Add(a, _consts[110])) = l1
	*(*int32)(unsafe.Add(a, _consts[111])) = u
	*(*int32)(unsafe.Add(a, _consts[120])) = u
	*(*int32)(unsafe.Add(a, _consts[121])) = u
	*(*int32)(unsafe.Add(a, _consts[122])) = u
	*(*int32)(unsafe.Add(a, _consts[106])) = u
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[2]))))
	aa = aG * 12
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	if uint32(b3) <= uint32(z) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3]))) = z + aH
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	b5 = 72
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(z)>>4)))) = uint8(b5)
	A = z
z:
	b7 = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aI + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 8
	aJ = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(B))) = u
	base.MemoryFill(m, aI+aJ, int32(0), int32(64))
	b8 = 8
	*(*int64)(unsafe.Add(a, _consts[124])) = 72
	b9 = 0
	*(*float64)(unsafe.Add(a, _consts[125])) = base.F64_convert_i32_u(A)
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[2]))))
	ab = aK * 12
	C = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	if uint32(ca) <= uint32(C) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3]))) = C + aL
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	cc = 72
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(C)>>4)))) = uint8(cc)
	D = C
B:
	ce = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aM + D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b8
	aN = D + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	base.MemoryFill(m, aM+aN, int32(0), int32(64))
	*(*int64)(unsafe.Add(a, _consts[126])) = 72
	cf = 0
	*(*float64)(unsafe.Add(a, _consts[127])) = base.F64_convert_i32_u(D)
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[2]))))
	ac = aO * 12
	F = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	if uint32(cg) <= uint32(F) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3]))) = F + aP
	ch = *(*int32)(unsafe.Add(a, _consts[5]))
	ci = 72
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(F)>>4)))) = uint8(ci)
	G = F
D:
	ck = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aQ + G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aR = G + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	base.MemoryFill(m, aQ+aR, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[128])) = 72
	cl = 0
	*(*float64)(unsafe.Add(a, _consts[129])) = base.F64_convert_i32_u(G)
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[2]))))
	ad = aS * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	if uint32(cm) <= uint32(I) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3]))) = I + aT
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	co = 72
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(I)>>4)))) = uint8(co)
	J = I
F:
	cq = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aU + J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	aV = J + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	base.MemoryFill(m, aU+aV, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[130])) = 72
	*(*float64)(unsafe.Add(a, _consts[131])) = base.F64_convert_i32_u(J)
	Fn771(m, b+416)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn860(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[111]))
	cw = *(*int32)(unsafe.Add(a, _consts[112]))
	if cv < cw {
		goto G
	}
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	cx = 0
	bp = *(*float64)(unsafe.Add(a, _consts[129]))
	aW = base.I32_trunc_sat_f64_u(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aW)
	bq = *(*float64)(unsafe.Add(a, _consts[125]))
	aX = base.I32_trunc_sat_f64_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aX)
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = e + aW
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if aY == cx {
		goto H
	}
	p = e + aX
	aZ = aY
	S = float64(0)
	g = 0
I:
	if base.F64_ne(S, base.F64_convert_i32_u(g)) != 0 {
		goto J
	}
	T = float64(0)
	Y = 0
	if uint32(aZ) <= uint32(g) {
		q = T
		j = Y
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cy) <= uint32(g) {
		q = T
		j = Y
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+cz+g<<3)))
	if i == 0 {
		q = T
		j = Y
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	q = base.F64_reinterpret_i64(i)
	j = 1
b:
	L = g | 1
	if g == 2147483646 {
		goto L
	}
	U = float64(0)
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(cB) <= uint32(L) {
		c = U
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cC) <= uint32(L) {
		c = U
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+cD+L<<3)))
	if s == 0 {
		c = U
		goto c
	}
	if 18444492273895866367 < uint64(s) {
		goto M
	}
	c = base.F64_reinterpret_i64(s)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ae = base.I32_trunc_sat_f64_s(c)
N:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[2]))))
	af = a4 * 12
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	cF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(cF) <= uint32(N) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = N + a5
	cG = *(*int32)(unsafe.Add(a, _consts[5]))
	cH = 72
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(N)>>4)))) = uint8(cH)
	v = N
P:
	cJ = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = a6 + v
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	a7 = v + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, a6+a7, int32(0), int32(32))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a8 == 0 {
		goto Q
	}
	h = 0
	V = float64(0)
	P = e
	a9 = a8
R:
	if h == 2147483647 {
		goto l
	}
	if base.F64_ne(V, base.F64_convert_i32_u(h)) != 0 {
		goto l
	}
	W = float64(0)
	Z = 0
	if uint32(a9) <= uint32(h) {
		r = W
		l = Z
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cK) <= uint32(h) {
		r = W
		l = Z
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = *(*int64)(unsafe.Add(a, uint32(P+cL)))
	if k == 0 {
		r = W
		l = Z
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto S
	}
	r = base.F64_reinterpret_i64(k)
	l = 1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	bM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	cN = Fn1850(m, b+112, b+96)
	a = m.M
	if cN == 0 {
		goto T
	}
	ag = h + 1
	if h == 2147483646 {
		goto U
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cO) <= uint32(ag) {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cP) <= uint32(ag) {
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = *(*int64)(unsafe.Add(a, uint32(P+cQ+8)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
g:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
W:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	Fn1842(m, b+416, v, b+48)
	a = m.M
T:
	bc = h + 3
	ai = base.F64_convert_i32_u(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(ai, base.F64_convert_i32_u(bd)) != 0 {
		h = bc
		V = ai
		P = P + 24
		a9 = bd
		goto R
	}
Q:
	Q = e + v
	cS = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch cS {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	cX = 0
	bx = *(*float64)(unsafe.Add(a, _consts[132]))
	by = *(*float64)(unsafe.Add(a, _consts[131]))
	bk = base.I32_trunc_sat_f64_u(by)
	cY = *(*int32)(unsafe.Add(a, uint32(e+bk)))
	*(*int32)(unsafe.Add(a, uint32(e+ae*24+base.I32_trunc_sat_f64_u(bx))+4)) = cY
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(v)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	bV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	Fn1842(m, b+416, bk, b+16)
	a = m.M
Z:
	bl = g + 2
	aj = base.F64_convert_i32_u(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(aj, base.F64_convert_i32_u(bm)) != 0 {
		aZ = bm
		S = aj
		g = bl
		goto I
	}
H:
	m.G0 = b + 432
	return cs
q:
	ah = float64(1)
	goto r
s:
	ay = 67
	goto t
u:
	ak = 67
	goto v
j:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aa
	}
	aD = 2147483647
ab:
	if base.F64_ne(f, f) != 0 {
		goto ac
	}
	aE = aD
ad:
	aF = aE
	goto x
aa:
	aD = -2147483648
	goto ab
ac:
	aE = 0
	goto ad
y:
	b6 = Fn1760(m, aH, 72)
	a = m.M
	A = b6
	goto z
A:
	cd = Fn1760(m, aL, 72)
	a = m.M
	D = cd
	goto B
C:
	cj = Fn1760(m, aP, 72)
	a = m.M
	G = cj
	goto D
E:
	cp = Fn1760(m, aT, 72)
	a = m.M
	J = cp
	goto F
a:
	return 0
G:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = 4673898585350209536
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn749(m, b, b)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	br = *(*float64)(unsafe.Add(a, uint32(b)+416))
	q = br
	j = bE
	goto b
J:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = S
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	bB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	bD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	Fn789(m, b+416, b+208, b+192)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto m
K:
	if i&4398046511104 != 0 {
		a0 = b + 416
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto m
	}
	q = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	j = int64(uint64(i)>>43) & 255
	goto b
n:
	bs = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = bs
	goto c
L:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	bF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	bH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	Fn789(m, b+416, b+176, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto n
M:
	if s&4398046511104 != 0 {
		a1 = b + 416
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto n
	}
	c = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto c
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ae
	}
	a2 = 2147483647
af:
	if base.F64_ne(c, c) != 0 {
		goto ag
	}
	a3 = a2
ah:
	ae = a3
	goto N
ae:
	a2 = -2147483648
	goto af
ag:
	a3 = 0
	goto ah
O:
	cI = Fn1760(m, a5, 72)
	a = m.M
	v = cI
	goto P
o:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+416))
	r = bt
	l = bL
	goto d
l:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = V
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	bI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	bK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	Fn789(m, b+416, b+144, b+128)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto o
S:
	if k&4398046511104 != 0 {
		ba = b + 416
		*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	r = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	l = int64(uint64(k)>>43) & 255
	goto d
f:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	goto g
U:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ag)
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	bO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	Fn789(m, b+352, b+80, b+64)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto W
V:
	if n&4398046511104 != 0 {
		bb = b + 416
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
Y:
	be = e + ae*24
	bf = 0
	bu = *(*float64)(unsafe.Add(a, _consts[132]))
	*(*uint8)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(bu))+1)) = uint8(bf)
	X = float64(0)
	cU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cU == bf {
		d = X
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if cV == 0 {
		d = X
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+cW)))
	if t == 0 {
		d = X
		goto e
	}
	if 18444492273895866367 < uint64(t) {
		goto ai
	}
	d = base.F64_reinterpret_i64(t)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	bj = base.I32_trunc_sat_f64_s(d)
aj:
	bw = *(*float64)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(bw))+4)) = bj + 1
	goto Z
X:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = 4673907381443231744
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn749(m, b, b+32)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if t&4398046511104 != 0 {
		bg = b + 416
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		bv = *(*float64)(unsafe.Add(a, uint32(b)+416))
		d = bv
		goto e
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto e
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ak
	}
	bh = 2147483647
al:
	if base.F64_ne(d, d) != 0 {
		goto am
	}
	bi = bh
an:
	bj = bi
	goto aj
ak:
	bh = -2147483648
	goto al
am:
	bi = 0
	goto an
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, bE, bF, f, bG, bH, bI, bJ, bK, am, bL, bM, bN, bO, an, ao int64
	var bP, bQ, ap, bR, bS, bT, bU, bV, bW, l, aq, bX, bY, ar, as, bZ int64
	var b0, b1, b2, b3 int64
	var b4, b, b5, b6, v, K, at, i, w, L, au, av, aw, ax, N, ay int32
	var O, n, az, aA, aB, aC, x, P, o, aD, aE, aF, Q, R, aG, aH int32
	var aI, aJ, aK, b7, S, y, aL, aM, b8, aN, z, T, b9, aO, U, aP int32
	var aQ, p, aR, aS, g, aT, c, d, A, ca, V, q, aU, aV, aW, aX int32
	var B, aY, cb, cc, aZ, a0, r, W, cd, a1, ce, a2, a3, cf, a4, C int32
	var cg, X, Y, D, a5, a6, ch, E, Z, F, ci, a7, s, a8, a9, cj int32
	var ba, bb, ck, bc, aa, cl, cm, bd, ab, be, bf, t, bg, cn, co, ac int32
	var ad, ae, cp, bh, cq, j, cr, bi, cs, ct, cu, G, af, cv, cw, bj int32
	var bk, bl, bm, bn, H, cx, ag, ah, cy, bo, bp, cz, I, bq, cA, br int32
	var bs, cB, bt, bu, ai, cC, J, h, bv, bw, bx, aj, cD, cE, cF, cG int32
	var cH, cI, by, bz, ak, cJ, cK, bA, bB int32
	var cL, e, bC, cM, u, k, bD, cN float64
	al = 0
	b4 = m.G0
	b = b4 - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b5 != 9 {
		goto g
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	Fn993(m, b+288, b+224)
	a = m.M
	cL = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(cL) != 0 {
		goto g
	}
	Fn714(m, b+240, 9)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+240))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(f)
	if v == 5 {
		g = 0
		goto h
	}
	K = base.I32_trunc_sat_f64_u(e)
	at = 2147483647
	if uint32(K) < uint32(at) {
		goto p
	}
	i = at
q:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(w+K)))
	if v != 67 {
		goto r
	}
	au = 1
	av = L << (uint(au) % 32)
	if au <= av {
		goto s
	}
	p = 374761393
f:
	aR = (int32(uint32(p)>>15) ^ p) * -2048144777
	aS = (int32(uint32(aR)>>13) ^ aR) * -1028477379
	g = int32(uint32(aS)>>16) ^ aS
h:
	aT = base.I32_trunc_sat_f64_u(bC)
	if aT == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + aT
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if A != 0 {
		goto t
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = bC
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	V = ca * 20
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = V + q
	if v != 5 {
		goto u
	}
	if V < 1 {
		goto a
	}
	aV = base.I32_trunc_sat_f64_u(e)
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto v
	}
	aX = aW
w:
	B = q
x:
	aY = c + B
	cb = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if cb != aX {
		goto y
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aY+18))))
	if cc&255 == 5 {
		j = B
		goto c
	}
y:
	aZ = B + 20
	if aZ < aU {
		B = aZ
		goto x
	}
a:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn789(m, l0, b+16, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto e
	}
b:
	m.G0 = b + 304
	return
r:
	S = L + i
	if L < 4 {
		z = i
		T = 374761393
		goto z
	}
	y = i
	aL = 374761393
A:
	aM = y + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(w+4+y)))
	aN = base.I32_rotl(b8*-1028477379+aL, int32(17)) * 668265263
	if y+8 <= S {
		y = aM
		aL = aN
		goto A
	}
	z = aM
	T = aN
z:
	if S == z {
		U = T
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(w+z)+4))
	aO = -1
	U = base.I32_rotl(b9&int32(int64(aO<<(uint((S-z)<<3)%32))^int64(aO))*-1028477379+T, int32(17)) * 668265263
B:
	aP = (int32(uint32(U)>>15) ^ U) * -2048144777
	aQ = (int32(uint32(aP)>>13) ^ aP) * -1028477379
	g = int32(uint32(aQ)>>16) ^ aQ
	goto h
g:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bJ
	Fn789(m, l0, b+208, b+192)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		goto b
	}
e:
	return
p:
	i = K
	goto q
s:
	aw = av + i
	ax = 0
	N = ax
	ay = ax
	O = 374761393
	n = i + 2
C:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(w+n+2))))
	aA = int32(int64(az&255<<(uint(N)%32)) | int64(ay))
	aB = N + 8
	if aB != 32 {
		x = aB
		P = aA
		o = O
		goto D
	}
	aC = 0
	x = aC
	P = aC
	o = base.I32_rotl(aA*-1028477379+O, int32(17)) * 668265263
D:
	aD = int32(uint32(az) >> 8)
	if aD == 0 {
		Q = x
		R = P
		goto E
	}
	aE = int32(int64(aD<<(uint(x)%32)) | int64(P))
	aF = x + 8
	if aF == 32 {
		goto F
	}
	Q = aF
	R = aE
E:
	if aw <= n {
		goto G
	}
	aI = Q
	aJ = R
	aK = o
H:
	N = aI
	ay = aJ
	O = aK
	n = n + 2
	goto C
G:
	if Q == 0 {
		p = o
		goto f
	}
	p = base.I32_rotl(R*-1028477379+o, int32(17)) * 668265263
	goto f
F:
	aG = base.I32_rotl(aE*-1028477379+o, int32(17)) * 668265263
	aH = 0
	if n < aw {
		aI = aH
		aJ = aH
		aK = aG
		goto H
	}
	p = aG
	goto f
d:
	h = J + -1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if bv != 0 {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = h * 20
	aj = c + bw + bx
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aj+16))))
	if cD&1 != 0 {
		goto J
	}
	bD = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if l != 58 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn1847(m, b+288, b+32)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto b
L:
	J = af + 1
	goto d
i:
	if ai != 0 {
		J = ai
		goto d
	}
	goto a
j:
	if base.F64_lt(k, float64(0)) != 0 {
		goto M
	}
	bt = 2147483647
N:
	if base.F64_ne(k, k) != 0 {
		goto O
	}
	bu = bt
P:
	ai = bu
	goto i
t:
	if v != 5 {
		goto Q
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bi == 0 {
		goto a
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[133]))
	cu = *(*int32)(unsafe.Add(a, uint32(c+ct+A*24)+8))
	G = cu + c + 17
	af = cs
R:
	cv = *(*int32)(unsafe.Add(a, uint32(G+-5)))
	if cv != base.I32_trunc_sat_f64_u(e) {
		goto S
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cw&255 == 5 {
		goto L
	}
S:
	bj = af + 1
	if bi != bj {
		G = G + 12
		af = bj
		goto R
	}
	goto a
c:
	if j == 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-cr), float64(20)), float64(1))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ai = base.I32_trunc_sat_f64_s(k)
	goto i
u:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a0&8 != 0 {
		goto T
	}
	if V < 1 {
		goto a
	}
	r = q
U:
	W = c + r
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if cd != g {
		goto V
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if a1 == base.I32_trunc_sat_f64_u(e) {
		j = r
		goto c
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(W+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	bL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	ce = Fn1850(m, b+96, b+80)
	a = m.M
	if ce != 0 {
		j = r
		goto c
	}
V:
	a2 = r + 20
	if a2 < aU {
		r = a2
		goto U
	}
	goto a
v:
	aX = aV
	goto w
T:
	if a0&32 == 0 {
		goto W
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	a3 = b + 288
	cf = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*float64)(unsafe.Add(a, uint32(b+144)))
	C = a4 + base.I32_trunc_sat_f64_u(cM)
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	X = a4 + cg
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+19)))
	D = Y & 31
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	a6 = int32(1) << (uint(Y) % 32)
	if a6 < 16 {
		E = cf
		goto k
	}
	if 15 < uint32(D) {
		goto X
	}
	u = base.F64_convert_i32_u(int32(5) << (uint(D) % 32))
Y:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto l
	}
	E = base.I32_trunc_sat_f64_s(u)
k:
	Z = int32(int64(X) + int64(int32(20)<<(uint(Y)%32)))
	if E == 0 {
		goto Z
	}
	base.MemoryFill(m, Z, int32(0), E)
Z:
	if a5 < 1 {
		goto aa
	}
	F = 0
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(X+F*20)))
	a7 = ci
ac:
	s = a7 & int32(int64(int32(2)<<(uint(D)%32))+int64(int32(-1)))
	if a6 < 32769 {
		goto ad
	}
	a8 = 2
	a9 = Z + int32(uint32(s)>>(uint(a8)%32))*20 + s<<(uint(a8)%32)&12
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cj != 0 {
		goto m
	}
	ba = F + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	aa = ba
ae:
	if aa != a5 {
		F = aa
		goto ab
	}
aa:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = an
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = an
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	cm = cl & 223
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(cm)
W:
	bd = c + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+19)))
	be = int32(int64(bd) + int64(int32(20)<<(uint(ab)%32)))
	bf = g
af:
	t = bf & int32(int64(int32(2)<<(uint(ab)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ab)%32) < 32769 {
		goto ag
	}
	bg = 2
	cn = *(*int32)(unsafe.Add(a, uint32(be+int32(uint32(t)>>(uint(bg)%32))*20+t<<(uint(bg)%32)&12)))
	ac = cn
ah:
	if ac == 0 {
		goto a
	}
	ad = q + -20 + ac*20
	ae = c + ad
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cp != g {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bh == base.I32_trunc_sat_f64_u(e) {
		j = ad
		goto c
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	bP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	cq = Fn1850(m, b+128, b+112)
	a = m.M
	if cq != 0 {
		j = ad
		goto c
	}
ai:
	bf = t + 1
	goto af
l:
	ch = Fn1747(m, u)
	a = m.M
	E = ch
	goto k
X:
	u = base.F64_convert_i32_s(int32(10) << (uint(D) % 32))
	goto Y
aj:
	bc = F + 1
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(bc)
	aa = bc
	goto ae
m:
	a7 = s + 1
	goto ac
ad:
	bb = Z + s>>3*20 + s<<1&14
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if ck == 0 {
		goto aj
	}
	goto m
ag:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(be+t>>3*20+t<<1&14))))
	ac = co
	goto ah
Q:
	if A == 1 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[133]))
	bl = A * 24
	bm = bk + bl
	bn = c + bm
	H = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	if 11 < uint32(H) {
		goto ak
	}
	if H == 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ag = c + cx + 8
	ah = 0
al:
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cy == g {
		goto am
	}
	bo = ah + 1
	if H != bo {
		ag = ag + 12
		ah = bo
		goto al
	}
	goto a
n:
	cA = *(*int32)(unsafe.Add(a, uint32(c+bq+bl)+8))
	br = c + cA + I*12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == base.I32_trunc_sat_f64_u(e) {
		J = I
		goto d
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(br+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	bR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	cB = Fn1850(m, b+176, b+160)
	a = m.M
	if cB == 0 {
		goto a
	}
	J = I
	goto d
am:
	I = ah + 1
	bq = bk
	goto n
ak:
	bp = Fn942(m, bm, H, g)
	a = m.M
	if bp == 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[133]))
	I = bp
	bq = cz
	goto n
M:
	bt = -2147483648
	goto N
O:
	bu = 0
	goto P
an:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = c + cK
	bB = h << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(bA+h+bB&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	cN = *(*float64)(unsafe.Add(a, uint32(bA+bB+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cN
	goto b
o:
	ak = *(*int32)(unsafe.Add(a, uint32(c+by+bz)))
	if ak != 0 {
		goto ao
	}
	ar = 0
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(ak)
	if ak != 0 {
		goto aq
	}
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto b
I:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[133]))
	cG = *(*int32)(unsafe.Add(a, uint32(c+cF+bv*24)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c+cG+h*12+16))))
	if cH&1 == cE {
		goto an
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = h<<3 + h&-8 + 8
	bz = cI
	goto o
J:
	by = bx + 8
	bz = bw
	goto o
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = bD
	goto b
ao:
	ar = 6
	goto ap
aq:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	Fn1170(m, l0, b+64, b+48)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b3, b4, b5, b6, ak, al, am, an, ao, t, ap, aq, b7, b8, b9 int64
	var ca, cb, ar, as, at, au, av, u, aw, ax, cc, cd, ce, ay, cf, cg int64
	var ch, ci, cj, ck, cl, az, cm, cn, co, cp, cq, cr, cs, aA, ct, cu int64
	var aB, cv, cw, cx, cy, cz, cA, aC, aD, aE, aF, aG, v, aH, aI, cB int64
	var cC, cD, cE, cF, aJ, aK, aL, aM, aN, w, aO, aP, cG, cH, cI, cJ int64
	var cK, aQ, aR, aS, aT, aU, x, aV, aW, cL, cM, cN, aX, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, aY, aZ, a0, a1, a2, y, a3, a4, cX, cY int64
	var cZ, z, a5, a6, c0, c1, c2, c3 int64
	var c4, b, c5, A, k, S, a7, a8, a9, T, B, c6, c7, c8, l, C int32
	var ba, c9, bb, da, U, bc, bd, db, dc, be, dd, de, bf, bg, bh, V int32
	var D, df, dg, dh, n, E, bi, di, bj, dj, W, bk, bl, dk, dl, bm int32
	var dm, o, d, F, bn, dn, bo, bp, bq, X, G, do, dp, dq, H, Y int32
	var br, bs, bt, I, bu, dr, ds, dt, Z, bv, bw, bx, aa, J, du, dv int32
	var dw, p, K, by, dx, bz, dy, ab, bA, bB, dz, dA, bC, dB, dC, bD int32
	var bE, bF, ac, L, dD, dE, dF, q, N, bG, dG, bH, dH, ad, bI, bJ int32
	var dI, dJ, bK, dK, bL, bM, bN, ae, O, dL, dM, dN, r, P, bO, dO int32
	var bP, dP, af, bQ, bR, dQ, dR, bS, dS, dT, bT, bU, bV, ag, Q, dU int32
	var dV, dW, s, R, bW, dX, bX, dY, ah, bY, bZ, dZ, d0, b0, d1, d2 int32
	var d3, d4, e, f, ai, b1, d5, aj, b2, d6, d7, g, h, i, d8, j float64
	var d9, ea float64
	c = 0
	c4 = m.G0
	b = c4 - 848
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b4
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c5 != 0 {
		goto l
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(d3) != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	k = A + l1
	d4 = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = d4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(S)
	switch S + -67 {
	case 0:
		goto B
	case 1, 2, 3, 4:
		goto C
	case 5:
		goto D
	default:
	}
	if S == 195 {
		goto E
	}
C:
	Fn1758(m, 42, 33472)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = b + 848
	return
d:
	d9 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = d9
	ea = *(*float64)(unsafe.Add(a, uint32(k)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ea
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c3
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto m
E:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bU = 72
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<1)+uint32(_consts[2]))))
	ag = bT * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	dU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	if uint32(dU) <= uint32(Q) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3]))) = Q + bV
	dV = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(Q)>>4)))) = uint8(bU)
	s = Q
G:
	R = A + s
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cW
	bW = b + 192
	j = *(*float64)(unsafe.Add(a, uint32(bW)))
	aY = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	aZ = aY + -1
	if 3 < uint64(aZ) {
		goto e
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	a0 = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(a0) {
		goto I
	}
	a1 = a0
J:
	y = a1
n:
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = d0 + s
	*(*int32)(unsafe.Add(a, uint32(b0))) = 1
	if y == 0 {
		goto K
	}
	a3 = y
L:
	*(*int64)(unsafe.Add(a, uint32(b0+dZ)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(s)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	cX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	Fn738(m, b+768, b+176, b+160)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto d
l:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	ai = *(*float64)(unsafe.Add(a, uint32(d)+56))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ai
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ay != 1 {
		goto M
	}
	if F != 1 {
		goto b
	}
	if base.F64_ne(b1, ai) != 0 {
		goto b
	}
o:
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cj
	d5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d5
N:
	bo = 7
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[2]))))
	X = bp * 12
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	do = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if uint32(do) <= uint32(G) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = G + bq
	dp = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(G)>>4)))) = uint8(bo)
	H = G
P:
	Y = o + H
	*(*int64)(unsafe.Add(a, uint32(Y))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	br = H + 16
	bs = 2147483647
	if uint32(br) < uint32(bs) {
		goto Q
	}
	bt = bs
R:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(H)
	aj = *(*float64)(unsafe.Add(a, uint32(d)+56))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aj
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az != 1 {
		goto S
	}
	if I != 1 {
		goto c
	}
	if base.F64_ne(b2, aj) != 0 {
		goto c
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(l1)
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cq
	d6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = d6
T:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aA
	ct = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cu
	aB = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	Fn807(m, b+752, b+464, b+448, 132808088)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cy
	Fn816(m, b+832, b+432, b+416)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d7
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(Z)
	switch Z + -67 {
	case 0:
		goto U
	case 1, 2, 3, 4:
		goto V
	case 5:
		goto W
	default:
	}
	if Z == 195 {
		goto X
	}
V:
	Fn1758(m, 42, 33472)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bg = 72
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[2]))))
	V = bf * 12
	D = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	df = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if uint32(df) <= uint32(D) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = D + bh
	dg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(D)>>4)))) = uint8(bg)
	n = D
Z:
	E = A + n
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	bi = b + 96
	f = *(*float64)(unsafe.Add(a, uint32(bi)))
	ar = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	as = ar + -1
	if 3 < uint64(as) {
		goto f
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aa
	}
	at = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(at) {
		goto ab
	}
	au = at
ac:
	u = au
q:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = dl + n
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	if u == 0 {
		goto ad
	}
	aw = u
ae:
	*(*int64)(unsafe.Add(a, uint32(bm+dk)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(n)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	cc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	Fn626(m, b+768, b+80, b+64)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto d
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	a8 = 72
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[2]))))
	T = a7 * 12
	B = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	c6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	if uint32(c6) <= uint32(B) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3]))) = B + a9
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(B)>>4)))) = uint8(a8)
	l = B
ag:
	C = A + l
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	ba = b + 144
	e = *(*float64)(unsafe.Add(a, uint32(ba)))
	ak = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	al = ak + -1
	if 3 < uint64(al) {
		goto g
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ah
	}
	am = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(am) {
		goto ai
	}
	an = am
aj:
	t = an
r:
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	be = dc + l
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	if t == 0 {
		goto ak
	}
	ap = t
al:
	*(*int64)(unsafe.Add(a, uint32(be+db)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	Fn788(m, b+768, b+128, b+112)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto d
af:
	c8 = Fn1760(m, a9, a8)
	a = m.M
	l = c8
	goto ag
g:
	t = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto r
ah:
	if base.F64_ge(e, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto g
	}
am:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
an:
	t = base.I64_extend_i32_u(bd) | -2212217395085312
	goto r
ai:
	an = 9221120237041090560
	goto aj
s:
	c9 = 0
	bb = Fn1738(m, c9, 4)
	a = m.M
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	U = bb + da
	ao = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(e, float64(0))
	if uint64(ao) < 4294967296 {
		goto ao
	}
	bc = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bc
	bd = bb
	goto an
ao:
	bc = 1
	goto ap
ak:
	ap = -2243003720663040
	goto al
a:
	return
Y:
	dh = Fn1760(m, bh, bg)
	a = m.M
	n = dh
	goto Z
f:
	u = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto q
aa:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
aq:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	bl = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ar:
	u = base.I64_extend_i32_u(bl) | -2212217395085312
	goto q
ab:
	au = 9221120237041090560
	goto ac
t:
	di = 0
	bj = Fn1738(m, di, 4)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	W = bj + dj
	av = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(W))) = base.F64_lt(f, float64(0))
	if uint64(av) < 4294967296 {
		goto as
	}
	bk = 2
at:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bk
	bl = bj
	goto ar
as:
	bk = 1
	goto at
ad:
	aw = -2243003720663040
	goto ae
b:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cl
	goto N
M:
	bn = base.I32_wrap_i64(ay)
	if bn&-129 != 67 {
		goto au
	}
	if F&127 == 67 {
		goto av
	}
au:
	if bn != F {
		goto b
	}
	if base.I32_trunc_sat_f64_u(b1) == base.I32_trunc_sat_f64_u(ai) {
		goto o
	}
	goto b
av:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ci
	dn = Fn1850(m, b+528, b+512)
	a = m.M
	if dn == 0 {
		goto b
	}
	goto o
O:
	dq = Fn1760(m, bq, bo)
	a = m.M
	H = dq
	goto P
Q:
	bt = br
	goto R
c:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cs
	goto T
S:
	bu = base.I32_wrap_i64(az)
	if bu&-129 != 67 {
		goto aw
	}
	if I&127 == 67 {
		goto ax
	}
aw:
	if bu != I {
		goto c
	}
	if base.I32_trunc_sat_f64_u(b2) == base.I32_trunc_sat_f64_u(aj) {
		goto p
	}
	goto c
ax:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cp
	dr = Fn1850(m, b+496, b+480)
	a = m.M
	if dr == 0 {
		goto c
	}
	goto p
h:
	d8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = d8
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	cO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	Fn1703(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto m
X:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bM = 72
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bL<<1)+uint32(_consts[2]))))
	ae = bL * 12
	O = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	dL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
	if uint32(dL) <= uint32(O) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3]))) = O + bN
	dM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dM+int32(uint32(O)>>4)))) = uint8(bM)
	r = O
az:
	P = o + r
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cK
	bO = b + 400
	i = *(*float64)(unsafe.Add(a, uint32(bO)))
	aQ = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	aR = aQ + -1
	if 3 < uint64(aR) {
		goto i
	}
	switch base.I32_wrap_i64(aR) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aA
	}
	aS = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aS) {
		goto aB
	}
	aT = aS
aC:
	x = aT
u:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = dR + r
	*(*int32)(unsafe.Add(a, uint32(bS))) = 1
	if x == 0 {
		goto aD
	}
	aV = x
aE:
	*(*int64)(unsafe.Add(a, uint32(bS+dQ)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(r)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	cL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cN
	Fn738(m, b+720, b+384, b+368)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto h
U:
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bE = 72
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[2]))))
	ac = bD * 12
	L = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	if uint32(dD) <= uint32(L) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3]))) = L + bF
	dE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(L)>>4)))) = uint8(bE)
	q = L
aG:
	N = o + q
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	cE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cF
	bG = b + 304
	h = *(*float64)(unsafe.Add(a, uint32(bG)))
	aJ = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	aK = aJ + -1
	if 3 < uint64(aK) {
		goto j
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aH
	}
	aL = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aL) {
		goto aI
	}
	aM = aL
aJ:
	w = aM
v:
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = dJ + q
	*(*int32)(unsafe.Add(a, uint32(bK))) = 1
	if w == 0 {
		goto aK
	}
	aO = w
aL:
	*(*int64)(unsafe.Add(a, uint32(bK+dI)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(q)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	cG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	Fn626(m, b+720, b+288, b+272)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto h
W:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bw = 72
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[2]))))
	aa = bv * 12
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	du = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	if uint32(du) <= uint32(J) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3]))) = J + bx
	dv = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dv+int32(uint32(J)>>4)))) = uint8(bw)
	p = J
aN:
	K = o + p
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	cz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cA
	by = b + 352
	g = *(*float64)(unsafe.Add(a, uint32(by)))
	aC = *(*int64)(unsafe.Add(a, uint32(by)+8))
	aD = aC + -1
	if 3 < uint64(aD) {
		goto k
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aO
	}
	aE = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aE) {
		goto aP
	}
	aF = aE
aQ:
	v = aF
w:
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = dA + p
	*(*int32)(unsafe.Add(a, uint32(bC))) = 1
	if v == 0 {
		goto aR
	}
	aH = v
aS:
	*(*int64)(unsafe.Add(a, uint32(bC+dz)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(p)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	cB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cD
	Fn788(m, b+720, b+336, b+320)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto h
aM:
	dw = Fn1760(m, bx, bw)
	a = m.M
	p = dw
	goto aN
k:
	v = aC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
aO:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
aT:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	bB = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aU:
	v = base.I64_extend_i32_u(bB) | -2212217395085312
	goto w
aP:
	aF = 9221120237041090560
	goto aQ
x:
	dx = 0
	bz = Fn1738(m, dx, 4)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bz + dy
	aG = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(g, float64(0))
	if uint64(aG) < 4294967296 {
		goto aV
	}
	bA = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bA
	bB = bz
	goto aU
aV:
	bA = 1
	goto aW
aR:
	aH = -2243003720663040
	goto aS
aF:
	dF = Fn1760(m, bF, bE)
	a = m.M
	q = dF
	goto aG
j:
	w = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto v
aH:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
aX:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto y
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aY:
	w = base.I64_extend_i32_u(bJ) | -2212217395085312
	goto v
aI:
	aM = 9221120237041090560
	goto aJ
y:
	dG = 0
	bH = Fn1738(m, dG, 4)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = bH + dH
	aN = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.F64_lt(h, float64(0))
	if uint64(aN) < 4294967296 {
		goto aZ
	}
	bI = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bI
	bJ = bH
	goto aY
aZ:
	bI = 1
	goto a0
aK:
	aO = -2243003720663040
	goto aL
ay:
	dN = Fn1760(m, bN, bM)
	a = m.M
	r = dN
	goto az
i:
	x = aQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto u
aA:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
a1:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	bR = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a2:
	x = base.I64_extend_i32_u(bR) | -2212217395085312
	goto u
aB:
	aT = 9221120237041090560
	goto aC
z:
	dO = 0
	bP = Fn1738(m, dO, 4)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	af = bP + dP
	aU = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(af))) = base.F64_lt(i, float64(0))
	if uint64(aU) < 4294967296 {
		goto a3
	}
	bQ = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bQ
	bR = bP
	goto a2
a3:
	bQ = 1
	goto a4
aD:
	aV = -2243003720663040
	goto aE
F:
	dW = Fn1760(m, bV, bU)
	a = m.M
	s = dW
	goto G
e:
	y = aY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
H:
	if base.F64_ge(j, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
a5:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	bZ = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
a6:
	y = base.I64_extend_i32_u(bZ) | -2212217395085312
	goto n
I:
	a1 = 9221120237041090560
	goto J
A:
	dX = 0
	bX = Fn1738(m, dX, 4)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = bX + dY
	a2 = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(ah))) = base.F64_lt(j, float64(0))
	if uint64(a2) < 4294967296 {
		goto a7
	}
	bY = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bY
	bZ = bX
	goto a6
a7:
	bY = 1
	goto a8
K:
	a3 = -2243003720663040
	goto L
}
func Fn987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, aJ, g, P, Q, R, y, S, d, h, aK, aL, T, U, V, W float64
	var z, aM, aN, X, aO, aP, aQ, aR, aS, Y, Z, aa, ab, ac, A, aT float64
	var i, aU, aV, aW, aX, j, aY, aZ, B, C, ad, ae, a0, a1, af, a2 int64
	var a3, D, ag, ah, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, ai, aj, ak, bh, bi, al, am, bj, bk, an, bl, bm, bn, bo, bp int64
	var bq, br, ao, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, ap, bD int64
	var bE, E, aq, ar, bF, bG, bH, bI, bJ, bK int64
	var bL, b, k, bM, F, bN, bO, bP, l, as, n, bQ, bR, bS, G, bT int32
	var bU, bV, o, bW, H, at, bX, f, bY, au, I, av, bZ, aw, ax, ay int32
	var J, p, b0, b1, b2, K, c, az, e, aA, b3, q, aB, b4, r, aC int32
	var b5, s, aD, b6, t, aE, b7, u, aF, b8, v, aG, b9, L, ca, cb int32
	var cc, cd, ce, cf, cg, aH, ch, ci, N, cj, ck, cl, w, cm, O, aI int32
	var cn int32
	x = float64(0)
	i = 0
	bL = m.G0
	b = bL - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k&-129 == 67 {
		d = x
		goto c
	}
	if k < 6 {
		d = x
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aJ) == 0) != 0 {
		d = x
		goto c
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	Fn832(m, b+512, b+352, b+336)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+512))
	j = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if base.I32_wrap_i64(j) != 0 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto s
	}
r:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	if 1 < uint64(j+-1) {
		goto t
	}
	P = float64(0)
	d = base.F64_convert_i32_s(base.F64_gt(g, P) | base.F64_lt(g, P))
c:
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if C == 0 {
		goto u
	}
	f = base.F64_ne(d, float64(0))
d:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bY != 9 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = au + base.I32_trunc_sat_f64_u(aN)
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if av != 0 {
		goto w
	}
	X = float64(0)
	ai = 195
x:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = X
	bZ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bZ != 0 {
		goto e
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aO) != 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	ax = 195
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[2]))))
	J = aw * 12
	p = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	if uint32(b0) <= uint32(p) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3]))) = p + ay
	b1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(p)>>4)))) = uint8(ax)
	K = p
z:
	c = au + K
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	e = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if e&64 == az {
		q = 0
		goto A
	}
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	b3 = 100
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b3)
	q = aA
A:
	if e&1 != 0 {
		goto B
	}
	r = q
C:
	if e&2 != 0 {
		goto D
	}
	s = r
E:
	if e&4 != 0 {
		goto F
	}
	t = s
G:
	if e&8 != 0 {
		goto H
	}
	u = t
I:
	if e&16 != 0 {
		goto J
	}
	v = u
K:
	if e&128 != 0 {
		goto L
	}
	L = v
M:
	if e&32 == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	ca = 121
	*(*uint8)(unsafe.Add(a, uint32(c+L)+4)) = uint8(ca)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(K)
e:
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	if an != 0 {
		goto k
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(aQ) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
l:
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if ao != 0 {
		goto m
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(aR) != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 0
n:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	Fn831(m, b+512, b+176, b+160)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aH = base.I32_trunc_sat_f64_u(aS)
	if C != 0 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto g
	}
o:
	Y = base.F64_convert_i32_u(aH)
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ap+-1) {
		goto P
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto p
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*float64)(unsafe.Add(a, uint32(l0))) = Y
Q:
	m.G0 = b + 528
	return
a:
	return
s:
	if k == 9 {
		goto R
	}
	S = float64(0)
S:
	d = S
	goto c
t:
	if base.B2i32(j == 0) != 0 {
		d = base.F64_convert_i32_s(int32(0))
		goto c
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aZ
	F = b + 320
	B = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if B != 1 {
		goto T
	}
	Q = *(*float64)(unsafe.Add(a, uint32(F)))
	R = float64(0)
	l = base.F64_gt(Q, R) | base.F64_lt(Q, R)
h:
	d = base.F64_convert_i32_s(l)
	goto c
T:
	y = *(*float64)(unsafe.Add(a, uint32(F)))
	if B&-129 == 67 {
		bN = 0
		bO = *(*int32)(unsafe.Add(a, _consts[0]))
		bP = *(*int32)(unsafe.Add(a, uint32(bO+base.I32_trunc_sat_f64_u(y))))
		l = base.B2i32(bP != bN)
		goto h
	}
	if B == 4 {
		l = base.F64_ne(y, float64(0))
		goto h
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto h
R:
	S = float64(1)
	goto S
u:
	as = base.F64_ne(d, float64(0))
	if base.I32_trunc_sat_f64_u(h) != 0 {
		f = as
		goto d
	}
	if base.F64_eq(d, float64(0)) != 0 {
		f = as
		goto d
	}
	n = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bQ != 0 {
		f = n
		goto d
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aK) != 0 {
		f = n
		goto d
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	ae = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	Fn832(m, b+416, b+304, b+288)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if bS != 6 {
		f = n
		goto d
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(aL) != 57312 {
		f = n
		goto d
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(af+-1) {
		goto U
	}
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto q
	}
f:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto Q
q:
	ag = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn807(m, b+512, b+48, b+32, 132808088)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if H&-129 == 67 {
		goto f
	}
	if H < 6 {
		goto f
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+512))
	at = 0
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != at) == at {
		goto f
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn816(m, b+480, b+16, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto f
U:
	if af == 0 {
		goto f
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	G = b + 64
	D = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if D != 1 {
		goto V
	}
	V = *(*float64)(unsafe.Add(a, uint32(G)))
	W = float64(0)
	o = base.F64_gt(V, W) | base.F64_lt(V, W)
i:
	if o == 0 {
		goto f
	}
	goto q
V:
	z = *(*float64)(unsafe.Add(a, uint32(G)))
	if D&-129 == 67 {
		bT = 0
		bU = *(*int32)(unsafe.Add(a, _consts[0]))
		bV = *(*int32)(unsafe.Add(a, uint32(bU+base.I32_trunc_sat_f64_u(z))))
		o = base.B2i32(bV != bT)
		goto i
	}
	if D == 4 {
		o = base.F64_ne(z, float64(0))
		goto i
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto i
v:
	if f == 0 {
		goto e
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	ak = 4674750706861735936
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	Fn832(m, b+448, b+272, b+256)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cc != 0 {
		goto e
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aP) != 0 {
		goto e
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	am = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	Fn832(m, b+432, b+240, b+224)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto e
w:
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(I)+22)))
	X = base.F64_convert_i32_s(av)
	ai = bg
	goto x
y:
	b2 = Fn1760(m, ay, ax)
	a = m.M
	K = b2
	goto z
B:
	aB = q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	b4 = 103
	*(*uint8)(unsafe.Add(a, uint32(c+q)+4)) = uint8(b4)
	r = aB
	goto C
D:
	aC = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	b5 = 105
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(b5)
	s = aC
	goto E
F:
	aD = s + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	b6 = 109
	*(*uint8)(unsafe.Add(a, uint32(c+s)+4)) = uint8(b6)
	t = aD
	goto G
H:
	aE = t + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	b7 = 115
	*(*uint8)(unsafe.Add(a, uint32(c+t)+4)) = uint8(b7)
	u = aE
	goto I
J:
	aF = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	b8 = 117
	*(*uint8)(unsafe.Add(a, uint32(c+u)+4)) = uint8(b8)
	v = aF
	goto K
L:
	aG = v + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	b9 = 118
	*(*uint8)(unsafe.Add(a, uint32(c+v)+4)) = uint8(b9)
	L = aG
	goto M
k:
	if an&4294967167 == 67 {
		goto l
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if bl&4294967167 != 67 {
		goto W
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bn
X:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = br
	goto l
W:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	Fn694(m, b+512, b+208)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto X
m:
	if ao&4294967167 == 67 {
		goto n
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if bs&4294967167 != 67 {
		goto Y
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bu
Z:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	goto n
Y:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	Fn694(m, b+512, b+192)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto Z
g:
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(ch+aH)+23)) = uint8(ci)
	goto o
O:
	if C != 6 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(h) == 57312 {
		goto o
	}
	goto g
p:
	if base.I32_trunc_sat_f64_u(h) == 57312 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 9
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = Y
	aq = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn807(m, b+512, b+128, b+112, 132808088)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if O&-129 == 67 {
		goto b
	}
	if O < 6 {
		goto b
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aI = 0
	if base.B2i32(O != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aT) != aI) == aI {
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	Fn816(m, b+480, b+96, b+80)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
P:
	if ap == 0 {
		goto b
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	N = b + 144
	E = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if E != 1 {
		goto aa
	}
	ab = *(*float64)(unsafe.Add(a, uint32(N)))
	ac = float64(0)
	w = base.F64_gt(ab, ac) | base.F64_lt(ab, ac)
j:
	if w == 0 {
		goto b
	}
	goto p
aa:
	A = *(*float64)(unsafe.Add(a, uint32(N)))
	if E&-129 == 67 {
		cj = 0
		ck = *(*int32)(unsafe.Add(a, _consts[0]))
		cl = *(*int32)(unsafe.Add(a, uint32(ck+base.I32_trunc_sat_f64_u(A))))
		w = base.B2i32(cl != cj)
		goto j
	}
	if E == 4 {
		w = base.F64_ne(A, float64(0))
		goto j
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto j
}
func Fn1183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, x, r, V, W, X, h, Y, Z, aa, ab, y, z int32
	var ac, ad, s, ae, af, ag, i, ah, ai, aj, ak, A, B, al, am, an int32
	var ao, ap, aq, C, D, ar, as, at, j, au, av, aw, k, ax, ay, az int32
	var l, aA, aB, aC, E, aD, aE, aF, aG, F, G, aH, aI, aJ, aK, n int32
	var aL, aM, aN, aO int32
	var g, aP, aQ, H, aR, aS, t, aT, aU, aV, aW, aX, aY, aZ, a0, c int64
	var a1, a2, a3, a4, a5, a6, a7, a8, I, a9, ba, u, bb, bc, bd, be int64
	var bf, bg, bh, bi, d, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, e, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, f, bL, bM, bN, bO, bP, bQ, o, bR, bS, bT, bU, bV, bW int64
	var p, bX, bY, bZ, b0, b1, b2, q, b3, b4, b5, b6, b7, b8 int64
	var J, K, L, N, v, b9, O, P, Q, R, w, ca, cb, cc, cd float64
	_, _, _, _ = av, ay, aB, aM
	S = m.G0
	b = S - 3024
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(T-(b+928)) < 131073 {
		goto g
	}
	Fn390(m, b+928)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch x + -11 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if x == 72 {
		goto n
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	Fn1867(m, b+880, b+128, 103656, 1288272)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if ao == 6 {
		goto o
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	Fn1158(m, b+848, b+112, b+96, b+80)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
p:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
b:
	m.G0 = b + 3024
	return
a:
	return
h:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto b
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn962(m, b+912, b+176, b+160, b+144)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto h
i:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	goto b
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = p
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	Fn911(m, b+912, b+400, b+384, b+368)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto i
n:
	aC = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(cc))+12))
	if aD == aC {
		goto q
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bE
	Fn1867(m, b+896, b+768, 103656, 1286616)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if aF == 6 {
		goto r
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bK
	Fn1158(m, b+848, b+752, b+736, b+720)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
j:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bQ
s:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
	goto b
t:
	az = m.G0
	l = az - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(l))) = 33561770
	aA = *(*int32)(unsafe.Add(a, _consts[67]))
	aB = Fn1732(m, aA, 33561788, l)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aw = m.G0
	k = aw - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(k))) = 33561770
	ax = *(*int32)(unsafe.Add(a, _consts[67]))
	ay = Fn1732(m, ax, 33561788, k)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	at = m.G0
	j = at - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(j))) = 33561770
	au = *(*int32)(unsafe.Add(a, _consts[67]))
	av = Fn1732(m, au, 33561788, j)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a8
	Fn993(m, b+816, b+576)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(I+-1) {
		goto w
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+816))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto k
	}
	goto d
l:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	Fn993(m, b+864, b+352)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(H+-1) {
		goto x
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+864))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto c
	}
y:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	Fn1867(m, b+896, b+320, 103656, 1286472)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if Z == 6 {
		goto z
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	Fn1158(m, b+848, b+304, b+288, b+272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
A:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a6
	goto h
x:
	if H == 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	r = b + 336
	t = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if t != 1 {
		goto B
	}
	L = *(*float64)(unsafe.Add(a, uint32(r)))
	N = float64(0)
	h = base.F64_gt(L, N) | base.F64_lt(L, N)
e:
	if h == 0 {
		goto c
	}
	goto y
B:
	v = *(*float64)(unsafe.Add(a, uint32(r)))
	if t&-129 == 67 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[0]))
		X = *(*int32)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(v))))
		h = base.B2i32(X != V)
		goto e
	}
	if t == 4 {
		h = base.F64_ne(v, float64(0))
		goto e
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto e
z:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	y = base.I32_trunc_sat_f64_u(b9)
	z = *(*int32)(unsafe.Add(a, uint32(ab+y)))
	if 1274 <= uint32(z) {
		goto v
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[135])))
	m.T0[ac].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(y)|4294967296, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto A
k:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bc
	Fn1867(m, b+896, b+544, 103656, 1286544)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if ai == 6 {
		goto C
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	Fn1158(m, b+848, b+528, b+512, b+496)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
D:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bo
	goto i
w:
	if I == 0 {
		goto d
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ba
	s = b + 560
	u = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if u != 1 {
		goto E
	}
	Q = *(*float64)(unsafe.Add(a, uint32(s)))
	R = float64(0)
	i = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if i == 0 {
		goto d
	}
	goto k
E:
	w = *(*float64)(unsafe.Add(a, uint32(s)))
	if u&-129 == 67 {
		ae = 0
		af = *(*int32)(unsafe.Add(a, _consts[0]))
		ag = *(*int32)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(w))))
		i = base.B2i32(ag != ae)
		goto f
	}
	if u == 4 {
		i = base.F64_ne(w, float64(0))
		goto f
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(w) != 0)
	goto f
C:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+896))
	A = base.I32_trunc_sat_f64_u(ca)
	B = *(*int32)(unsafe.Add(a, uint32(ak+A)))
	if 1274 <= uint32(B) {
		goto u
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	al = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[135])))
	m.T0[al].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(A)|4294967296, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto D
o:
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = *(*float64)(unsafe.Add(a, uint32(b)+880))
	C = base.I32_trunc_sat_f64_u(cb)
	D = *(*int32)(unsafe.Add(a, uint32(aq+C)))
	if 1274 <= uint32(D) {
		goto t
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = e
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	ar = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[135])))
	m.T0[ar].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(C)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto p
F:
	aK = m.G0
	n = aK - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(n))) = 33561770
	aL = *(*int32)(unsafe.Add(a, _consts[67]))
	aM = Fn1732(m, aL, 33561788, n)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = o
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	Fn583(m, b+912, b+624, b+608, b+592)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto s
r:
	cd = *(*float64)(unsafe.Add(a, uint32(b)+896))
	F = base.I32_trunc_sat_f64_u(cd)
	G = *(*int32)(unsafe.Add(a, uint32(E+F)))
	if 1274 <= uint32(G) {
		goto F
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = f
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[135])))
	m.T0[aH].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(F)|4294967296, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fg, b, W, fh, fi, b6, b7, b8, b9, X, fj, fk, fl, aL, fm, fn int32
	var p, fo, ca, cb, Y, fp, fq, fr, h, fs, ft, cc, fu, Z, cd, i int32
	var D, E, ce, cf, fv, q, F, fw, fx, fy, aM, fz, cg, aN, aa, fA int32
	var fB, ch, fC, fD, fE, fF, ci, cj, aO, ab, fG, fH, fI, ck, fJ, r int32
	var G, fK, fL, fM, aP, fN, cl, aQ, ac, fO, fP, cm, fQ, fR, fS, fT int32
	var H, fU, cn, co, cp, cq, cr, cs, ct, cu, fV, s, I, fW, fX, fY int32
	var aR, fZ, cv, aS, ad, f0, f1, cw, f2, f3, f4, f5, cx, cy, aT, ae int32
	var f6, f7, f8, cz, f9, t, J, ga, gb, gc, aU, gd, cA, aV, af, ge int32
	var gf, cB, gg, gh, gi, gj, f, gk, ag, cC, ah, cD, cE, gl, cF, aW int32
	var aX, ai, aY, aj, gm, cG, gn, cH, gp, gq, aZ, a0, cI, a1, a2, cJ int32
	var gr, cK, ak, cL, a3, gs, gt, gu, cM, u, v, cN, g, d, K, gv int32
	var cO, cP, gw, w, L, gx, gy, gz, a4, gA, cQ, a5, al, gB, gC, cR int32
	var gD, gE, gF, gG, cS, cT, a6, am, gH, gI, gJ, cU, gK, x, N, gL int32
	var gM, gN, a7, gO, cV, a8, an, gP, gQ, cW, gR, gS, gT, gU, O, gV int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, gW, y, P, gX, gY, gZ, a9, g0 int32
	var c5, ba, ao, g1, g2, c6, g3, g4, g5, g6, c7, c8, bb, ap, g7, g8 int32
	var g9, c9, ha, z, Q, hb, hc, hd, bc, he, da, bd, aq, hf, hg, db int32
	var hh, hi, hj, hk, c, j, dc, dd, de, be, bf, df, ar, as, at, hl int32
	var dg, hm, dh, hn, ho, bg, bh, di, bi, bj, dj, hp, dk, dl, bk, dm int32
	var hq, dn, bl, bm, au, bn, av, hr, do, hs, dp, ht, hu, bo, bp, dq int32
	var bq, br, dr, hv, ds, dt, hw, R, du, dv, dw, S, A, hx, bs, dx int32
	var dy, hy, B, T, hz, hA, hB, bt, hC, dz, bu, aw, hD, hE, dA, hF int32
	var hG, hH, hI, dB, dC, bv, ax, hJ, hK, hL, dD, hM, C, U, hN, hO int32
	var hP, bw, hQ, dE, bx, ay, hR, hS, dF, hT, hU, hV, hW, az, hX, hY int32
	var dG int32
	var dH, hZ, h0, by, h1, h2, dI, bz, h3, h4, dJ, dK, bA, dL, bB, dM int64
	var dN, aA, dO, dP, dQ, h5, h6, h7, dR, bC, h8, h9, dS, dT, bD, dU int64
	var bE, dV, dW, aB, dX, dY, dZ, ia, ib, ic, d0, bF, id, ie, d1, d2 int64
	var bG, d3, bH, d4, d5, aC, d6, d7, d8, ig, ih, ii, d9, bI, ij, ik int64
	var ea, eb, bJ, ec, bK, ed, ee, aD, ef, eg, eh, il, bL, aE, e, k int64
	var im, ei, ej, in, io, ek, ip, iq, el, bM, ir, is, em, en, bN, eo int64
	var bO, ep, eq, aF, er, es, et, it, iu, iv, eu, bP, iw, ix, ev, ew int64
	var bQ, ex, bR, ey, ez, aG, eA, eB, eC, iy, iz, iA, eD, bS, iB, iC int64
	var eE, eF, bT, eG, bU, eH, eI, aH, eJ, eK, eL, iD, iE, iF, eM, bV int64
	var iG, iH, eN, eO, bW, eP, bX, eQ, eR, aI, eS, eT, eU, iI, bY, V int64
	var l, eV, iJ, iK, eW, bZ, iL, iM, eX, eY, b0, eZ, b1, e0, e1, aJ int64
	var e2, e3, e4, iN, iO, iP, e5, b2, iQ, iR, e6, e7, b3, e8, b4, e9 int64
	var fa, aK, fb, fc, fd, iS int64
	var iT, iU, fe, b5, n, iV, iW, o, ff, iX, iY float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fh, fo, fs, fx, fC, fF, fL, fQ, fT, fX, f2, f5, gb, gg, gj, gv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gD, gG, gM, gR, gU, gY, g3, g6, hc, hh, hk, hA, hF, hI, hO
	_, _ = hT, hW
	fg = m.G0
	b = fg - 64
	m.G0 = b
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dH != 1 {
		goto K
	}
	iT = *(*float64)(unsafe.Add(a, uint32(l1)))
	Fn1855(m, l0, iT)
	a = m.M
f:
	m.G0 = b + 64
	return
K:
	W = base.I32_wrap_i64(dH)
	if W&-129 == 67 {
		hZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hZ
		h0 = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = h0
		goto f
	}
	switch W {
	case 0:
		S = 33561688
		goto c
	case 1, 3, 4, 5, 6:
		goto g
	case 2:
		goto L
	case 7:
		goto M
	default:
	}
	if W != 72 {
		goto g
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[0]))
	iU = *(*float64)(unsafe.Add(a, uint32(l1)))
	b6 = base.I32_trunc_sat_f64_u(iU)
	b7 = *(*int32)(unsafe.Add(a, uint32(fi+b6)))
	b8 = 195
	b9 = int32(*(*uint16)(unsafe.Add(a, _consts[2])))
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	fj = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(fj) <= uint32(X) {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = X + b9
	fk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fk+int32(uint32(X)>>4)))) = uint8(b8)
	aL = X
O:
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aL+fn))) = fm
	fe = base.F64_convert_i32_u(aL)
	if 1 <= b7 {
		goto P
	}
	eV = 195
	ff = fe
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	*(*float64)(unsafe.Add(a, uint32(l0))) = ff
	goto f
c:
	A = 0
R:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(S+A))))
	if hx != 0 {
		A = A + 1
		goto R
	}
	bs = A + 0
	dx = A + 4
	if uint32(dx) < 8193 {
		goto S
	}
	dy = 195
	hy = m.G0
	B = hy - 32
	m.G0 = B
	T = dx
m:
	hz = *(*int32)(unsafe.Add(a, _consts[35]))
	if hz != 0 {
		goto T
	}
	Fn1762(m)
	a = m.M
	goto m
g:
	if W == 6 {
		goto U
	}
	dw = 33561710
V:
	S = dw
	goto c
M:
	iY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iY) != 0 {
		goto g
	}
	S = 33561572
	goto c
L:
	iX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iX) != 0 {
		goto W
	}
	dv = 33561586
X:
	S = dv
	goto c
N:
	fl = Fn1760(m, b9, b8)
	a = m.M
	aL = fl
	goto O
P:
	by = 195
	b5 = fe
	p = 0
Y:
	if p == 0 {
		e = by
		n = b5
		goto n
	}
	fo = 0
	ca = 195
	cb = int32(*(*uint16)(unsafe.Add(a, _consts[2])))
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	fp = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(fp) <= uint32(Y) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = Y + cb
	fq = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fq+int32(uint32(Y)>>4)))) = uint8(ca)
	h = Y
aa:
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = h + ft
	*(*int32)(unsafe.Add(a, uint32(cc))) = 1
	fu = 44
	*(*uint8)(unsafe.Add(a, uint32(cc+4))) = uint8(fu)
	Z = base.I32_trunc_sat_f64_u(b5)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(cd+h)))
	D = *(*int32)(unsafe.Add(a, uint32(cd+Z)))
	E = i + D
	if by != 195 {
		goto ab
	}
	ce = E + 4
	if uint32(ce) < 8193 {
		goto ac
	}
	cf = 195
	fv = m.G0
	q = fv - 32
	m.G0 = q
	F = ce
o:
	fw = *(*int32)(unsafe.Add(a, _consts[35]))
	if fw != 0 {
		goto ad
	}
	Fn1762(m)
	a = m.M
	goto o
ae:
	eV = l
	ff = o
	goto Q
n:
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = cL + b6
	gs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(gs) <= uint32(p) {
		l = e
		o = n
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32(gt) <= uint32(p) {
		l = e
		o = n
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	k = *(*int64)(unsafe.Add(a, uint32(cL+gu+p<<3)))
	if k == 0 {
		l = e
		o = n
		goto a
	}
	if 18444492273895866367 < uint64(k) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
p:
	in = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = io
	Fn1858(m, b+24, b+8)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(b)+32))
	iW = *(*float64)(unsafe.Add(a, uint32(b)+24))
	u = base.I32_trunc_sat_f64_u(n)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = base.I32_trunc_sat_f64_u(iW)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(cN+v)))
	d = *(*int32)(unsafe.Add(a, uint32(cN+u)))
	K = g + d
	gv = base.B2i32(e != 195)
	if e != 195 {
		goto q
	}
	if ek != 195 {
		goto q
	}
	cO = K + 4
	if uint32(cO) < 8193 {
		goto ag
	}
	cP = 195
	gw = m.G0
	w = gw - 32
	m.G0 = w
	L = cO
r:
	gx = *(*int32)(unsafe.Add(a, _consts[35]))
	if gx != 0 {
		goto ah
	}
	Fn1762(m)
	a = m.M
	goto r
Z:
	fr = Fn1760(m, cb, ca)
	a = m.M
	h = fr
	goto aa
d:
	e = aE
	n = base.F64_convert_i32_u(ak)
	goto n
ab:
	cs = E << 1
	ct = cs + 4
	if uint32(ct) < 8193 {
		goto ai
	}
	cu = 67
	fV = m.G0
	s = fV - 32
	m.G0 = s
	I = ct
s:
	fW = *(*int32)(unsafe.Add(a, _consts[35]))
	if fW != 0 {
		goto aj
	}
	Fn1762(m)
	a = m.M
	goto s
h:
	fU = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	co = cn + H
	*(*int32)(unsafe.Add(a, uint32(co))) = E
	if D == fU {
		goto ak
	}
	cp = 4
	base.MemoryCopy(m, co+cp, cn+Z+cp, D)
ak:
	if i == 0 {
		goto al
	}
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = 4
	base.MemoryCopy(m, cq+H+D+cr, cq+h+cr, i)
al:
	aE = 195
	ak = H
	goto d
ac:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+11)>>3))+uint32(_consts[64]))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[2]))))
	aO = ci * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	fG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[4])))
	if uint32(fG) <= uint32(ab) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3]))) = ab + cj
	fH = *(*int32)(unsafe.Add(a, _consts[5]))
	fI = 195
	*(*uint8)(unsafe.Add(a, uint32(fH+int32(uint32(ab)>>4)))) = uint8(fI)
	H = ab
	goto h
an:
	H = ch
	goto h
ao:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = fD
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	h5 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(h5) >> 20)
	fE = *(*int32)(unsafe.Add(a, _consts[67]))
	fF = Fn1732(m, fE, 33561946, q)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = q + 32
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3]))) = aa + cg
	fB = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fB+int32(uint32(aa)>>4)))) = uint8(cf)
	ch = aa
	goto t
ad:
	fx = 0
	h1 = *(*int64)(unsafe.Add(a, _consts[68]))
	h2 = *(*int64)(unsafe.Add(a, _consts[69]))
	dI = h1 + h2
	bz = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	h3 = *(*int64)(unsafe.Add(a, _consts[71]))
	if h3 < 51 {
		bB = bz
		goto aq
	}
	h4 = *(*int64)(unsafe.Add(a, _consts[72]))
	dJ = h4 << 1
	dK = 134217728
	if dJ < dK {
		goto ar
	}
	bA = dK
as:
	if bz < bA {
		goto at
	}
	dL = bz
au:
	bB = dL
aq:
	dM = 134217728
	dN = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(dN) < uint64(dM) {
		goto av
	}
	aA = 0
aw:
	dO = 1048576
	if uint64(dO) < uint64(aA) {
		goto ax
	}
	dP = dO
ay:
	if uint64(aA) < uint64(bB) {
		goto az
	}
	dQ = bB
aA:
	if dI < dQ {
		goto aB
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn1781(m, dI)
	a = m.M
aB:
	if uint32(F) < 8193 {
		goto aC
	}
	fy = Fn1782(m, F, cf)
	a = m.M
	ch = fy
	goto t
ar:
	bA = dJ
	goto as
at:
	dL = bA
	goto au
av:
	aA = int64(uint64(dM-dN) >> 2)
	goto aw
ax:
	dP = aA
	goto ay
az:
	dQ = dP
	goto aA
aC:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[64]))))
	fz = Fn1780(m, aM)
	a = m.M
	if fz == 0 {
		goto ao
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[2]))))
	aN = aM * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	fA = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	if uint32(fA) <= uint32(aa) {
		F = cg
		goto o
	}
	goto ap
am:
	ck = 195
	fJ = m.G0
	r = fJ - 32
	m.G0 = r
	G = cj
u:
	fK = *(*int32)(unsafe.Add(a, _consts[35]))
	if fK != 0 {
		goto aD
	}
	Fn1762(m)
	a = m.M
	goto u
aE:
	H = cm
	goto h
aF:
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = fR
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	ia = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(ia) >> 20)
	fS = *(*int32)(unsafe.Add(a, _consts[67]))
	fT = Fn1732(m, fS, 33561946, r)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = r + 32
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3]))) = ac + cl
	fP = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fP+int32(uint32(ac)>>4)))) = uint8(ck)
	cm = ac
	goto v
aD:
	fL = 0
	h6 = *(*int64)(unsafe.Add(a, _consts[68]))
	h7 = *(*int64)(unsafe.Add(a, _consts[69]))
	dR = h6 + h7
	bC = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	h8 = *(*int64)(unsafe.Add(a, _consts[71]))
	if h8 < 51 {
		bE = bC
		goto aH
	}
	h9 = *(*int64)(unsafe.Add(a, _consts[72]))
	dS = h9 << 1
	dT = 134217728
	if dS < dT {
		goto aI
	}
	bD = dT
aJ:
	if bC < bD {
		goto aK
	}
	dU = bC
aL:
	bE = dU
aH:
	dV = 134217728
	dW = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(dW) < uint64(dV) {
		goto aM
	}
	aB = 0
aN:
	dX = 1048576
	if uint64(dX) < uint64(aB) {
		goto aO
	}
	dY = dX
aP:
	if uint64(aB) < uint64(bE) {
		goto aQ
	}
	dZ = bE
aR:
	if dR < dZ {
		goto aS
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn1781(m, dR)
	a = m.M
aS:
	if uint32(G) < 8193 {
		goto aT
	}
	fM = Fn1782(m, G, ck)
	a = m.M
	cm = fM
	goto v
aI:
	bD = dS
	goto aJ
aK:
	dU = bD
	goto aL
aM:
	aB = int64(uint64(dV-dW) >> 2)
	goto aN
aO:
	dY = aB
	goto aP
aQ:
	dZ = dY
	goto aR
aT:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[64]))))
	fN = Fn1780(m, aP)
	a = m.M
	if fN == 0 {
		goto aF
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[2]))))
	aQ = aP * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3])))
	fO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	if uint32(fO) <= uint32(ac) {
		G = cl
		goto u
	}
	goto aG
i:
	gk = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = ag + f
	*(*int32)(unsafe.Add(a, uint32(cC))) = E
	ah = D << 1
	if ah == gk {
		goto aU
	}
	cD = 4
	base.MemoryCopy(m, cC+cD, ag+Z+cD, ah)
aU:
	bL = 67
	if i == 0 {
		aE = bL
		ak = f
		goto d
	}
	cE = i & 3
	gl = 0
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i) < 4 {
		a0 = gl
		goto aV
	}
	aW = 0
	aX = ag + ah
aW:
	ai = aX + f
	aY = 4
	aj = cF + h + aW
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aj+aY))))
	*(*uint16)(unsafe.Add(a, uint32(ai+aY))) = uint16(gm)
	cG = 6
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aj+5))))
	*(*uint16)(unsafe.Add(a, uint32(ai+cG))) = uint16(gn)
	cH = 8
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aj+cG))))
	*(*uint16)(unsafe.Add(a, uint32(ai+cH))) = uint16(gp)
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(aj+7))))
	*(*uint16)(unsafe.Add(a, uint32(ai+10))) = uint16(gq)
	aZ = aW + aY
	if i&-4 != aZ {
		aW = aZ
		aX = aX + cH
		goto aW
	}
	if cE == 0 {
		aE = bL
		ak = f
		goto d
	}
	a0 = aZ
aV:
	cI = 4
	a1 = ag + (f + a0<<1 + ah) + cI
	a2 = cF + (a0 + h) + cI
	cJ = cE
aX:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(gr)
	cK = cJ + -1
	if cK != 0 {
		a1 = a1 + 2
		a2 = a2 + 1
		cJ = cK
		goto aX
	}
	aE = bL
	ak = f
	goto d
ai:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cs+11)>>3))+uint32(_consts[64]))))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx<<1)+uint32(_consts[2]))))
	aT = cx * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4])))
	if uint32(f6) <= uint32(ae) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3]))) = ae + cy
	f7 = *(*int32)(unsafe.Add(a, _consts[5]))
	f8 = 67
	*(*uint8)(unsafe.Add(a, uint32(f7+int32(uint32(ae)>>4)))) = uint8(f8)
	f = ae
	goto i
aZ:
	f = cw
	goto i
a0:
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = f3
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	ig = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(ig) >> 20)
	f4 = *(*int32)(unsafe.Add(a, _consts[67]))
	f5 = Fn1732(m, f4, 33561946, s)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = s + 32
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3]))) = ad + cv
	f1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(f1+int32(uint32(ad)>>4)))) = uint8(cu)
	cw = ad
	goto w
aj:
	fX = 0
	ib = *(*int64)(unsafe.Add(a, _consts[68]))
	ic = *(*int64)(unsafe.Add(a, _consts[69]))
	d0 = ib + ic
	bF = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	id = *(*int64)(unsafe.Add(a, _consts[71]))
	if id < 51 {
		bH = bF
		goto a2
	}
	ie = *(*int64)(unsafe.Add(a, _consts[72]))
	d1 = ie << 1
	d2 = 134217728
	if d1 < d2 {
		goto a3
	}
	bG = d2
a4:
	if bF < bG {
		goto a5
	}
	d3 = bF
a6:
	bH = d3
a2:
	d4 = 134217728
	d5 = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(d5) < uint64(d4) {
		goto a7
	}
	aC = 0
a8:
	d6 = 1048576
	if uint64(d6) < uint64(aC) {
		goto a9
	}
	d7 = d6
ba:
	if uint64(aC) < uint64(bH) {
		goto bb
	}
	d8 = bH
bc:
	if d0 < d8 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn1781(m, d0)
	a = m.M
bd:
	if uint32(I) < 8193 {
		goto be
	}
	fY = Fn1782(m, I, cu)
	a = m.M
	cw = fY
	goto w
a3:
	bG = d1
	goto a4
a5:
	d3 = bG
	goto a6
a7:
	aC = int64(uint64(d4-d5) >> 2)
	goto a8
a9:
	d7 = aC
	goto ba
bb:
	d8 = d7
	goto bc
be:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[64]))))
	fZ = Fn1780(m, aR)
	a = m.M
	if fZ == 0 {
		goto a0
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[2]))))
	aS = aR * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[4])))
	if uint32(f0) <= uint32(ad) {
		I = cv
		goto s
	}
	goto a1
aY:
	cz = 67
	f9 = m.G0
	t = f9 - 32
	m.G0 = t
	J = cy
x:
	ga = *(*int32)(unsafe.Add(a, _consts[35]))
	if ga != 0 {
		goto bf
	}
	Fn1762(m)
	a = m.M
	goto x
bg:
	f = cB
	goto i
bh:
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = gh
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	il = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(il) >> 20)
	gi = *(*int32)(unsafe.Add(a, _consts[67]))
	gj = Fn1732(m, gi, 33561946, t)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = t + 32
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3]))) = af + cA
	gf = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gf+int32(uint32(af)>>4)))) = uint8(cz)
	cB = af
	goto y
bf:
	gb = 0
	ih = *(*int64)(unsafe.Add(a, _consts[68]))
	ii = *(*int64)(unsafe.Add(a, _consts[69]))
	d9 = ih + ii
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	ij = *(*int64)(unsafe.Add(a, _consts[71]))
	if ij < 51 {
		bK = bI
		goto bj
	}
	ik = *(*int64)(unsafe.Add(a, _consts[72]))
	ea = ik << 1
	eb = 134217728
	if ea < eb {
		goto bk
	}
	bJ = eb
bl:
	if bI < bJ {
		goto bm
	}
	ec = bI
bn:
	bK = ec
bj:
	ed = 134217728
	ee = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(ee) < uint64(ed) {
		goto bo
	}
	aD = 0
bp:
	ef = 1048576
	if uint64(ef) < uint64(aD) {
		goto bq
	}
	eg = ef
br:
	if uint64(aD) < uint64(bK) {
		goto bs
	}
	eh = bK
bt:
	if d9 < eh {
		goto bu
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn1781(m, d9)
	a = m.M
bu:
	if uint32(J) < 8193 {
		goto bv
	}
	gc = Fn1782(m, J, cz)
	a = m.M
	cB = gc
	goto y
bk:
	bJ = ea
	goto bl
bm:
	ec = bJ
	goto bn
bo:
	aD = int64(uint64(ed-ee) >> 2)
	goto bp
bq:
	eg = aD
	goto br
bs:
	eh = eg
	goto bt
bv:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[64]))))
	gd = Fn1780(m, aU)
	a = m.M
	if gd == 0 {
		goto bh
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[2]))))
	aV = aU * 12
	af = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	ge = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	if uint32(ge) <= uint32(af) {
		J = cA
		goto x
	}
	goto bi
a:
	du = p + 1
	if du != b7 {
		by = l
		b5 = o
		p = du
		goto Y
	}
	goto ae
af:
	if k&4398046511104 == 0 {
		goto bw
	}
	cM = b + 40
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	im = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ej = im
bx:
	switch base.I32_wrap_i64(ej) {
	case 0:
		l = e
		o = n
		goto a
	default:
		goto p
	case 7:
		goto by
	}
bw:
	ei = int64(uint64(k)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	ej = ei
	goto bx
by:
	iV = *(*float64)(unsafe.Add(a, uint32(b)+40))
	if base.I32_trunc_sat_f64_u(iV) == 0 {
		l = e
		o = n
		goto a
	}
	goto p
b:
	l = V
	o = base.F64_convert_i32_u(R)
	goto a
q:
	c2 = K << 1
	c3 = c2 + 4
	if uint32(c3) < 8193 {
		goto bz
	}
	c4 = 67
	gW = m.G0
	y = gW - 32
	m.G0 = y
	P = c3
z:
	gX = *(*int32)(unsafe.Add(a, _consts[35]))
	if gX != 0 {
		goto bA
	}
	Fn1762(m)
	a = m.M
	goto z
j:
	gV = 0
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = cX + O
	*(*int32)(unsafe.Add(a, uint32(cY))) = K
	if d == gV {
		goto bB
	}
	cZ = 4
	base.MemoryCopy(m, cY+cZ, cX+u+cZ, d)
bB:
	if g == 0 {
		goto bC
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = 4
	base.MemoryCopy(m, c0+O+d+c1, c0+v+c1, g)
bC:
	V = 195
	R = O
	goto b
ag:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+11)>>3))+uint32(_consts[64]))))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[2]))))
	a6 = cS * 12
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3])))
	gH = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	if uint32(gH) <= uint32(am) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3]))) = am + cT
	gI = *(*int32)(unsafe.Add(a, _consts[5]))
	gJ = 195
	*(*uint8)(unsafe.Add(a, uint32(gI+int32(uint32(am)>>4)))) = uint8(gJ)
	O = am
	goto j
bE:
	O = cR
	goto j
bF:
	gD = 0
	gE = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = gE
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	it = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(it) >> 20)
	gF = *(*int32)(unsafe.Add(a, _consts[67]))
	gG = Fn1732(m, gF, 33561946, w)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = w + 32
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3]))) = al + cQ
	gC = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gC+int32(uint32(al)>>4)))) = uint8(cP)
	cR = al
	goto A
ah:
	gy = 0
	ip = *(*int64)(unsafe.Add(a, _consts[68]))
	iq = *(*int64)(unsafe.Add(a, _consts[69]))
	el = ip + iq
	bM = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	ir = *(*int64)(unsafe.Add(a, _consts[71]))
	if ir < 51 {
		bO = bM
		goto bH
	}
	is = *(*int64)(unsafe.Add(a, _consts[72]))
	em = is << 1
	en = 134217728
	if em < en {
		goto bI
	}
	bN = en
bJ:
	if bM < bN {
		goto bK
	}
	eo = bM
bL:
	bO = eo
bH:
	ep = 134217728
	eq = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(eq) < uint64(ep) {
		goto bM
	}
	aF = 0
bN:
	er = 1048576
	if uint64(er) < uint64(aF) {
		goto bO
	}
	es = er
bP:
	if uint64(aF) < uint64(bO) {
		goto bQ
	}
	et = bO
bR:
	if el < et {
		goto bS
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn1781(m, el)
	a = m.M
bS:
	if uint32(L) < 8193 {
		goto bT
	}
	gz = Fn1782(m, L, cP)
	a = m.M
	cR = gz
	goto A
bI:
	bN = em
	goto bJ
bK:
	eo = bN
	goto bL
bM:
	aF = int64(uint64(ep-eq) >> 2)
	goto bN
bO:
	es = aF
	goto bP
bQ:
	et = es
	goto bR
bT:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[64]))))
	gA = Fn1780(m, a4)
	a = m.M
	if gA == 0 {
		goto bF
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[2]))))
	a5 = a4 * 12
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3])))
	gB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4])))
	if uint32(gB) <= uint32(al) {
		L = cQ
		goto r
	}
	goto bG
bD:
	cU = 195
	gK = m.G0
	x = gK - 32
	m.G0 = x
	N = cT
B:
	gL = *(*int32)(unsafe.Add(a, _consts[35]))
	if gL != 0 {
		goto bU
	}
	Fn1762(m)
	a = m.M
	goto B
bV:
	O = cW
	goto j
bW:
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = gS
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	iy = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(iy) >> 20)
	gT = *(*int32)(unsafe.Add(a, _consts[67]))
	gU = Fn1732(m, gT, 33561946, x)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = x + 32
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3]))) = an + cV
	gQ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gQ+int32(uint32(an)>>4)))) = uint8(cU)
	cW = an
	goto C
bU:
	gM = 0
	iu = *(*int64)(unsafe.Add(a, _consts[68]))
	iv = *(*int64)(unsafe.Add(a, _consts[69]))
	eu = iu + iv
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	iw = *(*int64)(unsafe.Add(a, _consts[71]))
	if iw < 51 {
		bR = bP
		goto bY
	}
	ix = *(*int64)(unsafe.Add(a, _consts[72]))
	ev = ix << 1
	ew = 134217728
	if ev < ew {
		goto bZ
	}
	bQ = ew
b0:
	if bP < bQ {
		goto b1
	}
	ex = bP
b2:
	bR = ex
bY:
	ey = 134217728
	ez = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(ez) < uint64(ey) {
		goto b3
	}
	aG = 0
b4:
	eA = 1048576
	if uint64(eA) < uint64(aG) {
		goto b5
	}
	eB = eA
b6:
	if uint64(aG) < uint64(bR) {
		goto b7
	}
	eC = bR
b8:
	if eu < eC {
		goto b9
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn1781(m, eu)
	a = m.M
b9:
	if uint32(N) < 8193 {
		goto ca
	}
	gN = Fn1782(m, N, cU)
	a = m.M
	cW = gN
	goto C
bZ:
	bQ = ev
	goto b0
b1:
	ex = bQ
	goto b2
b3:
	aG = int64(uint64(ey-ez) >> 2)
	goto b4
b5:
	eB = aG
	goto b6
b7:
	eC = eB
	goto b8
ca:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[64]))))
	gO = Fn1780(m, a7)
	a = m.M
	if gO == 0 {
		goto bW
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[2]))))
	a8 = a7 * 12
	an = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	gP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4])))
	if uint32(gP) <= uint32(an) {
		N = cV
		goto B
	}
	goto bX
k:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = j + c
	*(*int32)(unsafe.Add(a, uint32(dc))) = K
	dd = dc + 4
	if e != 195 {
		goto cb
	}
	if d == 0 {
		goto e
	}
	de = d & 3
	if uint32(d) < 4 {
		bh = 0
		goto cc
	}
	be = c
	bf = u
	df = 0
cd:
	ar = j + be
	as = 4
	at = j + bf
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(at+as))))
	*(*uint16)(unsafe.Add(a, uint32(ar+as))) = uint16(hl)
	dg = 6
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(at+5))))
	*(*uint16)(unsafe.Add(a, uint32(ar+dg))) = uint16(hm)
	dh = 8
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(at+dg))))
	*(*uint16)(unsafe.Add(a, uint32(ar+dh))) = uint16(hn)
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(at+7))))
	*(*uint16)(unsafe.Add(a, uint32(ar+10))) = uint16(ho)
	bg = df + as
	if d&-4 != bg {
		be = be + dh
		bf = bf + as
		df = bg
		goto cd
	}
	if de == 0 {
		goto e
	}
	bh = bg
cc:
	di = j + 4
	bi = di + (bh + u)
	bj = di + (c + bh<<1)
	dj = de
ce:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(hp)
	dk = dj + -1
	if dk != 0 {
		bi = bi + 1
		bj = bj + 2
		dj = dk
		goto ce
	}
e:
	bk = d << 1
	if ek != 195 {
		goto cf
	}
	bY = 67
	if g == 0 {
		V = bY
		R = c
		goto b
	}
	dm = g & 3
	hq = 0
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g) < 4 {
		bp = hq
		goto cg
	}
	bl = 0
	bm = j + bk
ch:
	au = bm + c
	bn = 4
	av = dn + v + bl
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(av+bn))))
	*(*uint16)(unsafe.Add(a, uint32(au+bn))) = uint16(hr)
	do = 6
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(av+5))))
	*(*uint16)(unsafe.Add(a, uint32(au+do))) = uint16(hs)
	dp = 8
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(av+do))))
	*(*uint16)(unsafe.Add(a, uint32(au+dp))) = uint16(ht)
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(av+7))))
	*(*uint16)(unsafe.Add(a, uint32(au+10))) = uint16(hu)
	bo = bl + bn
	if g&-4 != bo {
		bl = bo
		bm = bm + dp
		goto ch
	}
	if dm == 0 {
		V = bY
		R = c
		goto b
	}
	bp = bo
cg:
	dq = 4
	bq = j + (c + bp<<1 + bk) + dq
	br = dn + (bp + v) + dq
	dr = dm
ci:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(hv)
	ds = dr + -1
	if ds != 0 {
		bq = bq + 2
		br = br + 1
		dr = ds
		goto ci
	}
	V = bY
	R = c
	goto b
bz:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c2+11)>>3))+uint32(_consts[64]))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[2]))))
	bb = c7 * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	if uint32(g7) <= uint32(ap) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3]))) = ap + c8
	g8 = *(*int32)(unsafe.Add(a, _consts[5]))
	g9 = 67
	*(*uint8)(unsafe.Add(a, uint32(g8+int32(uint32(ap)>>4)))) = uint8(g9)
	c = ap
	goto k
ck:
	c = c6
	goto k
cl:
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = g4
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	iD = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(iD) >> 20)
	g5 = *(*int32)(unsafe.Add(a, _consts[67]))
	g6 = Fn1732(m, g5, 33561946, y)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = y + 32
	goto ck
cm:
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3]))) = ao + c5
	g2 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(ao)>>4)))) = uint8(c4)
	c6 = ao
	goto D
bA:
	gY = 0
	iz = *(*int64)(unsafe.Add(a, _consts[68]))
	iA = *(*int64)(unsafe.Add(a, _consts[69]))
	eD = iz + iA
	bS = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	iB = *(*int64)(unsafe.Add(a, _consts[71]))
	if iB < 51 {
		bU = bS
		goto cn
	}
	iC = *(*int64)(unsafe.Add(a, _consts[72]))
	eE = iC << 1
	eF = 134217728
	if eE < eF {
		goto co
	}
	bT = eF
cp:
	if bS < bT {
		goto cq
	}
	eG = bS
cr:
	bU = eG
cn:
	eH = 134217728
	eI = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(eI) < uint64(eH) {
		goto cs
	}
	aH = 0
ct:
	eJ = 1048576
	if uint64(eJ) < uint64(aH) {
		goto cu
	}
	eK = eJ
cv:
	if uint64(aH) < uint64(bU) {
		goto cw
	}
	eL = bU
cx:
	if eD < eL {
		goto cy
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn1781(m, eD)
	a = m.M
cy:
	if uint32(P) < 8193 {
		goto cz
	}
	gZ = Fn1782(m, P, c4)
	a = m.M
	c6 = gZ
	goto D
co:
	bT = eE
	goto cp
cq:
	eG = bT
	goto cr
cs:
	aH = int64(uint64(eH-eI) >> 2)
	goto ct
cu:
	eK = aH
	goto cv
cw:
	eL = eK
	goto cx
cz:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[64]))))
	g0 = Fn1780(m, a9)
	a = m.M
	if g0 == 0 {
		goto cl
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[2]))))
	ba = a9 * 12
	ao = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4])))
	if uint32(g1) <= uint32(ao) {
		P = c5
		goto z
	}
	goto cm
cj:
	c9 = 67
	ha = m.G0
	z = ha - 32
	m.G0 = z
	Q = c8
E:
	hb = *(*int32)(unsafe.Add(a, _consts[35]))
	if hb != 0 {
		goto cA
	}
	Fn1762(m)
	a = m.M
	goto E
cB:
	c = db
	goto k
cC:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = hi
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	iI = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(iI) >> 20)
	hj = *(*int32)(unsafe.Add(a, _consts[67]))
	hk = Fn1732(m, hj, 33561946, z)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = z + 32
	goto cB
cD:
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3]))) = aq + da
	hg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hg+int32(uint32(aq)>>4)))) = uint8(c9)
	db = aq
	goto F
cA:
	hc = 0
	iE = *(*int64)(unsafe.Add(a, _consts[68]))
	iF = *(*int64)(unsafe.Add(a, _consts[69]))
	eM = iE + iF
	bV = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	iG = *(*int64)(unsafe.Add(a, _consts[71]))
	if iG < 51 {
		bX = bV
		goto cE
	}
	iH = *(*int64)(unsafe.Add(a, _consts[72]))
	eN = iH << 1
	eO = 134217728
	if eN < eO {
		goto cF
	}
	bW = eO
cG:
	if bV < bW {
		goto cH
	}
	eP = bV
cI:
	bX = eP
cE:
	eQ = 134217728
	eR = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(eR) < uint64(eQ) {
		goto cJ
	}
	aI = 0
cK:
	eS = 1048576
	if uint64(eS) < uint64(aI) {
		goto cL
	}
	eT = eS
cM:
	if uint64(aI) < uint64(bX) {
		goto cN
	}
	eU = bX
cO:
	if eM < eU {
		goto cP
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn1781(m, eM)
	a = m.M
cP:
	if uint32(Q) < 8193 {
		goto cQ
	}
	hd = Fn1782(m, Q, c9)
	a = m.M
	db = hd
	goto F
cF:
	bW = eN
	goto cG
cH:
	eP = bW
	goto cI
cJ:
	aI = int64(uint64(eQ-eR) >> 2)
	goto cK
cL:
	eT = aI
	goto cM
cN:
	eU = eT
	goto cO
cQ:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[64]))))
	he = Fn1780(m, bc)
	a = m.M
	if he == 0 {
		goto cC
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[2]))))
	bd = bc * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3])))
	hf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4])))
	if uint32(hf) <= uint32(aq) {
		Q = da
		goto E
	}
	goto cD
cb:
	dl = d << 1
	if dl == 0 {
		goto e
	}
	base.MemoryCopy(m, dd, j+u+4, dl)
	goto e
cf:
	dt = g << 1
	if dt == 0 {
		goto cR
	}
	hw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dd+bk, hw+v+4, dt)
cR:
	V = 67
	R = c
	goto b
W:
	dv = 33561581
	goto X
U:
	dw = 33561532
	goto V
l:
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[0]))
	dG = hY + az
	*(*int32)(unsafe.Add(a, uint32(dG))) = bs
	if bs == hX {
		goto cS
	}
	base.MemoryCopy(m, dG+4, S, bs)
cS:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(az)
	goto f
S:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+11)>>3))+uint32(_consts[64]))))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(dB<<1)+uint32(_consts[2]))))
	bv = dB * 12
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if uint32(hJ) <= uint32(ax) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3]))) = ax + dC
	hK = *(*int32)(unsafe.Add(a, _consts[5]))
	hL = 195
	*(*uint8)(unsafe.Add(a, uint32(hK+int32(uint32(ax)>>4)))) = uint8(hL)
	az = ax
	goto l
cU:
	az = dA
	goto l
cV:
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = hG
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	iN = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(iN) >> 20)
	hH = *(*int32)(unsafe.Add(a, _consts[67]))
	hI = Fn1732(m, hH, 33561946, B)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = B + 32
	goto cU
cW:
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3]))) = aw + dz
	hE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(aw)>>4)))) = uint8(dy)
	dA = aw
	goto G
T:
	hA = 0
	iJ = *(*int64)(unsafe.Add(a, _consts[68]))
	iK = *(*int64)(unsafe.Add(a, _consts[69]))
	eW = iJ + iK
	bZ = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	iL = *(*int64)(unsafe.Add(a, _consts[71]))
	if iL < 51 {
		b1 = bZ
		goto cX
	}
	iM = *(*int64)(unsafe.Add(a, _consts[72]))
	eX = iM << 1
	eY = 134217728
	if eX < eY {
		goto cY
	}
	b0 = eY
cZ:
	if bZ < b0 {
		goto c0
	}
	eZ = bZ
c1:
	b1 = eZ
cX:
	e0 = 134217728
	e1 = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(e1) < uint64(e0) {
		goto c2
	}
	aJ = 0
c3:
	e2 = 1048576
	if uint64(e2) < uint64(aJ) {
		goto c4
	}
	e3 = e2
c5:
	if uint64(aJ) < uint64(b1) {
		goto c6
	}
	e4 = b1
c7:
	if eW < e4 {
		goto c8
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn1781(m, eW)
	a = m.M
c8:
	if uint32(T) < 8193 {
		goto c9
	}
	hB = Fn1782(m, T, dy)
	a = m.M
	dA = hB
	goto G
cY:
	b0 = eX
	goto cZ
c0:
	eZ = b0
	goto c1
c2:
	aJ = int64(uint64(e0-e1) >> 2)
	goto c3
c4:
	e3 = aJ
	goto c5
c6:
	e4 = e3
	goto c7
c9:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[64]))))
	hC = Fn1780(m, bt)
	a = m.M
	if hC == 0 {
		goto cV
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[2]))))
	bu = bt * 12
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	hD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	if uint32(hD) <= uint32(aw) {
		T = dz
		goto m
	}
	goto cW
cT:
	dD = 195
	hM = m.G0
	C = hM - 32
	m.G0 = C
	U = dC
H:
	hN = *(*int32)(unsafe.Add(a, _consts[35]))
	if hN != 0 {
		goto da
	}
	Fn1762(m)
	a = m.M
	goto H
db:
	az = dF
	goto l
dc:
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = hU
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	iS = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(iS) >> 20)
	hV = *(*int32)(unsafe.Add(a, _consts[67]))
	hW = Fn1732(m, hV, 33561946, C)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = C + 32
	goto db
J:
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3]))) = ay + dE
	hS = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hS+int32(uint32(ay)>>4)))) = uint8(dD)
	dF = ay
	goto I
da:
	hO = 0
	iO = *(*int64)(unsafe.Add(a, _consts[68]))
	iP = *(*int64)(unsafe.Add(a, _consts[69]))
	e5 = iO + iP
	b2 = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	iQ = *(*int64)(unsafe.Add(a, _consts[71]))
	if iQ < 51 {
		b4 = b2
		goto dd
	}
	iR = *(*int64)(unsafe.Add(a, _consts[72]))
	e6 = iR << 1
	e7 = 134217728
	if e6 < e7 {
		goto de
	}
	b3 = e7
df:
	if b2 < b3 {
		goto dg
	}
	e8 = b2
dh:
	b4 = e8
dd:
	e9 = 134217728
	fa = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(fa) < uint64(e9) {
		goto di
	}
	aK = 0
dj:
	fb = 1048576
	if uint64(fb) < uint64(aK) {
		goto dk
	}
	fc = fb
dl:
	if uint64(aK) < uint64(b4) {
		goto dm
	}
	fd = b4
dn:
	if e5 < fd {
		goto do
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn1781(m, e5)
	a = m.M
do:
	if uint32(U) < 8193 {
		goto dp
	}
	hP = Fn1782(m, U, dD)
	a = m.M
	dF = hP
	goto I
de:
	b3 = e6
	goto df
dg:
	e8 = b3
	goto dh
di:
	aK = int64(uint64(e9-fa) >> 2)
	goto dj
dk:
	fc = aK
	goto dl
dm:
	fd = fc
	goto dn
dp:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[64]))))
	hQ = Fn1780(m, bw)
	a = m.M
	if hQ == 0 {
		goto dc
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[2]))))
	bx = bw * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	hR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[4])))
	if uint32(hR) <= uint32(ay) {
		U = dE
		goto H
	}
	goto J
	goto J
}
func Fn1896(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var bx, c, aq, d, A, B, C, D, ar, as, at, E, F, G, H, au int32
	var I, av, b int32
	var e int64
	var f, aw, ax, ay, J, K, az, aA, aB, aC, aD, aE, aF, aG, aH, g float64
	var aI, aJ, aK, L, h, aL, aM, aN, N, aO, aP, aQ, aR, aS, aT, O float64
	var aU, aV, aW, aX, aY, aZ, P, a0, a1, a2, a3, a4, a5, by, a6, bz float64
	var bA, i, a7, a8, a9, Q, R, j, k, w, S, ba, s, bb, T, bc float64
	var U, bd, be, V, W, X, l, n, x, Y, bf, t, bg, Z, bh, aa float64
	var bi, bj, ab, ac, ad, o, p, y, ae, bk, u, bl, af, bm, ag, bn float64
	var bo, ah, ai, aj, bp, bq, br, q, r, z, ak, bs, v, bt, al, bu float64
	var am, bv, bw, an, ao, ap float64
	bx = m.G0
	c = bx - 48
	m.G0 = c
	e = base.I64_reinterpret_f64(l0)
	aq = base.I32_wrap_i64(int64(uint64(e) >> 32))
	d = aq & 2147483647
	if 1074752122 < uint32(d) {
		if uint32(d) < 1075594812 {
			if uint32(d) < 1075183037 {
				if d == 1074977148 {
					i = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
					E = base.I32_trunc_sat_f64_s(i)
					a7 = base.F64_add(l0, base.F64_mul(i, float64(-1.5707963267341256)))
					a8 = base.F64_mul(i, float64(6.077100506506192e-11))
					a9 = base.F64_sub(a7, a8)
					if base.F64_lt(a9, float64(-0.7853981633974483)) != 0 {
						R = base.F64_add(i, float64(-1))
						F = E + -1
						j = R
						k = base.F64_add(l0, base.F64_mul(R, float64(-1.5707963267341256)))
						w = base.F64_mul(R, float64(6.077100506506192e-11))
					} else {
						if base.F64_gt(a9, float64(0.7853981633974483)) == 0 {
							F = E
							j = i
							k = a7
							w = a8
						} else {
							Q = base.F64_add(i, float64(1))
							F = E + 1
							j = Q
							k = base.F64_add(l0, base.F64_mul(Q, float64(-1.5707963267341256)))
							w = base.F64_mul(Q, float64(6.077100506506192e-11))
						}
					}
					S = base.F64_sub(k, w)
					*(*float64)(unsafe.Add(a, uint32(l1))) = S
					if 4544132024016830464 <= uint64(base.I64_reinterpret_f64(S)&9218868437227405312) {
						V = S
						W = k
						X = w
					} else {
						ba = base.F64_mul(j, float64(6.077100506303966e-11))
						s = base.F64_sub(k, ba)
						bb = base.F64_sub(base.F64_mul(j, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(k, s), ba))
						T = base.F64_sub(s, bb)
						*(*float64)(unsafe.Add(a, uint32(l1))) = T
						if uint64(base.I64_reinterpret_f64(T)&9151314442816847872) <= 4395513236313604095 {
							bc = base.F64_mul(j, float64(2.0222662487111665e-21))
							U = base.F64_sub(s, bc)
							bd = base.F64_sub(base.F64_mul(j, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(s, U), bc))
							be = base.F64_sub(U, bd)
							*(*float64)(unsafe.Add(a, uint32(l1))) = be
							V = be
							W = U
							X = bd
						} else {
							V = T
							W = s
							X = bb
						}
					}
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(W, V), X)
					b = F
				} else {
					if e < 0 {
						aR = base.F64_add(l0, float64(4.712388980202377))
						aS = float64(1.8231301519518578e-10)
						aT = base.F64_add(aR, aS)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aT
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aR, aT), aS)
						b = -3
					} else {
						aO = base.F64_add(l0, float64(-4.712388980202377))
						aP = float64(-1.8231301519518578e-10)
						aQ = base.F64_add(aO, aP)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aQ
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aO, aQ), aP)
						b = 3
					}
				}
			} else {
				if d != 1075388923 {
					if e < 0 {
						aX = base.F64_add(l0, float64(6.2831853069365025))
						aY = float64(2.430840202602477e-10)
						aZ = base.F64_add(aX, aY)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aZ
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aX, aZ), aY)
						b = -4
					} else {
						aU = base.F64_add(l0, float64(-6.2831853069365025))
						aV = float64(-2.430840202602477e-10)
						aW = base.F64_add(aU, aV)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aW
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aU, aW), aV)
						b = 4
					}
				} else {
					h = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
					C = base.I32_trunc_sat_f64_s(h)
					aL = base.F64_add(l0, base.F64_mul(h, float64(-1.5707963267341256)))
					aM = base.F64_mul(h, float64(6.077100506506192e-11))
					aN = base.F64_sub(aL, aM)
					if base.F64_lt(aN, float64(-0.7853981633974483)) == 0 {
						if base.F64_gt(aN, float64(0.7853981633974483)) == 0 {
							G = C
							l = h
							n = aL
							x = aM
						} else {
							O = base.F64_add(h, float64(1))
							G = C + 1
							l = O
							n = base.F64_add(l0, base.F64_mul(O, float64(-1.5707963267341256)))
							x = base.F64_mul(O, float64(6.077100506506192e-11))
						}
					} else {
						N = base.F64_add(h, float64(-1))
						G = C + -1
						l = N
						n = base.F64_add(l0, base.F64_mul(N, float64(-1.5707963267341256)))
						x = base.F64_mul(N, float64(6.077100506506192e-11))
					}
					Y = base.F64_sub(n, x)
					*(*float64)(unsafe.Add(a, uint32(l1))) = Y
					if 4544132024016830464 <= uint64(base.I64_reinterpret_f64(Y)&9218868437227405312) {
						ab = Y
						ac = n
						ad = x
					} else {
						bf = base.F64_mul(l, float64(6.077100506303966e-11))
						t = base.F64_sub(n, bf)
						bg = base.F64_sub(base.F64_mul(l, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(n, t), bf))
						Z = base.F64_sub(t, bg)
						*(*float64)(unsafe.Add(a, uint32(l1))) = Z
						if uint64(base.I64_reinterpret_f64(Z)&9151314442816847872) <= 4395513236313604095 {
							bh = base.F64_mul(l, float64(2.0222662487111665e-21))
							aa = base.F64_sub(t, bh)
							bi = base.F64_sub(base.F64_mul(l, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(t, aa), bh))
							bj = base.F64_sub(aa, bi)
							*(*float64)(unsafe.Add(a, uint32(l1))) = bj
							ab = bj
							ac = aa
							ad = bi
						} else {
							ab = Z
							ac = t
							ad = bg
						}
					}
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ac, ab), ad)
					b = G
				}
			}
		} else {
			if 1094263291 <= uint32(d) {
				if uint32(d) < 2146435072 {
					a1 = base.F64_reinterpret_i64(e&4503599627370495 | 4710765210229538816)
					a2 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(a1))
					*(*float64)(unsafe.Add(a, uint32(c)+8)) = a2
					a3 = float64(1.6777216e+07)
					a4 = base.F64_mul(base.F64_sub(a1, a2), a3)
					a5 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(a4))
					*(*float64)(unsafe.Add(a, uint32(c)+16)) = a5
					*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_mul(base.F64_sub(a4, a5), a3)
					D = c + 24
					ar = 4
					for {
						as = ar + -1
						by = *(*float64)(unsafe.Add(a, uint32(D)))
						if base.F64_eq(by, float64(0)) != 0 {
							D = D + -8
							ar = as
							continue
						}
						break
						break
					}
					at = Fn1893(m, c+8, c+32, int32(uint32(d)>>20)+-1046, as, 1)
					a = m.M
					a6 = *(*float64)(unsafe.Add(a, uint32(c)+32))
					if -1 < e {
						*(*float64)(unsafe.Add(a, uint32(l1))) = a6
						bA = *(*float64)(unsafe.Add(a, uint32(c)+40))
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = bA
						b = at
					} else {
						*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(a6)
						bz = *(*float64)(unsafe.Add(a, uint32(c)+40))
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(bz)
						b = 0 - at
					}
				} else {
					a0 = base.F64_sub(l0, l0)
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = a0
					*(*float64)(unsafe.Add(a, uint32(l1))) = a0
					b = 0
				}
			} else {
				g = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
				B = base.I32_trunc_sat_f64_s(g)
				aI = base.F64_add(l0, base.F64_mul(g, float64(-1.5707963267341256)))
				aJ = base.F64_mul(g, float64(6.077100506506192e-11))
				aK = base.F64_sub(aI, aJ)
				if base.F64_lt(aK, float64(-0.7853981633974483)) == 0 {
					if base.F64_gt(aK, float64(0.7853981633974483)) == 0 {
						H = B
						o = g
						p = aI
						y = aJ
					} else {
						P = base.F64_add(g, float64(1))
						H = B + 1
						o = P
						p = base.F64_add(l0, base.F64_mul(P, float64(-1.5707963267341256)))
						y = base.F64_mul(P, float64(6.077100506506192e-11))
					}
				} else {
					L = base.F64_add(g, float64(-1))
					H = B + -1
					o = L
					p = base.F64_add(l0, base.F64_mul(L, float64(-1.5707963267341256)))
					y = base.F64_mul(L, float64(6.077100506506192e-11))
				}
				ae = base.F64_sub(p, y)
				*(*float64)(unsafe.Add(a, uint32(l1))) = ae
				au = int32(uint32(d) >> 20)
				if au-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ae))>>52))&2047 <= 16 {
					ah = ae
					ai = p
					aj = y
				} else {
					bk = base.F64_mul(o, float64(6.077100506303966e-11))
					u = base.F64_sub(p, bk)
					bl = base.F64_sub(base.F64_mul(o, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(p, u), bk))
					af = base.F64_sub(u, bl)
					*(*float64)(unsafe.Add(a, uint32(l1))) = af
					if 50 <= au-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(af))>>52))&2047 {
						bm = base.F64_mul(o, float64(2.0222662487111665e-21))
						ag = base.F64_sub(u, bm)
						bn = base.F64_sub(base.F64_mul(o, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(u, ag), bm))
						bo = base.F64_sub(ag, bn)
						*(*float64)(unsafe.Add(a, uint32(l1))) = bo
						ah = bo
						ai = ag
						aj = bn
					} else {
						ah = af
						ai = u
						aj = bl
					}
				}
				*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ai, ah), aj)
				b = H
			}
		}
	} else {
		if aq&1048575 != 598523 {
			if 1073928572 < uint32(d) {
				if -1 < e {
					bp = base.F64_add(l0, float64(-3.1415926534682512))
					bq = float64(-1.2154201013012384e-10)
					br = base.F64_add(bp, bq)
					*(*float64)(unsafe.Add(a, uint32(l1))) = br
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(bp, br), bq)
					b = 2
				} else {
					aF = base.F64_add(l0, float64(3.1415926534682512))
					aG = float64(1.2154201013012384e-10)
					aH = base.F64_add(aF, aG)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aH
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aF, aH), aG)
					b = -2
				}
			} else {
				if e <= -1 {
					aC = base.F64_add(l0, float64(1.5707963267341256))
					aD = float64(6.077100506506192e-11)
					aE = base.F64_add(aC, aD)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aE
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aC, aE), aD)
					b = -1
				} else {
					az = base.F64_add(l0, float64(-1.5707963267341256))
					aA = float64(-6.077100506506192e-11)
					aB = base.F64_add(az, aA)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aB
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(az, aB), aA)
					b = 1
				}
			}
		} else {
			f = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
			A = base.I32_trunc_sat_f64_s(f)
			aw = base.F64_add(l0, base.F64_mul(f, float64(-1.5707963267341256)))
			ax = base.F64_mul(f, float64(6.077100506506192e-11))
			ay = base.F64_sub(aw, ax)
			if base.F64_lt(ay, float64(-0.7853981633974483)) == 0 {
				if base.F64_gt(ay, float64(0.7853981633974483)) == 0 {
					I = A
					q = f
					r = aw
					z = ax
				} else {
					K = base.F64_add(f, float64(1))
					I = A + 1
					q = K
					r = base.F64_add(l0, base.F64_mul(K, float64(-1.5707963267341256)))
					z = base.F64_mul(K, float64(6.077100506506192e-11))
				}
			} else {
				J = base.F64_add(f, float64(-1))
				I = A + -1
				q = J
				r = base.F64_add(l0, base.F64_mul(J, float64(-1.5707963267341256)))
				z = base.F64_mul(J, float64(6.077100506506192e-11))
			}
			ak = base.F64_sub(r, z)
			*(*float64)(unsafe.Add(a, uint32(l1))) = ak
			av = int32(uint32(d) >> 20)
			if av-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ak))>>52))&2047 <= 16 {
				an = ak
				ao = r
				ap = z
			} else {
				bs = base.F64_mul(q, float64(6.077100506303966e-11))
				v = base.F64_sub(r, bs)
				bt = base.F64_sub(base.F64_mul(q, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(r, v), bs))
				al = base.F64_sub(v, bt)
				*(*float64)(unsafe.Add(a, uint32(l1))) = al
				if 50 <= av-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(al))>>52))&2047 {
					bu = base.F64_mul(q, float64(2.0222662487111665e-21))
					am = base.F64_sub(v, bu)
					bv = base.F64_sub(base.F64_mul(q, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(v, am), bu))
					bw = base.F64_sub(am, bv)
					*(*float64)(unsafe.Add(a, uint32(l1))) = bw
					an = bw
					ao = am
					ap = bv
				} else {
					an = al
					ao = v
					ap = bt
				}
			}
			*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ao, an), ap)
			b = I
		}
	}
	m.G0 = c + 48
	return b
}

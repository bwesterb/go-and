//go:build !purego

package and

func and(dst, a, b []byte) {
	l := uint64(0)
	if len(a) >= 512 && avx512Worthwhile() {
		l = uint64(len(a)) >> 9
		andAVX512(&dst[0], &a[0], &b[0], l)
		l <<= 9
	}
	if hasAVX2() {
		if n := uint64(len(a)-int(l)) >> 8; n != 0 {
			andAVX2(&dst[l], &a[l], &b[l], n)
			l += n << 8
		}
	} else if hasAVX() {
		if n := uint64(len(a)-int(l)) >> 7; n != 0 {
			andAVX(&dst[l], &a[l], &b[l], n)
			l += n << 7
		}
	}
	andGeneric(dst[l:], a[l:], b[l:])
}

func or(dst, a, b []byte) {
	l := uint64(0)
	if len(a) >= 512 && avx512Worthwhile() {
		l = uint64(len(a)) >> 9
		orAVX512(&dst[0], &a[0], &b[0], l)
		l <<= 9
	}
	if hasAVX2() {
		if n := uint64(len(a)-int(l)) >> 8; n != 0 {
			orAVX2(&dst[l], &a[l], &b[l], n)
			l += n << 8
		}
	} else if hasAVX() {
		if n := uint64(len(a)-int(l)) >> 7; n != 0 {
			orAVX(&dst[l], &a[l], &b[l], n)
			l += n << 7
		}
	}
	orGeneric(dst[l:], a[l:], b[l:])
}

func xor(dst, a, b []byte) {
	l := uint64(0)
	if len(a) >= 512 && avx512Worthwhile() {
		l = uint64(len(a)) >> 9
		xorAVX512(&dst[0], &a[0], &b[0], l)
		l <<= 9
	}
	if hasAVX2() {
		if n := uint64(len(a)-int(l)) >> 8; n != 0 {
			xorAVX2(&dst[l], &a[l], &b[l], n)
			l += n << 8
		}
	} else if hasAVX() {
		if n := uint64(len(a)-int(l)) >> 7; n != 0 {
			xorAVX(&dst[l], &a[l], &b[l], n)
			l += n << 7
		}
	}
	xorGeneric(dst[l:], a[l:], b[l:])
}

func andNot(dst, a, b []byte) {
	l := uint64(0)
	if len(a) >= 512 && avx512Worthwhile() {
		l = uint64(len(a)) >> 9
		andNotAVX512(&dst[0], &a[0], &b[0], l)
		l <<= 9
	}
	if hasAVX2() {
		if n := uint64(len(a)-int(l)) >> 8; n != 0 {
			andNotAVX2(&dst[l], &a[l], &b[l], n)
			l += n << 8
		}
	} else if hasAVX() {
		if n := uint64(len(a)-int(l)) >> 7; n != 0 {
			andNotAVX(&dst[l], &a[l], &b[l], n)
			l += n << 7
		}
	}
	andNotGeneric(dst[l:], a[l:], b[l:])
}

func not(dst, a []byte) {
	l := uint64(0)
	if len(a) >= 512 && avx512Worthwhile() {
		l = uint64(len(a)) >> 9
		notAVX512(&dst[0], &a[0], l)
		l <<= 9
	}
	if hasAVX2() {
		if n := uint64(len(a)-int(l)) >> 8; n != 0 {
			notAVX2(&dst[l], &a[l], n)
			l += n << 8
		}
	} else if hasAVX() {
		if n := uint64(len(a)-int(l)) >> 7; n != 0 {
			notAVX(&dst[l], &a[l], n)
			l += n << 7
		}
	}
	notGeneric(dst[l:], a[l:])
}

func popcnt(a []byte) int {
	l := uint64(0)
	var ret int
	if len(a) >= 512 && hasAVX512VPOPCNTDQ() {
		l = uint64(len(a)) >> 9
		ret = popcntAVX512(&a[0], l)
		l <<= 9
	}
	if hasPopcnt() {
		if n := uint64(len(a)-int(l)) >> 6; n != 0 {
			ret += popcntAsm(&a[l], n)
			l += n << 6
		}
	}
	ret += popcntGeneric(a[l:])
	return ret
}

func popcntMasked(a, b []byte) int {
	l := uint64(0)
	var ret int
	if len(a) >= 512 && hasAVX512VPOPCNTDQ() {
		l = uint64(len(a)) >> 9
		ret = popcntMaskedAVX512(&a[0], &b[0], l)
		l <<= 9
	}
	if hasPopcnt() && hasAVX() {
		if n := uint64(len(a)-int(l)) >> 5; n != 0 {
			ret += popcntMaskedAsmAVX(&a[l], &b[l], n)
			l += n << 5
		}
	}
	ret += popcntMaskedGeneric(a[l:], b[l:])
	return ret
}

func memset(dst []byte, b byte) {
	l := uint64(0)
	if len(dst) >= 64 && avx512Worthwhile() {
		l = uint64(len(dst)) >> 6
		memsetAVX512(&dst[0], l, b)
		l <<= 6
	}
	if hasAVX2() {
		if n := uint64(len(dst)-int(l)) >> 5; n != 0 {
			memsetAVX2(&dst[l], n, b)
			l += n << 5
		}
	} else if hasAVX() {
		if n := uint64(len(dst)-int(l)) >> 4; n != 0 {
			memsetAVX(&dst[l], n, b)
			l += n << 4
		}
	}
	memsetGeneric(dst[l:], b)
}

func any_(a []byte) bool {
	l := uint64(0)
	if len(a) >= 512 && avx512Worthwhile() {
		l = uint64(len(a)) >> 9
		if anyAVX512(&a[0], l) {
			return true
		}
		l <<= 9
	}
	if hasAVX() {
		if n := uint64(len(a)-int(l)) >> 8; n != 0 {
			if anyAVX(&a[l], n) {
				return true
			}
			l += n << 8
		}
	}
	return anyGeneric(a[l:])
}

func anyMasked(a, b []byte) bool {
	l := uint64(0)
	if len(a) >= 512 && avx512Worthwhile() {
		l = uint64(len(a)) >> 9
		if anyMaskedAVX512(&a[0], &b[0], l) {
			return true
		}
		l <<= 9
	}
	if hasAVX() {
		if n := uint64(len(a)-int(l)) >> 8; n != 0 {
			if anyMaskedAVX(&a[l], &b[l], n) {
				return true
			}
			l += n << 8
		}
	}
	return anyMaskedGeneric(a[l:], b[l:])
}

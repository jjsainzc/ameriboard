// Code generated from mbelib 9a04ed5 by ccgo v4.39.6; DO NOT EDIT.
// Copyright (C) 2010 mbelib Author. See mbelib-LICENSE.

//go:build linux && arm64

package mbelib

import (
	"math"
	"reflect"
	"unsafe"

	"modernc.org/libc"
)

var _ = math.Pi
var _ reflect.Type
var _ unsafe.Pointer

const BUFSIZ = 1024
const EXIT_FAILURE = 1
const EXIT_SUCCESS = 0
const FILENAME_MAX = 4096
const FOPEN_MAX = 1000
const FP_ILOGB0 = "FP_ILOGBNAN"
const FP_INFINITE = 1
const FP_NAN = 0
const FP_NORMAL = 4
const FP_SUBNORMAL = 3
const FP_ZERO = 2
const HUGE = 3.40282346638528859812e+38
const HUGE_VALF = "INFINITY"
const L_ctermid = 20
const L_cuserid = 20
const L_tmpnam = 20
const MATH_ERREXCEPT = 2
const MATH_ERRNO = 1
const MBELIB_VERSION = "1.3.0"
const M_1_PI = 0.31830988618379067154
const M_2_PI = 0.63661977236758134308
const M_2_SQRTPI = 1.12837916709551257390
const M_E = 2.7182818284590452354
const M_LN10 = 2.30258509299404568402
const M_LN2 = 0.69314718055994530942
const M_LOG10E = 0.43429448190325182765
const M_LOG2E = 1.4426950408889634074
const M_PI = 3.141592653589793
const M_PI_2 = 1.57079632679489661923
const M_PI_4 = 0.78539816339744830962
const M_SQRT1_2 = 0.70710678118654752440
const M_SQRT2 = 1.4142135623730951
const P_tmpdir = "/tmp"
const RAND_MAX = 0x7fffffff
const TMP_MAX = 10000
const WNOHANG = 1
const WUNTRACED = 2
const _GNU_SOURCE = 1
const _IOFBF = 0
const _IOLBF = 1
const _IONBF = 2
const _LP64 = 1
const _STDC_PREDEF_H = 1
const __ATOMIC_ACQUIRE = 2
const __ATOMIC_ACQ_REL = 4
const __ATOMIC_CONSUME = 1
const __ATOMIC_HLE_ACQUIRE = 65536
const __ATOMIC_HLE_RELEASE = 131072
const __ATOMIC_RELAXED = 0
const __ATOMIC_RELEASE = 3
const __ATOMIC_SEQ_CST = 5
const __BIGGEST_ALIGNMENT__ = 16
const __BIG_ENDIAN = 4321
const __BYTE_ORDER = 1234
const __BYTE_ORDER__ = "__ORDER_LITTLE_ENDIAN__"
const __CCGO__ = 1
const __CHAR_BIT__ = 8
const __DBL_DECIMAL_DIG__ = 17
const __DBL_DIG__ = 15
const __DBL_HAS_DENORM__ = 1
const __DBL_HAS_INFINITY__ = 1
const __DBL_HAS_QUIET_NAN__ = 1
const __DBL_IS_IEC_60559__ = 2
const __DBL_MANT_DIG__ = 53
const __DBL_MAX_10_EXP__ = 308
const __DBL_MAX_EXP__ = 1024
const __DEC128_EPSILON__ = 1e-33
const __DEC128_MANT_DIG__ = 34
const __DEC128_MAX_EXP__ = 6145
const __DEC128_MAX__ = "9.999999999999999999999999999999999E6144"
const __DEC128_MIN__ = 1e-6143
const __DEC128_SUBNORMAL_MIN__ = 0.000000000000000000000000000000001e-6143
const __DEC32_EPSILON__ = 1e-6
const __DEC32_MANT_DIG__ = 7
const __DEC32_MAX_EXP__ = 97
const __DEC32_MAX__ = 9.999999e96
const __DEC32_MIN__ = 1e-95
const __DEC32_SUBNORMAL_MIN__ = 0.000001e-95
const __DEC64_EPSILON__ = 1e-15
const __DEC64_MANT_DIG__ = 16
const __DEC64_MAX_EXP__ = 385
const __DEC64_MAX__ = "9.999999999999999E384"
const __DEC64_MIN__ = 1e-383
const __DEC64_SUBNORMAL_MIN__ = 0.000000000000001e-383
const __DECIMAL_BID_FORMAT__ = 1
const __DECIMAL_DIG__ = 21
const __DEC_EVAL_METHOD__ = 2
const __ELF__ = 1
const __FINITE_MATH_ONLY__ = 0
const __FLOAT_WORD_ORDER__ = "__ORDER_LITTLE_ENDIAN__"
const __FLT128_DECIMAL_DIG__ = 36
const __FLT128_DENORM_MIN__ = 6.47517511943802511092443895822764655e-4966
const __FLT128_DIG__ = 33
const __FLT128_EPSILON__ = 1.92592994438723585305597794258492732e-34
const __FLT128_HAS_DENORM__ = 1
const __FLT128_HAS_INFINITY__ = 1
const __FLT128_HAS_QUIET_NAN__ = 1
const __FLT128_IS_IEC_60559__ = 2
const __FLT128_MANT_DIG__ = 113
const __FLT128_MAX_10_EXP__ = 4932
const __FLT128_MAX_EXP__ = 16384
const __FLT128_MAX__ = "1.18973149535723176508575932662800702e+4932"
const __FLT128_MIN__ = 3.36210314311209350626267781732175260e-4932
const __FLT128_NORM_MAX__ = "1.18973149535723176508575932662800702e+4932"
const __FLT16_DECIMAL_DIG__ = 5
const __FLT16_DENORM_MIN__ = 5.96046447753906250000000000000000000e-8
const __FLT16_DIG__ = 3
const __FLT16_EPSILON__ = 9.76562500000000000000000000000000000e-4
const __FLT16_HAS_DENORM__ = 1
const __FLT16_HAS_INFINITY__ = 1
const __FLT16_HAS_QUIET_NAN__ = 1
const __FLT16_IS_IEC_60559__ = 2
const __FLT16_MANT_DIG__ = 11
const __FLT16_MAX_10_EXP__ = 4
const __FLT16_MAX_EXP__ = 16
const __FLT16_MAX__ = 6.55040000000000000000000000000000000e+4
const __FLT16_MIN__ = 6.10351562500000000000000000000000000e-5
const __FLT16_NORM_MAX__ = 6.55040000000000000000000000000000000e+4
const __FLT32X_DECIMAL_DIG__ = 17
const __FLT32X_DENORM_MIN__ = 4.94065645841246544176568792868221372e-324
const __FLT32X_DIG__ = 15
const __FLT32X_EPSILON__ = 2.22044604925031308084726333618164062e-16
const __FLT32X_HAS_DENORM__ = 1
const __FLT32X_HAS_INFINITY__ = 1
const __FLT32X_HAS_QUIET_NAN__ = 1
const __FLT32X_IS_IEC_60559__ = 2
const __FLT32X_MANT_DIG__ = 53
const __FLT32X_MAX_10_EXP__ = 308
const __FLT32X_MAX_EXP__ = 1024
const __FLT32X_MAX__ = 1.79769313486231570814527423731704357e+308
const __FLT32X_MIN__ = 2.22507385850720138309023271733240406e-308
const __FLT32X_NORM_MAX__ = 1.79769313486231570814527423731704357e+308
const __FLT32_DECIMAL_DIG__ = 9
const __FLT32_DENORM_MIN__ = 1.40129846432481707092372958328991613e-45
const __FLT32_DIG__ = 6
const __FLT32_EPSILON__ = 1.19209289550781250000000000000000000e-7
const __FLT32_HAS_DENORM__ = 1
const __FLT32_HAS_INFINITY__ = 1
const __FLT32_HAS_QUIET_NAN__ = 1
const __FLT32_IS_IEC_60559__ = 2
const __FLT32_MANT_DIG__ = 24
const __FLT32_MAX_10_EXP__ = 38
const __FLT32_MAX_EXP__ = 128
const __FLT32_MAX__ = 3.40282346638528859811704183484516925e+38
const __FLT32_MIN__ = 1.17549435082228750796873653722224568e-38
const __FLT32_NORM_MAX__ = 3.40282346638528859811704183484516925e+38
const __FLT64X_DECIMAL_DIG__ = 21
const __FLT64X_DENORM_MIN__ = 3.64519953188247460252840593361941982e-4951
const __FLT64X_DIG__ = 18
const __FLT64X_EPSILON__ = 1.08420217248550443400745280086994171e-19
const __FLT64X_HAS_DENORM__ = 1
const __FLT64X_HAS_INFINITY__ = 1
const __FLT64X_HAS_QUIET_NAN__ = 1
const __FLT64X_IS_IEC_60559__ = 2
const __FLT64X_MANT_DIG__ = 64
const __FLT64X_MAX_10_EXP__ = 4932
const __FLT64X_MAX_EXP__ = 16384
const __FLT64X_MAX__ = "1.18973149535723176502126385303097021e+4932"
const __FLT64X_MIN__ = 3.36210314311209350626267781732175260e-4932
const __FLT64X_NORM_MAX__ = "1.18973149535723176502126385303097021e+4932"
const __FLT64_DECIMAL_DIG__ = 17
const __FLT64_DENORM_MIN__ = 4.94065645841246544176568792868221372e-324
const __FLT64_DIG__ = 15
const __FLT64_EPSILON__ = 2.22044604925031308084726333618164062e-16
const __FLT64_HAS_DENORM__ = 1
const __FLT64_HAS_INFINITY__ = 1
const __FLT64_HAS_QUIET_NAN__ = 1
const __FLT64_IS_IEC_60559__ = 2
const __FLT64_MANT_DIG__ = 53
const __FLT64_MAX_10_EXP__ = 308
const __FLT64_MAX_EXP__ = 1024
const __FLT64_MAX__ = 1.79769313486231570814527423731704357e+308
const __FLT64_MIN__ = 2.22507385850720138309023271733240406e-308
const __FLT64_NORM_MAX__ = 1.79769313486231570814527423731704357e+308
const __FLT_DECIMAL_DIG__ = 9
const __FLT_DENORM_MIN__ = 1.40129846432481707092372958328991613e-45
const __FLT_DIG__ = 6
const __FLT_EPSILON__ = 1.19209289550781250000000000000000000e-7
const __FLT_EVAL_METHOD_TS_18661_3__ = 0
const __FLT_EVAL_METHOD__ = 0
const __FLT_HAS_DENORM__ = 1
const __FLT_HAS_INFINITY__ = 1
const __FLT_HAS_QUIET_NAN__ = 1
const __FLT_IS_IEC_60559__ = 2
const __FLT_MANT_DIG__ = 24
const __FLT_MAX_10_EXP__ = 38
const __FLT_MAX_EXP__ = 128
const __FLT_MAX__ = 3.40282346638528859811704183484516925e+38
const __FLT_MIN__ = 1.17549435082228750796873653722224568e-38
const __FLT_NORM_MAX__ = 3.40282346638528859811704183484516925e+38
const __FLT_RADIX__ = 2
const __FUNCTION__ = "__func__"
const __FXSR__ = 1
const __GCC_ASM_FLAG_OUTPUTS__ = 1
const __GCC_ATOMIC_BOOL_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR16_T_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR32_T_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR_LOCK_FREE = 2
const __GCC_ATOMIC_INT_LOCK_FREE = 2
const __GCC_ATOMIC_LLONG_LOCK_FREE = 2
const __GCC_ATOMIC_LONG_LOCK_FREE = 2
const __GCC_ATOMIC_POINTER_LOCK_FREE = 2
const __GCC_ATOMIC_SHORT_LOCK_FREE = 2
const __GCC_ATOMIC_TEST_AND_SET_TRUEVAL = 1
const __GCC_ATOMIC_WCHAR_T_LOCK_FREE = 2
const __GCC_CONSTRUCTIVE_SIZE = 64
const __GCC_DESTRUCTIVE_SIZE = 64
const __GCC_HAVE_DWARF2_CFI_ASM = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_1 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_2 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_4 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_8 = 1
const __GCC_IEC_559 = 2
const __GCC_IEC_559_COMPLEX = 2
const __GNUC_EXECUTION_CHARSET_NAME = "UTF-8"
const __GNUC_MINOR__ = 2
const __GNUC_PATCHLEVEL__ = 0
const __GNUC_STDC_INLINE__ = 1
const __GNUC_WIDE_EXECUTION_CHARSET_NAME = "UTF-32LE"
const __GNUC__ = 12
const __GXX_ABI_VERSION = 1017
const __HAVE_SPECULATION_SAFE_VALUE = 1
const __INT16_MAX__ = 0x7fff
const __INT32_MAX__ = 0x7fffffff
const __INT32_TYPE__ = "int"
const __INT64_MAX__ = 0x7fffffffffffffff
const __INT8_MAX__ = 0x7f
const __INTMAX_MAX__ = 0x7fffffffffffffff
const __INTMAX_WIDTH__ = 64
const __INTPTR_MAX__ = 0x7fffffffffffffff
const __INTPTR_WIDTH__ = 64
const __INT_FAST16_MAX__ = 0x7fffffffffffffff
const __INT_FAST16_WIDTH__ = 64
const __INT_FAST32_MAX__ = 0x7fffffffffffffff
const __INT_FAST32_WIDTH__ = 64
const __INT_FAST64_MAX__ = 0x7fffffffffffffff
const __INT_FAST64_WIDTH__ = 64
const __INT_FAST8_MAX__ = 0x7f
const __INT_FAST8_WIDTH__ = 8
const __INT_LEAST16_MAX__ = 0x7fff
const __INT_LEAST16_WIDTH__ = 16
const __INT_LEAST32_MAX__ = 0x7fffffff
const __INT_LEAST32_TYPE__ = "int"
const __INT_LEAST32_WIDTH__ = 32
const __INT_LEAST64_MAX__ = 0x7fffffffffffffff
const __INT_LEAST64_WIDTH__ = 64
const __INT_LEAST8_MAX__ = 0x7f
const __INT_LEAST8_WIDTH__ = 8
const __INT_MAX__ = 0x7fffffff
const __INT_WIDTH__ = 32
const __LDBL_DECIMAL_DIG__ = 21
const __LDBL_DENORM_MIN__ = 3.64519953188247460252840593361941982e-4951
const __LDBL_DIG__ = 18
const __LDBL_EPSILON__ = 1.08420217248550443400745280086994171e-19
const __LDBL_HAS_DENORM__ = 1
const __LDBL_HAS_INFINITY__ = 1
const __LDBL_HAS_QUIET_NAN__ = 1
const __LDBL_IS_IEC_60559__ = 2
const __LDBL_MANT_DIG__ = 64
const __LDBL_MAX_10_EXP__ = 4932
const __LDBL_MAX_EXP__ = 16384
const __LDBL_MAX__ = "1.18973149535723176502126385303097021e+4932"
const __LDBL_MIN__ = 3.36210314311209350626267781732175260e-4932
const __LDBL_NORM_MAX__ = "1.18973149535723176502126385303097021e+4932"
const __LITTLE_ENDIAN = 1234
const __LONG_LONG_MAX__ = 0x7fffffffffffffff
const __LONG_LONG_WIDTH__ = 64
const __LONG_MAX = 0x7fffffffffffffff
const __LONG_MAX__ = 0x7fffffffffffffff
const __LONG_WIDTH__ = 64
const __LP64__ = 1
const __MMX_WITH_SSE__ = 1
const __MMX__ = 1
const __NO_INLINE__ = 1
const __ORDER_BIG_ENDIAN__ = 4321
const __ORDER_LITTLE_ENDIAN__ = 1234
const __ORDER_PDP_ENDIAN__ = 3412
const __PIC__ = 2
const __PIE__ = 2
const __PRAGMA_REDEFINE_EXTNAME = 1
const __PRETTY_FUNCTION__ = "__func__"
const __PTRDIFF_MAX__ = 0x7fffffffffffffff
const __PTRDIFF_WIDTH__ = 64
const __SCHAR_MAX__ = 0x7f
const __SCHAR_WIDTH__ = 8
const __SEG_FS = 1
const __SEG_GS = 1
const __SHRT_MAX__ = 0x7fff
const __SHRT_WIDTH__ = 16
const __SIG_ATOMIC_MAX__ = 0x7fffffff
const __SIG_ATOMIC_TYPE__ = "int"
const __SIG_ATOMIC_WIDTH__ = 32
const __SIZEOF_DOUBLE__ = 8
const __SIZEOF_FLOAT128__ = 16
const __SIZEOF_FLOAT80__ = 16
const __SIZEOF_FLOAT__ = 4
const __SIZEOF_INT128__ = 16
const __SIZEOF_INT__ = 4
const __SIZEOF_LONG_DOUBLE__ = 8
const __SIZEOF_LONG_LONG__ = 8
const __SIZEOF_LONG__ = 8
const __SIZEOF_POINTER__ = 8
const __SIZEOF_PTRDIFF_T__ = 8
const __SIZEOF_SHORT__ = 2
const __SIZEOF_SIZE_T__ = 8
const __SIZEOF_WCHAR_T__ = 4
const __SIZEOF_WINT_T__ = 4
const __SIZE_MAX__ = 0xffffffffffffffff
const __SIZE_WIDTH__ = 64
const __SSE2_MATH__ = 1
const __SSE2__ = 1
const __SSE_MATH__ = 1
const __SSE__ = 1
const __STDC_HOSTED__ = 1
const __STDC_IEC_559_COMPLEX__ = 1
const __STDC_IEC_559__ = 1
const __STDC_IEC_60559_BFP__ = 201404
const __STDC_IEC_60559_COMPLEX__ = 201404
const __STDC_ISO_10646__ = 201706
const __STDC_UTF_16__ = 1
const __STDC_UTF_32__ = 1
const __STDC_VERSION__ = 201710
const __STDC__ = 1
const __UINT16_MAX__ = 0xffff
const __UINT32_MAX__ = 0xffffffff
const __UINT64_MAX__ = 0xffffffffffffffff
const __UINT8_MAX__ = 0xff
const __UINTMAX_MAX__ = 0xffffffffffffffff
const __UINTPTR_MAX__ = 0xffffffffffffffff
const __UINT_FAST16_MAX__ = 0xffffffffffffffff
const __UINT_FAST32_MAX__ = 0xffffffffffffffff
const __UINT_FAST64_MAX__ = 0xffffffffffffffff
const __UINT_FAST8_MAX__ = 0xff
const __UINT_LEAST16_MAX__ = 0xffff
const __UINT_LEAST32_MAX__ = 0xffffffff
const __UINT_LEAST64_MAX__ = 0xffffffffffffffff
const __UINT_LEAST8_MAX__ = 0xff
const __USE_TIME_BITS64 = 1
const __VERSION__ = "12.2.0"
const __WCHAR_MAX__ = 0x7fffffff
const __WCHAR_TYPE__ = "int"
const __WCHAR_WIDTH__ = 32
const __WINT_MAX__ = 0xffffffff
const __WINT_MIN__ = 0
const __WINT_WIDTH__ = 32
const __amd64 = 1
const __amd64__ = 1
const __code_model_small__ = 1
const __gnu_linux__ = 1
const __inline = "inline"
const __k8 = 1
const __k8__ = 1
const __linux = 1
const __linux__ = 1
const __pic__ = 2
const __pie__ = 2
const __restrict = "restrict"
const __restrict_arr = "restrict"
const __unix = 1
const __unix__ = 1
const __x86_64 = 1
const __x86_64__ = 1
const alloca1 = "__builtin_alloca"
const linux = 1
const math_errhandling = 2
const unix = 1

type __builtin_va_list = uintptr

type __predefined_size_t = uint64

type __predefined_wchar_t = int32

type __predefined_ptrdiff_t = int64

type wchar_t = uint32

type size_t = uint64

type div_t = struct {
	Fquot int32
	Frem  int32
}

type ldiv_t = struct {
	Fquot int64
	Frem  int64
}

type lldiv_t = struct {
	Fquot int64
	Frem  int64
}

type ssize_t = int64

type off_t = int64

type va_list = uintptr

type __isoc_va_list = uintptr

type fpos_t = struct {
	F__lldata [0]int64
	F__align  [0]float64
	F__opaque [16]uint8
}

type _G_fpos64_t = fpos_t

type cookie_io_functions_t = struct {
	Fread   uintptr
	Fwrite  uintptr
	Fseek   uintptr
	Fclose1 uintptr
}

type _IO_cookie_io_functions_t = cookie_io_functions_t

type float_t = float32

type double_t = float64

type mbe_parameters = struct {
	Fw0     float32
	FL      int32
	FK      int32
	FVl     [57]int32
	FMl     [57]float32
	Flog2Ml [57]float32
	FPHIl   [57]float32
	FPSIl   [57]float32
	Fgamma  float32
	Fun     int32
	Frepeat int32
}

type mbe_parms = struct {
	Fw0     float32
	FL      int32
	FK      int32
	FVl     [57]int32
	FMl     [57]float32
	Flog2Ml [57]float32
	FPHIl   [57]float32
	FPSIl   [57]float32
	Fgamma  float32
	Fun     int32
	Frepeat int32
}

func mbe_dumpAmbe2450Data(tls *libc.TLS, ambe_d uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var ambe uintptr
	var i int32
	_, _ = ambe, i
	ambe = ambe_d
	i = 0
	for {
		if !(i < int32(49)) {
			break
		}
		libc.Xprintf(tls, __ccgo_ts, libc.VaList(bp+8, libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe)))))
		ambe = ambe + 1
		goto _1
	_1:
		;
		i = i + 1
	}
	libc.Xprintf(tls, __ccgo_ts+3, 0)
}

func mbe_dumpAmbe3600x2450Frame(tls *libc.TLS, ambe_fr uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var j int32
	_ = j
	// c0
	libc.Xprintf(tls, __ccgo_ts+5, 0)
	j = int32(23)
	for {
		if !(j >= 0) {
			break
		}
		libc.Xprintf(tls, __ccgo_ts, libc.VaList(bp+8, libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_fr + uintptr(j))))))
		goto _1
	_1:
		;
		j = j - 1
	}
	libc.Xprintf(tls, __ccgo_ts+3, 0)
	// c1
	libc.Xprintf(tls, __ccgo_ts+18, 0)
	j = int32(22)
	for {
		if !(j >= 0) {
			break
		}
		libc.Xprintf(tls, __ccgo_ts, libc.VaList(bp+8, libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_fr + 1*24 + uintptr(j))))))
		goto _2
	_2:
		;
		j = j - 1
	}
	libc.Xprintf(tls, __ccgo_ts+3, 0)
	// c2
	libc.Xprintf(tls, __ccgo_ts+31, 0)
	j = int32(10)
	for {
		if !(j >= 0) {
			break
		}
		libc.Xprintf(tls, __ccgo_ts, libc.VaList(bp+8, libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_fr + 2*24 + uintptr(j))))))
		goto _3
	_3:
		;
		j = j - 1
	}
	libc.Xprintf(tls, __ccgo_ts+3, 0)
	// c3
	libc.Xprintf(tls, __ccgo_ts+44, 0)
	j = int32(13)
	for {
		if !(j >= 0) {
			break
		}
		libc.Xprintf(tls, __ccgo_ts, libc.VaList(bp+8, libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_fr + 3*24 + uintptr(j))))))
		goto _4
	_4:
		;
		j = j - 1
	}
	libc.Xprintf(tls, __ccgo_ts+3, 0)
}

func mbe_eccAmbe3600x2450C0(tls *libc.TLS, ambe_fr uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var errs, j int32
	var _ /* in at bp+0 */ [23]uint8
	var _ /* out at bp+23 */ [23]uint8
	_, _ = errs, j
	j = 0
	for {
		if !(j < int32(23)) {
			break
		}
		(*(*[23]uint8)(__ccgo_ptr(bp)))[j] = *(*uint8)(__ccgo_ptr(ambe_fr + uintptr(j+int32(1))))
		goto _1
	_1:
		;
		j = j + 1
	}
	errs = mbe_golay2312(tls, bp, bp+23)
	// ambe_fr[0][0] should be the C0 golay24 parity bit.
	// TODO: actually test that here...
	j = 0
	for {
		if !(j < int32(23)) {
			break
		}
		*(*uint8)(__ccgo_ptr(ambe_fr + uintptr(j+int32(1)))) = (*(*[23]uint8)(__ccgo_ptr(bp + 23)))[j]
		goto _2
	_2:
		;
		j = j + 1
	}
	return errs
}

func mbe_eccAmbe3600x2450Data(tls *libc.TLS, ambe_fr uintptr, ambe_d uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var ambe uintptr
	var errs, j int32
	var _ /* gin at bp+0 */ [24]uint8
	var _ /* gout at bp+24 */ [24]uint8
	_, _, _ = ambe, errs, j
	ambe = ambe_d
	// just copy C0
	j = int32(23)
	for {
		if !(j > int32(11)) {
			break
		}
		*(*uint8)(__ccgo_ptr(ambe)) = *(*uint8)(__ccgo_ptr(ambe_fr + uintptr(j)))
		ambe = ambe + 1
		goto _1
	_1:
		;
		j = j - 1
	}
	// ecc and copy C1
	j = 0
	for {
		if !(j < int32(23)) {
			break
		}
		(*(*[24]uint8)(__ccgo_ptr(bp)))[j] = *(*uint8)(__ccgo_ptr(ambe_fr + 1*24 + uintptr(j)))
		goto _2
	_2:
		;
		j = j + 1
	}
	errs = mbe_golay2312(tls, bp, bp+24)
	j = int32(22)
	for {
		if !(j > int32(10)) {
			break
		}
		*(*uint8)(__ccgo_ptr(ambe)) = (*(*[24]uint8)(__ccgo_ptr(bp + 24)))[j]
		ambe = ambe + 1
		goto _3
	_3:
		;
		j = j - 1
	}
	// just copy C2
	j = int32(10)
	for {
		if !(j >= 0) {
			break
		}
		*(*uint8)(__ccgo_ptr(ambe)) = *(*uint8)(__ccgo_ptr(ambe_fr + 2*24 + uintptr(j)))
		ambe = ambe + 1
		goto _4
	_4:
		;
		j = j - 1
	}
	// just copy C3
	j = int32(13)
	for {
		if !(j >= 0) {
			break
		}
		*(*uint8)(__ccgo_ptr(ambe)) = *(*uint8)(__ccgo_ptr(ambe_fr + 3*24 + uintptr(j)))
		ambe = ambe + 1
		goto _5
	_5:
		;
		j = j - 1
	}
	return errs
}

func mbe_decodeAmbe2450Parms(tls *libc.TLS, ambe_d uintptr, cur_mp uintptr, prev_mp uintptr) (r int32) {
	bp := tls.Alloc(368)
	defer tls.Free(368)
	var BigGamma, Sum42, Sum43, c1, c2, deltaGamma, f0, rconst, sum, unvc float32
	var Gm, Ri [9]float32
	var Ji [5]int32
	var L, L9, ak, am, b0, b1, b2, b3, b4, b5, b6, b7, b8, i, j, ji, jl, k, l, m, silence int32
	var Tl, deltal, flokl [57]float32
	var intkl [57]int32
	var _ /* Cik at bp+0 */ [5][18]float32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BigGamma, Gm, Ji, L, L9, Ri, Sum42, Sum43, Tl, ak, am, b0, b1, b2, b3, b4, b5, b6, b7, b8, c1, c2, deltaGamma, deltal, f0, flokl, i, intkl, j, ji, jl, k, l, m, rconst, silence, sum, unvc
	silence = 0
	// copy repeat from prev_mp
	(*mbe_parms)(unsafe.Pointer(cur_mp)).Frepeat = (*mbe_parms)(unsafe.Pointer(prev_mp)).Frepeat
	// decode fundamental frequency w0 from b0
	b0 = 0
	b0 = b0 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d)))<<int32(6)
	b0 = b0 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 1)))<<int32(5)
	b0 = b0 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 2)))<<int32(4)
	b0 = b0 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 3)))<<int32(3)
	b0 = b0 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 37)))<<int32(2)
	b0 = b0 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 38)))<<int32(1)
	b0 = b0 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 39)))
	if b0 >= int32(120) && b0 <= int32(123) { // if w0 bits are 1111000, 1111001, 1111010 or 1111011, frame is erasure
		return int32(2)
	} else {
		if b0 == int32(124) || b0 == int32(125) { // if w0 bits are 1111100 or 1111101, frame is silence
			silence = int32(1)
			(*mbe_parms)(unsafe.Pointer(cur_mp)).Fw0 = float32(float64(float64(libc.Float32FromInt32(2))*libc.Float64FromFloat64(3.141592653589793)) / float64(libc.Float32FromInt32(32)))
			f0 = libc.Float32FromInt32(1) / libc.Float32FromInt32(32)
			L = int32(14)
			(*mbe_parms)(unsafe.Pointer(cur_mp)).FL = int32(14)
			l = int32(1)
			for {
				if !(l <= L) {
					break
				}
				*(*int32)(__ccgo_ptr(cur_mp + 12 + uintptr(l)*4)) = 0
				goto _1
			_1:
				;
				l = l + 1
			}
		} else {
			if b0 == int32(126) || b0 == int32(127) { // if w0 bits are 1111110 or 1111111, frame is tone
				return int32(3)
			}
		}
	}
	if silence == 0 {
		// w0 from specification document
		f0 = AmbeW0table[b0]
		(*mbe_parms)(unsafe.Pointer(cur_mp)).Fw0 = float32(float64(f0*libc.Float32FromInt32(2)) * float64(3.141592653589793))
		// w0 from patent filings
		//f0 = powf (2, ((float) b0 + (float) 195.626) / -(float) 45.368);
		//cur_mp->w0 = f0 * (float) 2 *M_PI;
	}
	unvc = libc.Float32FromFloat64(0.2046) / libc.Xsqrtf(tls, (*mbe_parms)(unsafe.Pointer(cur_mp)).Fw0)
	//unvc = (float) 1;
	//unvc = (float) 0.2046 / sqrtf (f0);
	// decode L
	if silence == 0 {
		// L from specification document
		// lookup L in tabl3
		L = int32(AmbeLtable[b0])
		// L formula from patent filings
		//L=(int)((float)0.4627 / f0);
		(*mbe_parms)(unsafe.Pointer(cur_mp)).FL = L
	}
	L9 = L - int32(9)
	// decode V/UV parameters
	// load b1 from ambe_d
	b1 = 0
	b1 = b1 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 4)))<<int32(4)
	b1 = b1 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 5)))<<int32(3)
	b1 = b1 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 6)))<<int32(2)
	b1 = b1 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 7)))<<int32(1)
	b1 = b1 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 35)))
	l = int32(1)
	for {
		if !(l <= L) {
			break
		}
		// jl from specification document
		jl = int32(float32(float32(float32(l)*libc.Float32FromFloat64(16)) * f0))
		// jl from patent filings?
		//jl = (int)(((float)l * (float)16.0 * f0) + 0.25);
		if silence == 0 {
			*(*int32)(__ccgo_ptr(cur_mp + 12 + uintptr(l)*4)) = *(*int32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbeVuv)) + uintptr(b1)*32 + uintptr(jl)*4))
		}
		goto _2
	_2:
		;
		l = l + 1
	}
	// decode gain vector
	// load b2 from ambe_d
	b2 = 0
	b2 = b2 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 8)))<<int32(4)
	b2 = b2 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 9)))<<int32(3)
	b2 = b2 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 10)))<<int32(2)
	b2 = b2 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 11)))<<int32(1)
	b2 = b2 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 36)))
	deltaGamma = AmbeDg[b2]
	(*mbe_parms)(unsafe.Pointer(cur_mp)).Fgamma = deltaGamma + float32(libc.Float32FromFloat64(0.5)*(*mbe_parms)(unsafe.Pointer(prev_mp)).Fgamma)
	// decode PRBA vectors
	Gm[int32(1)] = libc.Float32FromInt32(0)
	// load b3 from ambe_d
	b3 = 0
	b3 = b3 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 12)))<<int32(8)
	b3 = b3 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 13)))<<int32(7)
	b3 = b3 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 14)))<<int32(6)
	b3 = b3 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 15)))<<int32(5)
	b3 = b3 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 16)))<<int32(4)
	b3 = b3 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 17)))<<int32(3)
	b3 = b3 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 18)))<<int32(2)
	b3 = b3 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 19)))<<int32(1)
	b3 = b3 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 40)))
	Gm[int32(2)] = *(*float32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbePRBA24)) + uintptr(b3)*12))
	Gm[int32(3)] = *(*float32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbePRBA24)) + uintptr(b3)*12 + 1*4))
	Gm[int32(4)] = *(*float32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbePRBA24)) + uintptr(b3)*12 + 2*4))
	// load b4 from ambe_d
	b4 = 0
	b4 = b4 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 20)))<<int32(6)
	b4 = b4 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 21)))<<int32(5)
	b4 = b4 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 22)))<<int32(4)
	b4 = b4 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 23)))<<int32(3)
	b4 = b4 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 41)))<<int32(2)
	b4 = b4 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 42)))<<int32(1)
	b4 = b4 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 43)))
	Gm[int32(5)] = *(*float32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbePRBA58)) + uintptr(b4)*16))
	Gm[int32(6)] = *(*float32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbePRBA58)) + uintptr(b4)*16 + 1*4))
	Gm[int32(7)] = *(*float32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbePRBA58)) + uintptr(b4)*16 + 2*4))
	Gm[int32(8)] = *(*float32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbePRBA58)) + uintptr(b4)*16 + 3*4))
	// compute Ri
	i = int32(1)
	for {
		if !(i <= int32(8)) {
			break
		}
		sum = libc.Float32FromInt32(0)
		m = int32(1)
		for {
			if !(m <= int32(8)) {
				break
			}
			if m == int32(1) {
				am = int32(1)
			} else {
				am = int32(2)
			}
			sum = sum + float32(float32(float32(am)*Gm[m])*libc.Xcosf(tls, float32(float64(float64(float64(3.141592653589793)*float64(float32(m-libc.Int32FromInt32(1))))*float64(float32(i)-libc.Float32FromFloat64(0.5)))/float64(libc.Float32FromInt32(8)))))
			goto _4
		_4:
			;
			m = m + 1
		}
		Ri[i] = sum
		goto _3
	_3:
		;
		i = i + 1
	}
	// generate first to elements of each Ci,k block from PRBA vector
	rconst = float32(float64(libc.Float32FromInt32(1)) / float64(float64(libc.Float32FromInt32(2))*libc.Float64FromFloat64(1.4142135623730951)))
	*(*float32)(__ccgo_ptr(bp + 1*72 + 1*4)) = float32(libc.Float32FromFloat64(0.5) * (Ri[int32(1)] + Ri[int32(2)]))
	*(*float32)(__ccgo_ptr(bp + 1*72 + 2*4)) = float32(rconst * (Ri[int32(1)] - Ri[int32(2)]))
	*(*float32)(__ccgo_ptr(bp + 2*72 + 1*4)) = float32(libc.Float32FromFloat64(0.5) * (Ri[int32(3)] + Ri[int32(4)]))
	*(*float32)(__ccgo_ptr(bp + 2*72 + 2*4)) = float32(rconst * (Ri[int32(3)] - Ri[int32(4)]))
	*(*float32)(__ccgo_ptr(bp + 3*72 + 1*4)) = float32(libc.Float32FromFloat64(0.5) * (Ri[int32(5)] + Ri[int32(6)]))
	*(*float32)(__ccgo_ptr(bp + 3*72 + 2*4)) = float32(rconst * (Ri[int32(5)] - Ri[int32(6)]))
	*(*float32)(__ccgo_ptr(bp + 4*72 + 1*4)) = float32(libc.Float32FromFloat64(0.5) * (Ri[int32(7)] + Ri[int32(8)]))
	*(*float32)(__ccgo_ptr(bp + 4*72 + 2*4)) = float32(rconst * (Ri[int32(7)] - Ri[int32(8)]))
	// decode HOC
	// load b5 from ambe_d
	b5 = 0
	b5 = b5 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 24)))<<int32(4)
	b5 = b5 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 25)))<<int32(3)
	b5 = b5 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 26)))<<int32(2)
	b5 = b5 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 27)))<<int32(1)
	b5 = b5 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 44)))
	// load b6 from ambe_d
	b6 = 0
	b6 = b6 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 28)))<<int32(3)
	b6 = b6 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 29)))<<int32(2)
	b6 = b6 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 30)))<<int32(1)
	b6 = b6 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 45)))
	// load b7 from ambe_d
	b7 = 0
	b7 = b7 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 31)))<<int32(3)
	b7 = b7 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 32)))<<int32(2)
	b7 = b7 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 33)))<<int32(1)
	b7 = b7 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 46)))
	// load b8 from ambe_d
	b8 = 0
	b8 = b8 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 34)))<<int32(2)
	b8 = b8 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 47)))<<int32(1)
	b8 = b8 | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_d + 48)))
	// lookup Ji
	Ji[int32(1)] = *(*int32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbeLmprbl)) + uintptr(L)*16))
	Ji[int32(2)] = *(*int32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbeLmprbl)) + uintptr(L)*16 + 1*4))
	Ji[int32(3)] = *(*int32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbeLmprbl)) + uintptr(L)*16 + 2*4))
	Ji[int32(4)] = *(*int32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbeLmprbl)) + uintptr(L)*16 + 3*4))
	// Load Ci,k with the values from the HOC tables
	// there appear to be a couple typos in eq. 37 so we will just do what makes sense
	// (3 <= k <= Ji and k<=6)
	k = int32(3)
	for {
		if !(k <= Ji[int32(1)]) {
			break
		}
		if k > int32(6) {
			*(*float32)(__ccgo_ptr(bp + 1*72 + uintptr(k)*4)) = libc.Float32FromInt32(0)
		} else {
			*(*float32)(__ccgo_ptr(bp + 1*72 + uintptr(k)*4)) = *(*float32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbeHOCb5)) + uintptr(b5)*16 + uintptr(k-int32(3))*4))
		}
		goto _5
	_5:
		;
		k = k + 1
	}
	k = int32(3)
	for {
		if !(k <= Ji[int32(2)]) {
			break
		}
		if k > int32(6) {
			*(*float32)(__ccgo_ptr(bp + 2*72 + uintptr(k)*4)) = libc.Float32FromInt32(0)
		} else {
			*(*float32)(__ccgo_ptr(bp + 2*72 + uintptr(k)*4)) = *(*float32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbeHOCb6)) + uintptr(b6)*16 + uintptr(k-int32(3))*4))
		}
		goto _6
	_6:
		;
		k = k + 1
	}
	k = int32(3)
	for {
		if !(k <= Ji[int32(3)]) {
			break
		}
		if k > int32(6) {
			*(*float32)(__ccgo_ptr(bp + 3*72 + uintptr(k)*4)) = libc.Float32FromInt32(0)
		} else {
			*(*float32)(__ccgo_ptr(bp + 3*72 + uintptr(k)*4)) = *(*float32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbeHOCb7)) + uintptr(b7)*16 + uintptr(k-int32(3))*4))
		}
		goto _7
	_7:
		;
		k = k + 1
	}
	k = int32(3)
	for {
		if !(k <= Ji[int32(4)]) {
			break
		}
		if k > int32(6) {
			*(*float32)(__ccgo_ptr(bp + 4*72 + uintptr(k)*4)) = libc.Float32FromInt32(0)
		} else {
			*(*float32)(__ccgo_ptr(bp + 4*72 + uintptr(k)*4)) = *(*float32)(__ccgo_ptr(uintptr(unsafe.Pointer(&AmbeHOCb8)) + uintptr(b8)*16 + uintptr(k-int32(3))*4))
		}
		goto _8
	_8:
		;
		k = k + 1
	}
	// inverse DCT each Ci,k to give ci,j (Tl)
	l = int32(1)
	i = int32(1)
	for {
		if !(i <= int32(4)) {
			break
		}
		ji = Ji[i]
		j = int32(1)
		for {
			if !(j <= ji) {
				break
			}
			sum = libc.Float32FromInt32(0)
			k = int32(1)
			for {
				if !(k <= ji) {
					break
				}
				if k == int32(1) {
					ak = int32(1)
				} else {
					ak = int32(2)
				}
				sum = sum + float32(float32(float32(ak)**(*float32)(__ccgo_ptr(bp + uintptr(i)*72 + uintptr(k)*4)))*libc.Xcosf(tls, float32(float64(float64(float64(3.141592653589793)*float64(float32(k-libc.Int32FromInt32(1))))*float64(float32(j)-libc.Float32FromFloat64(0.5)))/float64(float32(ji)))))
				goto _11
			_11:
				;
				k = k + 1
			}
			Tl[l] = sum
			l = l + 1
			goto _10
		_10:
			;
			j = j + 1
		}
		goto _9
	_9:
		;
		i = i + 1
	}
	// determine log2Ml by applying ci,j to previous log2Ml
	// fix for when L > L(-1)
	if (*mbe_parms)(unsafe.Pointer(cur_mp)).FL > (*mbe_parms)(unsafe.Pointer(prev_mp)).FL {
		l = (*mbe_parms)(unsafe.Pointer(prev_mp)).FL + int32(1)
		for {
			if !(l <= (*mbe_parms)(unsafe.Pointer(cur_mp)).FL) {
				break
			}
			*(*float32)(__ccgo_ptr(prev_mp + 240 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(prev_mp + 240 + uintptr((*mbe_parms)(unsafe.Pointer(prev_mp)).FL)*4))
			*(*float32)(__ccgo_ptr(prev_mp + 468 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(prev_mp + 468 + uintptr((*mbe_parms)(unsafe.Pointer(prev_mp)).FL)*4))
			goto _12
		_12:
			;
			l = l + 1
		}
	}
	*(*float32)(__ccgo_ptr(prev_mp + 468)) = *(*float32)(__ccgo_ptr(prev_mp + 468 + 1*4))
	*(*float32)(__ccgo_ptr(prev_mp + 240)) = *(*float32)(__ccgo_ptr(prev_mp + 240 + 1*4))
	// Part 1
	Sum43 = libc.Float32FromInt32(0)
	l = int32(1)
	for {
		if !(l <= (*mbe_parms)(unsafe.Pointer(cur_mp)).FL) {
			break
		}
		// eq. 40
		flokl[l] = float32(float32((*mbe_parms)(unsafe.Pointer(prev_mp)).FL) / float32((*mbe_parms)(unsafe.Pointer(cur_mp)).FL) * float32(l))
		intkl[l] = int32(flokl[l])
		// eq. 41
		deltal[l] = flokl[l] - float32(intkl[l])
		// eq 43
		Sum43 = Sum43 + (float32((libc.Float32FromInt32(1)-deltal[l])**(*float32)(__ccgo_ptr(prev_mp + 468 + uintptr(intkl[l])*4))) + float32(deltal[l]**(*float32)(__ccgo_ptr(prev_mp + 468 + uintptr(intkl[l]+int32(1))*4))))
		goto _13
	_13:
		;
		l = l + 1
	}
	Sum43 = float32(libc.Float32FromFloat64(0.65) / float32((*mbe_parms)(unsafe.Pointer(cur_mp)).FL) * Sum43)
	// Part 2
	Sum42 = libc.Float32FromInt32(0)
	l = int32(1)
	for {
		if !(l <= (*mbe_parms)(unsafe.Pointer(cur_mp)).FL) {
			break
		}
		Sum42 = Sum42 + Tl[l]
		goto _14
	_14:
		;
		l = l + 1
	}
	Sum42 = Sum42 / float32((*mbe_parms)(unsafe.Pointer(cur_mp)).FL)
	BigGamma = float32(float64((*mbe_parms)(unsafe.Pointer(cur_mp)).Fgamma) - float64(float64(libc.Float32FromFloat64(0.5))*(libc.Xlog(tls, float64(float32((*mbe_parms)(unsafe.Pointer(cur_mp)).FL)))/libc.Xlog(tls, float64(libc.Float32FromInt32(2))))) - float64(Sum42))
	//BigGamma=cur_mp->gamma - ((float)0.5 * log((float)cur_mp->L)) - Sum42;
	// Part 3
	l = int32(1)
	for {
		if !(l <= (*mbe_parms)(unsafe.Pointer(cur_mp)).FL) {
			break
		}
		c1 = float32(float32(libc.Float32FromFloat64(0.65)*(libc.Float32FromInt32(1)-deltal[l])) * *(*float32)(__ccgo_ptr(prev_mp + 468 + uintptr(intkl[l])*4)))
		c2 = float32(float32(libc.Float32FromFloat64(0.65)*deltal[l]) * *(*float32)(__ccgo_ptr(prev_mp + 468 + uintptr(intkl[l]+int32(1))*4)))
		*(*float32)(__ccgo_ptr(cur_mp + 468 + uintptr(l)*4)) = Tl[l] + c1 + c2 - Sum43 + BigGamma
		// inverse log to generate spectral amplitudes
		if *(*int32)(__ccgo_ptr(cur_mp + 12 + uintptr(l)*4)) == int32(1) {
			*(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)) = float32(libc.Xexp(tls, float64(libc.Float32FromFloat64(0.693)**(*float32)(__ccgo_ptr(cur_mp + 468 + uintptr(l)*4)))))
		} else {
			*(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)) = float32(float64(unvc) * libc.Xexp(tls, float64(libc.Float32FromFloat64(0.693)**(*float32)(__ccgo_ptr(cur_mp + 468 + uintptr(l)*4)))))
		}
		goto _15
	_15:
		;
		l = l + 1
	}
	return 0
}

func mbe_demodulateAmbe3600x2450Data(tls *libc.TLS, ambe_fr uintptr) {
	var foo uint16
	var i, j, k int32
	var pr [115]uint16
	_, _, _, _, _ = foo, i, j, k, pr
	foo = uint16(0)
	// create pseudo-random modulator
	i = int32(23)
	for {
		if !(i >= int32(12)) {
			break
		}
		foo = libc.Uint16FromInt32(int32(foo) << libc.Int32FromInt32(1))
		foo = libc.Uint16FromInt32(int32(foo) | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_fr + uintptr(i)))))
		goto _1
	_1:
		;
		i = i - 1
	}
	pr[0] = libc.Uint16FromInt32(libc.Int32FromInt32(16) * libc.Int32FromUint16(foo))
	i = int32(1)
	for {
		if !(i < int32(24)) {
			break
		}
		pr[i] = libc.Uint16FromInt32(int32(173)*libc.Int32FromUint16(pr[i-int32(1)]) + int32(13849) - int32(65536)*((int32(173)*libc.Int32FromUint16(pr[i-int32(1)])+int32(13849))/int32(65536)))
		goto _2
	_2:
		;
		i = i + 1
	}
	i = int32(1)
	for {
		if !(i < int32(24)) {
			break
		}
		pr[i] = libc.Uint16FromInt32(libc.Int32FromUint16(pr[i]) / int32(32768))
		goto _3
	_3:
		;
		i = i + 1
	}
	// demodulate ambe_fr with pr
	k = int32(1)
	j = int32(22)
	for {
		if !(j >= 0) {
			break
		}
		*(*uint8)(__ccgo_ptr(ambe_fr + 1*24 + uintptr(j))) = libc.Uint8FromInt32(libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ambe_fr + 1*24 + uintptr(j)))) ^ libc.Int32FromUint16(pr[k]))
		k = k + 1
		goto _4
	_4:
		;
		j = j - 1
	}
}

func mbe_processAmbe2450Dataf(tls *libc.TLS, aout_buf uintptr, errs uintptr, errs2 uintptr, err_str uintptr, ambe_d uintptr, cur_mp uintptr, prev_mp uintptr, prev_mp_enhanced uintptr, uvquality int32) {
	var bad, i int32
	_, _ = bad, i
	i = 0
	for {
		if !(i < *(*int32)(__ccgo_ptr(errs2))) {
			break
		}
		*(*uint8)(__ccgo_ptr(err_str)) = uint8('=')
		err_str = err_str + 1
		goto _1
	_1:
		;
		i = i + 1
	}
	bad = mbe_decodeAmbe2450Parms(tls, ambe_d, cur_mp, prev_mp)
	if bad == int32(2) {
		// Erasure frame
		*(*uint8)(__ccgo_ptr(err_str)) = uint8('E')
		err_str = err_str + 1
		(*mbe_parms)(unsafe.Pointer(cur_mp)).Frepeat = 0
	} else {
		if bad == int32(3) {
			// Tone Frame
			*(*uint8)(__ccgo_ptr(err_str)) = uint8('T')
			err_str = err_str + 1
			(*mbe_parms)(unsafe.Pointer(cur_mp)).Frepeat = 0
		} else {
			if *(*int32)(__ccgo_ptr(errs2)) > int32(3) {
				mbe_useLastMbeParms(tls, cur_mp, prev_mp)
				(*mbe_parms)(unsafe.Pointer(cur_mp)).Frepeat = (*mbe_parms)(unsafe.Pointer(cur_mp)).Frepeat + 1
				*(*uint8)(__ccgo_ptr(err_str)) = uint8('R')
				err_str = err_str + 1
			} else {
				(*mbe_parms)(unsafe.Pointer(cur_mp)).Frepeat = 0
			}
		}
	}
	if bad == 0 {
		if (*mbe_parms)(unsafe.Pointer(cur_mp)).Frepeat <= int32(3) {
			mbe_moveMbeParms(tls, cur_mp, prev_mp)
			mbe_spectralAmpEnhance(tls, cur_mp)
			mbe_synthesizeSpeechf(tls, aout_buf, cur_mp, prev_mp_enhanced, uvquality)
			mbe_moveMbeParms(tls, cur_mp, prev_mp_enhanced)
		} else {
			*(*uint8)(__ccgo_ptr(err_str)) = uint8('M')
			err_str = err_str + 1
			mbe_synthesizeSilencef(tls, aout_buf)
			mbe_initMbeParms(tls, cur_mp, prev_mp, prev_mp_enhanced)
		}
	} else {
		mbe_synthesizeSilencef(tls, aout_buf)
		mbe_initMbeParms(tls, cur_mp, prev_mp, prev_mp_enhanced)
	}
	*(*uint8)(__ccgo_ptr(err_str)) = uint8(0)
}

func mbe_processAmbe2450Data(tls *libc.TLS, aout_buf uintptr, errs uintptr, errs2 uintptr, err_str uintptr, ambe_d uintptr, cur_mp uintptr, prev_mp uintptr, prev_mp_enhanced uintptr, uvquality int32) {
	bp := tls.Alloc(640)
	defer tls.Free(640)
	var _ /* float_buf at bp+0 */ [160]float32
	mbe_processAmbe2450Dataf(tls, bp, errs, errs2, err_str, ambe_d, cur_mp, prev_mp, prev_mp_enhanced, uvquality)
	mbe_floattoshort(tls, bp, aout_buf)
}

func mbe_processAmbe3600x2450Framef(tls *libc.TLS, aout_buf uintptr, errs uintptr, errs2 uintptr, err_str uintptr, ambe_fr uintptr, ambe_d uintptr, cur_mp uintptr, prev_mp uintptr, prev_mp_enhanced uintptr, uvquality int32) {
	*(*int32)(__ccgo_ptr(errs)) = 0
	*(*int32)(__ccgo_ptr(errs2)) = 0
	*(*int32)(__ccgo_ptr(errs)) = mbe_eccAmbe3600x2450C0(tls, ambe_fr)
	mbe_demodulateAmbe3600x2450Data(tls, ambe_fr)
	*(*int32)(__ccgo_ptr(errs2)) = *(*int32)(__ccgo_ptr(errs))
	*(*int32)(__ccgo_ptr(errs2)) += mbe_eccAmbe3600x2450Data(tls, ambe_fr, ambe_d)
	mbe_processAmbe2450Dataf(tls, aout_buf, errs, errs2, err_str, ambe_d, cur_mp, prev_mp, prev_mp_enhanced, uvquality)
}

func mbe_processAmbe3600x2450Frame(tls *libc.TLS, aout_buf uintptr, errs uintptr, errs2 uintptr, err_str uintptr, ambe_fr uintptr, ambe_d uintptr, cur_mp uintptr, prev_mp uintptr, prev_mp_enhanced uintptr, uvquality int32) {
	bp := tls.Alloc(640)
	defer tls.Free(640)
	var _ /* float_buf at bp+0 */ [160]float32
	mbe_processAmbe3600x2450Framef(tls, bp, errs, errs2, err_str, ambe_fr, ambe_d, cur_mp, prev_mp, prev_mp_enhanced, uvquality)
	mbe_floattoshort(tls, bp, aout_buf)
}

const M_E1 = 2.718281828459045
const M_SQRT21 = 1.41421356237309504880
const RAND_MAX1 = 2147483647

/*
 * Speech Synthesis Window, 48k version
 */
/*
const float Ws48k[1926] = {
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0,
  0, 0, 0, 0, 0,
  0, 0, 0, 0, 0,
  0, 0, 0, 0, 0,
  0, 0, 0, 0, 0,
  0, 0, 0, 0, 0,
  0.000, 0.003, 0.007,
  0.010, 0.013, 0.017,
  0.020, 0.023, 0.027,
  0.030, 0.033, 0.037,
  0.040, 0.043, 0.047,
  0.050, 0.053, 0.057,
  0.060, 0.063, 0.067,
  0.070, 0.073, 0.077,
  0.080, 0.083, 0.087,
  0.090, 0.093, 0.097,
  0.100, 0.103, 0.107,
  0.110, 0.113, 0.117,
  0.120, 0.123, 0.127,
  0.130, 0.133, 0.137,
  0.140, 0.143, 0.147,
  0.150, 0.153, 0.157,
  0.160, 0.163, 0.167,
  0.170, 0.173, 0.177,
  0.180, 0.183, 0.187,
  0.190, 0.193, 0.197,
  0.200, 0.203, 0.207,
  0.210, 0.213, 0.217,
  0.220, 0.223, 0.227,
  0.230, 0.233, 0.237,
  0.240, 0.243, 0.247,
  0.250, 0.253, 0.257,
  0.260, 0.263, 0.267,
  0.270, 0.273, 0.277,
  0.280, 0.283, 0.287,
  0.290, 0.293, 0.297,
  0.300, 0.303, 0.307,
  0.310, 0.313, 0.317,
  0.320, 0.323, 0.327,
  0.330, 0.333, 0.337,
  0.340, 0.343, 0.347,
  0.350, 0.353, 0.357,
  0.360, 0.363, 0.367,
  0.370, 0.373, 0.377,
  0.380, 0.383, 0.387,
  0.390, 0.393, 0.397,
  0.400, 0.403, 0.407,
  0.410, 0.413, 0.417,
  0.420, 0.423, 0.427,
  0.430, 0.433, 0.437,
  0.440, 0.443, 0.447,
  0.450, 0.453, 0.457,
  0.460, 0.463, 0.467,
  0.470, 0.473, 0.477,
  0.480, 0.483, 0.487,
  0.490, 0.493, 0.497,
  0.500, 0.503, 0.507,
  0.510, 0.513, 0.517,
  0.520, 0.523, 0.527,
  0.530, 0.533, 0.537,
  0.540, 0.543, 0.547,
  0.550, 0.553, 0.557,
  0.560, 0.563, 0.567,
  0.570, 0.573, 0.577,
  0.580, 0.583, 0.587,
  0.590, 0.593, 0.597,
  0.600, 0.603, 0.607,
  0.610, 0.613, 0.617,
  0.620, 0.623, 0.627,
  0.630, 0.633, 0.637,
  0.640, 0.643, 0.647,
  0.650, 0.653, 0.657,
  0.660, 0.663, 0.667,
  0.670, 0.673, 0.677,
  0.680, 0.683, 0.687,
  0.690, 0.693, 0.697,
  0.700, 0.703, 0.707,
  0.710, 0.713, 0.717,
  0.720, 0.723, 0.727,
  0.730, 0.733, 0.737,
  0.740, 0.743, 0.747,
  0.750, 0.753, 0.757,
  0.760, 0.763, 0.767,
  0.770, 0.773, 0.777,
  0.780, 0.783, 0.787,
  0.790, 0.793, 0.797,
  0.800, 0.803, 0.807,
  0.810, 0.813, 0.817,
  0.820, 0.823, 0.827,
  0.830, 0.833, 0.837,
  0.840, 0.843, 0.847,
  0.850, 0.853, 0.857,
  0.860, 0.863, 0.867,
  0.870, 0.873, 0.877,
  0.880, 0.883, 0.887,
  0.890, 0.893, 0.897,
  0.900, 0.903, 0.907,
  0.910, 0.913, 0.917,
  0.920, 0.923, 0.927,
  0.930, 0.933, 0.937,
  0.940, 0.943, 0.947,
  0.950, 0.953, 0.957,
  0.960, 0.963, 0.967,
  0.970, 0.973, 0.977,
  0.980, 0.983, 0.987,
  0.990, 0.993, 0.997,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
  0.997, 0.993, 0.990,
  0.987, 0.983, 0.980,
  0.977, 0.973, 0.970,
  0.967, 0.963, 0.960,
  0.957, 0.953, 0.950,
  0.947, 0.943, 0.940,
  0.937, 0.933, 0.930,
  0.927, 0.923, 0.920,
  0.917, 0.913, 0.910,
  0.907, 0.903, 0.900,
  0.897, 0.893, 0.890,
  0.887, 0.883, 0.880,
  0.877, 0.873, 0.870,
  0.867, 0.863, 0.860,
  0.857, 0.853, 0.850,
  0.847, 0.843, 0.840,
  0.837, 0.833, 0.830,
  0.827, 0.823, 0.820,
  0.817, 0.813, 0.810,
  0.807, 0.803, 0.800,
  0.797, 0.793, 0.790,
  0.787, 0.783, 0.780,
  0.777, 0.773, 0.770,
  0.767, 0.763, 0.760,
  0.757, 0.753, 0.750,
  0.747, 0.743, 0.740,
  0.737, 0.733, 0.730,
  0.727, 0.723, 0.720,
  0.717, 0.713, 0.710,
  0.707, 0.703, 0.700,
  0.697, 0.693, 0.690,
  0.687, 0.683, 0.680,
  0.677, 0.673, 0.670,
  0.667, 0.663, 0.660,
  0.657, 0.653, 0.650,
  0.647, 0.643, 0.640,
  0.637, 0.633, 0.630,
  0.627, 0.623, 0.620,
  0.617, 0.613, 0.610,
  0.607, 0.603, 0.600,
  0.597, 0.593, 0.590,
  0.587, 0.583, 0.580,
  0.577, 0.573, 0.570,
  0.567, 0.563, 0.560,
  0.557, 0.553, 0.550,
  0.547, 0.543, 0.540,
  0.537, 0.533, 0.530,
  0.527, 0.523, 0.520,
  0.517, 0.513, 0.510,
  0.507, 0.503, 0.500,
  0.497, 0.493, 0.490,
  0.487, 0.483, 0.480,
  0.477, 0.473, 0.470,
  0.467, 0.463, 0.460,
  0.457, 0.453, 0.450,
  0.447, 0.443, 0.440,
  0.437, 0.433, 0.430,
  0.427, 0.423, 0.420,
  0.417, 0.413, 0.410,
  0.407, 0.403, 0.400,
  0.397, 0.393, 0.390,
  0.387, 0.383, 0.380,
  0.377, 0.373, 0.370,
  0.367, 0.363, 0.360,
  0.357, 0.353, 0.350,
  0.347, 0.343, 0.340,
  0.337, 0.333, 0.330,
  0.327, 0.323, 0.320,
  0.317, 0.313, 0.310,
  0.307, 0.303, 0.300,
  0.297, 0.293, 0.290,
  0.287, 0.283, 0.280,
  0.277, 0.273, 0.270,
  0.267, 0.263, 0.260,
  0.257, 0.253, 0.250,
  0.247, 0.243, 0.240,
  0.237, 0.233, 0.230,
  0.227, 0.223, 0.220,
  0.217, 0.213, 0.210,
  0.207, 0.203, 0.200,
  0.197, 0.193, 0.190,
  0.187, 0.183, 0.180,
  0.177, 0.173, 0.170,
  0.167, 0.163, 0.160,
  0.157, 0.153, 0.150,
  0.147, 0.143, 0.140,
  0.137, 0.133, 0.130,
  0.127, 0.123, 0.120,
  0.117, 0.113, 0.110,
  0.107, 0.103, 0.100,
  0.097, 0.093, 0.090,
  0.087, 0.083, 0.080,
  0.077, 0.073, 0.070,
  0.067, 0.063, 0.060,
  0.057, 0.053, 0.050,
  0.047, 0.043, 0.040,
  0.037, 0.033, 0.030,
  0.027, 0.023, 0.020,
  0.017, 0.013, 0.010,
  0.007, 0.003, 0.000,
  0, 0, 0, 0, 0,
  0, 0, 0, 0, 0,
  0, 0, 0, 0, 0,
  0, 0, 0, 0, 0,
  0, 0, 0, 0, 0,
  0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
  0, 0, 0, 0, 0, 0, 0, 0, 0, 0
};
*/

// C documentation
//
//	/**
//	 * \return A pseudo-random float between [0.0, 1.0].
//	 * See http://www.azillionmonkeys.com/qed/random.html for further improvements
//	 */
func mbe_rand(tls *libc.TLS) (r float32) {
	return float32(libc.Xrand(tls)) / float32(libc.Int32FromInt32(RAND_MAX1))
}

// C documentation
//
//	/**
//	 * \return A pseudo-random float between [-pi, +pi].
//	 */
func mbe_rand_phase(tls *libc.TLS) (r float32) {
	return float32(mbe_rand(tls)*float32(libc.Float32FromFloat64(3.141592653589793)*libc.Float32FromFloat32(2))) - libc.Float32FromFloat64(3.141592653589793)
}

func mbe_printVersion(tls *libc.TLS, str uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	libc.Xsprintf(tls, str, __ccgo_ts+57, libc.VaList(bp+8, __ccgo_ts+60))
}

func mbe_moveMbeParms(tls *libc.TLS, cur_mp uintptr, prev_mp uintptr) {
	var l int32
	_ = l
	(*mbe_parms)(unsafe.Pointer(prev_mp)).Fw0 = (*mbe_parms)(unsafe.Pointer(cur_mp)).Fw0
	(*mbe_parms)(unsafe.Pointer(prev_mp)).FL = (*mbe_parms)(unsafe.Pointer(cur_mp)).FL
	(*mbe_parms)(unsafe.Pointer(prev_mp)).FK = (*mbe_parms)(unsafe.Pointer(cur_mp)).FK // necessary?
	*(*float32)(__ccgo_ptr(prev_mp + 240)) = libc.Float32FromInt32(0)
	(*mbe_parms)(unsafe.Pointer(prev_mp)).Fgamma = (*mbe_parms)(unsafe.Pointer(cur_mp)).Fgamma
	(*mbe_parms)(unsafe.Pointer(prev_mp)).Frepeat = (*mbe_parms)(unsafe.Pointer(cur_mp)).Frepeat
	l = 0
	for {
		if !(l <= int32(56)) {
			break
		}
		*(*float32)(__ccgo_ptr(prev_mp + 240 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4))
		*(*int32)(__ccgo_ptr(prev_mp + 12 + uintptr(l)*4)) = *(*int32)(__ccgo_ptr(cur_mp + 12 + uintptr(l)*4))
		*(*float32)(__ccgo_ptr(prev_mp + 468 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(cur_mp + 468 + uintptr(l)*4))
		*(*float32)(__ccgo_ptr(prev_mp + 696 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(cur_mp + 696 + uintptr(l)*4))
		*(*float32)(__ccgo_ptr(prev_mp + 924 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(cur_mp + 924 + uintptr(l)*4))
		goto _1
	_1:
		;
		l = l + 1
	}
}

func mbe_useLastMbeParms(tls *libc.TLS, cur_mp uintptr, prev_mp uintptr) {
	var l int32
	_ = l
	(*mbe_parms)(unsafe.Pointer(cur_mp)).Fw0 = (*mbe_parms)(unsafe.Pointer(prev_mp)).Fw0
	(*mbe_parms)(unsafe.Pointer(cur_mp)).FL = (*mbe_parms)(unsafe.Pointer(prev_mp)).FL
	(*mbe_parms)(unsafe.Pointer(cur_mp)).FK = (*mbe_parms)(unsafe.Pointer(prev_mp)).FK // necessary?
	*(*float32)(__ccgo_ptr(cur_mp + 240)) = libc.Float32FromInt32(0)
	(*mbe_parms)(unsafe.Pointer(cur_mp)).Fgamma = (*mbe_parms)(unsafe.Pointer(prev_mp)).Fgamma
	(*mbe_parms)(unsafe.Pointer(cur_mp)).Frepeat = (*mbe_parms)(unsafe.Pointer(prev_mp)).Frepeat
	l = 0
	for {
		if !(l <= int32(56)) {
			break
		}
		*(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(prev_mp + 240 + uintptr(l)*4))
		*(*int32)(__ccgo_ptr(cur_mp + 12 + uintptr(l)*4)) = *(*int32)(__ccgo_ptr(prev_mp + 12 + uintptr(l)*4))
		*(*float32)(__ccgo_ptr(cur_mp + 468 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(prev_mp + 468 + uintptr(l)*4))
		*(*float32)(__ccgo_ptr(cur_mp + 696 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(prev_mp + 696 + uintptr(l)*4))
		*(*float32)(__ccgo_ptr(cur_mp + 924 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(prev_mp + 924 + uintptr(l)*4))
		goto _1
	_1:
		;
		l = l + 1
	}
}

func mbe_initMbeParms(tls *libc.TLS, cur_mp uintptr, prev_mp uintptr, prev_mp_enhanced uintptr) {
	var l int32
	_ = l
	(*mbe_parms)(unsafe.Pointer(prev_mp)).Fw0 = float32(0.09378)
	(*mbe_parms)(unsafe.Pointer(prev_mp)).FL = int32(30)
	(*mbe_parms)(unsafe.Pointer(prev_mp)).FK = int32(10)
	(*mbe_parms)(unsafe.Pointer(prev_mp)).Fgamma = libc.Float32FromInt32(0)
	l = 0
	for {
		if !(l <= int32(56)) {
			break
		}
		*(*float32)(__ccgo_ptr(prev_mp + 240 + uintptr(l)*4)) = libc.Float32FromInt32(0)
		*(*int32)(__ccgo_ptr(prev_mp + 12 + uintptr(l)*4)) = 0
		*(*float32)(__ccgo_ptr(prev_mp + 468 + uintptr(l)*4)) = libc.Float32FromInt32(0) // log2 of 1 == 0
		*(*float32)(__ccgo_ptr(prev_mp + 696 + uintptr(l)*4)) = libc.Float32FromInt32(0)
		*(*float32)(__ccgo_ptr(prev_mp + 924 + uintptr(l)*4)) = float32(libc.Float64FromFloat64(3.141592653589793) / float64(libc.Float32FromInt32(2)))
		goto _1
	_1:
		;
		l = l + 1
	}
	(*mbe_parms)(unsafe.Pointer(prev_mp)).Frepeat = 0
	mbe_moveMbeParms(tls, prev_mp, cur_mp)
	mbe_moveMbeParms(tls, prev_mp, prev_mp_enhanced)
}

func mbe_spectralAmpEnhance(tls *libc.TLS, cur_mp uintptr) {
	var M, R2m0, R2m1, Rm0, Rm1, gamma, sum float32
	var Wl [57]float32
	var l int32
	_, _, _, _, _, _, _, _, _ = M, R2m0, R2m1, Rm0, Rm1, Wl, gamma, l, sum
	Rm0 = libc.Float32FromInt32(0)
	Rm1 = libc.Float32FromInt32(0)
	l = int32(1)
	for {
		if !(l <= (*mbe_parms)(unsafe.Pointer(cur_mp)).FL) {
			break
		}
		Rm0 = Rm0 + float32(*(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4))**(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)))
		Rm1 = Rm1 + float32(float32(*(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4))**(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)))*libc.Xcosf(tls, float32((*mbe_parms)(unsafe.Pointer(cur_mp)).Fw0*float32(l))))
		goto _1
	_1:
		;
		l = l + 1
	}
	R2m0 = float32(Rm0 * Rm0)
	R2m1 = float32(Rm1 * Rm1)
	l = int32(1)
	for {
		if !(l <= (*mbe_parms)(unsafe.Pointer(cur_mp)).FL) {
			break
		}
		if *(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)) != libc.Float32FromInt32(0) {
			Wl[l] = float32(libc.Xsqrtf(tls, *(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4))) * libc.Xpowf(tls, float32(float64(float64(float64(libc.Float32FromFloat64(0.96))*libc.Float64FromFloat64(3.141592653589793))*float64(R2m0+R2m1-float32(float32(float32(libc.Float32FromInt32(2)*Rm0)*Rm1)*libc.Xcosf(tls, float32((*mbe_parms)(unsafe.Pointer(cur_mp)).Fw0*float32(l))))))/float64(float32(float32((*mbe_parms)(unsafe.Pointer(cur_mp)).Fw0*Rm0)*(R2m0-R2m1)))), libc.Float32FromFloat64(0.25)))
			if int32(8)*l <= (*mbe_parms)(unsafe.Pointer(cur_mp)).FL {
			} else {
				if float64(Wl[l]) > float64(1.2) {
					*(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)) = float32(float64(1.2) * float64(*(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4))))
				} else {
					if float64(Wl[l]) < float64(0.5) {
						*(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)) = float32(float64(0.5) * float64(*(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4))))
					} else {
						*(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)) = float32(Wl[l] * *(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)))
					}
				}
			}
		}
		goto _2
	_2:
		;
		l = l + 1
	}
	// generate scaling factor
	sum = libc.Float32FromInt32(0)
	l = int32(1)
	for {
		if !(l <= (*mbe_parms)(unsafe.Pointer(cur_mp)).FL) {
			break
		}
		M = *(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4))
		if M < libc.Float32FromInt32(0) {
			M = -M
		}
		sum = sum + float32(M*M)
		goto _3
	_3:
		;
		l = l + 1
	}
	if sum == libc.Float32FromInt32(0) {
		gamma = libc.Float32FromFloat64(1)
	} else {
		gamma = libc.Xsqrtf(tls, Rm0/sum)
	}
	// apply scaling factor
	l = int32(1)
	for {
		if !(l <= (*mbe_parms)(unsafe.Pointer(cur_mp)).FL) {
			break
		}
		*(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)) = float32(gamma * *(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)))
		goto _4
	_4:
		;
		l = l + 1
	}
}

func mbe_synthesizeSilencef(tls *libc.TLS, aout_buf uintptr) {
	var aout_buf_p uintptr
	var n int32
	_, _ = aout_buf_p, n
	aout_buf_p = aout_buf
	n = 0
	for {
		if !(n < int32(160)) {
			break
		}
		*(*float32)(__ccgo_ptr(aout_buf_p)) = libc.Float32FromInt32(0)
		aout_buf_p += 4
		goto _1
	_1:
		;
		n = n + 1
	}
}

func mbe_synthesizeSilence(tls *libc.TLS, aout_buf uintptr) {
	var aout_buf_p uintptr
	var n int32
	_, _ = aout_buf_p, n
	aout_buf_p = aout_buf
	n = 0
	for {
		if !(n < int32(160)) {
			break
		}
		*(*int16)(__ccgo_ptr(aout_buf_p)) = libc.Int16FromInt32(0)
		aout_buf_p += 2
		goto _1
	_1:
		;
		n = n + 1
	}
}

func mbe_synthesizeSpeechf__ccgo_gp(tls *libc.TLS, aout_buf unsafe.Pointer, cur_mp uintptr, prev_mp uintptr, uvquality int32) {
	var C1, C2, C3, C4, cw0, cw0l, loguvquality, pw0, pw0l, qfactor, uvoffset, uvrand, uvsine, uvstep, uvthreshold, uvthresholdf float32
	var N, i, l, maxl, n, numUv int32
	var Ss unsafe.Pointer
	var rphase, rphase2 [64]float32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = C1, C2, C3, C4, N, Ss, cw0, cw0l, i, l, loguvquality, maxl, n, numUv, pw0, pw0l, qfactor, rphase, rphase2, uvoffset, uvrand, uvsine, uvstep, uvthreshold, uvthresholdf
	N = int32(160)
	uvthresholdf = libc.Float32FromInt32(2700)
	uvthreshold = float32(float64(float64(uvthresholdf)*libc.Float64FromFloat64(3.141592653589793)) / float64(libc.Float32FromInt32(4000)))
	// voiced/unvoiced/gain settings
	uvsine = float32(float64(libc.Float32FromFloat64(1.3591409)) * libc.Float64FromFloat64(2.718281828459045))
	uvrand = libc.Float32FromFloat64(2)
	if uvquality < int32(1) || uvquality > int32(64) {
		libc.Xprintf(tls, __ccgo_ts+66, 0)
		uvquality = int32(3)
	}
	// calculate loguvquality
	if uvquality == int32(1) {
		loguvquality = float32(float64(libc.Float32FromInt32(1)) / libc.Float64FromFloat64(2.718281828459045))
	} else {
		loguvquality = float32(libc.Xlog(tls, float64(float32(uvquality))) / float64(float32(uvquality)))
	}
	// calculate unvoiced step and offset values
	uvstep = libc.Float32FromFloat64(1) / float32(uvquality)
	qfactor = loguvquality
	uvoffset = float32(uvstep*float32(uvquality-libc.Int32FromInt32(1))) / libc.Float32FromInt32(2)
	// count number of unvoiced bands
	numUv = 0
	l = int32(1)
	for {
		if !(l <= (*mbe_parms)(unsafe.Pointer(cur_mp)).FL) {
			break
		}
		if *(*int32)(__ccgo_ptr(cur_mp + 12 + uintptr(l)*4)) == 0 {
			numUv = numUv + 1
		}
		goto _1
	_1:
		;
		l = l + 1
	}
	cw0 = (*mbe_parms)(unsafe.Pointer(cur_mp)).Fw0
	pw0 = (*mbe_parms)(unsafe.Pointer(prev_mp)).Fw0
	// init aout_buf
	Ss = aout_buf
	n = 0
	for {
		if !(n < N) {
			break
		}
		*(*float32)(Ss) = libc.Float32FromInt32(0)
		Ss = unsafe.Add(Ss, 4)
		goto _2
	_2:
		;
		n = n + 1
	}
	// eq 128 and 129
	if (*mbe_parms)(unsafe.Pointer(cur_mp)).FL > (*mbe_parms)(unsafe.Pointer(prev_mp)).FL {
		maxl = (*mbe_parms)(unsafe.Pointer(cur_mp)).FL
		l = (*mbe_parms)(unsafe.Pointer(prev_mp)).FL + int32(1)
		for {
			if !(l <= maxl) {
				break
			}
			*(*float32)(__ccgo_ptr(prev_mp + 240 + uintptr(l)*4)) = libc.Float32FromInt32(0)
			*(*int32)(__ccgo_ptr(prev_mp + 12 + uintptr(l)*4)) = int32(1)
			goto _3
		_3:
			;
			l = l + 1
		}
	} else {
		maxl = (*mbe_parms)(unsafe.Pointer(prev_mp)).FL
		l = (*mbe_parms)(unsafe.Pointer(cur_mp)).FL + int32(1)
		for {
			if !(l <= maxl) {
				break
			}
			*(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4)) = libc.Float32FromInt32(0)
			*(*int32)(__ccgo_ptr(cur_mp + 12 + uintptr(l)*4)) = int32(1)
			goto _4
		_4:
			;
			l = l + 1
		}
	}
	// update phil from eq 139,140
	l = int32(1)
	for {
		if !(l <= int32(56)) {
			break
		}
		*(*float32)(__ccgo_ptr(cur_mp + 924 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(prev_mp + 924 + uintptr(l)*4)) + float32((pw0+cw0)*(float32(l*N)/libc.Float32FromInt32(2)))
		if l <= (*mbe_parms)(unsafe.Pointer(cur_mp)).FL/libc.Int32FromInt32(4) {
			*(*float32)(__ccgo_ptr(cur_mp + 696 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(cur_mp + 924 + uintptr(l)*4))
		} else {
			*(*float32)(__ccgo_ptr(cur_mp + 696 + uintptr(l)*4)) = *(*float32)(__ccgo_ptr(cur_mp + 924 + uintptr(l)*4)) + float32(float32(numUv)*mbe_rand_phase(tls))/float32((*mbe_parms)(unsafe.Pointer(cur_mp)).FL)
		}
		goto _5
	_5:
		;
		l = l + 1
	}
	l = int32(1)
	for {
		if !(l <= maxl) {
			break
		}
		cw0l = float32(cw0 * float32(l))
		pw0l = float32(pw0 * float32(l))
		if *(*int32)(__ccgo_ptr(cur_mp + 12 + uintptr(l)*4)) == 0 && *(*int32)(__ccgo_ptr(prev_mp + 12 + uintptr(l)*4)) == int32(1) {
			Ss = aout_buf
			// init random phase
			i = 0
			for {
				if !(i < uvquality) {
					break
				}
				rphase[i] = mbe_rand_phase(tls)
				goto _7
			_7:
				;
				i = i + 1
			}
			n = 0
			for {
				if !(n < N) {
					break
				}
				C1 = libc.Float32FromInt32(0)
				// eq 131
				C1 = float32(float32(Ws[n+N]**(*float32)(__ccgo_ptr(prev_mp + 240 + uintptr(l)*4))) * libc.Xcosf(tls, float32(pw0l*float32(n))+*(*float32)(__ccgo_ptr(prev_mp + 696 + uintptr(l)*4))))
				C3 = libc.Float32FromInt32(0)
				// unvoiced multisine mix
				i = 0
				for {
					if !(i < uvquality) {
						break
					}
					C3 = C3 + libc.Xcosf(tls, float32(float32(cw0*float32(n))*(float32(l)+float32(float32(i)*uvstep)-uvoffset))+rphase[i])
					if cw0l > uvthreshold {
						C3 = C3 + float32(float32((cw0l-uvthreshold)*uvrand)*mbe_rand(tls))
					}
					goto _9
				_9:
					;
					i = i + 1
				}
				C3 = float32(float32(float32(float32(C3*uvsine)*Ws[n])**(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4))) * qfactor)
				*(*float32)(Ss) = *(*float32)(Ss) + C1 + C3
				Ss = unsafe.Add(Ss, 4)
				goto _8
			_8:
				;
				n = n + 1
			}
		} else {
			if *(*int32)(__ccgo_ptr(cur_mp + 12 + uintptr(l)*4)) == int32(1) && *(*int32)(__ccgo_ptr(prev_mp + 12 + uintptr(l)*4)) == 0 {
				Ss = aout_buf
				// init random phase
				i = 0
				for {
					if !(i < uvquality) {
						break
					}
					rphase[i] = mbe_rand_phase(tls)
					goto _10
				_10:
					;
					i = i + 1
				}
				n = 0
				for {
					if !(n < N) {
						break
					}
					C1 = libc.Float32FromInt32(0)
					// eq 132
					C1 = float32(float32(Ws[n]**(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4))) * libc.Xcosf(tls, float32(cw0l*float32(n-N))+*(*float32)(__ccgo_ptr(cur_mp + 696 + uintptr(l)*4))))
					C3 = libc.Float32FromInt32(0)
					// unvoiced multisine mix
					i = 0
					for {
						if !(i < uvquality) {
							break
						}
						C3 = C3 + libc.Xcosf(tls, float32(float32(pw0*float32(n))*(float32(l)+float32(float32(i)*uvstep)-uvoffset))+rphase[i])
						if pw0l > uvthreshold {
							C3 = C3 + float32(float32((pw0l-uvthreshold)*uvrand)*mbe_rand(tls))
						}
						goto _12
					_12:
						;
						i = i + 1
					}
					C3 = float32(float32(float32(float32(C3*uvsine)*Ws[n+N])**(*float32)(__ccgo_ptr(prev_mp + 240 + uintptr(l)*4))) * qfactor)
					*(*float32)(Ss) = *(*float32)(Ss) + C1 + C3
					Ss = unsafe.Add(Ss, 4)
					goto _11
				_11:
					;
					n = n + 1
				}
			} else {
				if *(*int32)(__ccgo_ptr(cur_mp + 12 + uintptr(l)*4)) == int32(1) || *(*int32)(__ccgo_ptr(prev_mp + 12 + uintptr(l)*4)) == int32(1) {
					Ss = aout_buf
					n = 0
					for {
						if !(n < N) {
							break
						}
						C1 = libc.Float32FromInt32(0)
						// eq 133-1
						C1 = float32(float32(Ws[n+N]**(*float32)(__ccgo_ptr(prev_mp + 240 + uintptr(l)*4))) * libc.Xcosf(tls, float32(pw0l*float32(n))+*(*float32)(__ccgo_ptr(prev_mp + 696 + uintptr(l)*4))))
						C2 = libc.Float32FromInt32(0)
						// eq 133-2
						C2 = float32(float32(Ws[n]**(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4))) * libc.Xcosf(tls, float32(cw0l*float32(n-N))+*(*float32)(__ccgo_ptr(cur_mp + 696 + uintptr(l)*4))))
						*(*float32)(Ss) = *(*float32)(Ss) + C1 + C2
						Ss = unsafe.Add(Ss, 4)
						goto _13
					_13:
						;
						n = n + 1
					}
				} else {
					Ss = aout_buf
					// init random phase
					i = 0
					for {
						if !(i < uvquality) {
							break
						}
						rphase[i] = mbe_rand_phase(tls)
						goto _14
					_14:
						;
						i = i + 1
					}
					// init random phase
					i = 0
					for {
						if !(i < uvquality) {
							break
						}
						rphase2[i] = mbe_rand_phase(tls)
						goto _15
					_15:
						;
						i = i + 1
					}
					n = 0
					for {
						if !(n < N) {
							break
						}
						C3 = libc.Float32FromInt32(0)
						// unvoiced multisine mix
						i = 0
						for {
							if !(i < uvquality) {
								break
							}
							C3 = C3 + libc.Xcosf(tls, float32(float32(pw0*float32(n))*(float32(l)+float32(float32(i)*uvstep)-uvoffset))+rphase[i])
							if pw0l > uvthreshold {
								C3 = C3 + float32(float32((pw0l-uvthreshold)*uvrand)*mbe_rand(tls))
							}
							goto _17
						_17:
							;
							i = i + 1
						}
						C3 = float32(float32(float32(float32(C3*uvsine)*Ws[n+N])**(*float32)(__ccgo_ptr(prev_mp + 240 + uintptr(l)*4))) * qfactor)
						C4 = libc.Float32FromInt32(0)
						// unvoiced multisine mix
						i = 0
						for {
							if !(i < uvquality) {
								break
							}
							C4 = C4 + libc.Xcosf(tls, float32(float32(cw0*float32(n))*(float32(l)+float32(float32(i)*uvstep)-uvoffset))+rphase2[i])
							if cw0l > uvthreshold {
								C4 = C4 + float32(float32((cw0l-uvthreshold)*uvrand)*mbe_rand(tls))
							}
							goto _18
						_18:
							;
							i = i + 1
						}
						C4 = float32(float32(float32(float32(C4*uvsine)*Ws[n])**(*float32)(__ccgo_ptr(cur_mp + 240 + uintptr(l)*4))) * qfactor)
						*(*float32)(Ss) = *(*float32)(Ss) + C3 + C4
						Ss = unsafe.Add(Ss, 4)
						goto _16
					_16:
						;
						n = n + 1
					}
				}
			}
		}
		goto _6
	_6:
		;
		l = l + 1
	}
}

func mbe_synthesizeSpeechf(tls *libc.TLS, aout_buf uintptr, cur_mp uintptr, prev_mp uintptr, uvquality int32) {
	mbe_synthesizeSpeechf__ccgo_gp(tls, unsafe.Pointer(aout_buf), cur_mp, prev_mp, uvquality)
}

func mbe_synthesizeSpeech(tls *libc.TLS, aout_buf uintptr, cur_mp uintptr, prev_mp uintptr, uvquality int32) {
	var float_buf [160]float32
	_ = float_buf
	mbe_synthesizeSpeechf__ccgo_gp(tls, unsafe.Pointer(&float_buf), cur_mp, prev_mp, uvquality)
	mbe_floattoshort__ccgo_gp(tls, unsafe.Pointer(&float_buf), aout_buf)
}

func mbe_floattoshort__ccgo_gp(tls *libc.TLS, float_buf unsafe.Pointer, aout_buf uintptr) {
	var again, i int32
	var aout_buf_p uintptr
	var audio float32
	var float_buf_p unsafe.Pointer
	_, _, _, _, _ = again, aout_buf_p, audio, float_buf_p, i
	again = int32(7)
	aout_buf_p = aout_buf
	float_buf_p = float_buf
	i = 0
	for {
		if !(i < int32(160)) {
			break
		}
		audio = float32(float32(again) * *(*float32)(float_buf_p))
		if audio > libc.Float32FromInt32(32760) {
			audio = libc.Float32FromInt32(32760)
		} else {
			if audio < float32(-libc.Int32FromInt32(32760)) {
				audio = float32(-libc.Int32FromInt32(32760))
			}
		}
		*(*int16)(__ccgo_ptr(aout_buf_p)) = int16(audio)
		aout_buf_p += 2
		float_buf_p = unsafe.Add(float_buf_p, 4)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func mbe_floattoshort(tls *libc.TLS, float_buf uintptr, aout_buf uintptr) {
	mbe_floattoshort__ccgo_gp(tls, unsafe.Pointer(float_buf), aout_buf)
}

const M_E2 = 2.7182818284590452354
const M_PI1 = 3.14159265358979323846

func mbe_checkGolayBlock__ccgo_gp(tls *libc.TLS, block unsafe.Pointer) {
	var block_l, mask int64
	_, _ = block_l, mask
	block_l = *(*int64)(block)
	mask = int64(0x400000)
	eccexpected = 0
	i = 0
	for {
		if !(i < int32(12)) {
			break
		}
		if block_l&mask != 0 {
			eccexpected = eccexpected ^ golayGenerator[i]
		}
		mask = mask >> int32(1)
		goto _1
	_1:
		;
		i = i + 1
	}
	eccbits = int32(block_l & libc.Int64FromInt64(0x7ff))
	syndrome = eccexpected ^ eccbits
	databits = int32(block_l >> libc.Int32FromInt32(11))
	databits = databits ^ golayMatrix[syndrome]
	*(*int64)(block) = int64(databits)
}

var i int32

var syndrome int32

var eccexpected int32

var eccbits int32

var databits int32

func mbe_checkGolayBlock(tls *libc.TLS, block uintptr) {
	mbe_checkGolayBlock__ccgo_gp(tls, unsafe.Pointer(block))
}

func mbe_golay2312(tls *libc.TLS, in uintptr, out uintptr) (r int32) {
	var block int64
	var errs, i int32
	_, _, _ = block, errs, i
	block = 0
	i = int32(22)
	for {
		if !(i >= 0) {
			break
		}
		block = block << int32(1)
		block = block + libc.Int64FromUint8(*(*uint8)(__ccgo_ptr(in + uintptr(i))))
		goto _1
	_1:
		;
		i = i - 1
	}
	mbe_checkGolayBlock__ccgo_gp(tls, unsafe.Pointer(&block))
	i = int32(22)
	for {
		if !(i >= int32(11)) {
			break
		}
		*(*uint8)(__ccgo_ptr(out + uintptr(i))) = libc.Uint8FromInt64(block & int64(2048) >> int32(11))
		block = block << int32(1)
		goto _2
	_2:
		;
		i = i - 1
	}
	i = int32(10)
	for {
		if !(i >= 0) {
			break
		}
		*(*uint8)(__ccgo_ptr(out + uintptr(i))) = *(*uint8)(__ccgo_ptr(in + uintptr(i)))
		goto _3
	_3:
		;
		i = i - 1
	}
	errs = 0
	i = int32(22)
	for {
		if !(i >= int32(11)) {
			break
		}
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(out + uintptr(i)))) != libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(in + uintptr(i)))) {
			errs = errs + 1
		}
		goto _4
	_4:
		;
		i = i - 1
	}
	return errs
}

func mbe_hamming1511(tls *libc.TLS, in uintptr, out uintptr) (r int32) {
	var block, errs, i, j, stmp, stmp2, syndrome int32
	_, _, _, _, _, _, _ = block, errs, i, j, stmp, stmp2, syndrome
	errs = 0
	block = 0
	i = int32(14)
	for {
		if !(i >= 0) {
			break
		}
		block = block << int32(1)
		block = block | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(in + uintptr(i))))
		goto _1
	_1:
		;
		i = i - 1
	}
	syndrome = 0
	i = 0
	for {
		if !(i < int32(4)) {
			break
		}
		syndrome = syndrome << int32(1)
		stmp = block
		stmp = stmp & hammingGenerator[i]
		stmp2 = stmp % int32(2)
		j = 0
		for {
			if !(j < int32(14)) {
				break
			}
			stmp = stmp >> int32(1)
			stmp2 = stmp2 ^ stmp%int32(2)
			goto _3
		_3:
			;
			j = j + 1
		}
		syndrome = syndrome | stmp2
		goto _2
	_2:
		;
		i = i + 1
	}
	if syndrome > 0 {
		errs = errs + 1
		block = block ^ hammingMatrix[syndrome]
	}
	i = int32(14)
	for {
		if !(i >= 0) {
			break
		}
		*(*uint8)(__ccgo_ptr(out + uintptr(i))) = libc.Uint8FromInt32(block & int32(0x4000) >> int32(14))
		block = block << int32(1)
		goto _4
	_4:
		;
		i = i - 1
	}
	return errs
}

func mbe_7100x4400hamming1511(tls *libc.TLS, in uintptr, out uintptr) (r int32) {
	var block, errs, i, j, stmp, stmp2, syndrome int32
	_, _, _, _, _, _, _ = block, errs, i, j, stmp, stmp2, syndrome
	errs = 0
	block = 0
	i = int32(14)
	for {
		if !(i >= 0) {
			break
		}
		block = block << int32(1)
		block = block | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(in + uintptr(i))))
		goto _1
	_1:
		;
		i = i - 1
	}
	syndrome = 0
	i = 0
	for {
		if !(i < int32(4)) {
			break
		}
		syndrome = syndrome << int32(1)
		stmp = block
		stmp = stmp & imbe7100x4400hammingGenerator[i]
		stmp2 = stmp % int32(2)
		j = 0
		for {
			if !(j < int32(14)) {
				break
			}
			stmp = stmp >> int32(1)
			stmp2 = stmp2 ^ stmp%int32(2)
			goto _3
		_3:
			;
			j = j + 1
		}
		syndrome = syndrome | stmp2
		goto _2
	_2:
		;
		i = i + 1
	}
	if syndrome > 0 {
		errs = errs + 1
		block = block ^ hammingMatrix[syndrome]
	}
	i = int32(14)
	for {
		if !(i >= 0) {
			break
		}
		*(*uint8)(__ccgo_ptr(out + uintptr(i))) = libc.Uint8FromInt32(block & int32(0x4000) >> int32(14))
		block = block << int32(1)
		goto _4
	_4:
		;
		i = i - 1
	}
	return errs
}

func __ccgo_ptr(p uintptr) unsafe.Pointer {
	return unsafe.Pointer(p)
}

var AmbeDg = [32]float32{
	0:  float32(-libc.Float64FromFloat64(2)),
	1:  float32(-libc.Float64FromFloat64(0.67)),
	2:  float32(0.297941),
	3:  float32(0.663728),
	4:  float32(1.036829),
	5:  float32(1.438136),
	6:  float32(1.890077),
	7:  float32(2.22797),
	8:  float32(2.478289),
	9:  float32(2.667544),
	10: float32(2.793619),
	11: float32(2.893261),
	12: float32(3.02063),
	13: float32(3.138586),
	14: float32(3.237579),
	15: float32(3.32257),
	16: float32(3.432367),
	17: float32(3.571863),
	18: float32(3.69665),
	19: float32(3.814917),
	20: float32(3.920932),
	21: float32(4.022503),
	22: float32(4.123569),
	23: float32(4.228291),
	24: float32(4.370569),
	25: float32(4.5437),
	26: float32(4.707695),
	27: float32(4.848879),
	28: float32(5.056757),
	29: float32(5.326468),
	30: float32(5.777581),
	31: float32(6.874496),
}

var AmbeHOCb5 = [32][4]float32{
	0: {
		0: float32(0.264108),
		1: float32(0.045976),
		2: float32(-libc.Float64FromFloat64(0.200999)),
		3: float32(-libc.Float64FromFloat64(0.122344)),
	},
	1: {
		0: float32(0.479006),
		1: float32(0.227924),
		2: float32(-libc.Float64FromFloat64(0.016114)),
		3: float32(-libc.Float64FromFloat64(0.006835)),
	},
	2: {
		0: float32(0.077297),
		1: float32(0.080775),
		2: float32(-libc.Float64FromFloat64(0.068936)),
		3: float32(0.041733),
	},
	3: {
		0: float32(0.185486),
		1: float32(0.23184),
		2: float32(0.18241),
		3: float32(0.101613),
	},
	4: {
		0: float32(-libc.Float64FromFloat64(0.012442)),
		1: float32(0.223718),
		2: float32(-libc.Float64FromFloat64(0.277803)),
		3: float32(-libc.Float64FromFloat64(0.03437)),
	},
	5: {
		0: float32(-libc.Float64FromFloat64(0.059507)),
		1: float32(0.139621),
		2: float32(-libc.Float64FromFloat64(0.024708)),
		3: float32(-libc.Float64FromFloat64(0.104205)),
	},
	6: {
		0: float32(-libc.Float64FromFloat64(0.248676)),
		1: float32(0.255502),
		2: float32(-libc.Float64FromFloat64(0.134894)),
		3: float32(-libc.Float64FromFloat64(0.058338)),
	},
	7: {
		0: float32(-libc.Float64FromFloat64(0.055122)),
		1: float32(0.427253),
		2: float32(0.025059),
		3: float32(-libc.Float64FromFloat64(0.045051)),
	},
	8: {
		0: float32(-libc.Float64FromFloat64(0.058898)),
		1: float32(-libc.Float64FromFloat64(0.061945)),
		2: float32(0.02803),
		3: float32(-libc.Float64FromFloat64(0.022242)),
	},
	9: {
		0: float32(0.084153),
		1: float32(0.025327),
		2: float32(0.06678),
		3: float32(-libc.Float64FromFloat64(0.180839)),
	},
	10: {
		0: float32(-libc.Float64FromFloat64(0.193125)),
		1: float32(-libc.Float64FromFloat64(0.082632)),
		2: float32(0.140899),
		3: float32(-libc.Float64FromFloat64(0.089559)),
	},
	11: {
		1: float32(0.033758),
		2: float32(0.276623),
		3: float32(0.002493),
	},
	12: {
		0: float32(-libc.Float64FromFloat64(0.396582)),
		1: float32(-libc.Float64FromFloat64(0.049543)),
		2: float32(-libc.Float64FromFloat64(0.1181)),
		3: float32(-libc.Float64FromFloat64(0.208305)),
	},
	13: {
		0: float32(-libc.Float64FromFloat64(0.287112)),
		1: float32(0.09662),
		2: float32(0.04965),
		3: float32(-libc.Float64FromFloat64(0.079312)),
	},
	14: {
		0: float32(-libc.Float64FromFloat64(0.54376)),
		1: float32(0.171107),
		2: float32(-libc.Float64FromFloat64(0.062173)),
		3: float32(-libc.Float64FromFloat64(0.010483)),
	},
	15: {
		0: float32(-libc.Float64FromFloat64(0.353572)),
		1: float32(0.22744),
		2: float32(0.230128),
		3: float32(-libc.Float64FromFloat64(0.032089)),
	},
	16: {
		0: float32(0.248579),
		1: float32(-libc.Float64FromFloat64(0.279824)),
		2: float32(-libc.Float64FromFloat64(0.209589)),
		3: float32(0.070903),
	},
	17: {
		0: float32(0.377604),
		1: float32(-libc.Float64FromFloat64(0.119639)),
		2: float32(0.008463),
		3: float32(-libc.Float64FromFloat64(0.005589)),
	},
	18: {
		0: float32(0.102127),
		1: float32(-libc.Float64FromFloat64(0.093666)),
		2: float32(-libc.Float64FromFloat64(0.061325)),
		3: float32(0.052082),
	},
	19: {
		0: float32(0.154134),
		1: float32(-libc.Float64FromFloat64(0.105724)),
		2: float32(0.099317),
		3: float32(0.187972),
	},
	20: {
		0: float32(-libc.Float64FromFloat64(0.139232)),
		1: float32(-libc.Float64FromFloat64(0.091146)),
		2: float32(-libc.Float64FromFloat64(0.275479)),
		3: float32(-libc.Float64FromFloat64(0.038435)),
	},
	21: {
		0: float32(-libc.Float64FromFloat64(0.144169)),
		1: float32(0.034314),
		2: float32(-libc.Float64FromFloat64(0.03084)),
		3: float32(0.022207),
	},
	22: {
		0: float32(-libc.Float64FromFloat64(0.143985)),
		1: float32(0.079414),
		2: float32(-libc.Float64FromFloat64(0.194701)),
		3: float32(0.175312),
	},
	23: {
		0: float32(-libc.Float64FromFloat64(0.195329)),
		1: float32(0.087467),
		2: float32(0.067711),
		3: float32(0.186783),
	},
	24: {
		0: float32(-libc.Float64FromFloat64(0.123515)),
		1: float32(-libc.Float64FromFloat64(0.377873)),
		2: float32(-libc.Float64FromFloat64(0.209929)),
		3: float32(-libc.Float64FromFloat64(0.212677)),
	},
	25: {
		0: float32(0.068698),
		1: float32(-libc.Float64FromFloat64(0.255933)),
		2: float32(0.120463),
		3: float32(-libc.Float64FromFloat64(0.095629)),
	},
	26: {
		0: float32(-libc.Float64FromFloat64(0.10681)),
		1: float32(-libc.Float64FromFloat64(0.319964)),
		2: float32(-libc.Float64FromFloat64(0.089322)),
		3: float32(0.106947),
	},
	27: {
		0: float32(-libc.Float64FromFloat64(0.158605)),
		1: float32(-libc.Float64FromFloat64(0.309606)),
		2: float32(0.1909),
		3: float32(0.08934),
	},
	28: {
		0: float32(-libc.Float64FromFloat64(0.489162)),
		1: float32(-libc.Float64FromFloat64(0.432784)),
		2: float32(-libc.Float64FromFloat64(0.151215)),
		3: float32(-libc.Float64FromFloat64(0.005786)),
	},
	29: {
		0: float32(-libc.Float64FromFloat64(0.370883)),
		1: float32(-libc.Float64FromFloat64(0.154342)),
		2: float32(-libc.Float64FromFloat64(0.022545)),
		3: float32(0.114054),
	},
	30: {
		0: float32(-libc.Float64FromFloat64(0.742866)),
		1: float32(-libc.Float64FromFloat64(0.204364)),
		2: float32(-libc.Float64FromFloat64(0.123865)),
		3: float32(-libc.Float64FromFloat64(0.038888)),
	},
	31: {
		0: float32(-libc.Float64FromFloat64(0.573077)),
		1: float32(-libc.Float64FromFloat64(0.115287)),
		2: float32(0.208879),
		3: float32(-libc.Float64FromFloat64(0.027698)),
	},
}

var AmbeHOCb6 = [16][4]float32{
	0: {
		0: float32(-libc.Float64FromFloat64(0.143886)),
		1: float32(0.235528),
		2: float32(-libc.Float64FromFloat64(0.116707)),
		3: float32(0.025541),
	},
	1: {
		0: float32(-libc.Float64FromFloat64(0.170182)),
		1: float32(-libc.Float64FromFloat64(0.063822)),
		2: float32(-libc.Float64FromFloat64(0.096934)),
		3: float32(0.109704),
	},
	2: {
		0: float32(0.232915),
		1: float32(0.269793),
		2: float32(0.047064),
		3: float32(-libc.Float64FromFloat64(0.032761)),
	},
	3: {
		0: float32(0.153458),
		1: float32(0.06813),
		2: float32(-libc.Float64FromFloat64(0.033513)),
		3: float32(0.126553),
	},
	4: {
		0: float32(-libc.Float64FromFloat64(0.440712)),
		1: float32(0.132952),
		2: float32(0.081378),
		3: float32(-libc.Float64FromFloat64(0.01321)),
	},
	5: {
		0: float32(-libc.Float64FromFloat64(0.480433)),
		1: float32(-libc.Float64FromFloat64(0.249687)),
		2: float32(-libc.Float64FromFloat64(0.01228)),
		3: float32(0.007112),
	},
	6: {
		0: float32(-libc.Float64FromFloat64(0.088001)),
		1: float32(0.167609),
		2: float32(0.148323),
		3: float32(-libc.Float64FromFloat64(0.119892)),
	},
	7: {
		0: float32(-libc.Float64FromFloat64(0.104628)),
		1: float32(0.102639),
		2: float32(0.18356),
		3: float32(0.121674),
	},
	8: {
		0: float32(0.047408),
		1: float32(-libc.Float64FromFloat64(0.000908)),
		2: float32(-libc.Float64FromFloat64(0.214196)),
		3: float32(-libc.Float64FromFloat64(0.109372)),
	},
	9: {
		0: float32(0.113418),
		1: float32(-libc.Float64FromFloat64(0.24034)),
		2: float32(-libc.Float64FromFloat64(0.12142)),
		3: float32(0.041117),
	},
	10: {
		0: float32(0.385609),
		1: float32(0.042913),
		2: float32(-libc.Float64FromFloat64(0.184584)),
		3: float32(-libc.Float64FromFloat64(0.017851)),
	},
	11: {
		0: float32(0.45383),
		1: float32(-libc.Float64FromFloat64(0.180745)),
		2: float32(0.050455),
		3: float32(0.030984),
	},
	12: {
		0: float32(-libc.Float64FromFloat64(0.155984)),
		1: float32(-libc.Float64FromFloat64(0.144212)),
		2: float32(0.018226),
		3: float32(-libc.Float64FromFloat64(0.146356)),
	},
	13: {
		0: float32(-libc.Float64FromFloat64(0.104028)),
		1: float32(-libc.Float64FromFloat64(0.260377)),
		2: float32(0.146472),
		3: float32(0.101389),
	},
	14: {
		0: float32(0.012376),
		1: float32(-libc.Float64FromFloat64(0.000267)),
		2: float32(0.006657),
		3: float32(-libc.Float64FromFloat64(0.013941)),
	},
	15: {
		0: float32(0.165852),
		1: float32(-libc.Float64FromFloat64(0.103467)),
		2: float32(0.119713),
		3: float32(-libc.Float64FromFloat64(0.075455)),
	},
}

var AmbeHOCb7 = [16][4]float32{
	0: {
		0: float32(0.182478),
		1: float32(0.271794),
		2: float32(-libc.Float64FromFloat64(0.057639)),
		3: float32(0.026115),
	},
	1: {
		0: float32(0.110795),
		1: float32(0.092854),
		2: float32(0.078125),
		3: float32(-libc.Float64FromFloat64(0.082726)),
	},
	2: {
		0: float32(0.057964),
		1: float32(0.000833),
		2: float32(0.176048),
		3: float32(0.135404),
	},
	3: {
		0: float32(-libc.Float64FromFloat64(0.027315)),
		1: float32(0.098668),
		2: float32(-libc.Float64FromFloat64(0.065801)),
		3: float32(0.116421),
	},
	4: {
		0: float32(-libc.Float64FromFloat64(0.222796)),
		1: float32(0.062967),
		2: float32(0.20174),
		3: float32(-libc.Float64FromFloat64(0.089975)),
	},
	5: {
		0: float32(-libc.Float64FromFloat64(0.193571)),
		1: float32(0.309225),
		2: float32(-libc.Float64FromFloat64(0.014101)),
		3: float32(-libc.Float64FromFloat64(0.034574)),
	},
	6: {
		0: float32(-libc.Float64FromFloat64(0.389053)),
		1: float32(-libc.Float64FromFloat64(0.181476)),
		2: float32(0.107682),
		3: float32(0.050169),
	},
	7: {
		0: float32(-libc.Float64FromFloat64(0.345604)),
		1: float32(0.0649),
		2: float32(-libc.Float64FromFloat64(0.065014)),
		3: float32(0.065642),
	},
	8: {
		0: float32(0.319393),
		1: float32(-libc.Float64FromFloat64(0.055491)),
		2: float32(-libc.Float64FromFloat64(0.220727)),
		3: float32(-libc.Float64FromFloat64(0.067499)),
	},
	9: {
		0: float32(0.460572),
		1: float32(0.084686),
		2: float32(0.048453),
		3: float32(-libc.Float64FromFloat64(0.01105)),
	},
	10: {
		0: float32(0.201623),
		1: float32(-libc.Float64FromFloat64(0.068994)),
		2: float32(-libc.Float64FromFloat64(0.067101)),
		3: float32(0.10832),
	},
	11: {
		0: float32(0.227528),
		1: float32(-libc.Float64FromFloat64(0.1739)),
		2: float32(0.092417),
		3: float32(-libc.Float64FromFloat64(0.066515)),
	},
	12: {
		0: float32(-libc.Float64FromFloat64(0.016927)),
		1: float32(0.047757),
		2: float32(-libc.Float64FromFloat64(0.177686)),
		3: float32(-libc.Float64FromFloat64(0.102163)),
	},
	13: {
		0: float32(-libc.Float64FromFloat64(0.052553)),
		1: float32(-libc.Float64FromFloat64(0.065689)),
		2: float32(0.019328),
		3: float32(-libc.Float64FromFloat64(0.03306)),
	},
	14: {
		0: float32(-libc.Float64FromFloat64(0.14491)),
		1: float32(-libc.Float64FromFloat64(0.238617)),
		2: float32(-libc.Float64FromFloat64(0.195206)),
		3: float32(-libc.Float64FromFloat64(0.063917)),
	},
	15: {
		0: float32(-libc.Float64FromFloat64(0.024159)),
		1: float32(-libc.Float64FromFloat64(0.338822)),
		2: float32(0.003581),
		3: float32(0.060995),
	},
}

var AmbeHOCb8 = [8][4]float32{
	0: {
		0: float32(0.323968),
		1: float32(0.008964),
		2: float32(-libc.Float64FromFloat64(0.063117)),
		3: float32(0.027909),
	},
	1: {
		0: float32(0.0109),
		1: float32(-libc.Float64FromFloat64(0.00403)),
		2: float32(-libc.Float64FromFloat64(0.125016)),
		3: float32(-libc.Float64FromFloat64(0.080818)),
	},
	2: {
		0: float32(0.109969),
		1: float32(0.256272),
		2: float32(0.04247),
		3: float32(0.000749),
	},
	3: {
		0: float32(-libc.Float64FromFloat64(0.135446)),
		1: float32(0.201769),
		2: float32(-libc.Float64FromFloat64(0.083426)),
		3: float32(0.093888),
	},
	4: {
		0: float32(-libc.Float64FromFloat64(0.441995)),
		1: float32(0.038159),
		2: float32(0.022784),
		3: float32(0.003943),
	},
	5: {
		0: float32(-libc.Float64FromFloat64(0.155951)),
		1: float32(0.032467),
		2: float32(0.145309),
		3: float32(-libc.Float64FromFloat64(0.041725)),
	},
	6: {
		0: float32(-libc.Float64FromFloat64(0.149182)),
		1: float32(-libc.Float64FromFloat64(0.223356)),
		2: float32(-libc.Float64FromFloat64(0.065793)),
		3: float32(0.075016),
	},
	7: {
		0: float32(0.096949),
		1: float32(-libc.Float64FromFloat64(0.0964)),
		2: float32(0.083194),
		3: float32(0.049306),
	},
}

var AmbeLmprbl = [57][4]int32{
	0: {},
	1: {},
	2: {},
	3: {},
	4: {},
	5: {},
	6: {},
	7: {},
	8: {},
	9: {
		0: int32(2),
		1: int32(2),
		2: int32(2),
		3: int32(3),
	},
	10: {
		0: int32(2),
		1: int32(2),
		2: int32(3),
		3: int32(3),
	},
	11: {
		0: int32(2),
		1: int32(3),
		2: int32(3),
		3: int32(3),
	},
	12: {
		0: int32(2),
		1: int32(3),
		2: int32(3),
		3: int32(4),
	},
	13: {
		0: int32(3),
		1: int32(3),
		2: int32(3),
		3: int32(4),
	},
	14: {
		0: int32(3),
		1: int32(3),
		2: int32(4),
		3: int32(4),
	},
	15: {
		0: int32(3),
		1: int32(3),
		2: int32(4),
		3: int32(5),
	},
	16: {
		0: int32(3),
		1: int32(4),
		2: int32(4),
		3: int32(5),
	},
	17: {
		0: int32(3),
		1: int32(4),
		2: int32(5),
		3: int32(5),
	},
	18: {
		0: int32(4),
		1: int32(4),
		2: int32(5),
		3: int32(5),
	},
	19: {
		0: int32(4),
		1: int32(4),
		2: int32(5),
		3: int32(6),
	},
	20: {
		0: int32(4),
		1: int32(4),
		2: int32(6),
		3: int32(6),
	},
	21: {
		0: int32(4),
		1: int32(5),
		2: int32(6),
		3: int32(6),
	},
	22: {
		0: int32(4),
		1: int32(5),
		2: int32(6),
		3: int32(7),
	},
	23: {
		0: int32(5),
		1: int32(5),
		2: int32(6),
		3: int32(7),
	},
	24: {
		0: int32(5),
		1: int32(5),
		2: int32(7),
		3: int32(7),
	},
	25: {
		0: int32(5),
		1: int32(6),
		2: int32(7),
		3: int32(7),
	},
	26: {
		0: int32(5),
		1: int32(6),
		2: int32(7),
		3: int32(8),
	},
	27: {
		0: int32(5),
		1: int32(6),
		2: int32(8),
		3: int32(8),
	},
	28: {
		0: int32(6),
		1: int32(6),
		2: int32(8),
		3: int32(8),
	},
	29: {
		0: int32(6),
		1: int32(6),
		2: int32(8),
		3: int32(9),
	},
	30: {
		0: int32(6),
		1: int32(7),
		2: int32(8),
		3: int32(9),
	},
	31: {
		0: int32(6),
		1: int32(7),
		2: int32(9),
		3: int32(9),
	},
	32: {
		0: int32(6),
		1: int32(7),
		2: int32(9),
		3: int32(10),
	},
	33: {
		0: int32(7),
		1: int32(7),
		2: int32(9),
		3: int32(10),
	},
	34: {
		0: int32(7),
		1: int32(8),
		2: int32(9),
		3: int32(10),
	},
	35: {
		0: int32(7),
		1: int32(8),
		2: int32(10),
		3: int32(10),
	},
	36: {
		0: int32(7),
		1: int32(8),
		2: int32(10),
		3: int32(11),
	},
	37: {
		0: int32(8),
		1: int32(8),
		2: int32(10),
		3: int32(11),
	},
	38: {
		0: int32(8),
		1: int32(9),
		2: int32(10),
		3: int32(11),
	},
	39: {
		0: int32(8),
		1: int32(9),
		2: int32(11),
		3: int32(11),
	},
	40: {
		0: int32(8),
		1: int32(9),
		2: int32(11),
		3: int32(12),
	},
	41: {
		0: int32(8),
		1: int32(9),
		2: int32(11),
		3: int32(13),
	},
	42: {
		0: int32(8),
		1: int32(9),
		2: int32(12),
		3: int32(13),
	},
	43: {
		0: int32(8),
		1: int32(10),
		2: int32(12),
		3: int32(13),
	},
	44: {
		0: int32(9),
		1: int32(10),
		2: int32(12),
		3: int32(13),
	},
	45: {
		0: int32(9),
		1: int32(10),
		2: int32(12),
		3: int32(14),
	},
	46: {
		0: int32(9),
		1: int32(10),
		2: int32(13),
		3: int32(14),
	},
	47: {
		0: int32(9),
		1: int32(11),
		2: int32(13),
		3: int32(14),
	},
	48: {
		0: int32(10),
		1: int32(11),
		2: int32(13),
		3: int32(14),
	},
	49: {
		0: int32(10),
		1: int32(11),
		2: int32(13),
		3: int32(15),
	},
	50: {
		0: int32(10),
		1: int32(11),
		2: int32(14),
		3: int32(15),
	},
	51: {
		0: int32(10),
		1: int32(12),
		2: int32(14),
		3: int32(15),
	},
	52: {
		0: int32(10),
		1: int32(12),
		2: int32(14),
		3: int32(16),
	},
	53: {
		0: int32(11),
		1: int32(12),
		2: int32(14),
		3: int32(16),
	},
	54: {
		0: int32(11),
		1: int32(12),
		2: int32(15),
		3: int32(16),
	},
	55: {
		0: int32(11),
		1: int32(12),
		2: int32(15),
		3: int32(17),
	},
	56: {
		0: int32(11),
		1: int32(13),
		2: int32(15),
		3: int32(17),
	},
}

var AmbeLtable = [120]float32{
	0:   libc.Float32FromInt32(9),
	1:   libc.Float32FromInt32(9),
	2:   libc.Float32FromInt32(9),
	3:   libc.Float32FromInt32(9),
	4:   libc.Float32FromInt32(9),
	5:   libc.Float32FromInt32(9),
	6:   libc.Float32FromInt32(10),
	7:   libc.Float32FromInt32(10),
	8:   libc.Float32FromInt32(10),
	9:   libc.Float32FromInt32(10),
	10:  libc.Float32FromInt32(10),
	11:  libc.Float32FromInt32(10),
	12:  libc.Float32FromInt32(11),
	13:  libc.Float32FromInt32(11),
	14:  libc.Float32FromInt32(11),
	15:  libc.Float32FromInt32(11),
	16:  libc.Float32FromInt32(11),
	17:  libc.Float32FromInt32(11),
	18:  libc.Float32FromInt32(12),
	19:  libc.Float32FromInt32(12),
	20:  libc.Float32FromInt32(12),
	21:  libc.Float32FromInt32(12),
	22:  libc.Float32FromInt32(12),
	23:  libc.Float32FromInt32(13),
	24:  libc.Float32FromInt32(13),
	25:  libc.Float32FromInt32(13),
	26:  libc.Float32FromInt32(13),
	27:  libc.Float32FromInt32(13),
	28:  libc.Float32FromInt32(14),
	29:  libc.Float32FromInt32(14),
	30:  libc.Float32FromInt32(14),
	31:  libc.Float32FromInt32(14),
	32:  libc.Float32FromInt32(15),
	33:  libc.Float32FromInt32(15),
	34:  libc.Float32FromInt32(15),
	35:  libc.Float32FromInt32(15),
	36:  libc.Float32FromInt32(16),
	37:  libc.Float32FromInt32(16),
	38:  libc.Float32FromInt32(16),
	39:  libc.Float32FromInt32(16),
	40:  libc.Float32FromInt32(17),
	41:  libc.Float32FromInt32(17),
	42:  libc.Float32FromInt32(17),
	43:  libc.Float32FromInt32(17),
	44:  libc.Float32FromInt32(18),
	45:  libc.Float32FromInt32(18),
	46:  libc.Float32FromInt32(18),
	47:  libc.Float32FromInt32(18),
	48:  libc.Float32FromInt32(19),
	49:  libc.Float32FromInt32(19),
	50:  libc.Float32FromInt32(19),
	51:  libc.Float32FromInt32(20),
	52:  libc.Float32FromInt32(20),
	53:  libc.Float32FromInt32(20),
	54:  libc.Float32FromInt32(21),
	55:  libc.Float32FromInt32(21),
	56:  libc.Float32FromInt32(21),
	57:  libc.Float32FromInt32(22),
	58:  libc.Float32FromInt32(22),
	59:  libc.Float32FromInt32(22),
	60:  libc.Float32FromInt32(23),
	61:  libc.Float32FromInt32(23),
	62:  libc.Float32FromInt32(23),
	63:  libc.Float32FromInt32(24),
	64:  libc.Float32FromInt32(24),
	65:  libc.Float32FromInt32(24),
	66:  libc.Float32FromInt32(25),
	67:  libc.Float32FromInt32(25),
	68:  libc.Float32FromInt32(26),
	69:  libc.Float32FromInt32(26),
	70:  libc.Float32FromInt32(26),
	71:  libc.Float32FromInt32(27),
	72:  libc.Float32FromInt32(27),
	73:  libc.Float32FromInt32(28),
	74:  libc.Float32FromInt32(28),
	75:  libc.Float32FromInt32(29),
	76:  libc.Float32FromInt32(29),
	77:  libc.Float32FromInt32(30),
	78:  libc.Float32FromInt32(30),
	79:  libc.Float32FromInt32(30),
	80:  libc.Float32FromInt32(31),
	81:  libc.Float32FromInt32(31),
	82:  libc.Float32FromInt32(32),
	83:  libc.Float32FromInt32(32),
	84:  libc.Float32FromInt32(33),
	85:  libc.Float32FromInt32(33),
	86:  libc.Float32FromInt32(34),
	87:  libc.Float32FromInt32(34),
	88:  libc.Float32FromInt32(35),
	89:  libc.Float32FromInt32(36),
	90:  libc.Float32FromInt32(36),
	91:  libc.Float32FromInt32(37),
	92:  libc.Float32FromInt32(37),
	93:  libc.Float32FromInt32(38),
	94:  libc.Float32FromInt32(38),
	95:  libc.Float32FromInt32(39),
	96:  libc.Float32FromInt32(40),
	97:  libc.Float32FromInt32(40),
	98:  libc.Float32FromInt32(41),
	99:  libc.Float32FromInt32(42),
	100: libc.Float32FromInt32(42),
	101: libc.Float32FromInt32(43),
	102: libc.Float32FromInt32(43),
	103: libc.Float32FromInt32(44),
	104: libc.Float32FromInt32(45),
	105: libc.Float32FromInt32(46),
	106: libc.Float32FromInt32(46),
	107: libc.Float32FromInt32(47),
	108: libc.Float32FromInt32(48),
	109: libc.Float32FromInt32(48),
	110: libc.Float32FromInt32(49),
	111: libc.Float32FromInt32(50),
	112: libc.Float32FromInt32(51),
	113: libc.Float32FromInt32(52),
	114: libc.Float32FromInt32(52),
	115: libc.Float32FromInt32(53),
	116: libc.Float32FromInt32(54),
	117: libc.Float32FromInt32(55),
	118: libc.Float32FromInt32(56),
	119: libc.Float32FromInt32(56),
}

var AmbePRBA24 = [512][3]float32{
	0: {
		0: float32(0.526055),
		1: float32(-libc.Float64FromFloat64(0.328567)),
		2: float32(-libc.Float64FromFloat64(0.304727)),
	},
	1: {
		0: float32(0.441044),
		1: float32(-libc.Float64FromFloat64(0.303127)),
		2: float32(-libc.Float64FromFloat64(0.201114)),
	},
	2: {
		0: float32(1.030896),
		1: float32(-libc.Float64FromFloat64(0.32473)),
		2: float32(-libc.Float64FromFloat64(0.397204)),
	},
	3: {
		0: float32(0.839696),
		1: float32(-libc.Float64FromFloat64(0.351933)),
		2: float32(-libc.Float64FromFloat64(0.224909)),
	},
	4: {
		0: float32(0.272958),
		1: float32(-libc.Float64FromFloat64(0.176118)),
		2: float32(-libc.Float64FromFloat64(0.098893)),
	},
	5: {
		0: float32(0.221466),
		1: float32(-libc.Float64FromFloat64(0.160045)),
		2: float32(-libc.Float64FromFloat64(0.061026)),
	},
	6: {
		0: float32(0.496555),
		1: float32(-libc.Float64FromFloat64(0.211499)),
		2: float32(0.047305),
	},
	7: {
		0: float32(0.424376),
		1: float32(-libc.Float64FromFloat64(0.223752)),
		2: float32(0.069911),
	},
	8: {
		0: float32(0.264531),
		1: float32(-libc.Float64FromFloat64(0.353355)),
		2: float32(-libc.Float64FromFloat64(0.330505)),
	},
	9: {
		0: float32(0.27365),
		1: float32(-libc.Float64FromFloat64(0.253004)),
		2: float32(-libc.Float64FromFloat64(0.250241)),
	},
	10: {
		0: float32(0.484531),
		1: float32(-libc.Float64FromFloat64(0.297627)),
		2: float32(-libc.Float64FromFloat64(0.071051)),
	},
	11: {
		0: float32(0.410814),
		1: float32(-libc.Float64FromFloat64(0.224961)),
		2: float32(-libc.Float64FromFloat64(0.084998)),
	},
	12: {
		0: float32(0.039519),
		1: float32(-libc.Float64FromFloat64(0.252904)),
		2: float32(-libc.Float64FromFloat64(0.115128)),
	},
	13: {
		0: float32(0.017423),
		1: float32(-libc.Float64FromFloat64(0.296519)),
		2: float32(-libc.Float64FromFloat64(0.045921)),
	},
	14: {
		0: float32(0.225113),
		1: float32(-libc.Float64FromFloat64(0.224371)),
		2: float32(0.037882),
	},
	15: {
		0: float32(0.183424),
		1: float32(-libc.Float64FromFloat64(0.260492)),
		2: float32(0.050491),
	},
	16: {
		0: float32(0.308704),
		1: float32(-libc.Float64FromFloat64(0.073205)),
		2: float32(-libc.Float64FromFloat64(0.40588)),
	},
	17: {
		0: float32(0.213125),
		1: float32(-libc.Float64FromFloat64(0.101632)),
		2: float32(-libc.Float64FromFloat64(0.333208)),
	},
	18: {
		0: float32(0.617735),
		1: float32(-libc.Float64FromFloat64(0.137299)),
		2: float32(-libc.Float64FromFloat64(0.21367)),
	},
	19: {
		0: float32(0.514382),
		1: float32(-libc.Float64FromFloat64(0.126485)),
		2: float32(-libc.Float64FromFloat64(0.170204)),
	},
	20: {
		0: float32(0.130009),
		1: float32(-libc.Float64FromFloat64(0.076955)),
		2: float32(-libc.Float64FromFloat64(0.229303)),
	},
	21: {
		0: float32(0.06174),
		1: float32(-libc.Float64FromFloat64(0.108259)),
		2: float32(-libc.Float64FromFloat64(0.203887)),
	},
	22: {
		0: float32(0.244473),
		1: float32(-libc.Float64FromFloat64(0.110094)),
		2: float32(-libc.Float64FromFloat64(0.051689)),
	},
	23: {
		0: float32(0.230452),
		1: float32(-libc.Float64FromFloat64(0.076147)),
		2: float32(-libc.Float64FromFloat64(0.02819)),
	},
	24: {
		0: float32(0.059837),
		1: float32(-libc.Float64FromFloat64(0.254595)),
		2: float32(-libc.Float64FromFloat64(0.562704)),
	},
	25: {
		0: float32(0.01163),
		1: float32(-libc.Float64FromFloat64(0.135223)),
		2: float32(-libc.Float64FromFloat64(0.432791)),
	},
	26: {
		0: float32(0.207077),
		1: float32(-libc.Float64FromFloat64(0.152248)),
		2: float32(-libc.Float64FromFloat64(0.148391)),
	},
	27: {
		0: float32(0.158078),
		1: float32(-libc.Float64FromFloat64(0.1288)),
		2: float32(-libc.Float64FromFloat64(0.12215)),
	},
	28: {
		0: float32(-libc.Float64FromFloat64(0.265982)),
		1: float32(-libc.Float64FromFloat64(0.144742)),
		2: float32(-libc.Float64FromFloat64(0.199894)),
	},
	29: {
		0: float32(-libc.Float64FromFloat64(0.356479)),
		1: float32(-libc.Float64FromFloat64(0.20474)),
		2: float32(-libc.Float64FromFloat64(0.156465)),
	},
	30: {
		0: float32(0.000324),
		1: float32(-libc.Float64FromFloat64(0.139549)),
		2: float32(-libc.Float64FromFloat64(0.066471)),
	},
	31: {
		0: float32(0.001888),
		1: float32(-libc.Float64FromFloat64(0.170557)),
		2: float32(-libc.Float64FromFloat64(0.025025)),
	},
	32: {
		0: float32(0.402913),
		1: float32(-libc.Float64FromFloat64(0.581478)),
		2: float32(-libc.Float64FromFloat64(0.274626)),
	},
	33: {
		0: float32(0.191289),
		1: float32(-libc.Float64FromFloat64(0.540335)),
		2: float32(-libc.Float64FromFloat64(0.19304)),
	},
	34: {
		0: float32(0.632914),
		1: float32(-libc.Float64FromFloat64(0.40141)),
		2: float32(-libc.Float64FromFloat64(0.006636)),
	},
	35: {
		0: float32(0.471086),
		1: float32(-libc.Float64FromFloat64(0.463144)),
		2: float32(0.061489),
	},
	36: {
		0: float32(0.044829),
		1: float32(-libc.Float64FromFloat64(0.438487)),
		2: float32(0.033433),
	},
	37: {
		0: float32(0.015513),
		1: float32(-libc.Float64FromFloat64(0.539475)),
		2: float32(-libc.Float64FromFloat64(0.006719)),
	},
	38: {
		0: float32(0.336218),
		1: float32(-libc.Float64FromFloat64(0.351311)),
		2: float32(0.214087),
	},
	39: {
		0: float32(0.239967),
		1: float32(-libc.Float64FromFloat64(0.380836)),
		2: float32(0.157681),
	},
	40: {
		0: float32(0.347609),
		1: float32(-libc.Float64FromFloat64(0.901619)),
		2: float32(-libc.Float64FromFloat64(0.688432)),
	},
	41: {
		0: float32(0.064067),
		1: float32(-libc.Float64FromFloat64(0.826753)),
		2: float32(-libc.Float64FromFloat64(0.492089)),
	},
	42: {
		0: float32(0.303089),
		1: float32(-libc.Float64FromFloat64(0.396757)),
		2: float32(-libc.Float64FromFloat64(0.108446)),
	},
	43: {
		0: float32(0.23559),
		1: float32(-libc.Float64FromFloat64(0.446122)),
		2: float32(0.006437),
	},
	44: {
		0: float32(-libc.Float64FromFloat64(0.236964)),
		1: float32(-libc.Float64FromFloat64(0.652532)),
		2: float32(-libc.Float64FromFloat64(0.13552)),
	},
	45: {
		0: float32(-libc.Float64FromFloat64(0.418285)),
		1: float32(-libc.Float64FromFloat64(0.793014)),
		2: float32(-libc.Float64FromFloat64(0.03473)),
	},
	46: {
		0: float32(-libc.Float64FromFloat64(0.038262)),
		1: float32(-libc.Float64FromFloat64(0.516984)),
		2: float32(0.273681),
	},
	47: {
		0: float32(-libc.Float64FromFloat64(0.037419)),
		1: float32(-libc.Float64FromFloat64(0.958198)),
		2: float32(0.214749),
	},
	48: {
		0: float32(0.061624),
		1: float32(-libc.Float64FromFloat64(0.238233)),
		2: float32(-libc.Float64FromFloat64(0.237184)),
	},
	49: {
		0: float32(-libc.Float64FromFloat64(0.013944)),
		1: float32(-libc.Float64FromFloat64(0.235704)),
		2: float32(-libc.Float64FromFloat64(0.204811)),
	},
	50: {
		0: float32(0.286428),
		1: float32(-libc.Float64FromFloat64(0.210542)),
		2: float32(-libc.Float64FromFloat64(0.029587)),
	},
	51: {
		0: float32(0.257656),
		1: float32(-libc.Float64FromFloat64(0.261837)),
		2: float32(-libc.Float64FromFloat64(0.056566)),
	},
	52: {
		0: float32(-libc.Float64FromFloat64(0.235852)),
		1: float32(-libc.Float64FromFloat64(0.31076)),
		2: float32(-libc.Float64FromFloat64(0.165147)),
	},
	53: {
		0: float32(-libc.Float64FromFloat64(0.334949)),
		1: float32(-libc.Float64FromFloat64(0.38587)),
		2: float32(-libc.Float64FromFloat64(0.197362)),
	},
	54: {
		0: float32(0.09487),
		1: float32(-libc.Float64FromFloat64(0.241144)),
		2: float32(0.059122),
	},
	55: {
		0: float32(0.060177),
		1: float32(-libc.Float64FromFloat64(0.225884)),
		2: float32(0.03114),
	},
	56: {
		0: float32(-libc.Float64FromFloat64(0.301184)),
		1: float32(-libc.Float64FromFloat64(0.306545)),
		2: float32(-libc.Float64FromFloat64(0.446189)),
	},
	57: {
		0: float32(-libc.Float64FromFloat64(0.293528)),
		1: float32(-libc.Float64FromFloat64(0.504146)),
		2: float32(-libc.Float64FromFloat64(0.429844)),
	},
	58: {
		0: float32(-libc.Float64FromFloat64(0.055084)),
		1: float32(-libc.Float64FromFloat64(0.379015)),
		2: float32(-libc.Float64FromFloat64(0.125887)),
	},
	59: {
		0: float32(-libc.Float64FromFloat64(0.115434)),
		1: float32(-libc.Float64FromFloat64(0.375008)),
		2: float32(-libc.Float64FromFloat64(0.059939)),
	},
	60: {
		0: float32(-libc.Float64FromFloat64(0.777425)),
		1: float32(-libc.Float64FromFloat64(0.592163)),
		2: float32(-libc.Float64FromFloat64(0.107585)),
	},
	61: {
		0: float32(-libc.Float64FromFloat64(0.9505)),
		1: float32(-libc.Float64FromFloat64(0.893847)),
		2: float32(-libc.Float64FromFloat64(0.181762)),
	},
	62: {
		0: float32(-libc.Float64FromFloat64(0.259402)),
		1: float32(-libc.Float64FromFloat64(0.396726)),
		2: float32(0.010357),
	},
	63: {
		0: float32(-libc.Float64FromFloat64(0.368905)),
		1: float32(-libc.Float64FromFloat64(0.449026)),
		2: float32(0.038299),
	},
	64: {
		0: float32(0.279719),
		1: float32(-libc.Float64FromFloat64(0.063196)),
		2: float32(-libc.Float64FromFloat64(0.184628)),
	},
	65: {
		0: float32(0.255265),
		1: float32(-libc.Float64FromFloat64(0.067248)),
		2: float32(-libc.Float64FromFloat64(0.121124)),
	},
	66: {
		0: float32(0.458433),
		1: float32(-libc.Float64FromFloat64(0.103777)),
		2: float32(0.010074),
	},
	67: {
		0: float32(0.437231),
		1: float32(-libc.Float64FromFloat64(0.092496)),
		2: float32(-libc.Float64FromFloat64(0.031028)),
	},
	68: {
		0: float32(0.082265),
		1: float32(-libc.Float64FromFloat64(0.02805)),
		2: float32(-libc.Float64FromFloat64(0.041262)),
	},
	69: {
		0: float32(0.04592),
		1: float32(-libc.Float64FromFloat64(0.051719)),
		2: float32(-libc.Float64FromFloat64(0.030155)),
	},
	70: {
		0: float32(0.271149),
		1: float32(-libc.Float64FromFloat64(0.043613)),
		2: float32(0.112085),
	},
	71: {
		0: float32(0.246881),
		1: float32(-libc.Float64FromFloat64(0.065274)),
		2: float32(0.105436),
	},
	72: {
		0: float32(0.05659),
		1: float32(-libc.Float64FromFloat64(0.117773)),
		2: float32(-libc.Float64FromFloat64(0.142283)),
	},
	73: {
		0: float32(0.058824),
		1: float32(-libc.Float64FromFloat64(0.104418)),
		2: float32(-libc.Float64FromFloat64(0.099608)),
	},
	74: {
		0: float32(0.213781),
		1: float32(-libc.Float64FromFloat64(0.111974)),
		2: float32(0.031269),
	},
	75: {
		0: float32(0.187554),
		1: float32(-libc.Float64FromFloat64(0.07034)),
		2: float32(0.011834),
	},
	76: {
		0: float32(-libc.Float64FromFloat64(0.185701)),
		1: float32(-libc.Float64FromFloat64(0.081106)),
		2: float32(-libc.Float64FromFloat64(0.073803)),
	},
	77: {
		0: float32(-libc.Float64FromFloat64(0.266112)),
		1: float32(-libc.Float64FromFloat64(0.074133)),
		2: float32(-libc.Float64FromFloat64(0.08537)),
	},
	78: {
		0: float32(-libc.Float64FromFloat64(0.029368)),
		1: float32(-libc.Float64FromFloat64(0.04649)),
		2: float32(0.124679),
	},
	79: {
		0: float32(-libc.Float64FromFloat64(0.017378)),
		1: float32(-libc.Float64FromFloat64(0.102882)),
		2: float32(0.140482),
	},
	80: {
		0: float32(0.1147),
		1: float32(0.092738),
		2: float32(-libc.Float64FromFloat64(0.244271)),
	},
	81: {
		0: float32(0.072922),
		1: float32(0.007863),
		2: float32(-libc.Float64FromFloat64(0.231476)),
	},
	82: {
		0: float32(0.270022),
		1: float32(0.031819),
		2: float32(-libc.Float64FromFloat64(0.094208)),
	},
	83: {
		0: float32(0.254403),
		1: float32(0.024805),
		2: float32(-libc.Float64FromFloat64(0.050389)),
	},
	84: {
		0: float32(-libc.Float64FromFloat64(0.182905)),
		1: float32(0.021629),
		2: float32(-libc.Float64FromFloat64(0.168481)),
	},
	85: {
		0: float32(-libc.Float64FromFloat64(0.225864)),
		1: float32(-libc.Float64FromFloat64(0.010109)),
		2: float32(-libc.Float64FromFloat64(0.130374)),
	},
	86: {
		0: float32(0.040089),
		1: float32(0.013969),
		2: float32(0.016028),
	},
	87: {
		0: float32(0.001442),
		1: float32(0.010551),
		2: float32(0.032942),
	},
	88: {
		0: float32(-libc.Float64FromFloat64(0.287472)),
		1: float32(-libc.Float64FromFloat64(0.03613)),
		2: float32(-libc.Float64FromFloat64(0.296798)),
	},
	89: {
		0: float32(-libc.Float64FromFloat64(0.332344)),
		1: float32(-libc.Float64FromFloat64(0.108862)),
		2: float32(-libc.Float64FromFloat64(0.342196)),
	},
	90: {
		0: float32(0.0127),
		1: float32(0.022917),
		2: float32(-libc.Float64FromFloat64(0.052501)),
	},
	91: {
		0: float32(-libc.Float64FromFloat64(0.040681)),
		1: float32(-libc.Float64FromFloat64(0.001805)),
		2: float32(-libc.Float64FromFloat64(0.050548)),
	},
	92: {
		0: float32(-libc.Float64FromFloat64(0.718522)),
		1: float32(-libc.Float64FromFloat64(0.061234)),
		2: float32(-libc.Float64FromFloat64(0.27882)),
	},
	93: {
		0: float32(-libc.Float64FromFloat64(0.879205)),
		1: float32(-libc.Float64FromFloat64(0.213588)),
		2: float32(-libc.Float64FromFloat64(0.303508)),
	},
	94: {
		0: float32(-libc.Float64FromFloat64(0.234102)),
		1: float32(-libc.Float64FromFloat64(0.065407)),
		2: float32(0.013686),
	},
	95: {
		0: float32(-libc.Float64FromFloat64(0.281223)),
		1: float32(-libc.Float64FromFloat64(0.076139)),
		2: float32(0.04683),
	},
	96: {
		0: float32(0.141967),
		1: float32(-libc.Float64FromFloat64(0.193679)),
		2: float32(-libc.Float64FromFloat64(0.055697)),
	},
	97: {
		0: float32(0.100318),
		1: float32(-libc.Float64FromFloat64(0.161222)),
		2: float32(-libc.Float64FromFloat64(0.063062)),
	},
	98: {
		0: float32(0.265859),
		1: float32(-libc.Float64FromFloat64(0.132747)),
		2: float32(0.078209),
	},
	99: {
		0: float32(0.244805),
		1: float32(-libc.Float64FromFloat64(0.139776)),
		2: float32(0.122123),
	},
	100: {
		0: float32(-libc.Float64FromFloat64(0.121802)),
		1: float32(-libc.Float64FromFloat64(0.179976)),
		2: float32(0.031732),
	},
	101: {
		0: float32(-libc.Float64FromFloat64(0.185318)),
		1: float32(-libc.Float64FromFloat64(0.214011)),
		2: float32(0.018117),
	},
	102: {
		0: float32(0.047014),
		1: float32(-libc.Float64FromFloat64(0.153961)),
		2: float32(0.218068),
	},
	103: {
		0: float32(0.047305),
		1: float32(-libc.Float64FromFloat64(0.187402)),
		2: float32(0.282114),
	},
	104: {
		0: float32(-libc.Float64FromFloat64(0.027533)),
		1: float32(-libc.Float64FromFloat64(0.415868)),
		2: float32(-libc.Float64FromFloat64(0.333841)),
	},
	105: {
		0: float32(-libc.Float64FromFloat64(0.125886)),
		1: float32(-libc.Float64FromFloat64(0.334492)),
		2: float32(-libc.Float64FromFloat64(0.290317)),
	},
	106: {
		0: float32(-libc.Float64FromFloat64(0.030602)),
		1: float32(-libc.Float64FromFloat64(0.190918)),
		2: float32(0.097454),
	},
	107: {
		0: float32(-libc.Float64FromFloat64(0.054936)),
		1: float32(-libc.Float64FromFloat64(0.209948)),
		2: float32(0.158977),
	},
	108: {
		0: float32(-libc.Float64FromFloat64(0.507223)),
		1: float32(-libc.Float64FromFloat64(0.295876)),
		2: float32(-libc.Float64FromFloat64(0.217183)),
	},
	109: {
		0: float32(-libc.Float64FromFloat64(0.581733)),
		1: float32(-libc.Float64FromFloat64(0.403194)),
		2: float32(-libc.Float64FromFloat64(0.208936)),
	},
	110: {
		0: float32(-libc.Float64FromFloat64(0.299719)),
		1: float32(-libc.Float64FromFloat64(0.289679)),
		2: float32(0.297101),
	},
	111: {
		0: float32(-libc.Float64FromFloat64(0.363169)),
		1: float32(-libc.Float64FromFloat64(0.362718)),
		2: float32(0.436529),
	},
	112: {
		0: float32(-libc.Float64FromFloat64(0.124627)),
		1: float32(-libc.Float64FromFloat64(0.0421)),
		2: float32(-libc.Float64FromFloat64(0.157011)),
	},
	113: {
		0: float32(-libc.Float64FromFloat64(0.161571)),
		1: float32(-libc.Float64FromFloat64(0.092846)),
		2: float32(-libc.Float64FromFloat64(0.183636)),
	},
	114: {
		0: float32(0.08452),
		1: float32(-libc.Float64FromFloat64(0.100217)),
		2: float32(-libc.Float64FromFloat64(0.000901)),
	},
	115: {
		0: float32(0.055655),
		1: float32(-libc.Float64FromFloat64(0.136381)),
		2: float32(0.032764),
	},
	116: {
		0: float32(-libc.Float64FromFloat64(0.545087)),
		1: float32(-libc.Float64FromFloat64(0.197713)),
		2: float32(-libc.Float64FromFloat64(0.026888)),
	},
	117: {
		0: float32(-libc.Float64FromFloat64(0.662772)),
		1: float32(-libc.Float64FromFloat64(0.179815)),
		2: float32(0.026419),
	},
	118: {
		0: float32(-libc.Float64FromFloat64(0.165583)),
		1: float32(-libc.Float64FromFloat64(0.148913)),
		2: float32(0.090382),
	},
	119: {
		0: float32(-libc.Float64FromFloat64(0.240772)),
		1: float32(-libc.Float64FromFloat64(0.18283)),
		2: float32(0.105474),
	},
	120: {
		0: float32(-libc.Float64FromFloat64(0.576315)),
		1: float32(-libc.Float64FromFloat64(0.359473)),
		2: float32(-libc.Float64FromFloat64(0.456844)),
	},
	121: {
		0: float32(-libc.Float64FromFloat64(0.71343)),
		1: float32(-libc.Float64FromFloat64(0.554156)),
		2: float32(-libc.Float64FromFloat64(0.476739)),
	},
	122: {
		0: float32(-libc.Float64FromFloat64(0.275628)),
		1: float32(-libc.Float64FromFloat64(0.22364)),
		2: float32(-libc.Float64FromFloat64(0.051584)),
	},
	123: {
		0: float32(-libc.Float64FromFloat64(0.359501)),
		1: float32(-libc.Float64FromFloat64(0.230758)),
		2: float32(-libc.Float64FromFloat64(0.027006)),
	},
	124: {
		0: float32(-libc.Float64FromFloat64(1.282559)),
		1: float32(-libc.Float64FromFloat64(0.284807)),
		2: float32(-libc.Float64FromFloat64(0.233743)),
	},
	125: {
		0: float32(-libc.Float64FromFloat64(1.060476)),
		1: float32(-libc.Float64FromFloat64(0.399911)),
		2: float32(-libc.Float64FromFloat64(0.562698)),
	},
	126: {
		0: float32(-libc.Float64FromFloat64(0.871952)),
		1: float32(-libc.Float64FromFloat64(0.272197)),
		2: float32(0.016126),
	},
	127: {
		0: float32(-libc.Float64FromFloat64(0.747922)),
		1: float32(-libc.Float64FromFloat64(0.329404)),
		2: float32(0.276696),
	},
	128: {
		0: float32(0.643086),
		1: float32(0.046175),
		2: float32(-libc.Float64FromFloat64(0.660078)),
	},
	129: {
		0: float32(0.738204),
		1: float32(-libc.Float64FromFloat64(0.127844)),
		2: float32(-libc.Float64FromFloat64(0.433708)),
	},
	130: {
		0: float32(1.158072),
		1: float32(0.025571),
		2: float32(-libc.Float64FromFloat64(0.177856)),
	},
	131: {
		0: float32(0.97484),
		1: float32(-libc.Float64FromFloat64(0.009417)),
		2: float32(-libc.Float64FromFloat64(0.112337)),
	},
	132: {
		0: float32(0.418014),
		1: float32(0.032741),
		2: float32(-libc.Float64FromFloat64(0.124545)),
	},
	133: {
		0: float32(0.381422),
		1: float32(-libc.Float64FromFloat64(0.001557)),
		2: float32(-libc.Float64FromFloat64(0.085504)),
	},
	134: {
		0: float32(0.76828),
		1: float32(0.056085),
		2: float32(0.095375),
	},
	135: {
		0: float32(0.680004),
		1: float32(0.052035),
		2: float32(0.152318),
	},
	136: {
		0: float32(0.473182),
		1: float32(0.01256),
		2: float32(-libc.Float64FromFloat64(0.264221)),
	},
	137: {
		0: float32(0.345153),
		1: float32(0.036627),
		2: float32(-libc.Float64FromFloat64(0.248756)),
	},
	138: {
		0: float32(0.746238),
		1: float32(-libc.Float64FromFloat64(0.02588)),
		2: float32(-libc.Float64FromFloat64(0.10605)),
	},
	139: {
		0: float32(0.644319),
		1: float32(-libc.Float64FromFloat64(0.058256)),
		2: float32(-libc.Float64FromFloat64(0.095133)),
	},
	140: {
		0: float32(0.185924),
		1: float32(-libc.Float64FromFloat64(0.02223)),
		2: float32(-libc.Float64FromFloat64(0.07054)),
	},
	141: {
		0: float32(0.146068),
		1: float32(-libc.Float64FromFloat64(0.00955)),
		2: float32(-libc.Float64FromFloat64(0.057871)),
	},
	142: {
		0: float32(0.338488),
		1: float32(0.013022),
		2: float32(0.069961),
	},
	143: {
		0: float32(0.298969),
		1: float32(0.047403),
		2: float32(0.052598),
	},
	144: {
		0: float32(0.346002),
		1: float32(0.256253),
		2: float32(-libc.Float64FromFloat64(0.380261)),
	},
	145: {
		0: float32(0.313092),
		1: float32(0.163821),
		2: float32(-libc.Float64FromFloat64(0.314004)),
	},
	146: {
		0: float32(0.719154),
		1: float32(0.103108),
		2: float32(-libc.Float64FromFloat64(0.252648)),
	},
	147: {
		0: float32(0.621429),
		1: float32(0.172423),
		2: float32(-libc.Float64FromFloat64(0.26518)),
	},
	148: {
		0: float32(0.240461),
		1: float32(0.104684),
		2: float32(-libc.Float64FromFloat64(0.202582)),
	},
	149: {
		0: float32(0.206946),
		1: float32(0.139642),
		2: float32(-libc.Float64FromFloat64(0.138016)),
	},
	150: {
		0: float32(0.359915),
		1: float32(0.101273),
		2: float32(-libc.Float64FromFloat64(0.052997)),
	},
	151: {
		0: float32(0.318117),
		1: float32(0.125888),
		2: float32(-libc.Float64FromFloat64(0.003486)),
	},
	152: {
		0: float32(0.150452),
		1: float32(0.050219),
		2: float32(-libc.Float64FromFloat64(0.409155)),
	},
	153: {
		0: float32(0.188753),
		1: float32(0.091894),
		2: float32(-libc.Float64FromFloat64(0.325733)),
	},
	154: {
		0: float32(0.334922),
		1: float32(0.029098),
		2: float32(-libc.Float64FromFloat64(0.098587)),
	},
	155: {
		0: float32(0.324508),
		1: float32(0.015809),
		2: float32(-libc.Float64FromFloat64(0.135408)),
	},
	156: {
		0: float32(-libc.Float64FromFloat64(0.042506)),
		1: float32(0.038667),
		2: float32(-libc.Float64FromFloat64(0.208535)),
	},
	157: {
		0: float32(-libc.Float64FromFloat64(0.083003)),
		1: float32(0.094758),
		2: float32(-libc.Float64FromFloat64(0.174054)),
	},
	158: {
		0: float32(0.094773),
		1: float32(0.102653),
		2: float32(-libc.Float64FromFloat64(0.025701)),
	},
	159: {
		0: float32(0.063284),
		1: float32(0.118703),
		2: float32(-libc.Float64FromFloat64(7.1e-05)),
	},
	160: {
		0: float32(0.355965),
		1: float32(-libc.Float64FromFloat64(0.139239)),
		2: float32(-libc.Float64FromFloat64(0.191705)),
	},
	161: {
		0: float32(0.392742),
		1: float32(-libc.Float64FromFloat64(0.105496)),
		2: float32(-libc.Float64FromFloat64(0.132103)),
	},
	162: {
		0: float32(0.663678),
		1: float32(-libc.Float64FromFloat64(0.204627)),
		2: float32(-libc.Float64FromFloat64(0.031242)),
	},
	163: {
		0: float32(0.609381),
		1: float32(-libc.Float64FromFloat64(0.146914)),
		2: float32(0.07961),
	},
	164: {
		0: float32(0.151855),
		1: float32(-libc.Float64FromFloat64(0.132843)),
		2: float32(-libc.Float64FromFloat64(0.007125)),
	},
	165: {
		0: float32(0.146404),
		1: float32(-libc.Float64FromFloat64(0.161917)),
		2: float32(0.024842),
	},
	166: {
		0: float32(0.400524),
		1: float32(-libc.Float64FromFloat64(0.135221)),
		2: float32(0.232289),
	},
	167: {
		0: float32(0.324931),
		1: float32(-libc.Float64FromFloat64(0.116605)),
		2: float32(0.253458),
	},
	168: {
		0: float32(0.169066),
		1: float32(-libc.Float64FromFloat64(0.215132)),
		2: float32(-libc.Float64FromFloat64(0.185604)),
	},
	169: {
		0: float32(0.128681),
		1: float32(-libc.Float64FromFloat64(0.189394)),
		2: float32(-libc.Float64FromFloat64(0.160279)),
	},
	170: {
		0: float32(0.356194),
		1: float32(-libc.Float64FromFloat64(0.116992)),
		2: float32(-libc.Float64FromFloat64(0.038381)),
	},
	171: {
		0: float32(0.342866),
		1: float32(-libc.Float64FromFloat64(0.144687)),
		2: float32(0.020265),
	},
	172: {
		0: float32(-libc.Float64FromFloat64(0.065545)),
		1: float32(-libc.Float64FromFloat64(0.202593)),
		2: float32(-libc.Float64FromFloat64(0.043688)),
	},
	173: {
		0: float32(-libc.Float64FromFloat64(0.124296)),
		1: float32(-libc.Float64FromFloat64(0.260225)),
		2: float32(-libc.Float64FromFloat64(0.03537)),
	},
	174: {
		0: float32(0.083224),
		1: float32(-libc.Float64FromFloat64(0.235149)),
		2: float32(0.153301),
	},
	175: {
		0: float32(0.046256),
		1: float32(-libc.Float64FromFloat64(0.309608)),
		2: float32(0.190944),
	},
	176: {
		0: float32(0.187385),
		1: float32(-libc.Float64FromFloat64(0.008168)),
		2: float32(-libc.Float64FromFloat64(0.198575)),
	},
	177: {
		0: float32(0.190401),
		1: float32(-libc.Float64FromFloat64(0.018699)),
		2: float32(-libc.Float64FromFloat64(0.136858)),
	},
	178: {
		0: float32(0.398009),
		1: float32(-libc.Float64FromFloat64(0.0257)),
		2: float32(-libc.Float64FromFloat64(0.007458)),
	},
	179: {
		0: float32(0.346948),
		1: float32(-libc.Float64FromFloat64(0.022258)),
		2: float32(-libc.Float64FromFloat64(0.020905)),
	},
	180: {
		0: float32(-libc.Float64FromFloat64(0.047064)),
		1: float32(-libc.Float64FromFloat64(0.085629)),
		2: float32(-libc.Float64FromFloat64(0.080677)),
	},
	181: {
		0: float32(-libc.Float64FromFloat64(0.067523)),
		1: float32(-libc.Float64FromFloat64(0.128972)),
		2: float32(-libc.Float64FromFloat64(0.119538)),
	},
	182: {
		0: float32(0.186086),
		1: float32(-libc.Float64FromFloat64(0.016828)),
		2: float32(0.070014),
	},
	183: {
		0: float32(0.187364),
		1: float32(0.017133),
		2: float32(0.075949),
	},
	184: {
		0: float32(-libc.Float64FromFloat64(0.112669)),
		1: float32(-libc.Float64FromFloat64(0.037433)),
		2: float32(-libc.Float64FromFloat64(0.298944)),
	},
	185: {
		0: float32(-libc.Float64FromFloat64(0.068276)),
		1: float32(-libc.Float64FromFloat64(0.114504)),
		2: float32(-libc.Float64FromFloat64(0.265795)),
	},
	186: {
		0: float32(0.14751),
		1: float32(-libc.Float64FromFloat64(0.040616)),
		2: float32(-libc.Float64FromFloat64(0.013687)),
	},
	187: {
		0: float32(0.133084),
		1: float32(-libc.Float64FromFloat64(0.062849)),
		2: float32(-libc.Float64FromFloat64(0.032637)),
	},
	188: {
		0: float32(-libc.Float64FromFloat64(0.416571)),
		1: float32(-libc.Float64FromFloat64(0.041544)),
		2: float32(-libc.Float64FromFloat64(0.125088)),
	},
	189: {
		0: float32(-libc.Float64FromFloat64(0.505337)),
		1: float32(-libc.Float64FromFloat64(0.044193)),
		2: float32(-libc.Float64FromFloat64(0.157651)),
	},
	190: {
		0: float32(-libc.Float64FromFloat64(0.154132)),
		1: float32(-libc.Float64FromFloat64(0.075106)),
		2: float32(0.050466),
	},
	191: {
		0: float32(-libc.Float64FromFloat64(0.148036)),
		1: float32(-libc.Float64FromFloat64(0.059719)),
		2: float32(0.121516),
	},
	192: {
		0: float32(0.490555),
		1: float32(0.157659),
		2: float32(-libc.Float64FromFloat64(0.222208)),
	},
	193: {
		0: float32(0.4367),
		1: float32(0.1205),
		2: float32(-libc.Float64FromFloat64(0.205869)),
	},
	194: {
		0: float32(0.754525),
		1: float32(0.269323),
		2: float32(0.04581),
	},
	195: {
		0: float32(0.645077),
		1: float32(0.271923),
		2: float32(0.013942),
	},
	196: {
		0: float32(0.237023),
		1: float32(0.115337),
		2: float32(-libc.Float64FromFloat64(0.026429)),
	},
	197: {
		0: float32(0.204895),
		1: float32(0.12102),
		2: float32(-libc.Float64FromFloat64(0.008541)),
	},
	198: {
		0: float32(0.383999),
		1: float32(0.153963),
		2: float32(0.171763),
	},
	199: {
		0: float32(0.385026),
		1: float32(0.222074),
		2: float32(0.239731),
	},
	200: {
		0: float32(0.198232),
		1: float32(0.072972),
		2: float32(-libc.Float64FromFloat64(0.108179)),
	},
	201: {
		0: float32(0.147882),
		1: float32(0.074743),
		2: float32(-libc.Float64FromFloat64(0.123341)),
	},
	202: {
		0: float32(0.390929),
		1: float32(0.075205),
		2: float32(0.081828),
	},
	203: {
		0: float32(0.341623),
		1: float32(0.089405),
		2: float32(0.069389),
	},
	204: {
		0: float32(-libc.Float64FromFloat64(0.003381)),
		1: float32(0.159694),
		2: float32(-libc.Float64FromFloat64(0.016026)),
	},
	205: {
		0: float32(-libc.Float64FromFloat64(0.043653)),
		1: float32(0.20686),
		2: float32(-libc.Float64FromFloat64(0.040729)),
	},
	206: {
		0: float32(0.135515),
		1: float32(0.107824),
		2: float32(0.17931),
	},
	207: {
		0: float32(0.081086),
		1: float32(0.119673),
		2: float32(0.174282),
	},
	208: {
		0: float32(0.192637),
		1: float32(0.400335),
		2: float32(-libc.Float64FromFloat64(0.341906)),
	},
	209: {
		0: float32(0.171196),
		1: float32(0.284921),
		2: float32(-libc.Float64FromFloat64(0.221516)),
	},
	210: {
		0: float32(0.377807),
		1: float32(0.359087),
		2: float32(-libc.Float64FromFloat64(0.151523)),
	},
	211: {
		0: float32(0.411052),
		1: float32(0.297925),
		2: float32(-libc.Float64FromFloat64(0.099774)),
	},
	212: {
		0: float32(-libc.Float64FromFloat64(0.01006)),
		1: float32(0.261887),
		2: float32(-libc.Float64FromFloat64(0.149567)),
	},
	213: {
		0: float32(-libc.Float64FromFloat64(0.107877)),
		1: float32(0.287756),
		2: float32(-libc.Float64FromFloat64(0.116982)),
	},
	214: {
		0: float32(0.158003),
		1: float32(0.209727),
		2: float32(0.077988),
	},
	215: {
		0: float32(0.10971),
		1: float32(0.232272),
		2: float32(0.088135),
	},
	216: {
		0: float32(0.000698),
		1: float32(0.209353),
		2: float32(-libc.Float64FromFloat64(0.395208)),
	},
	217: {
		0: float32(-libc.Float64FromFloat64(0.094015)),
		1: float32(0.230322),
		2: float32(-libc.Float64FromFloat64(0.279928)),
	},
	218: {
		0: float32(0.137355),
		1: float32(0.230881),
		2: float32(-libc.Float64FromFloat64(0.124115)),
	},
	219: {
		0: float32(0.103058),
		1: float32(0.166855),
		2: float32(-libc.Float64FromFloat64(0.100386)),
	},
	220: {
		0: float32(-libc.Float64FromFloat64(0.305058)),
		1: float32(0.305422),
		2: float32(-libc.Float64FromFloat64(0.176026)),
	},
	221: {
		0: float32(-libc.Float64FromFloat64(0.422049)),
		1: float32(0.337137),
		2: float32(-libc.Float64FromFloat64(0.293297)),
	},
	222: {
		0: float32(-libc.Float64FromFloat64(0.121744)),
		1: float32(0.185124),
		2: float32(0.048115),
	},
	223: {
		0: float32(-libc.Float64FromFloat64(0.171052)),
		1: float32(0.200312),
		2: float32(0.052812),
	},
	224: {
		0: float32(0.224091),
		1: float32(-libc.Float64FromFloat64(0.010673)),
		2: float32(-libc.Float64FromFloat64(0.019727)),
	},
	225: {
		0: float32(0.200266),
		1: float32(-libc.Float64FromFloat64(0.020167)),
		2: float32(0.001798),
	},
	226: {
		0: float32(0.382742),
		1: float32(0.032362),
		2: float32(0.161665),
	},
	227: {
		0: float32(0.345631),
		1: float32(-libc.Float64FromFloat64(0.019705)),
		2: float32(0.164451),
	},
	228: {
		0: float32(0.029431),
		1: float32(0.04501),
		2: float32(0.071518),
	},
	229: {
		0: float32(0.03194),
		1: float32(0.010876),
		2: float32(0.087037),
	},
	230: {
		0: float32(0.181935),
		1: float32(0.039112),
		2: float32(0.202316),
	},
	231: {
		0: float32(0.18181),
		1: float32(0.033189),
		2: float32(0.253435),
	},
	232: {
		0: float32(-libc.Float64FromFloat64(0.008677)),
		1: float32(-libc.Float64FromFloat64(0.066679)),
		2: float32(-libc.Float64FromFloat64(0.144737)),
	},
	233: {
		0: float32(-libc.Float64FromFloat64(0.021768)),
		1: float32(-libc.Float64FromFloat64(0.021288)),
		2: float32(-libc.Float64FromFloat64(0.125903)),
	},
	234: {
		0: float32(0.136766),
		1: float32(0.0001),
		2: float32(0.059449),
	},
	235: {
		0: float32(0.135405),
		1: float32(-libc.Float64FromFloat64(0.020446)),
		2: float32(0.103793),
	},
	236: {
		0: float32(-libc.Float64FromFloat64(0.289115)),
		1: float32(0.039747),
		2: float32(-libc.Float64FromFloat64(0.012256)),
	},
	237: {
		0: float32(-libc.Float64FromFloat64(0.338683)),
		1: float32(0.025909),
		2: float32(-libc.Float64FromFloat64(0.034058)),
	},
	238: {
		0: float32(-libc.Float64FromFloat64(0.016515)),
		1: float32(0.048584),
		2: float32(0.197981),
	},
	239: {
		0: float32(-libc.Float64FromFloat64(0.04679)),
		1: float32(0.011816),
		2: float32(0.199964),
	},
	240: {
		0: float32(0.094214),
		1: float32(0.127422),
		2: float32(-libc.Float64FromFloat64(0.169936)),
	},
	241: {
		0: float32(0.048279),
		1: float32(0.096189),
		2: float32(-libc.Float64FromFloat64(0.148153)),
	},
	242: {
		0: float32(0.217391),
		1: float32(0.081732),
		2: float32(0.013677),
	},
	243: {
		0: float32(0.179656),
		1: float32(0.084671),
		2: float32(0.031434),
	},
	244: {
		0: float32(-libc.Float64FromFloat64(0.227367)),
		1: float32(0.118176),
		2: float32(-libc.Float64FromFloat64(0.039803)),
	},
	245: {
		0: float32(-libc.Float64FromFloat64(0.327096)),
		1: float32(0.159747),
		2: float32(-libc.Float64FromFloat64(0.018931)),
	},
	246: {
		0: float32(0.000834),
		1: float32(0.113118),
		2: float32(0.125325),
	},
	247: {
		0: float32(-libc.Float64FromFloat64(0.014617)),
		1: float32(0.128924),
		2: float32(0.163776),
	},
	248: {
		0: float32(-libc.Float64FromFloat64(0.25457)),
		1: float32(0.154329),
		2: float32(-libc.Float64FromFloat64(0.232018)),
	},
	249: {
		0: float32(-libc.Float64FromFloat64(0.353068)),
		1: float32(0.124341),
		2: float32(-libc.Float64FromFloat64(0.174409)),
	},
	250: {
		0: float32(-libc.Float64FromFloat64(0.061004)),
		1: float32(0.107744),
		2: float32(0.037257),
	},
	251: {
		0: float32(-libc.Float64FromFloat64(0.100991)),
		1: float32(0.080302),
		2: float32(0.062701),
	},
	252: {
		0: float32(-libc.Float64FromFloat64(0.927022)),
		1: float32(0.28566),
		2: float32(-libc.Float64FromFloat64(0.240549)),
	},
	253: {
		0: float32(-libc.Float64FromFloat64(1.153224)),
		1: float32(0.277232),
		2: float32(-libc.Float64FromFloat64(0.322538)),
	},
	254: {
		0: float32(-libc.Float64FromFloat64(0.569012)),
		1: float32(0.108135),
		2: float32(0.172634),
	},
	255: {
		0: float32(-libc.Float64FromFloat64(0.555273)),
		1: float32(0.131461),
		2: float32(0.32593),
	},
	256: {
		0: float32(0.518847),
		1: float32(0.065683),
		2: float32(-libc.Float64FromFloat64(0.132877)),
	},
	257: {
		0: float32(0.501324),
		1: float32(-libc.Float64FromFloat64(0.006585)),
		2: float32(-libc.Float64FromFloat64(0.094884)),
	},
	258: {
		0: float32(1.06619),
		1: float32(-libc.Float64FromFloat64(0.15038)),
		2: float32(0.201791),
	},
	259: {
		0: float32(0.858377),
		1: float32(-libc.Float64FromFloat64(0.166415)),
		2: float32(0.081686),
	},
	260: {
		0: float32(0.320584),
		1: float32(-libc.Float64FromFloat64(0.031499)),
		2: float32(0.039534),
	},
	261: {
		0: float32(0.311442),
		1: float32(-libc.Float64FromFloat64(0.07512)),
		2: float32(0.026013),
	},
	262: {
		0: float32(0.625829),
		1: float32(-libc.Float64FromFloat64(0.019856)),
		2: float32(0.346041),
	},
	263: {
		0: float32(0.525271),
		1: float32(-libc.Float64FromFloat64(0.003948)),
		2: float32(0.284868),
	},
	264: {
		0: float32(0.312594),
		1: float32(-libc.Float64FromFloat64(0.075673)),
		2: float32(-libc.Float64FromFloat64(0.066642)),
	},
	265: {
		0: float32(0.295732),
		1: float32(-libc.Float64FromFloat64(0.057895)),
		2: float32(-libc.Float64FromFloat64(0.042207)),
	},
	266: {
		0: float32(0.550446),
		1: float32(-libc.Float64FromFloat64(0.02911)),
		2: float32(0.04685),
	},
	267: {
		0: float32(0.465467),
		1: float32(-libc.Float64FromFloat64(0.068987)),
		2: float32(0.096167),
	},
	268: {
		0: float32(0.122669),
		1: float32(-libc.Float64FromFloat64(0.051786)),
		2: float32(0.044283),
	},
	269: {
		0: float32(0.079669),
		1: float32(-libc.Float64FromFloat64(0.044145)),
		2: float32(0.045805),
	},
	270: {
		0: float32(0.238778),
		1: float32(-libc.Float64FromFloat64(0.031835)),
		2: float32(0.171694),
	},
	271: {
		0: float32(0.200734),
		1: float32(-libc.Float64FromFloat64(0.072619)),
		2: float32(0.178726),
	},
	272: {
		0: float32(0.342512),
		1: float32(0.13127),
		2: float32(-libc.Float64FromFloat64(0.163021)),
	},
	273: {
		0: float32(0.294028),
		1: float32(0.111759),
		2: float32(-libc.Float64FromFloat64(0.125793)),
	},
	274: {
		0: float32(0.589523),
		1: float32(0.121808),
		2: float32(-libc.Float64FromFloat64(0.049372)),
	},
	275: {
		0: float32(0.550506),
		1: float32(0.132318),
		2: float32(0.017485),
	},
	276: {
		0: float32(0.16428),
		1: float32(0.04756),
		2: float32(-libc.Float64FromFloat64(0.058383)),
	},
	277: {
		0: float32(0.12011),
		1: float32(0.049242),
		2: float32(-libc.Float64FromFloat64(0.052403)),
	},
	278: {
		0: float32(0.269181),
		1: float32(0.035),
		2: float32(0.103494),
	},
	279: {
		0: float32(0.297466),
		1: float32(0.038517),
		2: float32(0.139289),
	},
	280: {
		0: float32(0.094549),
		1: float32(-libc.Float64FromFloat64(0.03088)),
		2: float32(-libc.Float64FromFloat64(0.153376)),
	},
	281: {
		0: float32(0.080363),
		1: float32(0.024359),
		2: float32(-libc.Float64FromFloat64(0.127578)),
	},
	282: {
		0: float32(0.281351),
		1: float32(0.055178),
		2: float32(0.000155),
	},
	283: {
		0: float32(0.2349),
		1: float32(0.039477),
		2: float32(0.013957),
	},
	284: {
		0: float32(-libc.Float64FromFloat64(0.118161)),
		1: float32(0.011976),
		2: float32(-libc.Float64FromFloat64(0.03427)),
	},
	285: {
		0: float32(-libc.Float64FromFloat64(0.157654)),
		1: float32(0.027765),
		2: float32(-libc.Float64FromFloat64(0.00501)),
	},
	286: {
		0: float32(0.102631),
		1: float32(0.027283),
		2: float32(0.099723),
	},
	287: {
		0: float32(0.077285),
		1: float32(0.052532),
		2: float32(0.115583),
	},
	288: {
		0: float32(0.329398),
		1: float32(-libc.Float64FromFloat64(0.278552)),
		2: float32(0.016316),
	},
	289: {
		0: float32(0.305993),
		1: float32(-libc.Float64FromFloat64(0.267896)),
		2: float32(0.094952),
	},
	290: {
		0: float32(0.77527),
		1: float32(-libc.Float64FromFloat64(0.394995)),
		2: float32(0.290748),
	},
	291: {
		0: float32(0.58318),
		1: float32(-libc.Float64FromFloat64(0.252159)),
		2: float32(0.285391),
	},
	292: {
		0: float32(0.192226),
		1: float32(-libc.Float64FromFloat64(0.182242)),
		2: float32(0.126859),
	},
	293: {
		0: float32(0.185908),
		1: float32(-libc.Float64FromFloat64(0.245779)),
		2: float32(0.15994),
	},
	294: {
		0: float32(0.346293),
		1: float32(-libc.Float64FromFloat64(0.250404)),
		2: float32(0.355682),
	},
	295: {
		0: float32(0.35416),
		1: float32(-libc.Float64FromFloat64(0.364521)),
		2: float32(0.472337),
	},
	296: {
		0: float32(0.134942),
		1: float32(-libc.Float64FromFloat64(0.313666)),
		2: float32(-libc.Float64FromFloat64(0.115181)),
	},
	297: {
		0: float32(0.126077),
		1: float32(-libc.Float64FromFloat64(0.286568)),
		2: float32(-libc.Float64FromFloat64(0.039927)),
	},
	298: {
		0: float32(0.405618),
		1: float32(-libc.Float64FromFloat64(0.211792)),
		2: float32(0.199095),
	},
	299: {
		0: float32(0.312099),
		1: float32(-libc.Float64FromFloat64(0.213642)),
		2: float32(0.190972),
	},
	300: {
		0: float32(-libc.Float64FromFloat64(0.071392)),
		1: float32(-libc.Float64FromFloat64(0.297366)),
		2: float32(0.081426),
	},
	301: {
		0: float32(-libc.Float64FromFloat64(0.165839)),
		1: float32(-libc.Float64FromFloat64(0.301986)),
		2: float32(0.16064),
	},
	302: {
		0: float32(0.147808),
		1: float32(-libc.Float64FromFloat64(0.290712)),
		2: float32(0.298198),
	},
	303: {
		0: float32(0.063302),
		1: float32(-libc.Float64FromFloat64(0.310149)),
		2: float32(0.396302),
	},
	304: {
		0: float32(0.141444),
		1: float32(-libc.Float64FromFloat64(0.081377)),
		2: float32(-libc.Float64FromFloat64(0.076621)),
	},
	305: {
		0: float32(0.115936),
		1: float32(-libc.Float64FromFloat64(0.10444)),
		2: float32(-libc.Float64FromFloat64(0.039885)),
	},
	306: {
		0: float32(0.367023),
		1: float32(-libc.Float64FromFloat64(0.087281)),
		2: float32(0.09639),
	},
	307: {
		0: float32(0.330038),
		1: float32(-libc.Float64FromFloat64(0.117958)),
		2: float32(0.12705),
	},
	308: {
		0: float32(0.002897),
		1: float32(-libc.Float64FromFloat64(0.062454)),
		2: float32(0.025151),
	},
	309: {
		0: float32(-libc.Float64FromFloat64(0.052404)),
		1: float32(-libc.Float64FromFloat64(0.0822)),
		2: float32(0.041975),
	},
	310: {
		0: float32(0.181553),
		1: float32(-libc.Float64FromFloat64(0.137004)),
		2: float32(0.230489),
	},
	311: {
		0: float32(0.140768),
		1: float32(-libc.Float64FromFloat64(0.094604)),
		2: float32(0.265928),
	},
	312: {
		0: float32(-libc.Float64FromFloat64(0.101763)),
		1: float32(-libc.Float64FromFloat64(0.209566)),
		2: float32(-libc.Float64FromFloat64(0.135964)),
	},
	313: {
		0: float32(-libc.Float64FromFloat64(0.159056)),
		1: float32(-libc.Float64FromFloat64(0.191005)),
		2: float32(-libc.Float64FromFloat64(0.095509)),
	},
	314: {
		0: float32(0.045016),
		1: float32(-libc.Float64FromFloat64(0.081562)),
		2: float32(0.075942),
	},
	315: {
		0: float32(0.016808),
		1: float32(-libc.Float64FromFloat64(0.112482)),
		2: float32(0.068593),
	},
	316: {
		0: float32(-libc.Float64FromFloat64(0.408578)),
		1: float32(-libc.Float64FromFloat64(0.132377)),
		2: float32(0.079163),
	},
	317: {
		0: float32(-libc.Float64FromFloat64(0.431534)),
		1: float32(-libc.Float64FromFloat64(0.214646)),
		2: float32(0.157714),
	},
	318: {
		0: float32(-libc.Float64FromFloat64(0.096931)),
		1: float32(-libc.Float64FromFloat64(0.101938)),
		2: float32(0.200304),
	},
	319: {
		0: float32(-libc.Float64FromFloat64(0.167867)),
		1: float32(-libc.Float64FromFloat64(0.114851)),
		2: float32(0.262964),
	},
	320: {
		0: float32(0.393882),
		1: float32(0.086002),
		2: float32(0.008961),
	},
	321: {
		0: float32(0.338747),
		1: float32(0.048405),
		2: float32(-libc.Float64FromFloat64(0.004187)),
	},
	322: {
		0: float32(0.877844),
		1: float32(0.374373),
		2: float32(0.171008),
	},
	323: {
		0: float32(0.74079),
		1: float32(0.324525),
		2: float32(0.242248),
	},
	324: {
		0: float32(0.200218),
		1: float32(0.07015),
		2: float32(0.085891),
	},
	325: {
		0: float32(0.17176),
		1: float32(0.090531),
		2: float32(0.102579),
	},
	326: {
		0: float32(0.314263),
		1: float32(0.126417),
		2: float32(0.322833),
	},
	327: {
		0: float32(0.313523),
		1: float32(0.065445),
		2: float32(0.403855),
	},
	328: {
		0: float32(0.164261),
		1: float32(0.057745),
		2: float32(-libc.Float64FromFloat64(0.00549)),
	},
	329: {
		0: float32(0.122141),
		1: float32(0.024122),
		2: float32(0.00919),
	},
	330: {
		0: float32(0.308248),
		1: float32(0.078401),
		2: float32(0.180577),
	},
	331: {
		0: float32(0.251222),
		1: float32(0.073868),
		2: float32(0.160457),
	},
	332: {
		0: float32(-libc.Float64FromFloat64(0.047526)),
		1: float32(0.023725),
		2: float32(0.086336),
	},
	333: {
		0: float32(-libc.Float64FromFloat64(0.091643)),
		1: float32(0.005539),
		2: float32(0.093179),
	},
	334: {
		0: float32(0.079339),
		1: float32(0.044135),
		2: float32(0.206697),
	},
	335: {
		0: float32(0.104213),
		1: float32(0.011277),
		2: float32(0.24006),
	},
	336: {
		0: float32(0.226607),
		1: float32(0.186234),
		2: float32(-libc.Float64FromFloat64(0.056881)),
	},
	337: {
		0: float32(0.173281),
		1: float32(0.158131),
		2: float32(-libc.Float64FromFloat64(0.059413)),
	},
	338: {
		0: float32(0.3394),
		1: float32(0.214501),
		2: float32(0.052905),
	},
	339: {
		0: float32(0.309166),
		1: float32(0.188181),
		2: float32(0.058028),
	},
	340: {
		0: float32(0.014442),
		1: float32(0.194715),
		2: float32(0.048945),
	},
	341: {
		0: float32(-libc.Float64FromFloat64(0.028793)),
		1: float32(0.194766),
		2: float32(0.089078),
	},
	342: {
		0: float32(0.069564),
		1: float32(0.206743),
		2: float32(0.193568),
	},
	343: {
		0: float32(0.091532),
		1: float32(0.202786),
		2: float32(0.26968),
	},
	344: {
		0: float32(-libc.Float64FromFloat64(0.071196)),
		1: float32(0.135604),
		2: float32(-libc.Float64FromFloat64(0.103744)),
	},
	345: {
		0: float32(-libc.Float64FromFloat64(0.118288)),
		1: float32(0.152837),
		2: float32(-libc.Float64FromFloat64(0.060151)),
	},
	346: {
		0: float32(0.146856),
		1: float32(0.143174),
		2: float32(0.061789),
	},
	347: {
		0: float32(0.104379),
		1: float32(0.143672),
		2: float32(0.056797),
	},
	348: {
		0: float32(-libc.Float64FromFloat64(0.541832)),
		1: float32(0.250034),
		2: float32(-libc.Float64FromFloat64(0.017602)),
	},
	349: {
		0: float32(-libc.Float64FromFloat64(0.641583)),
		1: float32(0.278411),
		2: float32(-libc.Float64FromFloat64(0.111909)),
	},
	350: {
		0: float32(-libc.Float64FromFloat64(0.094447)),
		1: float32(0.159393),
		2: float32(0.164848),
	},
	351: {
		0: float32(-libc.Float64FromFloat64(0.113612)),
		1: float32(0.120702),
		2: float32(0.221656),
	},
	352: {
		0: float32(0.204918),
		1: float32(-libc.Float64FromFloat64(0.078894)),
		2: float32(0.075524),
	},
	353: {
		0: float32(0.161232),
		1: float32(-libc.Float64FromFloat64(0.090256)),
		2: float32(0.088701),
	},
	354: {
		0: float32(0.37846),
		1: float32(-libc.Float64FromFloat64(0.033687)),
		2: float32(0.309964),
	},
	355: {
		0: float32(0.311701),
		1: float32(-libc.Float64FromFloat64(0.049984)),
		2: float32(0.316881),
	},
	356: {
		0: float32(0.019311),
		1: float32(-libc.Float64FromFloat64(0.050048)),
		2: float32(0.212387),
	},
	357: {
		0: float32(0.002473),
		1: float32(-libc.Float64FromFloat64(0.062855)),
		2: float32(0.278462),
	},
	358: {
		0: float32(0.151448),
		1: float32(-libc.Float64FromFloat64(0.090652)),
		2: float32(0.410031),
	},
	359: {
		0: float32(0.162778),
		1: float32(-libc.Float64FromFloat64(0.071291)),
		2: float32(0.531252),
	},
	360: {
		0: float32(-libc.Float64FromFloat64(0.083704)),
		1: float32(-libc.Float64FromFloat64(0.076839)),
		2: float32(-libc.Float64FromFloat64(0.020798)),
	},
	361: {
		0: float32(-libc.Float64FromFloat64(0.092832)),
		1: float32(-libc.Float64FromFloat64(0.043492)),
		2: float32(0.029202),
	},
	362: {
		0: float32(0.136844),
		1: float32(-libc.Float64FromFloat64(0.077791)),
		2: float32(0.186493),
	},
	363: {
		0: float32(0.089536),
		1: float32(-libc.Float64FromFloat64(0.086826)),
		2: float32(0.184711),
	},
	364: {
		0: float32(-libc.Float64FromFloat64(0.270255)),
		1: float32(-libc.Float64FromFloat64(0.058858)),
		2: float32(0.173048),
	},
	365: {
		0: float32(-libc.Float64FromFloat64(0.350416)),
		1: float32(-libc.Float64FromFloat64(0.009219)),
		2: float32(0.27326),
	},
	366: {
		0: float32(-libc.Float64FromFloat64(0.105248)),
		1: float32(-libc.Float64FromFloat64(0.205534)),
		2: float32(0.425159),
	},
	367: {
		0: float32(-libc.Float64FromFloat64(0.13503)),
		1: float32(-libc.Float64FromFloat64(0.197464)),
		2: float32(0.62355),
	},
	368: {
		0: float32(-libc.Float64FromFloat64(0.051717)),
		1: float32(0.069756),
		2: float32(-libc.Float64FromFloat64(0.043829)),
	},
	369: {
		0: float32(-libc.Float64FromFloat64(0.08105)),
		1: float32(0.056947),
		2: float32(-libc.Float64FromFloat64(0.000205)),
	},
	370: {
		0: float32(0.190388),
		1: float32(0.016366),
		2: float32(0.145922),
	},
	371: {
		0: float32(0.142662),
		1: float32(0.002575),
		2: float32(0.159182),
	},
	372: {
		0: float32(-libc.Float64FromFloat64(0.35289)),
		1: float32(0.011117),
		2: float32(0.09104),
	},
	373: {
		0: float32(-libc.Float64FromFloat64(0.367374)),
		1: float32(0.056547),
		2: float32(0.147209),
	},
	374: {
		0: float32(-libc.Float64FromFloat64(0.003179)),
		1: float32(0.02657),
		2: float32(0.282541),
	},
	375: {
		0: float32(-libc.Float64FromFloat64(0.069934)),
		1: float32(-libc.Float64FromFloat64(0.005171)),
		2: float32(0.337678),
	},
	376: {
		0: float32(-libc.Float64FromFloat64(0.496181)),
		1: float32(0.026464),
		2: float32(0.019432),
	},
	377: {
		0: float32(-libc.Float64FromFloat64(0.690384)),
		1: float32(0.069313),
		2: float32(-libc.Float64FromFloat64(0.004175)),
	},
	378: {
		0: float32(-libc.Float64FromFloat64(0.146138)),
		1: float32(0.046372),
		2: float32(0.161839),
	},
	379: {
		0: float32(-libc.Float64FromFloat64(0.197581)),
		1: float32(0.034093),
		2: float32(0.241003),
	},
	380: {
		0: float32(-libc.Float64FromFloat64(0.989567)),
		1: float32(0.040993),
		2: float32(0.049384),
	},
	381: {
		0: float32(-libc.Float64FromFloat64(1.151075)),
		1: float32(0.210556),
		2: float32(0.237374),
	},
	382: {
		0: float32(-libc.Float64FromFloat64(0.335366)),
		1: float32(-libc.Float64FromFloat64(0.058208)),
		2: float32(0.480168),
	},
	383: {
		0: float32(-libc.Float64FromFloat64(0.502419)),
		1: float32(-libc.Float64FromFloat64(0.093761)),
		2: float32(0.67524),
	},
	384: {
		0: float32(0.862548),
		1: float32(0.264137),
		2: float32(-libc.Float64FromFloat64(0.294905)),
	},
	385: {
		0: float32(0.782668),
		1: float32(0.251324),
		2: float32(-libc.Float64FromFloat64(0.122108)),
	},
	386: {
		0: float32(1.597797),
		1: float32(0.463818),
		2: float32(-libc.Float64FromFloat64(0.133153)),
	},
	387: {
		0: float32(1.615756),
		1: float32(0.060653),
		2: float32(0.084764),
	},
	388: {
		0: float32(0.435588),
		1: float32(0.209832),
		2: float32(0.09505),
	},
	389: {
		0: float32(0.431013),
		1: float32(0.165328),
		2: float32(0.047909),
	},
	390: {
		0: float32(1.248164),
		1: float32(0.265923),
		2: float32(0.488086),
	},
	391: {
		0: float32(1.009933),
		1: float32(0.34544),
		2: float32(0.473702),
	},
	392: {
		0: float32(0.477017),
		1: float32(0.194237),
		2: float32(-libc.Float64FromFloat64(0.058012)),
	},
	393: {
		0: float32(0.401362),
		1: float32(0.186915),
		2: float32(-libc.Float64FromFloat64(0.054137)),
	},
	394: {
		0: float32(1.202158),
		1: float32(0.284782),
		2: float32(-libc.Float64FromFloat64(0.066531)),
	},
	395: {
		0: float32(1.064907),
		1: float32(0.203766),
		2: float32(0.046383),
	},
	396: {
		0: float32(0.255848),
		1: float32(0.133398),
		2: float32(0.046049),
	},
	397: {
		0: float32(0.21868),
		1: float32(0.128833),
		2: float32(0.065326),
	},
	398: {
		0: float32(0.490817),
		1: float32(0.182041),
		2: float32(0.286583),
	},
	399: {
		0: float32(0.440714),
		1: float32(0.106576),
		2: float32(0.30112),
	},
	400: {
		0: float32(0.604263),
		1: float32(0.522925),
		2: float32(-libc.Float64FromFloat64(0.238629)),
	},
	401: {
		0: float32(0.526329),
		1: float32(0.377577),
		2: float32(-libc.Float64FromFloat64(0.1981)),
	},
	402: {
		0: float32(1.038632),
		1: float32(0.606242),
		2: float32(-libc.Float64FromFloat64(0.121253)),
	},
	403: {
		0: float32(0.995283),
		1: float32(0.552202),
		2: float32(0.1107),
	},
	404: {
		0: float32(0.262232),
		1: float32(0.313664),
		2: float32(-libc.Float64FromFloat64(0.086909)),
	},
	405: {
		0: float32(0.230835),
		1: float32(0.273385),
		2: float32(-libc.Float64FromFloat64(0.054268)),
	},
	406: {
		0: float32(0.548466),
		1: float32(0.490721),
		2: float32(0.278201),
	},
	407: {
		0: float32(0.466984),
		1: float32(0.355859),
		2: float32(0.28916),
	},
	408: {
		0: float32(0.367137),
		1: float32(0.23616),
		2: float32(-libc.Float64FromFloat64(0.228114)),
	},
	409: {
		0: float32(0.309359),
		1: float32(0.233843),
		2: float32(-libc.Float64FromFloat64(0.171325)),
	},
	410: {
		0: float32(0.465268),
		1: float32(0.276569),
		2: float32(0.010951),
	},
	411: {
		0: float32(0.378124),
		1: float32(0.250237),
		2: float32(0.011131),
	},
	412: {
		0: float32(0.061885),
		1: float32(0.29681),
		2: float32(-libc.Float64FromFloat64(0.01142)),
	},
	413: {
		0: float32(0.000125),
		1: float32(0.350029),
		2: float32(-libc.Float64FromFloat64(0.011277)),
	},
	414: {
		0: float32(0.163815),
		1: float32(0.261191),
		2: float32(0.175863),
	},
	415: {
		0: float32(0.165132),
		1: float32(0.308797),
		2: float32(0.2278),
	},
	416: {
		0: float32(0.461418),
		1: float32(0.052075),
		2: float32(-libc.Float64FromFloat64(0.016543)),
	},
	417: {
		0: float32(0.472372),
		1: float32(0.046962),
		2: float32(0.045746),
	},
	418: {
		0: float32(0.856406),
		1: float32(0.136415),
		2: float32(0.245074),
	},
	419: {
		0: float32(0.834616),
		1: float32(0.003254),
		2: float32(0.372643),
	},
	420: {
		0: float32(0.337869),
		1: float32(0.036994),
		2: float32(0.232513),
	},
	421: {
		0: float32(0.267414),
		1: float32(0.027593),
		2: float32(0.252779),
	},
	422: {
		0: float32(0.584983),
		1: float32(0.113046),
		2: float32(0.583119),
	},
	423: {
		0: float32(0.475406),
		1: float32(-libc.Float64FromFloat64(0.024234)),
		2: float32(0.65507),
	},
	424: {
		0: float32(0.264823),
		1: float32(-libc.Float64FromFloat64(0.029292)),
		2: float32(0.00427),
	},
	425: {
		0: float32(0.246071),
		1: float32(-libc.Float64FromFloat64(0.019109)),
		2: float32(0.030048),
	},
	426: {
		0: float32(0.477401),
		1: float32(0.021039),
		2: float32(0.155448),
	},
	427: {
		0: float32(0.458453),
		1: float32(-libc.Float64FromFloat64(0.043959)),
		2: float32(0.18785),
	},
	428: {
		0: float32(0.067059),
		1: float32(-libc.Float64FromFloat64(0.061227)),
		2: float32(0.126904),
	},
	429: {
		0: float32(0.044608),
		1: float32(-libc.Float64FromFloat64(0.034575)),
		2: float32(0.150205),
	},
	430: {
		0: float32(0.191304),
		1: float32(-libc.Float64FromFloat64(0.00381)),
		2: float32(0.316776),
	},
	431: {
		0: float32(0.153078),
		1: float32(0.029915),
		2: float32(0.361303),
	},
	432: {
		0: float32(0.320704),
		1: float32(0.17895),
		2: float32(-libc.Float64FromFloat64(0.088835)),
	},
	433: {
		0: float32(0.300866),
		1: float32(0.137645),
		2: float32(-libc.Float64FromFloat64(0.056893)),
	},
	434: {
		0: float32(0.553442),
		1: float32(0.162339),
		2: float32(0.131987),
	},
	435: {
		0: float32(0.490083),
		1: float32(0.123682),
		2: float32(0.146163),
	},
	436: {
		0: float32(0.11895),
		1: float32(0.083109),
		2: float32(0.034052),
	},
	437: {
		0: float32(0.099344),
		1: float32(0.066212),
		2: float32(0.054329),
	},
	438: {
		0: float32(0.228325),
		1: float32(0.122445),
		2: float32(0.309219),
	},
	439: {
		0: float32(0.172093),
		1: float32(0.135754),
		2: float32(0.323361),
	},
	440: {
		0: float32(0.064213),
		1: float32(0.063405),
		2: float32(-libc.Float64FromFloat64(0.058243)),
	},
	441: {
		0: float32(0.011906),
		1: float32(0.088795),
		2: float32(-libc.Float64FromFloat64(0.069678)),
	},
	442: {
		0: float32(0.194232),
		1: float32(0.129185),
		2: float32(0.125708),
	},
	443: {
		0: float32(0.155182),
		1: float32(0.174013),
		2: float32(0.144099),
	},
	444: {
		0: float32(-libc.Float64FromFloat64(0.217068)),
		1: float32(0.112731),
		2: float32(0.093497),
	},
	445: {
		0: float32(-libc.Float64FromFloat64(0.30759)),
		1: float32(0.171146),
		2: float32(0.110735),
	},
	446: {
		0: float32(-libc.Float64FromFloat64(0.014897)),
		1: float32(0.138094),
		2: float32(0.232455),
	},
	447: {
		0: float32(-libc.Float64FromFloat64(0.036936)),
		1: float32(0.170135),
		2: float32(0.279166),
	},
	448: {
		0: float32(0.681886),
		1: float32(0.437121),
		2: float32(0.078458),
	},
	449: {
		0: float32(0.548559),
		1: float32(0.376914),
		2: float32(0.092485),
	},
	450: {
		0: float32(1.259194),
		1: float32(0.901494),
		2: float32(0.256085),
	},
	451: {
		0: float32(1.296139),
		1: float32(0.607949),
		2: float32(0.302184),
	},
	452: {
		0: float32(0.319619),
		1: float32(0.307231),
		2: float32(0.099647),
	},
	453: {
		0: float32(0.287232),
		1: float32(0.359355),
		2: float32(0.186844),
	},
	454: {
		0: float32(0.751306),
		1: float32(0.676688),
		2: float32(0.499386),
	},
	455: {
		0: float32(0.479609),
		1: float32(0.55303),
		2: float32(0.560447),
	},
	456: {
		0: float32(0.276377),
		1: float32(0.214032),
		2: float32(-libc.Float64FromFloat64(0.003661)),
	},
	457: {
		0: float32(0.238146),
		1: float32(0.223595),
		2: float32(0.028806),
	},
	458: {
		0: float32(0.542688),
		1: float32(0.266205),
		2: float32(0.171393),
	},
	459: {
		0: float32(0.460188),
		1: float32(0.283979),
		2: float32(0.158288),
	},
	460: {
		0: float32(0.057385),
		1: float32(0.309853),
		2: float32(0.144517),
	},
	461: {
		0: float32(-libc.Float64FromFloat64(0.006881)),
		1: float32(0.348152),
		2: float32(0.09731),
	},
	462: {
		0: float32(0.244434),
		1: float32(0.247298),
		2: float32(0.322601),
	},
	463: {
		0: float32(0.253992),
		1: float32(0.33542),
		2: float32(0.402241),
	},
	464: {
		0: float32(0.354006),
		1: float32(0.579776),
		2: float32(-libc.Float64FromFloat64(0.130176)),
	},
	465: {
		0: float32(0.267043),
		1: float32(0.461976),
		2: float32(-libc.Float64FromFloat64(0.058178)),
	},
	466: {
		0: float32(0.534049),
		1: float32(0.626549),
		2: float32(0.046747),
	},
	467: {
		0: float32(0.441835),
		1: float32(0.46826),
		2: float32(0.057556),
	},
	468: {
		0: float32(0.110477),
		1: float32(0.628795),
		2: float32(0.10295),
	},
	469: {
		0: float32(0.031409),
		1: float32(0.489068),
		2: float32(0.090605),
	},
	470: {
		0: float32(0.229564),
		1: float32(0.52564),
		2: float32(0.325454),
	},
	471: {
		0: float32(0.10557),
		1: float32(0.582151),
		2: float32(0.509738),
	},
	472: {
		0: float32(0.00569),
		1: float32(0.521474),
		2: float32(-libc.Float64FromFloat64(0.157885)),
	},
	473: {
		0: float32(0.104463),
		1: float32(0.424022),
		2: float32(-libc.Float64FromFloat64(0.080647)),
	},
	474: {
		0: float32(0.223784),
		1: float32(0.38986),
		2: float32(0.060904),
	},
	475: {
		0: float32(0.159806),
		1: float32(0.340571),
		2: float32(0.062061),
	},
	476: {
		0: float32(-libc.Float64FromFloat64(0.173976)),
		1: float32(0.573425),
		2: float32(0.027383),
	},
	477: {
		0: float32(-libc.Float64FromFloat64(0.376008)),
		1: float32(0.587868),
		2: float32(0.133042),
	},
	478: {
		0: float32(-libc.Float64FromFloat64(0.051773)),
		1: float32(0.348339),
		2: float32(0.231923),
	},
	479: {
		0: float32(-libc.Float64FromFloat64(0.122571)),
		1: float32(0.473049),
		2: float32(0.251159),
	},
	480: {
		0: float32(0.324321),
		1: float32(0.14851),
		2: float32(0.116006),
	},
	481: {
		0: float32(0.282263),
		1: float32(0.12173),
		2: float32(0.114016),
	},
	482: {
		0: float32(0.690108),
		1: float32(0.256346),
		2: float32(0.418128),
	},
	483: {
		0: float32(0.542523),
		1: float32(0.294427),
		2: float32(0.461973),
	},
	484: {
		0: float32(0.056944),
		1: float32(0.107667),
		2: float32(0.281797),
	},
	485: {
		0: float32(0.027844),
		1: float32(0.106858),
		2: float32(0.355071),
	},
	486: {
		0: float32(0.160456),
		1: float32(0.177656),
		2: float32(0.528819),
	},
	487: {
		0: float32(0.227537),
		1: float32(0.177976),
		2: float32(0.689465),
	},
	488: {
		0: float32(0.111585),
		1: float32(0.097896),
		2: float32(0.109244),
	},
	489: {
		0: float32(0.083994),
		1: float32(0.133245),
		2: float32(0.115789),
	},
	490: {
		0: float32(0.20874),
		1: float32(0.142084),
		2: float32(0.208953),
	},
	491: {
		0: float32(0.156072),
		1: float32(0.143303),
		2: float32(0.231368),
	},
	492: {
		0: float32(-libc.Float64FromFloat64(0.18583)),
		1: float32(0.214347),
		2: float32(0.309774),
	},
	493: {
		0: float32(-libc.Float64FromFloat64(0.311053)),
		1: float32(0.240517),
		2: float32(0.328512),
	},
	494: {
		0: float32(-libc.Float64FromFloat64(0.041749)),
		1: float32(0.090901),
		2: float32(0.511373),
	},
	495: {
		0: float32(-libc.Float64FromFloat64(0.156164)),
		1: float32(0.098486),
		2: float32(0.47802),
	},
	496: {
		0: float32(0.151543),
		1: float32(0.263073),
		2: float32(-libc.Float64FromFloat64(0.033471)),
	},
	497: {
		0: float32(0.126322),
		1: float32(0.213004),
		2: float32(-libc.Float64FromFloat64(0.007014)),
	},
	498: {
		0: float32(0.245313),
		1: float32(0.217564),
		2: float32(0.12021),
	},
	499: {
		0: float32(0.259136),
		1: float32(0.225542),
		2: float32(0.176601),
	},
	500: {
		0: float32(-libc.Float64FromFloat64(0.190632)),
		1: float32(0.260214),
		2: float32(0.141755),
	},
	501: {
		0: float32(-libc.Float64FromFloat64(0.189271)),
		1: float32(0.331768),
		2: float32(0.170606),
	},
	502: {
		0: float32(0.054763),
		1: float32(0.294766),
		2: float32(0.357775),
	},
	503: {
		0: float32(-libc.Float64FromFloat64(0.033724)),
		1: float32(0.257645),
		2: float32(0.365069),
	},
	504: {
		0: float32(-libc.Float64FromFloat64(0.184971)),
		1: float32(0.396532),
		2: float32(0.057728),
	},
	505: {
		0: float32(-libc.Float64FromFloat64(0.293313)),
		1: float32(0.400259),
		2: float32(0.001123),
	},
	506: {
		0: float32(-libc.Float64FromFloat64(0.015219)),
		1: float32(0.232287),
		2: float32(0.177913),
	},
	507: {
		0: float32(-libc.Float64FromFloat64(0.022524)),
		1: float32(0.244724),
		2: float32(0.240753),
	},
	508: {
		0: float32(-libc.Float64FromFloat64(0.520342)),
		1: float32(0.34795),
		2: float32(0.249265),
	},
	509: {
		0: float32(-libc.Float64FromFloat64(0.671997)),
		1: float32(0.410782),
		2: float32(0.153434),
	},
	510: {
		0: float32(-libc.Float64FromFloat64(0.253089)),
		1: float32(0.412356),
		2: float32(0.489854),
	},
	511: {
		0: float32(-libc.Float64FromFloat64(0.410922)),
		1: float32(0.562454),
		2: float32(0.543891),
	},
}

var AmbePRBA58 = [128][4]float32{
	0: {
		0: float32(-libc.Float64FromFloat64(0.10366)),
		1: float32(0.094597),
		2: float32(-libc.Float64FromFloat64(0.013149)),
		3: float32(0.081501),
	},
	1: {
		0: float32(-libc.Float64FromFloat64(0.170709)),
		1: float32(0.129958),
		2: float32(-libc.Float64FromFloat64(0.057316)),
		3: float32(0.112324),
	},
	2: {
		0: float32(-libc.Float64FromFloat64(0.095113)),
		1: float32(0.080892),
		2: float32(-libc.Float64FromFloat64(0.027554)),
		3: float32(0.003371),
	},
	3: {
		0: float32(-libc.Float64FromFloat64(0.154153)),
		1: float32(0.113437),
		2: float32(-libc.Float64FromFloat64(0.074522)),
		3: float32(0.003446),
	},
	4: {
		0: float32(-libc.Float64FromFloat64(0.109553)),
		1: float32(0.153519),
		2: float32(0.006858),
		3: float32(0.04093),
	},
	5: {
		0: float32(-libc.Float64FromFloat64(0.181931)),
		1: float32(0.217882),
		2: float32(-libc.Float64FromFloat64(0.019042)),
		3: float32(0.040049),
	},
	6: {
		0: float32(-libc.Float64FromFloat64(0.096246)),
		1: float32(0.144191),
		2: float32(-libc.Float64FromFloat64(0.024147)),
		3: float32(-libc.Float64FromFloat64(0.03512)),
	},
	7: {
		0: float32(-libc.Float64FromFloat64(0.174811)),
		1: float32(0.193357),
		2: float32(-libc.Float64FromFloat64(0.054261)),
		3: float32(-libc.Float64FromFloat64(0.0717)),
	},
	8: {
		0: float32(-libc.Float64FromFloat64(0.183241)),
		1: float32(-libc.Float64FromFloat64(0.05284)),
		2: float32(0.117923),
		3: float32(0.03096),
	},
	9: {
		0: float32(-libc.Float64FromFloat64(0.242634)),
		1: float32(0.009075),
		2: float32(0.098007),
		3: float32(0.091643),
	},
	10: {
		0: float32(-libc.Float64FromFloat64(0.143847)),
		1: float32(-libc.Float64FromFloat64(0.028529)),
		2: float32(0.040171),
		3: float32(-libc.Float64FromFloat64(0.002812)),
	},
	11: {
		0: float32(-libc.Float64FromFloat64(0.198809)),
		1: float32(0.00699),
		2: float32(0.020668),
		3: float32(0.026641),
	},
	12: {
		0: float32(-libc.Float64FromFloat64(0.233172)),
		1: float32(-libc.Float64FromFloat64(0.028793)),
		2: float32(0.14013),
		3: float32(-libc.Float64FromFloat64(0.071927)),
	},
	13: {
		0: float32(-libc.Float64FromFloat64(0.309313)),
		1: float32(0.056873),
		2: float32(0.108262),
		3: float32(-libc.Float64FromFloat64(0.01893)),
	},
	14: {
		0: float32(-libc.Float64FromFloat64(0.172782)),
		1: float32(-libc.Float64FromFloat64(0.002037)),
		2: float32(0.048755),
		3: float32(-libc.Float64FromFloat64(0.087065)),
	},
	15: {
		0: float32(-libc.Float64FromFloat64(0.242901)),
		1: float32(0.036076),
		2: float32(0.015064),
		3: float32(-libc.Float64FromFloat64(0.064366)),
	},
	16: {
		0: float32(0.077107),
		1: float32(0.172685),
		2: float32(0.159939),
		3: float32(0.097456),
	},
	17: {
		0: float32(0.02482),
		1: float32(0.209676),
		2: float32(0.087347),
		3: float32(0.105204),
	},
	18: {
		0: float32(0.085113),
		1: float32(0.151639),
		2: float32(0.084272),
		3: float32(0.022747),
	},
	19: {
		0: float32(0.047975),
		1: float32(0.196695),
		2: float32(0.03877),
		3: float32(0.029953),
	},
	20: {
		0: float32(0.113925),
		1: float32(0.236813),
		2: float32(0.176121),
		3: float32(0.016635),
	},
	21: {
		0: float32(0.009708),
		1: float32(0.267969),
		2: float32(0.12766),
		3: float32(0.015872),
	},
	22: {
		0: float32(0.114044),
		1: float32(0.202311),
		2: float32(0.096892),
		3: float32(-libc.Float64FromFloat64(0.043071)),
	},
	23: {
		0: float32(0.047219),
		1: float32(0.260395),
		2: float32(0.050952),
		3: float32(-libc.Float64FromFloat64(0.046996)),
	},
	24: {
		0: float32(-libc.Float64FromFloat64(0.055095)),
		1: float32(0.034041),
		2: float32(0.200464),
		3: float32(0.03905),
	},
	25: {
		0: float32(-libc.Float64FromFloat64(0.061582)),
		1: float32(0.069566),
		2: float32(0.113048),
		3: float32(0.027511),
	},
	26: {
		0: float32(-libc.Float64FromFloat64(0.025469)),
		1: float32(0.04044),
		2: float32(0.132777),
		3: float32(-libc.Float64FromFloat64(0.039098)),
	},
	27: {
		0: float32(-libc.Float64FromFloat64(0.031388)),
		1: float32(0.06401),
		2: float32(0.067559),
		3: float32(-libc.Float64FromFloat64(0.017117)),
	},
	28: {
		0: float32(-libc.Float64FromFloat64(0.074386)),
		1: float32(0.086579),
		2: float32(0.228232),
		3: float32(-libc.Float64FromFloat64(0.055461)),
	},
	29: {
		0: float32(-libc.Float64FromFloat64(0.107352)),
		1: float32(0.120874),
		2: float32(0.137364),
		3: float32(-libc.Float64FromFloat64(0.030252)),
	},
	30: {
		0: float32(-libc.Float64FromFloat64(0.036897)),
		1: float32(0.089972),
		2: float32(0.155831),
		3: float32(-libc.Float64FromFloat64(0.128475)),
	},
	31: {
		0: float32(-libc.Float64FromFloat64(0.05907)),
		1: float32(0.097879),
		2: float32(0.084489),
		3: float32(-libc.Float64FromFloat64(0.075821)),
	},
	32: {
		0: float32(-libc.Float64FromFloat64(0.050865)),
		1: float32(-libc.Float64FromFloat64(0.025167)),
		2: float32(-libc.Float64FromFloat64(0.086636)),
		3: float32(0.011256),
	},
	33: {
		0: float32(-libc.Float64FromFloat64(0.051426)),
		1: float32(0.013301),
		2: float32(-libc.Float64FromFloat64(0.144665)),
		3: float32(0.038541),
	},
	34: {
		0: float32(-libc.Float64FromFloat64(0.073831)),
		1: float32(-libc.Float64FromFloat64(0.028917)),
		2: float32(-libc.Float64FromFloat64(0.142416)),
		3: float32(-libc.Float64FromFloat64(0.025268)),
	},
	35: {
		0: float32(-libc.Float64FromFloat64(0.08391)),
		1: float32(0.015004),
		2: float32(-libc.Float64FromFloat64(0.227113)),
		3: float32(-libc.Float64FromFloat64(0.002808)),
	},
	36: {
		0: float32(-libc.Float64FromFloat64(0.03084)),
		1: float32(-libc.Float64FromFloat64(0.009326)),
		2: float32(-libc.Float64FromFloat64(0.070517)),
		3: float32(-libc.Float64FromFloat64(0.041304)),
	},
	37: {
		0: float32(-libc.Float64FromFloat64(0.022018)),
		1: float32(0.029381),
		2: float32(-libc.Float64FromFloat64(0.124961)),
		3: float32(-libc.Float64FromFloat64(0.031624)),
	},
	38: {
		0: float32(-libc.Float64FromFloat64(0.064222)),
		1: float32(-libc.Float64FromFloat64(0.01464)),
		2: float32(-libc.Float64FromFloat64(0.108798)),
		3: float32(-libc.Float64FromFloat64(0.092342)),
	},
	39: {
		0: float32(-libc.Float64FromFloat64(0.038801)),
		1: float32(0.038133),
		2: float32(-libc.Float64FromFloat64(0.188992)),
		3: float32(-libc.Float64FromFloat64(0.094221)),
	},
	40: {
		0: float32(-libc.Float64FromFloat64(0.154059)),
		1: float32(-libc.Float64FromFloat64(0.183932)),
		2: float32(-libc.Float64FromFloat64(0.019894)),
		3: float32(0.082105),
	},
	41: {
		0: float32(-libc.Float64FromFloat64(0.188022)),
		1: float32(-libc.Float64FromFloat64(0.113072)),
		2: float32(-libc.Float64FromFloat64(0.11738)),
		3: float32(0.090911),
	},
	42: {
		0: float32(-libc.Float64FromFloat64(0.243301)),
		1: float32(-libc.Float64FromFloat64(0.207086)),
		2: float32(-libc.Float64FromFloat64(0.053735)),
		3: float32(-libc.Float64FromFloat64(0.001975)),
	},
	43: {
		0: float32(-libc.Float64FromFloat64(0.275931)),
		1: float32(-libc.Float64FromFloat64(0.121035)),
		2: float32(-libc.Float64FromFloat64(0.161261)),
		3: float32(0.004231),
	},
	44: {
		0: float32(-libc.Float64FromFloat64(0.118142)),
		1: float32(-libc.Float64FromFloat64(0.157537)),
		2: float32(-libc.Float64FromFloat64(0.036594)),
		3: float32(-libc.Float64FromFloat64(0.008679)),
	},
	45: {
		0: float32(-libc.Float64FromFloat64(0.153627)),
		1: float32(-libc.Float64FromFloat64(0.111372)),
		2: float32(-libc.Float64FromFloat64(0.103095)),
		3: float32(-libc.Float64FromFloat64(0.00946)),
	},
	46: {
		0: float32(-libc.Float64FromFloat64(0.173458)),
		1: float32(-libc.Float64FromFloat64(0.180158)),
		2: float32(-libc.Float64FromFloat64(0.05713)),
		3: float32(-libc.Float64FromFloat64(0.103198)),
	},
	47: {
		0: float32(-libc.Float64FromFloat64(0.208509)),
		1: float32(-libc.Float64FromFloat64(0.127679)),
		2: float32(-libc.Float64FromFloat64(0.149336)),
		3: float32(-libc.Float64FromFloat64(0.109289)),
	},
	48: {
		0: float32(0.09631),
		1: float32(0.047927),
		2: float32(-libc.Float64FromFloat64(0.024094)),
		3: float32(-libc.Float64FromFloat64(0.057018)),
	},
	49: {
		0: float32(0.044289),
		1: float32(0.075486),
		2: float32(-libc.Float64FromFloat64(0.008505)),
		3: float32(-libc.Float64FromFloat64(0.067635)),
	},
	50: {
		0: float32(0.076751),
		1: float32(0.02556),
		2: float32(-libc.Float64FromFloat64(0.066428)),
		3: float32(-libc.Float64FromFloat64(0.102991)),
	},
	51: {
		0: float32(0.025215),
		1: float32(0.090417),
		2: float32(-libc.Float64FromFloat64(0.058616)),
		3: float32(-libc.Float64FromFloat64(0.114284)),
	},
	52: {
		0: float32(0.12598),
		1: float32(0.070078),
		2: float32(0.016282),
		3: float32(-libc.Float64FromFloat64(0.112355)),
	},
	53: {
		0: float32(0.070859),
		1: float32(0.118988),
		2: float32(0.00118),
		3: float32(-libc.Float64FromFloat64(0.116359)),
	},
	54: {
		0: float32(0.09752),
		1: float32(0.059219),
		2: float32(-libc.Float64FromFloat64(0.026821)),
		3: float32(-libc.Float64FromFloat64(0.17285)),
	},
	55: {
		0: float32(0.048226),
		1: float32(0.145459),
		2: float32(-libc.Float64FromFloat64(0.050093)),
		3: float32(-libc.Float64FromFloat64(0.188853)),
	},
	56: {
		0: float32(0.007242),
		1: float32(-libc.Float64FromFloat64(0.135796)),
		2: float32(0.147832),
		3: float32(-libc.Float64FromFloat64(0.03408)),
	},
	57: {
		0: float32(0.012843),
		1: float32(-libc.Float64FromFloat64(0.069616)),
		2: float32(0.077139),
		3: float32(-libc.Float64FromFloat64(0.047909)),
	},
	58: {
		0: float32(-libc.Float64FromFloat64(0.050911)),
		1: float32(-libc.Float64FromFloat64(0.116323)),
		2: float32(0.082521),
		3: float32(-libc.Float64FromFloat64(0.056362)),
	},
	59: {
		0: float32(-libc.Float64FromFloat64(0.03963)),
		1: float32(-libc.Float64FromFloat64(0.055678)),
		2: float32(0.036066),
		3: float32(-libc.Float64FromFloat64(0.067992)),
	},
	60: {
		0: float32(0.042694),
		1: float32(-libc.Float64FromFloat64(0.091527)),
		2: float32(0.15094),
		3: float32(-libc.Float64FromFloat64(0.124225)),
	},
	61: {
		0: float32(0.029225),
		1: float32(-libc.Float64FromFloat64(0.039401)),
		2: float32(0.071664),
		3: float32(-libc.Float64FromFloat64(0.113665)),
	},
	62: {
		0: float32(-libc.Float64FromFloat64(0.025085)),
		1: float32(-libc.Float64FromFloat64(0.099013)),
		2: float32(0.074622),
		3: float32(-libc.Float64FromFloat64(0.138674)),
	},
	63: {
		0: float32(-libc.Float64FromFloat64(0.03122)),
		1: float32(-libc.Float64FromFloat64(0.035717)),
		2: float32(0.02087),
		3: float32(-libc.Float64FromFloat64(0.143376)),
	},
	64: {
		0: float32(0.040638),
		1: float32(0.087903),
		2: float32(-libc.Float64FromFloat64(0.0495)),
		3: float32(0.094607),
	},
	65: {
		0: float32(0.02686),
		1: float32(0.125924),
		2: float32(-libc.Float64FromFloat64(0.103449)),
		3: float32(0.140882),
	},
	66: {
		0: float32(0.075166),
		1: float32(0.110186),
		2: float32(-libc.Float64FromFloat64(0.115173)),
		3: float32(0.06733),
	},
	67: {
		0: float32(0.036642),
		1: float32(0.163193),
		2: float32(-libc.Float64FromFloat64(0.188762)),
		3: float32(0.103724),
	},
	68: {
		0: float32(0.028179),
		1: float32(0.095124),
		2: float32(-libc.Float64FromFloat64(0.053258)),
		3: float32(0.0289),
	},
	69: {
		0: float32(0.002307),
		1: float32(0.148211),
		2: float32(-libc.Float64FromFloat64(0.096037)),
		3: float32(0.046189),
	},
	70: {
		0: float32(0.072227),
		1: float32(0.137595),
		2: float32(-libc.Float64FromFloat64(0.095629)),
		3: float32(0.001339),
	},
	71: {
		0: float32(0.033308),
		1: float32(0.22148),
		2: float32(-libc.Float64FromFloat64(0.152201)),
		3: float32(0.012125),
	},
	72: {
		0: float32(0.003458),
		1: float32(-libc.Float64FromFloat64(0.085112)),
		2: float32(0.04185),
		3: float32(0.113836),
	},
	73: {
		0: float32(-libc.Float64FromFloat64(0.04061)),
		1: float32(-libc.Float64FromFloat64(0.04488)),
		2: float32(0.029732),
		3: float32(0.177011),
	},
	74: {
		0: float32(0.011404),
		1: float32(-libc.Float64FromFloat64(0.054324)),
		2: float32(-libc.Float64FromFloat64(0.012426)),
		3: float32(0.077815),
	},
	75: {
		0: float32(-libc.Float64FromFloat64(0.042413)),
		1: float32(-libc.Float64FromFloat64(0.03093)),
		2: float32(-libc.Float64FromFloat64(0.034844)),
		3: float32(0.122946),
	},
	76: {
		0: float32(-libc.Float64FromFloat64(0.002206)),
		1: float32(-libc.Float64FromFloat64(0.045698)),
		2: float32(0.050651),
		3: float32(0.054886),
	},
	77: {
		0: float32(-libc.Float64FromFloat64(0.041729)),
		1: float32(-libc.Float64FromFloat64(0.01611)),
		2: float32(0.048005),
		3: float32(0.102125),
	},
	78: {
		0: float32(0.013963),
		1: float32(-libc.Float64FromFloat64(0.022204)),
		2: float32(0.001613),
		3: float32(0.028997),
	},
	79: {
		0: float32(-libc.Float64FromFloat64(0.030218)),
		1: float32(-libc.Float64FromFloat64(0.002052)),
		2: float32(-libc.Float64FromFloat64(0.004365)),
		3: float32(0.065343),
	},
	80: {
		0: float32(0.299049),
		1: float32(0.04626),
		2: float32(0.07632),
		3: float32(0.070784),
	},
	81: {
		0: float32(0.25016),
		1: float32(0.09844),
		2: float32(0.01259),
		3: float32(0.137479),
	},
	82: {
		0: float32(0.25417),
		1: float32(0.09531),
		2: float32(0.018749),
		3: float32(0.004288),
	},
	83: {
		0: float32(0.218892),
		1: float32(0.145554),
		2: float32(-libc.Float64FromFloat64(0.035161)),
		3: float32(0.069784),
	},
	84: {
		0: float32(0.303486),
		1: float32(0.101424),
		2: float32(0.135996),
		3: float32(-libc.Float64FromFloat64(0.013096)),
	},
	85: {
		0: float32(0.262919),
		1: float32(0.165133),
		2: float32(0.077237),
		3: float32(0.071721),
	},
	86: {
		0: float32(0.319358),
		1: float32(0.170283),
		2: float32(0.054554),
		3: float32(-libc.Float64FromFloat64(0.07221)),
	},
	87: {
		0: float32(0.272983),
		1: float32(0.231181),
		2: float32(-libc.Float64FromFloat64(0.014471)),
		3: float32(0.011689),
	},
	88: {
		0: float32(0.134116),
		1: float32(-libc.Float64FromFloat64(0.026693)),
		2: float32(0.1614),
		3: float32(0.110292),
	},
	89: {
		0: float32(0.100379),
		1: float32(0.026517),
		2: float32(0.086236),
		3: float32(0.130478),
	},
	90: {
		0: float32(0.144718),
		1: float32(-libc.Float64FromFloat64(0.000895)),
		2: float32(0.093767),
		3: float32(0.044514),
	},
	91: {
		0: float32(0.114943),
		1: float32(0.022145),
		2: float32(0.035871),
		3: float32(0.069193),
	},
	92: {
		0: float32(0.122051),
		1: float32(0.011043),
		2: float32(0.192803),
		3: float32(0.022796),
	},
	93: {
		0: float32(0.079482),
		1: float32(0.026156),
		2: float32(0.117725),
		3: float32(0.056565),
	},
	94: {
		0: float32(0.124641),
		1: float32(0.027387),
		2: float32(0.122956),
		3: float32(-libc.Float64FromFloat64(0.025369)),
	},
	95: {
		0: float32(0.090708),
		1: float32(0.027357),
		2: float32(0.06445),
		3: float32(0.013058),
	},
	96: {
		0: float32(0.159781),
		1: float32(-libc.Float64FromFloat64(0.055202)),
		2: float32(-libc.Float64FromFloat64(0.090597)),
		3: float32(0.151598),
	},
	97: {
		0: float32(0.084577),
		1: float32(-libc.Float64FromFloat64(0.037203)),
		2: float32(-libc.Float64FromFloat64(0.126698)),
		3: float32(0.119739),
	},
	98: {
		0: float32(0.192484),
		1: float32(-libc.Float64FromFloat64(0.100195)),
		2: float32(-libc.Float64FromFloat64(0.162066)),
		3: float32(0.104148),
	},
	99: {
		0: float32(0.114579),
		1: float32(-libc.Float64FromFloat64(0.04627)),
		2: float32(-libc.Float64FromFloat64(0.219547)),
		3: float32(0.100067),
	},
	100: {
		0: float32(0.153083),
		1: float32(-libc.Float64FromFloat64(0.010127)),
		2: float32(-libc.Float64FromFloat64(0.086266)),
		3: float32(0.068648),
	},
	101: {
		0: float32(0.088202),
		1: float32(-libc.Float64FromFloat64(0.010515)),
		2: float32(-libc.Float64FromFloat64(0.102196)),
		3: float32(0.046281),
	},
	102: {
		0: float32(0.164494),
		1: float32(-libc.Float64FromFloat64(0.057325)),
		2: float32(-libc.Float64FromFloat64(0.13286)),
		3: float32(0.024093),
	},
	103: {
		0: float32(0.109419),
		1: float32(-libc.Float64FromFloat64(0.013999)),
		2: float32(-libc.Float64FromFloat64(0.169596)),
		3: float32(0.020412),
	},
	104: {
		0: float32(0.03918),
		1: float32(-libc.Float64FromFloat64(0.209168)),
		2: float32(-libc.Float64FromFloat64(0.035872)),
		3: float32(0.087949),
	},
	105: {
		0: float32(0.01279),
		1: float32(-libc.Float64FromFloat64(0.177723)),
		2: float32(-libc.Float64FromFloat64(0.129986)),
		3: float32(0.073364),
	},
	106: {
		0: float32(0.045261),
		1: float32(-libc.Float64FromFloat64(0.256694)),
		2: float32(-libc.Float64FromFloat64(0.088186)),
		3: float32(0.004212),
	},
	107: {
		0: float32(-libc.Float64FromFloat64(0.005314)),
		1: float32(-libc.Float64FromFloat64(0.231202)),
		2: float32(-libc.Float64FromFloat64(0.191671)),
		3: float32(-libc.Float64FromFloat64(0.002628)),
	},
	108: {
		0: float32(0.037963),
		1: float32(-libc.Float64FromFloat64(0.153227)),
		2: float32(-libc.Float64FromFloat64(0.045364)),
		3: float32(0.003322),
	},
	109: {
		0: float32(0.0308),
		1: float32(-libc.Float64FromFloat64(0.126452)),
		2: float32(-libc.Float64FromFloat64(0.114266)),
		3: float32(-libc.Float64FromFloat64(0.010414)),
	},
	110: {
		0: float32(0.044125),
		1: float32(-libc.Float64FromFloat64(0.184146)),
		2: float32(-libc.Float64FromFloat64(0.0814)),
		3: float32(-libc.Float64FromFloat64(0.077341)),
	},
	111: {
		0: float32(0.029204),
		1: float32(-libc.Float64FromFloat64(0.157393)),
		2: float32(-libc.Float64FromFloat64(0.172017)),
		3: float32(-libc.Float64FromFloat64(0.089814)),
	},
	112: {
		0: float32(0.393519),
		1: float32(-libc.Float64FromFloat64(0.043228)),
		2: float32(-libc.Float64FromFloat64(0.111365)),
		3: float32(-libc.Float64FromFloat64(0.00074)),
	},
	113: {
		0: float32(0.289581),
		1: float32(0.018928),
		2: float32(-libc.Float64FromFloat64(0.12314)),
		3: float32(0.000713),
	},
	114: {
		0: float32(0.311229),
		1: float32(-libc.Float64FromFloat64(0.059735)),
		2: float32(-libc.Float64FromFloat64(0.198982)),
		3: float32(-libc.Float64FromFloat64(0.081664)),
	},
	115: {
		0: float32(0.258659),
		1: float32(0.052505),
		2: float32(-libc.Float64FromFloat64(0.211913)),
		3: float32(-libc.Float64FromFloat64(0.034928)),
	},
	116: {
		0: float32(0.300693),
		1: float32(0.011381),
		2: float32(-libc.Float64FromFloat64(0.083545)),
		3: float32(-libc.Float64FromFloat64(0.086683)),
	},
	117: {
		0: float32(0.214523),
		1: float32(0.053878),
		2: float32(-libc.Float64FromFloat64(0.101199)),
		3: float32(-libc.Float64FromFloat64(0.061018)),
	},
	118: {
		0: float32(0.253422),
		1: float32(0.028496),
		2: float32(-libc.Float64FromFloat64(0.156752)),
		3: float32(-libc.Float64FromFloat64(0.163342)),
	},
	119: {
		0: float32(0.199123),
		1: float32(0.113877),
		2: float32(-libc.Float64FromFloat64(0.16622)),
		3: float32(-libc.Float64FromFloat64(0.102584)),
	},
	120: {
		0: float32(0.249134),
		1: float32(-libc.Float64FromFloat64(0.165135)),
		2: float32(0.028917),
		3: float32(0.051838),
	},
	121: {
		0: float32(0.156434),
		1: float32(-libc.Float64FromFloat64(0.123708)),
		2: float32(0.017053),
		3: float32(0.043043),
	},
	122: {
		0: float32(0.214763),
		1: float32(-libc.Float64FromFloat64(0.101243)),
		2: float32(-libc.Float64FromFloat64(0.005581)),
		3: float32(-libc.Float64FromFloat64(0.020703)),
	},
	123: {
		0: float32(0.140554),
		1: float32(-libc.Float64FromFloat64(0.072067)),
		2: float32(-libc.Float64FromFloat64(0.015063)),
		3: float32(-libc.Float64FromFloat64(0.011165)),
	},
	124: {
		0: float32(0.241791),
		1: float32(-libc.Float64FromFloat64(0.152048)),
		2: float32(0.106403),
		3: float32(-libc.Float64FromFloat64(0.046857)),
	},
	125: {
		0: float32(0.142316),
		1: float32(-libc.Float64FromFloat64(0.131899)),
		2: float32(0.054076),
		3: float32(-libc.Float64FromFloat64(0.026485)),
	},
	126: {
		0: float32(0.206535),
		1: float32(-libc.Float64FromFloat64(0.086116)),
		2: float32(0.04664),
		3: float32(-libc.Float64FromFloat64(0.097615)),
	},
	127: {
		0: float32(0.129759),
		1: float32(-libc.Float64FromFloat64(0.081874)),
		2: float32(0.004693),
		3: float32(-libc.Float64FromFloat64(0.073169)),
	},
}

var AmbeVuv = [32][8]int32{
	0: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
		3: int32(1),
		4: int32(1),
		5: int32(1),
		6: int32(1),
		7: int32(1),
	},
	1: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
		3: int32(1),
		4: int32(1),
		5: int32(1),
		6: int32(1),
		7: int32(1),
	},
	2: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
		3: int32(1),
		4: int32(1),
		5: int32(1),
		6: int32(1),
	},
	3: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
		3: int32(1),
		4: int32(1),
		5: int32(1),
		6: int32(1),
		7: int32(1),
	},
	4: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
		3: int32(1),
		4: int32(1),
		5: int32(1),
	},
	5: {
		0: int32(1),
		1: int32(1),
		3: int32(1),
		4: int32(1),
		5: int32(1),
		6: int32(1),
		7: int32(1),
	},
	6: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
		4: int32(1),
		5: int32(1),
		6: int32(1),
		7: int32(1),
	},
	7: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
		3: int32(1),
		4: int32(1),
		6: int32(1),
		7: int32(1),
	},
	8: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
		3: int32(1),
	},
	9: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
		3: int32(1),
		4: int32(1),
	},
	10: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
	},
	11: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
		7: int32(1),
	},
	12: {
		0: int32(1),
		1: int32(1),
	},
	13: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
	},
	14: {
		0: int32(1),
	},
	15: {
		0: int32(1),
		1: int32(1),
		2: int32(1),
	},
	16: {},
	17: {},
	18: {},
	19: {},
	20: {},
	21: {},
	22: {},
	23: {},
	24: {},
	25: {},
	26: {},
	27: {},
	28: {},
	29: {},
	30: {},
	31: {},
}

var AmbeW0table = [120]float32{
	0:   float32(0.049971),
	1:   float32(0.049215),
	2:   float32(0.048471),
	3:   float32(0.047739),
	4:   float32(0.04701),
	5:   float32(0.046299),
	6:   float32(0.045601),
	7:   float32(0.044905),
	8:   float32(0.044226),
	9:   float32(0.043558),
	10:  float32(0.0429),
	11:  float32(0.042246),
	12:  float32(0.041609),
	13:  float32(0.040979),
	14:  float32(0.040356),
	15:  float32(0.039747),
	16:  float32(0.039148),
	17:  float32(0.038559),
	18:  float32(0.037971),
	19:  float32(0.037399),
	20:  float32(0.036839),
	21:  float32(0.036278),
	22:  float32(0.035732),
	23:  float32(0.035198),
	24:  float32(0.034672),
	25:  float32(0.034145),
	26:  float32(0.033636),
	27:  float32(0.033133),
	28:  float32(0.032635),
	29:  float32(0.032148),
	30:  float32(0.03167),
	31:  float32(0.031122),
	32:  float32(0.030647),
	33:  float32(0.030184),
	34:  float32(0.029728),
	35:  float32(0.029272),
	36:  float32(0.028831),
	37:  float32(0.028395),
	38:  float32(0.027966),
	39:  float32(0.027538),
	40:  float32(0.027122),
	41:  float32(0.026712),
	42:  float32(0.026304),
	43:  float32(0.025906),
	44:  float32(0.025515),
	45:  float32(0.025129),
	46:  float32(0.024746),
	47:  float32(0.024372),
	48:  float32(0.024002),
	49:  float32(0.023636),
	50:  float32(0.023279),
	51:  float32(0.022926),
	52:  float32(0.022581),
	53:  float32(0.022236),
	54:  float32(0.0219),
	55:  float32(0.02157),
	56:  float32(0.02124),
	57:  float32(0.02092),
	58:  float32(0.020605),
	59:  float32(0.020294),
	60:  float32(0.019983),
	61:  float32(0.019684),
	62:  float32(0.019386),
	63:  float32(0.019094),
	64:  float32(0.018805),
	65:  float32(0.01852),
	66:  float32(0.018242),
	67:  float32(0.017965),
	68:  float32(0.017696),
	69:  float32(0.017431),
	70:  float32(0.01717),
	71:  float32(0.016911),
	72:  float32(0.016657),
	73:  float32(0.016409),
	74:  float32(0.016163),
	75:  float32(0.015923),
	76:  float32(0.015686),
	77:  float32(0.015411),
	78:  float32(0.015177),
	79:  float32(0.014946),
	80:  float32(0.014721),
	81:  float32(0.014496),
	82:  float32(0.014277),
	83:  float32(0.014061),
	84:  float32(0.013847),
	85:  float32(0.013636),
	86:  float32(0.01343),
	87:  float32(0.013227),
	88:  float32(0.013025),
	89:  float32(0.012829),
	90:  float32(0.012634),
	91:  float32(0.012444),
	92:  float32(0.012253),
	93:  float32(0.012068),
	94:  float32(0.011887),
	95:  float32(0.011703),
	96:  float32(0.011528),
	97:  float32(0.011353),
	98:  float32(0.011183),
	99:  float32(0.011011),
	100: float32(0.010845),
	101: float32(0.010681),
	102: float32(0.010517),
	103: float32(0.010359),
	104: float32(0.010202),
	105: float32(0.01005),
	106: float32(0.009895),
	107: float32(0.009747),
	108: float32(0.0096),
	109: float32(0.009453),
	110: float32(0.009312),
	111: float32(0.009172),
	112: float32(0.009033),
	113: float32(0.008896),
	114: float32(0.008762),
	115: float32(0.008633),
	116: float32(0.008501),
	117: float32(0.008375),
	118: float32(0.008249),
	119: float32(0.008125),
}

var Ws = [321]float32{
	56:  float32(0.02),
	57:  float32(0.04),
	58:  float32(0.06),
	59:  float32(0.08),
	60:  float32(0.1),
	61:  float32(0.12),
	62:  float32(0.14),
	63:  float32(0.16),
	64:  float32(0.18),
	65:  float32(0.2),
	66:  float32(0.22),
	67:  float32(0.24),
	68:  float32(0.26),
	69:  float32(0.28),
	70:  float32(0.3),
	71:  float32(0.32),
	72:  float32(0.34),
	73:  float32(0.36),
	74:  float32(0.38),
	75:  float32(0.4),
	76:  float32(0.42),
	77:  float32(0.44),
	78:  float32(0.46),
	79:  float32(0.48),
	80:  float32(0.5),
	81:  float32(0.52),
	82:  float32(0.54),
	83:  float32(0.56),
	84:  float32(0.58),
	85:  float32(0.6),
	86:  float32(0.62),
	87:  float32(0.64),
	88:  float32(0.66),
	89:  float32(0.68),
	90:  float32(0.7),
	91:  float32(0.72),
	92:  float32(0.74),
	93:  float32(0.76),
	94:  float32(0.78),
	95:  float32(0.8),
	96:  float32(0.82),
	97:  float32(0.84),
	98:  float32(0.86),
	99:  float32(0.88),
	100: float32(0.9),
	101: float32(0.92),
	102: float32(0.94),
	103: float32(0.96),
	104: float32(0.98),
	105: libc.Float32FromInt32(1),
	106: libc.Float32FromInt32(1),
	107: libc.Float32FromInt32(1),
	108: libc.Float32FromInt32(1),
	109: libc.Float32FromInt32(1),
	110: libc.Float32FromInt32(1),
	111: libc.Float32FromInt32(1),
	112: libc.Float32FromInt32(1),
	113: libc.Float32FromInt32(1),
	114: libc.Float32FromInt32(1),
	115: libc.Float32FromInt32(1),
	116: libc.Float32FromInt32(1),
	117: libc.Float32FromInt32(1),
	118: libc.Float32FromInt32(1),
	119: libc.Float32FromInt32(1),
	120: libc.Float32FromInt32(1),
	121: libc.Float32FromInt32(1),
	122: libc.Float32FromInt32(1),
	123: libc.Float32FromInt32(1),
	124: libc.Float32FromInt32(1),
	125: libc.Float32FromInt32(1),
	126: libc.Float32FromInt32(1),
	127: libc.Float32FromInt32(1),
	128: libc.Float32FromInt32(1),
	129: libc.Float32FromInt32(1),
	130: libc.Float32FromInt32(1),
	131: libc.Float32FromInt32(1),
	132: libc.Float32FromInt32(1),
	133: libc.Float32FromInt32(1),
	134: libc.Float32FromInt32(1),
	135: libc.Float32FromInt32(1),
	136: libc.Float32FromInt32(1),
	137: libc.Float32FromInt32(1),
	138: libc.Float32FromInt32(1),
	139: libc.Float32FromInt32(1),
	140: libc.Float32FromInt32(1),
	141: libc.Float32FromInt32(1),
	142: libc.Float32FromInt32(1),
	143: libc.Float32FromInt32(1),
	144: libc.Float32FromInt32(1),
	145: libc.Float32FromInt32(1),
	146: libc.Float32FromInt32(1),
	147: libc.Float32FromInt32(1),
	148: libc.Float32FromInt32(1),
	149: libc.Float32FromInt32(1),
	150: libc.Float32FromInt32(1),
	151: libc.Float32FromInt32(1),
	152: libc.Float32FromInt32(1),
	153: libc.Float32FromInt32(1),
	154: libc.Float32FromInt32(1),
	155: libc.Float32FromInt32(1),
	156: libc.Float32FromInt32(1),
	157: libc.Float32FromInt32(1),
	158: libc.Float32FromInt32(1),
	159: libc.Float32FromInt32(1),
	160: libc.Float32FromInt32(1),
	161: libc.Float32FromInt32(1),
	162: libc.Float32FromInt32(1),
	163: libc.Float32FromInt32(1),
	164: libc.Float32FromInt32(1),
	165: libc.Float32FromInt32(1),
	166: libc.Float32FromInt32(1),
	167: libc.Float32FromInt32(1),
	168: libc.Float32FromInt32(1),
	169: libc.Float32FromInt32(1),
	170: libc.Float32FromInt32(1),
	171: libc.Float32FromInt32(1),
	172: libc.Float32FromInt32(1),
	173: libc.Float32FromInt32(1),
	174: libc.Float32FromInt32(1),
	175: libc.Float32FromInt32(1),
	176: libc.Float32FromInt32(1),
	177: libc.Float32FromInt32(1),
	178: libc.Float32FromInt32(1),
	179: libc.Float32FromInt32(1),
	180: libc.Float32FromInt32(1),
	181: libc.Float32FromInt32(1),
	182: libc.Float32FromInt32(1),
	183: libc.Float32FromInt32(1),
	184: libc.Float32FromInt32(1),
	185: libc.Float32FromInt32(1),
	186: libc.Float32FromInt32(1),
	187: libc.Float32FromInt32(1),
	188: libc.Float32FromInt32(1),
	189: libc.Float32FromInt32(1),
	190: libc.Float32FromInt32(1),
	191: libc.Float32FromInt32(1),
	192: libc.Float32FromInt32(1),
	193: libc.Float32FromInt32(1),
	194: libc.Float32FromInt32(1),
	195: libc.Float32FromInt32(1),
	196: libc.Float32FromInt32(1),
	197: libc.Float32FromInt32(1),
	198: libc.Float32FromInt32(1),
	199: libc.Float32FromInt32(1),
	200: libc.Float32FromInt32(1),
	201: libc.Float32FromInt32(1),
	202: libc.Float32FromInt32(1),
	203: libc.Float32FromInt32(1),
	204: libc.Float32FromInt32(1),
	205: libc.Float32FromInt32(1),
	206: libc.Float32FromInt32(1),
	207: libc.Float32FromInt32(1),
	208: libc.Float32FromInt32(1),
	209: libc.Float32FromInt32(1),
	210: libc.Float32FromInt32(1),
	211: libc.Float32FromInt32(1),
	212: libc.Float32FromInt32(1),
	213: libc.Float32FromInt32(1),
	214: libc.Float32FromInt32(1),
	215: libc.Float32FromInt32(1),
	216: float32(0.98),
	217: float32(0.96),
	218: float32(0.94),
	219: float32(0.92),
	220: float32(0.9),
	221: float32(0.88),
	222: float32(0.86),
	223: float32(0.84),
	224: float32(0.82),
	225: float32(0.8),
	226: float32(0.78),
	227: float32(0.76),
	228: float32(0.74),
	229: float32(0.72),
	230: float32(0.7),
	231: float32(0.68),
	232: float32(0.66),
	233: float32(0.64),
	234: float32(0.62),
	235: float32(0.6),
	236: float32(0.58),
	237: float32(0.56),
	238: float32(0.54),
	239: float32(0.52),
	240: float32(0.5),
	241: float32(0.48),
	242: float32(0.46),
	243: float32(0.44),
	244: float32(0.42),
	245: float32(0.4),
	246: float32(0.38),
	247: float32(0.36),
	248: float32(0.34),
	249: float32(0.32),
	250: float32(0.3),
	251: float32(0.28),
	252: float32(0.26),
	253: float32(0.24),
	254: float32(0.22),
	255: float32(0.2),
	256: float32(0.18),
	257: float32(0.16),
	258: float32(0.14),
	259: float32(0.12),
	260: float32(0.1),
	261: float32(0.08),
	262: float32(0.06),
	263: float32(0.04),
	264: float32(0.02),
}

var golayGenerator = [12]int32{
	0:  int32(0x63a),
	1:  int32(0x31d),
	2:  int32(0x7b4),
	3:  int32(0x3da),
	4:  int32(0x1ed),
	5:  int32(0x6cc),
	6:  int32(0x366),
	7:  int32(0x1b3),
	8:  int32(0x6e3),
	9:  int32(0x54b),
	10: int32(0x49f),
	11: int32(0x475),
}

var golayMatrix = [2048]int32{
	15:   int32(72),
	23:   int32(2084),
	27:   int32(769),
	29:   int32(1024),
	30:   int32(144),
	31:   int32(2),
	39:   int32(72),
	43:   int32(72),
	45:   int32(72),
	46:   int32(72),
	47:   int32(72),
	51:   int32(16),
	53:   int32(1),
	54:   int32(1538),
	55:   int32(384),
	57:   int32(134),
	58:   int32(2048),
	59:   int32(1056),
	60:   int32(288),
	61:   int32(2576),
	62:   int32(5),
	63:   int32(72),
	71:   int32(1280),
	75:   int32(4),
	77:   int32(546),
	78:   int32(144),
	79:   int32(2049),
	83:   int32(66),
	85:   int32(1),
	86:   int32(144),
	87:   int32(520),
	89:   int32(2056),
	90:   int32(144),
	91:   int32(1056),
	92:   int32(144),
	93:   int32(324),
	94:   int32(144),
	95:   int32(144),
	99:   int32(2688),
	101:  int32(1),
	102:  int32(32),
	103:  int32(22),
	105:  int32(272),
	106:  int32(3),
	107:  int32(1056),
	108:  int32(3076),
	109:  int32(128),
	110:  int32(768),
	111:  int32(72),
	113:  int32(1),
	114:  int32(268),
	115:  int32(1056),
	116:  int32(1),
	117:  int32(1),
	118:  int32(2112),
	119:  int32(1),
	120:  int32(576),
	121:  int32(1056),
	122:  int32(1056),
	123:  int32(1056),
	124:  int32(10),
	125:  int32(1),
	126:  int32(144),
	127:  int32(1056),
	135:  int32(1280),
	139:  int32(160),
	141:  int32(21),
	142:  int32(2560),
	143:  int32(2),
	147:  int32(16),
	149:  int32(704),
	150:  int32(9),
	151:  int32(2),
	153:  int32(2056),
	154:  int32(1092),
	155:  int32(2),
	156:  int32(288),
	157:  int32(2),
	158:  int32(2),
	159:  int32(2),
	163:  int32(16),
	165:  int32(2050),
	166:  int32(132),
	167:  int32(545),
	169:  int32(1536),
	170:  int32(3),
	171:  int32(2308),
	172:  int32(288),
	173:  int32(128),
	174:  int32(1040),
	175:  int32(72),
	177:  int32(16),
	178:  int32(16),
	179:  int32(16),
	180:  int32(288),
	181:  int32(1036),
	182:  int32(2112),
	183:  int32(16),
	184:  int32(288),
	185:  int32(65),
	186:  int32(648),
	187:  int32(16),
	188:  int32(288),
	189:  int32(288),
	190:  int32(288),
	191:  int32(2),
	195:  int32(1280),
	197:  int32(1280),
	198:  int32(1280),
	199:  int32(1280),
	201:  int32(2056),
	202:  int32(3),
	203:  int32(592),
	204:  int32(64),
	205:  int32(128),
	206:  int32(44),
	207:  int32(1280),
	209:  int32(2056),
	210:  int32(544),
	211:  int32(133),
	212:  int32(6),
	213:  int32(48),
	214:  int32(2112),
	215:  int32(1280),
	216:  int32(2056),
	217:  int32(2056),
	218:  int32(256),
	219:  int32(2056),
	220:  int32(1537),
	221:  int32(2056),
	222:  int32(144),
	223:  int32(2),
	225:  int32(100),
	226:  int32(3),
	227:  int32(8),
	228:  int32(536),
	229:  int32(128),
	230:  int32(2112),
	231:  int32(1280),
	232:  int32(3),
	233:  int32(128),
	234:  int32(3),
	235:  int32(3),
	236:  int32(128),
	237:  int32(128),
	238:  int32(3),
	239:  int32(128),
	240:  int32(1152),
	241:  int32(770),
	242:  int32(2112),
	243:  int32(16),
	244:  int32(2112),
	245:  int32(1),
	246:  int32(2112),
	247:  int32(2112),
	248:  int32(20),
	249:  int32(2056),
	250:  int32(3),
	251:  int32(1056),
	252:  int32(288),
	253:  int32(128),
	254:  int32(2112),
	255:  int32(516),
	263:  int32(131),
	267:  int32(4),
	269:  int32(1024),
	270:  int32(2560),
	271:  int32(304),
	275:  int32(16),
	277:  int32(1024),
	278:  int32(320),
	279:  int32(520),
	281:  int32(1024),
	282:  int32(42),
	283:  int32(2240),
	284:  int32(1024),
	285:  int32(1024),
	286:  int32(5),
	287:  int32(1024),
	291:  int32(16),
	293:  int32(772),
	294:  int32(32),
	295:  int32(3072),
	297:  int32(2081),
	298:  int32(1408),
	299:  int32(514),
	300:  int32(18),
	301:  int32(128),
	302:  int32(5),
	303:  int32(72),
	305:  int32(16),
	306:  int32(16),
	307:  int32(16),
	308:  int32(2184),
	309:  int32(98),
	310:  int32(5),
	311:  int32(16),
	312:  int32(576),
	313:  int32(264),
	314:  int32(5),
	315:  int32(16),
	316:  int32(5),
	317:  int32(1024),
	318:  int32(5),
	319:  int32(5),
	323:  int32(4),
	325:  int32(2128),
	326:  int32(32),
	327:  int32(520),
	329:  int32(4),
	330:  int32(4),
	331:  int32(4),
	332:  int32(265),
	333:  int32(128),
	334:  int32(1090),
	335:  int32(4),
	337:  int32(416),
	338:  int32(3073),
	339:  int32(520),
	340:  int32(6),
	341:  int32(520),
	342:  int32(520),
	343:  int32(520),
	344:  int32(576),
	345:  int32(19),
	346:  int32(256),
	347:  int32(4),
	348:  int32(2080),
	349:  int32(1024),
	350:  int32(144),
	351:  int32(520),
	353:  int32(1034),
	354:  int32(32),
	355:  int32(321),
	356:  int32(32),
	357:  int32(128),
	358:  int32(32),
	359:  int32(32),
	360:  int32(576),
	361:  int32(128),
	362:  int32(2072),
	363:  int32(4),
	364:  int32(128),
	365:  int32(128),
	366:  int32(32),
	367:  int32(128),
	368:  int32(576),
	369:  int32(2052),
	370:  int32(130),
	371:  int32(16),
	372:  int32(1296),
	373:  int32(1),
	374:  int32(32),
	375:  int32(520),
	376:  int32(576),
	377:  int32(576),
	378:  int32(576),
	379:  int32(1056),
	380:  int32(576),
	381:  int32(128),
	382:  int32(5),
	383:  int32(2306),
	387:  int32(16),
	389:  int32(40),
	390:  int32(2560),
	391:  int32(68),
	393:  int32(322),
	394:  int32(2560),
	395:  int32(1033),
	396:  int32(2560),
	397:  int32(128),
	398:  int32(2560),
	399:  int32(2560),
	401:  int32(16),
	402:  int32(16),
	403:  int32(16),
	404:  int32(6),
	405:  int32(2305),
	406:  int32(1184),
	407:  int32(16),
	408:  int32(129),
	409:  int32(548),
	410:  int32(256),
	411:  int32(16),
	412:  int32(88),
	413:  int32(1024),
	414:  int32(2560),
	415:  int32(2),
	417:  int32(16),
	418:  int32(16),
	419:  int32(16),
	420:  int32(1089),
	421:  int32(128),
	422:  int32(266),
	423:  int32(16),
	424:  int32(12),
	425:  int32(128),
	426:  int32(96),
	427:  int32(16),
	428:  int32(128),
	429:  int32(128),
	430:  int32(2560),
	431:  int32(128),
	432:  int32(16),
	433:  int32(16),
	434:  int32(16),
	435:  int32(16),
	436:  int32(512),
	437:  int32(16),
	438:  int32(16),
	439:  int32(16),
	440:  int32(3074),
	441:  int32(16),
	442:  int32(16),
	443:  int32(16),
	444:  int32(288),
	445:  int32(128),
	446:  int32(5),
	447:  int32(16),
	449:  int32(513),
	450:  int32(200),
	451:  int32(2082),
	452:  int32(6),
	453:  int32(128),
	454:  int32(17),
	455:  int32(1280),
	456:  int32(1072),
	457:  int32(128),
	458:  int32(256),
	459:  int32(4),
	460:  int32(128),
	461:  int32(128),
	462:  int32(2560),
	463:  int32(128),
	464:  int32(6),
	465:  int32(1088),
	466:  int32(256),
	467:  int32(16),
	468:  int32(6),
	469:  int32(6),
	470:  int32(6),
	471:  int32(520),
	472:  int32(256),
	473:  int32(2056),
	474:  int32(256),
	475:  int32(256),
	476:  int32(6),
	477:  int32(128),
	478:  int32(256),
	479:  int32(97),
	480:  int32(2304),
	481:  int32(128),
	482:  int32(1540),
	483:  int32(16),
	484:  int32(128),
	485:  int32(128),
	486:  int32(32),
	487:  int32(128),
	488:  int32(128),
	489:  int32(128),
	490:  int32(3),
	491:  int32(128),
	492:  int32(128),
	493:  int32(128),
	494:  int32(128),
	495:  int32(128),
	496:  int32(41),
	497:  int32(16),
	498:  int32(16),
	499:  int32(16),
	500:  int32(6),
	501:  int32(128),
	502:  int32(2112),
	503:  int32(16),
	504:  int32(576),
	505:  int32(128),
	506:  int32(256),
	507:  int32(16),
	508:  int32(128),
	509:  int32(128),
	510:  int32(1032),
	511:  int32(128),
	519:  int32(528),
	523:  int32(160),
	525:  int32(1024),
	526:  int32(262),
	527:  int32(2049),
	531:  int32(66),
	533:  int32(1024),
	534:  int32(9),
	535:  int32(384),
	537:  int32(1024),
	538:  int32(2048),
	539:  int32(28),
	540:  int32(1024),
	541:  int32(1024),
	542:  int32(608),
	543:  int32(1024),
	547:  int32(1029),
	549:  int32(2050),
	550:  int32(32),
	551:  int32(384),
	553:  int32(272),
	554:  int32(2048),
	555:  int32(514),
	556:  int32(641),
	557:  int32(36),
	558:  int32(1040),
	559:  int32(72),
	561:  int32(552),
	562:  int32(2048),
	563:  int32(384),
	564:  int32(84),
	565:  int32(384),
	566:  int32(384),
	567:  int32(384),
	568:  int32(2048),
	569:  int32(65),
	570:  int32(2048),
	571:  int32(2048),
	572:  int32(10),
	573:  int32(1024),
	574:  int32(2048),
	575:  int32(384),
	579:  int32(66),
	581:  int32(140),
	582:  int32(32),
	583:  int32(2049),
	585:  int32(272),
	586:  int32(1544),
	587:  int32(2049),
	588:  int32(64),
	589:  int32(2049),
	590:  int32(2049),
	591:  int32(2049),
	593:  int32(66),
	594:  int32(66),
	595:  int32(66),
	596:  int32(2816),
	597:  int32(48),
	598:  int32(1028),
	599:  int32(66),
	600:  int32(37),
	601:  int32(640),
	602:  int32(256),
	603:  int32(66),
	604:  int32(10),
	605:  int32(1024),
	606:  int32(144),
	607:  int32(2049),
	609:  int32(272),
	610:  int32(32),
	611:  int32(8),
	612:  int32(32),
	613:  int32(1600),
	614:  int32(32),
	615:  int32(32),
	616:  int32(272),
	617:  int32(272),
	618:  int32(196),
	619:  int32(272),
	620:  int32(10),
	621:  int32(272),
	622:  int32(32),
	623:  int32(2049),
	624:  int32(1152),
	625:  int32(2052),
	626:  int32(529),
	627:  int32(66),
	628:  int32(10),
	629:  int32(1),
	630:  int32(32),
	631:  int32(384),
	632:  int32(10),
	633:  int32(272),
	634:  int32(2048),
	635:  int32(1056),
	636:  int32(10),
	637:  int32(10),
	638:  int32(10),
	639:  int32(516),
	643:  int32(160),
	645:  int32(2050),
	646:  int32(9),
	647:  int32(68),
	649:  int32(160),
	650:  int32(160),
	651:  int32(160),
	652:  int32(64),
	653:  int32(776),
	654:  int32(1040),
	655:  int32(160),
	657:  int32(260),
	658:  int32(9),
	659:  int32(3584),
	660:  int32(9),
	661:  int32(48),
	662:  int32(9),
	663:  int32(9),
	664:  int32(530),
	665:  int32(65),
	666:  int32(256),
	667:  int32(160),
	668:  int32(2180),
	669:  int32(1024),
	670:  int32(9),
	671:  int32(2),
	673:  int32(2050),
	674:  int32(832),
	675:  int32(8),
	676:  int32(2050),
	677:  int32(2050),
	678:  int32(1040),
	679:  int32(2050),
	680:  int32(12),
	681:  int32(65),
	682:  int32(1040),
	683:  int32(160),
	684:  int32(1040),
	685:  int32(2050),
	686:  int32(1040),
	687:  int32(1040),
	688:  int32(1152),
	689:  int32(65),
	690:  int32(38),
	691:  int32(16),
	692:  int32(512),
	693:  int32(2050),
	694:  int32(9),
	695:  int32(384),
	696:  int32(65),
	697:  int32(65),
	698:  int32(2048),
	699:  int32(65),
	700:  int32(288),
	701:  int32(65),
	702:  int32(1040),
	703:  int32(516),
	705:  int32(513),
	706:  int32(2068),
	707:  int32(8),
	708:  int32(64),
	709:  int32(48),
	710:  int32(642),
	711:  int32(1280),
	712:  int32(64),
	713:  int32(1030),
	714:  int32(256),
	715:  int32(160),
	716:  int32(64),
	717:  int32(64),
	718:  int32(64),
	719:  int32(2049),
	720:  int32(1152),
	721:  int32(48),
	722:  int32(256),
	723:  int32(66),
	724:  int32(48),
	725:  int32(48),
	726:  int32(9),
	727:  int32(48),
	728:  int32(256),
	729:  int32(2056),
	730:  int32(256),
	731:  int32(256),
	732:  int32(64),
	733:  int32(48),
	734:  int32(256),
	735:  int32(516),
	736:  int32(1152),
	737:  int32(8),
	738:  int32(8),
	739:  int32(8),
	740:  int32(261),
	741:  int32(2050),
	742:  int32(32),
	743:  int32(8),
	744:  int32(2592),
	745:  int32(272),
	746:  int32(3),
	747:  int32(8),
	748:  int32(64),
	749:  int32(128),
	750:  int32(1040),
	751:  int32(516),
	752:  int32(1152),
	753:  int32(1152),
	754:  int32(1152),
	755:  int32(8),
	756:  int32(1152),
	757:  int32(48),
	758:  int32(2112),
	759:  int32(516),
	760:  int32(1152),
	761:  int32(65),
	762:  int32(256),
	763:  int32(516),
	764:  int32(10),
	765:  int32(516),
	766:  int32(516),
	767:  int32(516),
	771:  int32(2312),
	773:  int32(1024),
	774:  int32(32),
	775:  int32(68),
	777:  int32(1024),
	778:  int32(81),
	779:  int32(514),
	780:  int32(1024),
	781:  int32(1024),
	782:  int32(136),
	783:  int32(1024),
	785:  int32(1024),
	786:  int32(644),
	787:  int32(33),
	788:  int32(1024),
	789:  int32(1024),
	790:  int32(2066),
	791:  int32(1024),
	792:  int32(1024),
	793:  int32(1024),
	794:  int32(256),
	795:  int32(1024),
	796:  int32(1024),
	797:  int32(1024),
	798:  int32(1024),
	799:  int32(1024),
	801:  int32(192),
	802:  int32(32),
	803:  int32(514),
	804:  int32(32),
	805:  int32(25),
	806:  int32(32),
	807:  int32(32),
	808:  int32(12),
	809:  int32(514),
	810:  int32(514),
	811:  int32(514),
	812:  int32(2368),
	813:  int32(1024),
	814:  int32(32),
	815:  int32(514),
	816:  int32(259),
	817:  int32(2052),
	818:  int32(1096),
	819:  int32(16),
	820:  int32(512),
	821:  int32(1024),
	822:  int32(32),
	823:  int32(384),
	824:  int32(176),
	825:  int32(1024),
	826:  int32(2048),
	827:  int32(514),
	828:  int32(1024),
	829:  int32(1024),
	830:  int32(5),
	831:  int32(1024),
	833:  int32(513),
	834:  int32(32),
	835:  int32(1168),
	836:  int32(32),
	837:  int32(258),
	838:  int32(32),
	839:  int32(32),
	840:  int32(2178),
	841:  int32(104),
	842:  int32(256),
	843:  int32(4),
	844:  int32(532),
	845:  int32(1024),
	846:  int32(32),
	847:  int32(2049),
	848:  int32(24),
	849:  int32(2052),
	850:  int32(256),
	851:  int32(66),
	852:  int32(193),
	853:  int32(1024),
	854:  int32(32),
	855:  int32(520),
	856:  int32(256),
	857:  int32(1024),
	858:  int32(256),
	859:  int32(256),
	860:  int32(1024),
	861:  int32(1024),
	862:  int32(256),
	863:  int32(1024),
	864:  int32(32),
	865:  int32(2052),
	866:  int32(32),
	867:  int32(32),
	868:  int32(32),
	869:  int32(32),
	870:  int32(32),
	871:  int32(32),
	872:  int32(1025),
	873:  int32(272),
	874:  int32(32),
	875:  int32(514),
	876:  int32(32),
	877:  int32(128),
	878:  int32(32),
	879:  int32(32),
	880:  int32(2052),
	881:  int32(2052),
	882:  int32(32),
	883:  int32(2052),
	884:  int32(32),
	885:  int32(2052),
	886:  int32(32),
	887:  int32(32),
	888:  int32(576),
	889:  int32(2052),
	890:  int32(256),
	891:  int32(137),
	892:  int32(10),
	893:  int32(1024),
	894:  int32(32),
	895:  int32(80),
	897:  int32(513),
	898:  int32(1026),
	899:  int32(68),
	900:  int32(400),
	901:  int32(68),
	902:  int32(68),
	903:  int32(68),
	904:  int32(12),
	905:  int32(2064),
	906:  int32(256),
	907:  int32(160),
	908:  int32(35),
	909:  int32(1024),
	910:  int32(2560),
	911:  int32(68),
	912:  int32(2144),
	913:  int32(138),
	914:  int32(256),
	915:  int32(16),
	916:  int32(512),
	917:  int32(1024),
	918:  int32(9),
	919:  int32(68),
	920:  int32(256),
	921:  int32(1024),
	922:  int32(256),
	923:  int32(256),
	924:  int32(1024),
	925:  int32(1024),
	926:  int32(256),
	927:  int32(1024),
	928:  int32(12),
	929:  int32(1312),
	930:  int32(2177),
	931:  int32(16),
	932:  int32(512),
	933:  int32(2050),
	934:  int32(32),
	935:  int32(68),
	936:  int32(12),
	937:  int32(12),
	938:  int32(12),
	939:  int32(514),
	940:  int32(12),
	941:  int32(128),
	942:  int32(1040),
	943:  int32(257),
	944:  int32(512),
	945:  int32(16),
	946:  int32(16),
	947:  int32(16),
	948:  int32(512),
	949:  int32(512),
	950:  int32(512),
	951:  int32(16),
	952:  int32(12),
	953:  int32(65),
	954:  int32(256),
	955:  int32(16),
	956:  int32(512),
	957:  int32(1024),
	958:  int32(194),
	959:  int32(2088),
	960:  int32(513),
	961:  int32(513),
	962:  int32(256),
	963:  int32(513),
	964:  int32(3080),
	965:  int32(513),
	966:  int32(32),
	967:  int32(68),
	968:  int32(256),
	969:  int32(513),
	970:  int32(256),
	971:  int32(256),
	972:  int32(64),
	973:  int32(128),
	974:  int32(256),
	975:  int32(26),
	976:  int32(256),
	977:  int32(513),
	978:  int32(256),
	979:  int32(256),
	980:  int32(6),
	981:  int32(48),
	982:  int32(256),
	983:  int32(2176),
	984:  int32(256),
	985:  int32(256),
	986:  int32(256),
	987:  int32(256),
	988:  int32(256),
	989:  int32(1024),
	990:  int32(256),
	991:  int32(256),
	992:  int32(82),
	993:  int32(513),
	994:  int32(32),
	995:  int32(8),
	996:  int32(32),
	997:  int32(128),
	998:  int32(32),
	999:  int32(32),
	1000: int32(12),
	1001: int32(128),
	1002: int32(256),
	1003: int32(3136),
	1004: int32(128),
	1005: int32(128),
	1006: int32(32),
	1007: int32(128),
	1008: int32(1152),
	1009: int32(2052),
	1010: int32(256),
	1011: int32(16),
	1012: int32(512),
	1013: int32(328),
	1014: int32(32),
	1015: int32(1027),
	1016: int32(256),
	1017: int32(34),
	1018: int32(256),
	1019: int32(256),
	1020: int32(2065),
	1021: int32(128),
	1022: int32(256),
	1023: int32(516),
	1031: int32(528),
	1035: int32(4),
	1037: int32(2432),
	1038: int32(1057),
	1039: int32(2),
	1043: int32(1160),
	1045: int32(1),
	1046: int32(320),
	1047: int32(2),
	1049: int32(112),
	1050: int32(2048),
	1051: int32(2),
	1052: int32(524),
	1053: int32(2),
	1054: int32(2),
	1055: int32(2),
	1059: int32(290),
	1061: int32(1),
	1062: int32(132),
	1063: int32(3072),
	1065: int32(1536),
	1066: int32(2048),
	1067: int32(145),
	1068: int32(18),
	1069: int32(36),
	1070: int32(768),
	1071: int32(72),
	1073: int32(1),
	1074: int32(2048),
	1075: int32(580),
	1076: int32(1),
	1077: int32(1),
	1078: int32(56),
	1079: int32(1),
	1080: int32(2048),
	1081: int32(264),
	1082: int32(2048),
	1083: int32(2048),
	1084: int32(1216),
	1085: int32(1),
	1086: int32(2048),
	1087: int32(2),
	1091: int32(4),
	1093: int32(1),
	1094: int32(2058),
	1095: int32(224),
	1097: int32(4),
	1098: int32(4),
	1099: int32(4),
	1100: int32(64),
	1101: int32(1048),
	1102: int32(768),
	1103: int32(4),
	1105: int32(1),
	1106: int32(544),
	1107: int32(2320),
	1108: int32(1),
	1109: int32(1),
	1110: int32(1028),
	1111: int32(1),
	1112: int32(1282),
	1113: int32(640),
	1114: int32(73),
	1115: int32(4),
	1116: int32(2080),
	1117: int32(1),
	1118: int32(144),
	1119: int32(2),
	1121: int32(1),
	1122: int32(1104),
	1123: int32(8),
	1124: int32(1),
	1125: int32(1),
	1126: int32(768),
	1127: int32(1),
	1128: int32(168),
	1129: int32(2114),
	1130: int32(768),
	1131: int32(4),
	1132: int32(768),
	1133: int32(1),
	1134: int32(768),
	1135: int32(768),
	1136: int32(1),
	1137: int32(1),
	1138: int32(130),
	1139: int32(1),
	1140: int32(1),
	1141: int32(1),
	1142: int32(1),
	1143: int32(1),
	1144: int32(20),
	1145: int32(1),
	1146: int32(2048),
	1147: int32(1056),
	1148: int32(1),
	1149: int32(1),
	1150: int32(768),
	1151: int32(1),
	1155: int32(2113),
	1157: int32(40),
	1158: int32(132),
	1159: int32(2),
	1161: int32(1536),
	1162: int32(280),
	1163: int32(2),
	1164: int32(64),
	1165: int32(2),
	1166: int32(2),
	1167: int32(2),
	1169: int32(260),
	1170: int32(544),
	1171: int32(2),
	1172: int32(3088),
	1173: int32(2),
	1174: int32(2),
	1175: int32(2),
	1176: int32(129),
	1177: int32(2),
	1178: int32(2),
	1179: int32(2),
	1180: int32(2),
	1181: int32(2),
	1182: int32(2),
	1183: int32(2),
	1185: int32(1536),
	1186: int32(132),
	1187: int32(8),
	1188: int32(132),
	1189: int32(336),
	1190: int32(132),
	1191: int32(132),
	1192: int32(1536),
	1193: int32(1536),
	1194: int32(96),
	1195: int32(1536),
	1196: int32(2057),
	1197: int32(1536),
	1198: int32(132),
	1199: int32(2),
	1200: int32(74),
	1201: int32(2208),
	1202: int32(1281),
	1203: int32(16),
	1204: int32(512),
	1205: int32(1),
	1206: int32(132),
	1207: int32(2),
	1208: int32(20),
	1209: int32(1536),
	1210: int32(2048),
	1211: int32(2),
	1212: int32(288),
	1213: int32(2),
	1214: int32(2),
	1215: int32(2),
	1217: int32(146),
	1218: int32(544),
	1219: int32(8),
	1220: int32(64),
	1221: int32(2564),
	1222: int32(17),
	1223: int32(1280),
	1224: int32(64),
	1225: int32(289),
	1226: int32(3200),
	1227: int32(4),
	1228: int32(64),
	1229: int32(64),
	1230: int32(64),
	1231: int32(2),
	1232: int32(544),
	1233: int32(1088),
	1234: int32(544),
	1235: int32(544),
	1236: int32(392),
	1237: int32(1),
	1238: int32(544),
	1239: int32(2),
	1240: int32(20),
	1241: int32(2056),
	1242: int32(544),
	1243: int32(2),
	1244: int32(64),
	1245: int32(2),
	1246: int32(2),
	1247: int32(2),
	1248: int32(2304),
	1249: int32(8),
	1250: int32(8),
	1251: int32(8),
	1252: int32(1058),
	1253: int32(1),
	1254: int32(132),
	1255: int32(8),
	1256: int32(20),
	1257: int32(1536),
	1258: int32(3),
	1259: int32(8),
	1260: int32(64),
	1261: int32(128),
	1262: int32(768),
	1263: int32(2096),
	1264: int32(20),
	1265: int32(1),
	1266: int32(544),
	1267: int32(8),
	1268: int32(1),
	1269: int32(1),
	1270: int32(2112),
	1271: int32(1),
	1272: int32(20),
	1273: int32(20),
	1274: int32(20),
	1275: int32(448),
	1276: int32(20),
	1277: int32(1),
	1278: int32(1032),
	1279: int32(2),
	1283: int32(4),
	1285: int32(40),
	1286: int32(320),
	1287: int32(3072),
	1289: int32(4),
	1290: int32(4),
	1291: int32(4),
	1292: int32(18),
	1293: int32(577),
	1294: int32(136),
	1295: int32(4),
	1297: int32(2562),
	1298: int32(320),
	1299: int32(33),
	1300: int32(320),
	1301: int32(148),
	1302: int32(320),
	1303: int32(320),
	1304: int32(129),
	1305: int32(264),
	1306: int32(1552),
	1307: int32(4),
	1308: int32(2080),
	1309: int32(1024),
	1310: int32(320),
	1311: int32(2),
	1313: int32(192),
	1314: int32(521),
	1315: int32(3072),
	1316: int32(18),
	1317: int32(3072),
	1318: int32(3072),
	1319: int32(3072),
	1320: int32(18),
	1321: int32(264),
	1322: int32(96),
	1323: int32(4),
	1324: int32(18),
	1325: int32(18),
	1326: int32(18),
	1327: int32(3072),
	1328: int32(1060),
	1329: int32(264),
	1330: int32(130),
	1331: int32(16),
	1332: int32(512),
	1333: int32(1),
	1334: int32(320),
	1335: int32(3072),
	1336: int32(264),
	1337: int32(264),
	1338: int32(2048),
	1339: int32(264),
	1340: int32(18),
	1341: int32(264),
	1342: int32(5),
	1343: int32(672),
	1345: int32(4),
	1346: int32(4),
	1347: int32(4),
	1348: int32(1664),
	1349: int32(258),
	1350: int32(17),
	1351: int32(4),
	1352: int32(4),
	1353: int32(4),
	1354: int32(4),
	1355: int32(4),
	1356: int32(2080),
	1357: int32(4),
	1358: int32(4),
	1359: int32(4),
	1360: int32(24),
	1361: int32(1088),
	1362: int32(130),
	1363: int32(4),
	1364: int32(2080),
	1365: int32(1),
	1366: int32(320),
	1367: int32(520),
	1368: int32(2080),
	1369: int32(4),
	1370: int32(4),
	1371: int32(4),
	1372: int32(2080),
	1373: int32(2080),
	1374: int32(2080),
	1375: int32(4),
	1376: int32(2304),
	1377: int32(560),
	1378: int32(130),
	1379: int32(4),
	1380: int32(76),
	1381: int32(1),
	1382: int32(32),
	1383: int32(3072),
	1384: int32(1025),
	1385: int32(4),
	1386: int32(4),
	1387: int32(4),
	1388: int32(18),
	1389: int32(128),
	1390: int32(768),
	1391: int32(4),
	1392: int32(130),
	1393: int32(1),
	1394: int32(130),
	1395: int32(130),
	1396: int32(1),
	1397: int32(1),
	1398: int32(130),
	1399: int32(1),
	1400: int32(576),
	1401: int32(264),
	1402: int32(130),
	1403: int32(4),
	1404: int32(2080),
	1405: int32(1),
	1406: int32(1032),
	1407: int32(80),
	1409: int32(40),
	1410: int32(1026),
	1411: int32(896),
	1412: int32(40),
	1413: int32(40),
	1414: int32(17),
	1415: int32(40),
	1416: int32(129),
	1417: int32(2064),
	1418: int32(96),
	1419: int32(4),
	1420: int32(1284),
	1421: int32(40),
	1422: int32(2560),
	1423: int32(2),
	1424: int32(129),
	1425: int32(1088),
	1426: int32(2060),
	1427: int32(16),
	1428: int32(512),
	1429: int32(40),
	1430: int32(320),
	1431: int32(2),
	1432: int32(129),
	1433: int32(129),
	1434: int32(129),
	1435: int32(2),
	1436: int32(129),
	1437: int32(2),
	1438: int32(2),
	1439: int32(2),
	1440: int32(2304),
	1441: int32(7),
	1442: int32(96),
	1443: int32(16),
	1444: int32(512),
	1445: int32(40),
	1446: int32(132),
	1447: int32(3072),
	1448: int32(96),
	1449: int32(1536),
	1450: int32(96),
	1451: int32(96),
	1452: int32(18),
	1453: int32(128),
	1454: int32(96),
	1455: int32(257),
	1456: int32(512),
	1457: int32(16),
	1458: int32(16),
	1459: int32(16),
	1460: int32(512),
	1461: int32(512),
	1462: int32(512),
	1463: int32(16),
	1464: int32(129),
	1465: int32(264),
	1466: int32(96),
	1467: int32(16),
	1468: int32(512),
	1469: int32(2116),
	1470: int32(1032),
	1471: int32(2),
	1472: int32(2304),
	1473: int32(1088),
	1474: int32(17),
	1475: int32(4),
	1476: int32(17),
	1477: int32(40),
	1478: int32(17),
	1479: int32(17),
	1480: int32(522),
	1481: int32(4),
	1482: int32(4),
	1483: int32(4),
	1484: int32(64),
	1485: int32(128),
	1486: int32(17),
	1487: int32(4),
	1488: int32(1088),
	1489: int32(1088),
	1490: int32(544),
	1491: int32(1088),
	1492: int32(6),
	1493: int32(1088),
	1494: int32(17),
	1495: int32(2176),
	1496: int32(129),
	1497: int32(1088),
	1498: int32(256),
	1499: int32(4),
	1500: int32(2080),
	1501: int32(784),
	1502: int32(1032),
	1503: int32(2),
	1504: int32(2304),
	1505: int32(2304),
	1506: int32(2304),
	1507: int32(8),
	1508: int32(2304),
	1509: int32(128),
	1510: int32(17),
	1511: int32(578),
	1512: int32(2304),
	1513: int32(128),
	1514: int32(96),
	1515: int32(4),
	1516: int32(128),
	1517: int32(128),
	1518: int32(1032),
	1519: int32(128),
	1520: int32(2304),
	1521: int32(1088),
	1522: int32(130),
	1523: int32(16),
	1524: int32(512),
	1525: int32(1),
	1526: int32(1032),
	1527: int32(292),
	1528: int32(20),
	1529: int32(34),
	1530: int32(1032),
	1531: int32(2561),
	1532: int32(1032),
	1533: int32(128),
	1534: int32(1032),
	1535: int32(1032),
	1539: int32(528),
	1541: int32(528),
	1542: int32(528),
	1543: int32(528),
	1545: int32(11),
	1546: int32(2048),
	1547: int32(1344),
	1548: int32(64),
	1549: int32(36),
	1550: int32(136),
	1551: int32(528),
	1553: int32(260),
	1554: int32(2048),
	1555: int32(33),
	1556: int32(162),
	1557: int32(2120),
	1558: int32(1028),
	1559: int32(528),
	1560: int32(2048),
	1561: int32(640),
	1562: int32(2048),
	1563: int32(2048),
	1564: int32(273),
	1565: int32(1024),
	1566: int32(2048),
	1567: int32(2),
	1569: int32(192),
	1570: int32(2048),
	1571: int32(8),
	1572: int32(1288),
	1573: int32(36),
	1574: int32(67),
	1575: int32(528),
	1576: int32(2048),
	1577: int32(36),
	1578: int32(2048),
	1579: int32(2048),
	1580: int32(36),
	1581: int32(36),
	1582: int32(2048),
	1583: int32(36),
	1584: int32(2048),
	1585: int32(1042),
	1586: int32(2048),
	1587: int32(2048),
	1588: int32(512),
	1589: int32(1),
	1590: int32(2048),
	1591: int32(384),
	1592: int32(2048),
	1593: int32(2048),
	1594: int32(2048),
	1595: int32(2048),
	1596: int32(2048),
	1597: int32(36),
	1598: int32(2048),
	1599: int32(2048),
	1601: int32(3104),
	1602: int32(385),
	1603: int32(8),
	1604: int32(64),
	1605: int32(258),
	1606: int32(1028),
	1607: int32(528),
	1608: int32(64),
	1609: int32(640),
	1610: int32(50),
	1611: int32(4),
	1612: int32(64),
	1613: int32(64),
	1614: int32(64),
	1615: int32(2049),
	1616: int32(24),
	1617: int32(640),
	1618: int32(1028),
	1619: int32(66),
	1620: int32(1028),
	1621: int32(1),
	1622: int32(1028),
	1623: int32(1028),
	1624: int32(640),
	1625: int32(640),
	1626: int32(2048),
	1627: int32(640),
	1628: int32(64),
	1629: int32(640),
	1630: int32(1028),
	1631: int32(296),
	1632: int32(518),
	1633: int32(8),
	1634: int32(8),
	1635: int32(8),
	1636: int32(2192),
	1637: int32(1),
	1638: int32(32),
	1639: int32(8),
	1640: int32(1025),
	1641: int32(272),
	1642: int32(2048),
	1643: int32(8),
	1644: int32(64),
	1645: int32(36),
	1646: int32(768),
	1647: int32(1154),
	1648: int32(352),
	1649: int32(1),
	1650: int32(2048),
	1651: int32(8),
	1652: int32(1),
	1653: int32(1),
	1654: int32(1028),
	1655: int32(1),
	1656: int32(2048),
	1657: int32(640),
	1658: int32(2048),
	1659: int32(2048),
	1660: int32(10),
	1661: int32(1),
	1662: int32(2048),
	1663: int32(80),
	1665: int32(260),
	1666: int32(1026),
	1667: int32(8),
	1668: int32(64),
	1669: int32(1153),
	1670: int32(2336),
	1671: int32(528),
	1672: int32(64),
	1673: int32(2064),
	1674: int32(517),
	1675: int32(160),
	1676: int32(64),
	1677: int32(64),
	1678: int32(64),
	1679: int32(2),
	1680: int32(260),
	1681: int32(260),
	1682: int32(208),
	1683: int32(260),
	1684: int32(512),
	1685: int32(260),
	1686: int32(9),
	1687: int32(2),
	1688: int32(1064),
	1689: int32(260),
	1690: int32(2048),
	1691: int32(2),
	1692: int32(64),
	1693: int32(2),
	1694: int32(2),
	1695: int32(2),
	1696: int32(49),
	1697: int32(8),
	1698: int32(8),
	1699: int32(8),
	1700: int32(512),
	1701: int32(2050),
	1702: int32(132),
	1703: int32(8),
	1704: int32(386),
	1705: int32(1536),
	1706: int32(2048),
	1707: int32(8),
	1708: int32(64),
	1709: int32(36),
	1710: int32(1040),
	1711: int32(257),
	1712: int32(512),
	1713: int32(260),
	1714: int32(2048),
	1715: int32(8),
	1716: int32(512),
	1717: int32(512),
	1718: int32(512),
	1719: int32(1120),
	1720: int32(2048),
	1721: int32(65),
	1722: int32(2048),
	1723: int32(2048),
	1724: int32(512),
	1725: int32(152),
	1726: int32(2048),
	1727: int32(2),
	1728: int32(64),
	1729: int32(8),
	1730: int32(8),
	1731: int32(8),
	1732: int32(64),
	1733: int32(64),
	1734: int32(64),
	1735: int32(8),
	1736: int32(64),
	1737: int32(64),
	1738: int32(64),
	1739: int32(8),
	1740: int32(64),
	1741: int32(64),
	1742: int32(64),
	1743: int32(64),
	1744: int32(2051),
	1745: int32(260),
	1746: int32(544),
	1747: int32(8),
	1748: int32(64),
	1749: int32(48),
	1750: int32(1028),
	1751: int32(2176),
	1752: int32(64),
	1753: int32(640),
	1754: int32(256),
	1755: int32(1041),
	1756: int32(64),
	1757: int32(64),
	1758: int32(64),
	1759: int32(2),
	1760: int32(8),
	1761: int32(8),
	1762: int32(8),
	1763: int32(8),
	1764: int32(64),
	1765: int32(8),
	1766: int32(8),
	1767: int32(8),
	1768: int32(64),
	1769: int32(8),
	1770: int32(8),
	1771: int32(8),
	1772: int32(64),
	1773: int32(64),
	1774: int32(64),
	1775: int32(8),
	1776: int32(1152),
	1777: int32(8),
	1778: int32(8),
	1779: int32(8),
	1780: int32(512),
	1781: int32(1),
	1782: int32(274),
	1783: int32(8),
	1784: int32(20),
	1785: int32(34),
	1786: int32(2048),
	1787: int32(8),
	1788: int32(64),
	1789: int32(3328),
	1790: int32(161),
	1791: int32(516),
	1793: int32(192),
	1794: int32(1026),
	1795: int32(33),
	1796: int32(2053),
	1797: int32(258),
	1798: int32(136),
	1799: int32(528),
	1800: int32(800),
	1801: int32(2064),
	1802: int32(136),
	1803: int32(4),
	1804: int32(136),
	1805: int32(1024),
	1806: int32(136),
	1807: int32(136),
	1808: int32(24),
	1809: int32(33),
	1810: int32(33),
	1811: int32(33),
	1812: int32(512),
	1813: int32(1024),
	1814: int32(320),
	1815: int32(33),
	1816: int32(70),
	1817: int32(1024),
	1818: int32(2048),
	1819: int32(33),
	1820: int32(1024),
	1821: int32(1024),
	1822: int32(136),
	1823: int32(1024),
	1824: int32(192),
	1825: int32(192),
	1826: int32(276),
	1827: int32(192),
	1828: int32(512),
	1829: int32(192),
	1830: int32(32),
	1831: int32(3072),
	1832: int32(1025),
	1833: int32(192),
	1834: int32(2048),
	1835: int32(514),
	1836: int32(18),
	1837: int32(36),
	1838: int32(136),
	1839: int32(257),
	1840: int32(512),
	1841: int32(192),
	1842: int32(2048),
	1843: int32(33),
	1844: int32(512),
	1845: int32(512),
	1846: int32(512),
	1847: int32(14),
	1848: int32(2048),
	1849: int32(264),
	1850: int32(2048),
	1851: int32(2048),
	1852: int32(512),
	1853: int32(1024),
	1854: int32(2048),
	1855: int32(80),
	1856: int32(24),
	1857: int32(258),
	1858: int32(2624),
	1859: int32(4),
	1860: int32(258),
	1861: int32(258),
	1862: int32(32),
	1863: int32(258),
	1864: int32(1025),
	1865: int32(4),
	1866: int32(4),
	1867: int32(4),
	1868: int32(64),
	1869: int32(258),
	1870: int32(136),
	1871: int32(4),
	1872: int32(24),
	1873: int32(24),
	1874: int32(24),
	1875: int32(33),
	1876: int32(24),
	1877: int32(258),
	1878: int32(1028),
	1879: int32(2176),
	1880: int32(24),
	1881: int32(640),
	1882: int32(256),
	1883: int32(4),
	1884: int32(2080),
	1885: int32(1024),
	1886: int32(515),
	1887: int32(80),
	1888: int32(1025),
	1889: int32(192),
	1890: int32(32),
	1891: int32(8),
	1892: int32(32),
	1893: int32(258),
	1894: int32(32),
	1895: int32(32),
	1896: int32(1025),
	1897: int32(1025),
	1898: int32(1025),
	1899: int32(4),
	1900: int32(1025),
	1901: int32(2568),
	1902: int32(32),
	1903: int32(80),
	1904: int32(24),
	1905: int32(2052),
	1906: int32(130),
	1907: int32(1792),
	1908: int32(512),
	1909: int32(1),
	1910: int32(32),
	1911: int32(80),
	1912: int32(1025),
	1913: int32(34),
	1914: int32(2048),
	1915: int32(80),
	1916: int32(388),
	1917: int32(80),
	1918: int32(80),
	1919: int32(80),
	1920: int32(1026),
	1921: int32(2064),
	1922: int32(1026),
	1923: int32(1026),
	1924: int32(512),
	1925: int32(40),
	1926: int32(1026),
	1927: int32(68),
	1928: int32(2064),
	1929: int32(2064),
	1930: int32(1026),
	1931: int32(2064),
	1932: int32(64),
	1933: int32(2064),
	1934: int32(136),
	1935: int32(257),
	1936: int32(512),
	1937: int32(260),
	1938: int32(1026),
	1939: int32(33),
	1940: int32(512),
	1941: int32(512),
	1942: int32(512),
	1943: int32(2176),
	1944: int32(129),
	1945: int32(2064),
	1946: int32(256),
	1947: int32(584),
	1948: int32(512),
	1949: int32(1024),
	1950: int32(52),
	1951: int32(2),
	1952: int32(512),
	1953: int32(192),
	1954: int32(1026),
	1955: int32(8),
	1956: int32(512),
	1957: int32(512),
	1958: int32(512),
	1959: int32(257),
	1960: int32(12),
	1961: int32(2064),
	1962: int32(96),
	1963: int32(257),
	1964: int32(512),
	1965: int32(257),
	1966: int32(257),
	1967: int32(257),
	1968: int32(512),
	1969: int32(512),
	1970: int32(512),
	1971: int32(16),
	1972: int32(512),
	1973: int32(512),
	1974: int32(512),
	1975: int32(512),
	1976: int32(512),
	1977: int32(34),
	1978: int32(2048),
	1979: int32(1156),
	1980: int32(512),
	1981: int32(512),
	1982: int32(512),
	1983: int32(257),
	1984: int32(164),
	1985: int32(513),
	1986: int32(1026),
	1987: int32(8),
	1988: int32(64),
	1989: int32(258),
	1990: int32(17),
	1991: int32(2176),
	1992: int32(64),
	1993: int32(2064),
	1994: int32(256),
	1995: int32(4),
	1996: int32(64),
	1997: int32(64),
	1998: int32(64),
	1999: int32(1568),
	2000: int32(24),
	2001: int32(1088),
	2002: int32(256),
	2003: int32(2176),
	2004: int32(512),
	2005: int32(2176),
	2006: int32(2176),
	2007: int32(2176),
	2008: int32(256),
	2009: int32(34),
	2010: int32(256),
	2011: int32(256),
	2012: int32(64),
	2013: int32(13),
	2014: int32(256),
	2015: int32(2176),
	2016: int32(2304),
	2017: int32(8),
	2018: int32(8),
	2019: int32(8),
	2020: int32(512),
	2021: int32(1044),
	2022: int32(32),
	2023: int32(8),
	2024: int32(1025),
	2025: int32(34),
	2026: int32(656),
	2027: int32(8),
	2028: int32(64),
	2029: int32(128),
	2030: int32(2054),
	2031: int32(257),
	2032: int32(512),
	2033: int32(34),
	2034: int32(69),
	2035: int32(8),
	2036: int32(512),
	2037: int32(512),
	2038: int32(512),
	2039: int32(2176),
	2040: int32(34),
	2041: int32(34),
	2042: int32(256),
	2043: int32(34),
	2044: int32(512),
	2045: int32(34),
	2046: int32(1032),
	2047: int32(80),
}

var hammingGenerator = [4]int32{
	0: int32(0x7f08),
	1: int32(0x78e4),
	2: int32(0x66d2),
	3: int32(0x55b1),
}

var hammingMatrix = [16]int32{
	1:  int32(0x1),
	2:  int32(0x2),
	3:  int32(0x4),
	4:  int32(0x8),
	5:  int32(0x10),
	6:  int32(0x20),
	7:  int32(0x40),
	8:  int32(0x80),
	9:  int32(0x100),
	10: int32(0x200),
	11: int32(0x400),
	12: int32(0x800),
	13: int32(0x1000),
	14: int32(0x2000),
	15: int32(0x4000),
}

var imbe7100x4400hammingGenerator = [4]int32{
	0: int32(0x7ac8),
	1: int32(0x3d64),
	2: int32(0x1eb2),
	3: int32(0x7591),
}

var __ccgo_ts = (*reflect.StringHeader)(unsafe.Pointer(&__ccgo_ts1)).Data

var __ccgo_ts1 = "%i\x00 \x00ambe_fr c0: \x00ambe_fr c1: \x00ambe_fr c2: \x00ambe_fr c3: \x00%s\x001.3.0\x00\nmbelib: Error - uvquality must be within the range 1 - 64, setting to default value of 3\n\x00"

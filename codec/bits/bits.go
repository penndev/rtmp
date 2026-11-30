package bits

import "errors"

// Reader reads an RBSP. The error sticks so the caller can finish the syntax and check once.
type Reader struct {
	buf []byte
	i   int
	err error
}

func New(b []byte) *Reader {
	return &Reader{buf: b}
}

func (r *Reader) U(n int) uint32 {
	if r.err != nil {
		return 0
	}
	if n < 1 || n > 32 || r.i+n > len(r.buf)*8 {
		r.err = errors.New("bits: truncated")
		return 0
	}
	var v uint64
	for k := 0; k < n; k++ {
		v = v<<1 | uint64((r.buf[r.i/8]>>(7-uint(r.i%8)))&1)
		r.i++
	}
	return uint32(v)
}

func (r *Reader) UE() uint32 {
	zeros := 0
	for r.err == nil && r.U(1) == 0 {
		zeros++
		if zeros > 31 {
			r.err = errors.New("bits: exp-golomb")
			return 0
		}
	}
	if r.err != nil || zeros == 0 {
		return 0
	}
	return (1 << zeros) - 1 + r.U(zeros)
}

func (r *Reader) SE() int32 {
	v := r.UE()
	if v&1 == 0 {
		return -int32(v / 2)
	}
	return int32((v + 1) / 2)
}

func (r *Reader) Err() error { return r.err }

// Fail sticks err unless a read already failed.
func (r *Reader) Fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *Reader) Aligned() bool { return r.i%8 == 0 }

func (r *Reader) Empty() bool { return r.i >= len(r.buf)*8 }

// More is more_rbsp_data(): a bit remains that is not rbsp_trailing_bits.
func (r *Reader) More() bool {
	if r.err != nil || r.i >= len(r.buf)*8 {
		return false
	}
	for i := r.i; i < len(r.buf)*8; i++ {
		bit := (r.buf[i/8] >> (7 - uint(i%8))) & 1
		if i == r.i {
			if bit == 0 {
				return true
			}
			continue
		}
		if bit != 0 {
			return true
		}
	}
	return false
}

// RBSP removes emulation_prevention_three_byte sequences.
func RBSP(nal []byte) []byte {
	out := make([]byte, 0, len(nal))
	for i := 0; i < len(nal); i++ {
		if i+2 < len(nal) && nal[i] == 0 && nal[i+1] == 0 && nal[i+2] == 3 {
			out = append(out, 0, 0)
			i += 2
			continue
		}
		out = append(out, nal[i])
	}
	return out
}

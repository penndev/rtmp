package h264

import (
	"errors"

	"github.com/penndev/rtmp/codec/bits"
)

// SeqParameterSet is seq_parameter_set_data() (T-REC-H.264 7.3.2.1.1).
// chroma_format_idc and the bit depths are the inferred values when the profile omits them.
type SeqParameterSet struct {
	ProfileIDC         byte
	ConstraintSet0Flag bool
	ConstraintSet1Flag bool
	ConstraintSet2Flag bool
	ConstraintSet3Flag bool
	ConstraintSet4Flag bool
	ConstraintSet5Flag bool
	LevelIDC           byte
	SeqParameterSetID  uint32

	ChromaFormatIDC                 uint32
	SeparateColourPlaneFlag         bool
	BitDepthLumaMinus8              uint32
	BitDepthChromaMinus8            uint32
	QPPrimeYZeroTransformBypassFlag bool
	SeqScalingMatrixPresentFlag     bool
	ScalingList4x4                  [6]ScalingList
	ScalingList8x8                  [6]ScalingList
	Log2MaxFrameNumMinus4           uint32
	PicOrderCntType                 uint32
	Log2MaxPicOrderCntLsbMinus4     uint32
	DeltaPicOrderAlwaysZeroFlag     bool
	OffsetForNonRefPic              int32
	OffsetForTopToBottomField       int32
	OffsetForRefFrame               []int32
	MaxNumRefFrames                 uint32
	GapsInFrameNumValueAllowedFlag  bool
	PicWidthInMbsMinus1             uint32
	PicHeightInMapUnitsMinus1       uint32
	FrameMbsOnlyFlag                bool
	MbAdaptiveFrameFieldFlag        bool
	Direct8x8InferenceFlag          bool
	FrameCroppingFlag               bool
	FrameCropLeftOffset             uint32
	FrameCropRightOffset            uint32
	FrameCropTopOffset              uint32
	FrameCropBottomOffset           uint32
	VuiParametersPresentFlag        bool
	Vui                             VuiParameters
}

// ScalingList is one scaling_list(). Value is nil when seq_scaling_list_present_flag is 0.
type ScalingList struct {
	UseDefault bool
	Value      []byte
}

// VuiParameters is vui_parameters() (Annex E.1.1).
type VuiParameters struct {
	AspectRatioInfoPresentFlag         bool
	AspectRatioIDC                     byte
	SarWidth                           uint16
	SarHeight                          uint16
	OverscanInfoPresentFlag            bool
	OverscanAppropriateFlag            bool
	VideoSignalTypePresentFlag         bool
	VideoFormat                        byte
	VideoFullRangeFlag                 bool
	ColourDescriptionPresentFlag       bool
	ColourPrimaries                    byte
	TransferCharacteristics            byte
	MatrixCoefficients                 byte
	ChromaLocInfoPresentFlag           bool
	ChromaSampleLocTypeTopField        uint32
	ChromaSampleLocTypeBottomField     uint32
	TimingInfoPresentFlag              bool
	NumUnitsInTick                     uint32
	TimeScale                          uint32
	FixedFrameRateFlag                 bool
	NalHrd                             *HrdParameters
	VclHrd                             *HrdParameters
	LowDelayHrdFlag                    bool
	PicStructPresentFlag               bool
	BitstreamRestrictionFlag           bool
	MotionVectorsOverPicBoundariesFlag bool
	MaxBytesPerPicDenom                uint32
	MaxBitsPerMbDenom                  uint32
	Log2MaxMvLengthHorizontal          uint32
	Log2MaxMvLengthVertical            uint32
	MaxNumReorderFrames                uint32
	MaxDecFrameBuffering               uint32
}

// HrdParameters is hrd_parameters() (Annex E.1.2).
type HrdParameters struct {
	CpbCntMinus1                       uint32
	BitRateScale                       uint32
	CpbSizeScale                       uint32
	BitRateValueMinus1                 []uint32
	CpbSizeValueMinus1                 []uint32
	CbrFlag                            []bool
	InitialCpbRemovalDelayLengthMinus1 uint32
	CpbRemovalDelayLengthMinus1        uint32
	DpbOutputDelayLengthMinus1         uint32
	TimeOffsetLength                   uint32
}

func parseSeqParameterSet(nal []byte) (SeqParameterSet, error) {
	var s SeqParameterSet
	if len(nal) < 4 || nal[0]&0x1f != 7 {
		return s, errors.New("h264: not an SPS")
	}
	b := bits.New(bits.RBSP(nal[1:]))
	s.ProfileIDC = byte(b.U(8))
	s.ConstraintSet0Flag = b.U(1) == 1
	s.ConstraintSet1Flag = b.U(1) == 1
	s.ConstraintSet2Flag = b.U(1) == 1
	s.ConstraintSet3Flag = b.U(1) == 1
	s.ConstraintSet4Flag = b.U(1) == 1
	s.ConstraintSet5Flag = b.U(1) == 1
	b.U(2) // reserved_zero_2bits, decoders ignore it
	s.LevelIDC = byte(b.U(8))
	s.SeqParameterSetID = b.UE()
	// 7.4.2.1.1: absent chroma_format_idc is inferred as 1, bit depths as 0.
	s.ChromaFormatIDC = 1
	switch s.ProfileIDC {
	case 100, 110, 122, 244, 44, 83, 86, 118, 128, 138, 139, 134, 135:
		s.ChromaFormatIDC = b.UE()
		if s.ChromaFormatIDC == 3 {
			s.SeparateColourPlaneFlag = b.U(1) == 1
		}
		s.BitDepthLumaMinus8 = b.UE()
		s.BitDepthChromaMinus8 = b.UE()
		s.QPPrimeYZeroTransformBypassFlag = b.U(1) == 1
		s.SeqScalingMatrixPresentFlag = b.U(1) == 1
		if s.SeqScalingMatrixPresentFlag {
			n := 8
			if s.ChromaFormatIDC == 3 {
				n = 12
			}
			for i := 0; i < n; i++ {
				if b.U(1) == 0 {
					continue
				}
				if i < 6 {
					s.ScalingList4x4[i] = scalingList(b, 16)
				} else {
					s.ScalingList8x8[i-6] = scalingList(b, 64)
				}
			}
		}
	}
	s.Log2MaxFrameNumMinus4 = b.UE()
	s.PicOrderCntType = b.UE()
	switch s.PicOrderCntType {
	case 0:
		s.Log2MaxPicOrderCntLsbMinus4 = b.UE()
	case 1:
		s.DeltaPicOrderAlwaysZeroFlag = b.U(1) == 1
		s.OffsetForNonRefPic = b.SE()
		s.OffsetForTopToBottomField = b.SE()
		n := b.UE()
		if n > 255 {
			return s, errors.New("h264: sps num_ref_frames_in_pic_order_cnt_cycle")
		}
		s.OffsetForRefFrame = make([]int32, n)
		for i := uint32(0); i < n; i++ {
			s.OffsetForRefFrame[i] = b.SE()
		}
	case 2:
	default:
		if b.Err() != nil {
			return s, b.Err()
		}
		return s, errors.New("h264: sps pic_order_cnt_type")
	}
	s.MaxNumRefFrames = b.UE()
	s.GapsInFrameNumValueAllowedFlag = b.U(1) == 1
	s.PicWidthInMbsMinus1 = b.UE()
	s.PicHeightInMapUnitsMinus1 = b.UE()
	s.FrameMbsOnlyFlag = b.U(1) == 1
	if !s.FrameMbsOnlyFlag {
		s.MbAdaptiveFrameFieldFlag = b.U(1) == 1
	}
	s.Direct8x8InferenceFlag = b.U(1) == 1
	s.FrameCroppingFlag = b.U(1) == 1
	if s.FrameCroppingFlag {
		s.FrameCropLeftOffset = b.UE()
		s.FrameCropRightOffset = b.UE()
		s.FrameCropTopOffset = b.UE()
		s.FrameCropBottomOffset = b.UE()
	}
	s.VuiParametersPresentFlag = b.U(1) == 1
	if s.VuiParametersPresentFlag {
		s.Vui = vuiParameters(b)
	}
	if b.Err() != nil {
		return s, b.Err()
	}
	if b.U(1) != 1 {
		if b.Err() != nil {
			return s, b.Err()
		}
		return s, errors.New("h264: sps rbsp stop bit")
	}
	for !b.Aligned() {
		if b.U(1) != 0 {
			if b.Err() != nil {
				return s, b.Err()
			}
			return s, errors.New("h264: sps rbsp alignment")
		}
	}
	if b.Err() != nil {
		return s, b.Err()
	}
	if !b.Empty() {
		return s, errors.New("h264: sps trailing data")
	}
	return s, nil
}

func scalingList(b *bits.Reader, n int) ScalingList {
	s := ScalingList{Value: make([]byte, n)}
	last, next := int32(8), int32(8)
	for j := 0; j < n; j++ {
		if next != 0 {
			next = (last + b.SE() + 256) % 256
			if j == 0 && next == 0 {
				s.UseDefault = true
			}
		}
		if next == 0 {
			s.Value[j] = byte(last)
		} else {
			s.Value[j] = byte(next)
			last = next
		}
	}
	return s
}

func vuiParameters(b *bits.Reader) VuiParameters {
	var v VuiParameters
	v.AspectRatioInfoPresentFlag = b.U(1) == 1
	if v.AspectRatioInfoPresentFlag {
		v.AspectRatioIDC = byte(b.U(8))
		if v.AspectRatioIDC == 255 {
			v.SarWidth = uint16(b.U(16))
			v.SarHeight = uint16(b.U(16))
		}
	}
	v.OverscanInfoPresentFlag = b.U(1) == 1
	if v.OverscanInfoPresentFlag {
		v.OverscanAppropriateFlag = b.U(1) == 1
	}
	v.VideoSignalTypePresentFlag = b.U(1) == 1
	if v.VideoSignalTypePresentFlag {
		v.VideoFormat = byte(b.U(3))
		v.VideoFullRangeFlag = b.U(1) == 1
		v.ColourDescriptionPresentFlag = b.U(1) == 1
		if v.ColourDescriptionPresentFlag {
			v.ColourPrimaries = byte(b.U(8))
			v.TransferCharacteristics = byte(b.U(8))
			v.MatrixCoefficients = byte(b.U(8))
		}
	}
	v.ChromaLocInfoPresentFlag = b.U(1) == 1
	if v.ChromaLocInfoPresentFlag {
		v.ChromaSampleLocTypeTopField = b.UE()
		v.ChromaSampleLocTypeBottomField = b.UE()
	}
	v.TimingInfoPresentFlag = b.U(1) == 1
	if v.TimingInfoPresentFlag {
		v.NumUnitsInTick = b.U(32)
		v.TimeScale = b.U(32)
		v.FixedFrameRateFlag = b.U(1) == 1
	}
	if b.U(1) == 1 {
		v.NalHrd = hrdParameters(b)
	}
	if b.U(1) == 1 {
		v.VclHrd = hrdParameters(b)
	}
	if v.NalHrd != nil || v.VclHrd != nil {
		v.LowDelayHrdFlag = b.U(1) == 1
	}
	v.PicStructPresentFlag = b.U(1) == 1
	v.BitstreamRestrictionFlag = b.U(1) == 1
	if v.BitstreamRestrictionFlag {
		v.MotionVectorsOverPicBoundariesFlag = b.U(1) == 1
		v.MaxBytesPerPicDenom = b.UE()
		v.MaxBitsPerMbDenom = b.UE()
		v.Log2MaxMvLengthHorizontal = b.UE()
		v.Log2MaxMvLengthVertical = b.UE()
		v.MaxNumReorderFrames = b.UE()
		v.MaxDecFrameBuffering = b.UE()
	}
	return v
}

func hrdParameters(b *bits.Reader) *HrdParameters {
	h := &HrdParameters{CpbCntMinus1: b.UE()}
	if h.CpbCntMinus1 > 31 {
		b.Fail(errors.New("h264: hrd cpb_cnt"))
		return h
	}
	h.BitRateScale = b.U(4)
	h.CpbSizeScale = b.U(4)
	n := h.CpbCntMinus1 + 1
	h.BitRateValueMinus1 = make([]uint32, n)
	h.CpbSizeValueMinus1 = make([]uint32, n)
	h.CbrFlag = make([]bool, n)
	for i := uint32(0); i < n; i++ {
		h.BitRateValueMinus1[i] = b.UE()
		h.CpbSizeValueMinus1[i] = b.UE()
		h.CbrFlag[i] = b.U(1) == 1
	}
	h.InitialCpbRemovalDelayLengthMinus1 = b.U(5)
	h.CpbRemovalDelayLengthMinus1 = b.U(5)
	h.DpbOutputDelayLengthMinus1 = b.U(5)
	h.TimeOffsetLength = b.U(5)
	return h
}

// FrameSize is the cropped display size, equations 7-13..7-24.
func (s SeqParameterSet) FrameSize() (uint16, uint16, error) {
	chroma := s.ChromaFormatIDC
	if s.SeparateColourPlaneFlag {
		chroma = 0
	}
	vert := uint32(1)
	if !s.FrameMbsOnlyFlag {
		vert = 2
	}
	width := (s.PicWidthInMbsMinus1 + 1) * 16
	height := vert * (s.PicHeightInMapUnitsMinus1 + 1) * 16
	if s.FrameCroppingFlag {
		unitX, unitY := uint32(1), vert
		switch chroma {
		case 1:
			unitX, unitY = 2, 2*vert
		case 2:
			unitX, unitY = 2, vert
		}
		dw := unitX * (s.FrameCropLeftOffset + s.FrameCropRightOffset)
		dh := unitY * (s.FrameCropTopOffset + s.FrameCropBottomOffset)
		if dw >= width || dh >= height {
			return 0, 0, errors.New("h264: sps crop exceeds picture")
		}
		width -= dw
		height -= dh
	}
	if width == 0 || height == 0 || width > 0xffff || height > 0xffff {
		return 0, 0, errors.New("h264: sps size out of range")
	}
	return uint16(width), uint16(height), nil
}

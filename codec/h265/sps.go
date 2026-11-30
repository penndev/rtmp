package h265

import (
	"errors"

	"github.com/penndev/rtmp/codec/bits"
)

// SeqParameterSet is seq_parameter_set_rbsp() (T-REC-H.265 7.3.2.2.1).
type SeqParameterSet struct {
	VideoParameterSetID         uint32
	MaxSubLayersMinus1          uint32
	TemporalIDNestingFlag       bool
	Profile                     ProfileTierLevel
	SeqParameterSetID           uint32
	ChromaFormatIDC             uint32
	SeparateColourPlaneFlag     bool
	PicWidthInLumaSamples       uint32
	PicHeightInLumaSamples      uint32
	ConformanceWindowFlag       bool
	ConfWinLeftOffset           uint32
	ConfWinRightOffset          uint32
	ConfWinTopOffset            uint32
	ConfWinBottomOffset         uint32
	BitDepthLumaMinus8          uint32
	BitDepthChromaMinus8        uint32
	Log2MaxPicOrderCntLsbMinus4 uint32

	SubLayerOrderingInfoPresentFlag bool
	MaxDecPicBufferingMinus1        []uint32
	MaxNumReorderPics               []uint32
	MaxLatencyIncreasePlus1         []uint32

	Log2MinLumaCodingBlockSizeMinus3     uint32
	Log2DiffMaxMinLumaCodingBlockSize    uint32
	Log2MinLumaTransformBlockSizeMinus2  uint32
	Log2DiffMaxMinLumaTransformBlockSize uint32
	MaxTransformHierarchyDepthInter      uint32
	MaxTransformHierarchyDepthIntra      uint32
	ScalingListEnabledFlag               bool
	ScalingListDataPresentFlag           bool
	ScalingList                          ScalingListData
	AmpEnabledFlag                       bool
	SampleAdaptiveOffsetEnabledFlag      bool
	PcmEnabledFlag                       bool
	PcmSampleBitDepthLumaMinus1          uint32
	PcmSampleBitDepthChromaMinus1        uint32
	Log2MinPcmLumaCodingBlockSizeMinus3  uint32
	Log2DiffMaxMinPcmLumaCodingBlockSize uint32
	PcmLoopFilterDisabledFlag            bool
	ShortTermRefPicSet                   []ShortTermRefPicSet
	LongTermRefPicsPresentFlag           bool
	LtRefPicPocLsbSps                    []uint32
	UsedByCurrPicLtSpsFlag               []bool
	TemporalMvpEnabledFlag               bool
	StrongIntraSmoothingEnabledFlag      bool
	VuiParametersPresentFlag             bool
	Vui                                  VuiParameters
	ExtensionPresentFlag                 bool
	RangeExtensionFlag                   bool
	MultilayerExtensionFlag              bool
	Extension3DFlag                      bool
	SCCExtensionFlag                     bool
	Extension4Bits                       uint32
	Range                                RangeExtension
	ExtensionData                        []bool
}

// ProfileTierLevel is profile_tier_level() (7.3.3).
type ProfileTierLevel struct {
	ProfileSpace                 byte
	TierFlag                     bool
	ProfileIDC                   byte
	ProfileCompatibility         [32]bool
	ProgressiveSourceFlag        bool
	InterlacedSourceFlag         bool
	NonPackedConstraintFlag      bool
	FrameOnlyConstraintFlag      bool
	Max12bitConstraintFlag       bool
	Max10bitConstraintFlag       bool
	Max8bitConstraintFlag        bool
	Max422ChromaConstraintFlag   bool
	Max420ChromaConstraintFlag   bool
	MaxMonochromeConstraintFlag  bool
	IntraConstraintFlag          bool
	OnePictureOnlyConstraintFlag bool
	LowerBitRateConstraintFlag   bool
	Max14bitConstraintFlag       bool
	InbldFlag                    bool
	LevelIDC                     byte
	SubLayer                     []SubLayer
}

// SubLayer is one sub-layer entry of profile_tier_level().
type SubLayer struct {
	ProfilePresent bool
	LevelPresent   bool
	Profile        ProfileTierLevel
}

// ScalingListData is scaling_list_data() (7.3.4).
// Coef is nil when scaling_list_pred_mode_flag is 0.
type ScalingListData struct {
	PredModeFlag      [4][6]bool
	PredMatrixIDDelta [4][6]uint32
	DCCoefMinus8      [2][6]int32
	Coef              [4][6][]byte
}

// ShortTermRefPicSet is st_ref_pic_set() (7.3.7).
type ShortTermRefPicSet struct {
	InterRefPicSetPredictionFlag bool
	DeltaIdxMinus1               uint32
	DeltaRpsSign                 bool
	AbsDeltaRpsMinus1            uint32
	UsedByCurrPic                []bool
	UseDelta                     []bool
	NumNegativePics              uint32
	NumPositivePics              uint32
	DeltaPocS0Minus1             []uint32
	UsedByCurrPicS0              []bool
	DeltaPocS1Minus1             []uint32
	UsedByCurrPicS1              []bool
}

// VuiParameters is vui_parameters() (Annex E.2.1).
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
	MatrixCoeffs                       byte
	ChromaLocInfoPresentFlag           bool
	ChromaSampleLocTypeTopField        uint32
	ChromaSampleLocTypeBottomField     uint32
	NeutralChromaIndicationFlag        bool
	FieldSeqFlag                       bool
	FrameFieldInfoPresentFlag          bool
	DefaultDisplayWindowFlag           bool
	DefDispWinLeftOffset               uint32
	DefDispWinRightOffset              uint32
	DefDispWinTopOffset                uint32
	DefDispWinBottomOffset             uint32
	TimingInfoPresentFlag              bool
	NumUnitsInTick                     uint32
	TimeScale                          uint32
	PocProportionalToTimingFlag        bool
	NumTicksPocDiffOneMinus1           uint32
	HrdParametersPresentFlag           bool
	Hrd                                *HrdParameters
	BitstreamRestrictionFlag           bool
	TilesFixedStructureFlag            bool
	MotionVectorsOverPicBoundariesFlag bool
	RestrictedRefPicListsFlag          bool
	MinSpatialSegmentationIDC          uint32
	MaxBytesPerPicDenom                uint32
	MaxBitsPerMinCuDenom               uint32
	Log2MaxMvLengthHorizontal          uint32
	Log2MaxMvLengthVertical            uint32
}

// HrdParameters is hrd_parameters() (Annex E.2.2).
type HrdParameters struct {
	NalHrdParametersPresentFlag            bool
	VclHrdParametersPresentFlag            bool
	SubPicHrdParamsPresentFlag             bool
	TickDivisorMinus2                      uint32
	DuCpbRemovalDelayIncrementLengthMinus1 uint32
	SubPicCpbParamsInPicTimingSEIFlag      bool
	DpbOutputDelayDuLengthMinus1           uint32
	BitRateScale                           uint32
	CpbSizeScale                           uint32
	CpbSizeDuScale                         uint32
	InitialCpbRemovalDelayLengthMinus1     uint32
	AuCpbRemovalDelayLengthMinus1          uint32
	DpbOutputDelayLengthMinus1             uint32
	FixedPicRateGeneralFlag                []bool
	FixedPicRateWithinCvsFlag              []bool
	ElementalDurationInTcMinus1            []uint32
	LowDelayHrdFlag                        []bool
	CpbCntMinus1                           []uint32
	NalSubLayer                            []SubLayerHrd
	VclSubLayer                            []SubLayerHrd
}

// SubLayerHrd is sub_layer_hrd_parameters() (Annex E.2.3).
type SubLayerHrd struct {
	BitRateValueMinus1   []uint32
	CpbSizeValueMinus1   []uint32
	BitRateDuValueMinus1 []uint32
	CpbSizeDuValueMinus1 []uint32
	CbrFlag              []bool
}

// RangeExtension is sps_range_extension() (7.3.2.2.2).
type RangeExtension struct {
	TransformSkipRotationEnabledFlag    bool
	TransformSkipContextEnabledFlag     bool
	ImplicitRdpcmEnabledFlag            bool
	ExplicitRdpcmEnabledFlag            bool
	ExtendedPrecisionProcessingFlag     bool
	IntraSmoothingDisabledFlag          bool
	HighPrecisionOffsetsEnabledFlag     bool
	PersistentRiceAdaptationEnabledFlag bool
	CabacBypassAlignmentEnabledFlag     bool
}

// delta pictures of one short-term set, kept so a later predicted set can be read.
type pocSet struct {
	neg []int
	pos []int
}

func parseSeqParameterSet(nal []byte) (SeqParameterSet, error) {
	var s SeqParameterSet
	if len(nal) < 3 || (nal[0]>>1)&0x3f != 33 {
		return s, errors.New("h265: not an SPS")
	}
	b := bits.New(bits.RBSP(nal[2:]))
	s.VideoParameterSetID = b.U(4)
	s.MaxSubLayersMinus1 = b.U(3)
	s.TemporalIDNestingFlag = b.U(1) == 1
	s.Profile = profileTierLevel(b, s.MaxSubLayersMinus1)
	s.SeqParameterSetID = b.UE()
	s.ChromaFormatIDC = b.UE()
	if s.ChromaFormatIDC == 3 {
		s.SeparateColourPlaneFlag = b.U(1) == 1
	}
	if s.ChromaFormatIDC > 3 {
		return s, errors.New("h265: sps chroma_format_idc")
	}
	s.PicWidthInLumaSamples = b.UE()
	s.PicHeightInLumaSamples = b.UE()
	s.ConformanceWindowFlag = b.U(1) == 1
	if s.ConformanceWindowFlag {
		s.ConfWinLeftOffset = b.UE()
		s.ConfWinRightOffset = b.UE()
		s.ConfWinTopOffset = b.UE()
		s.ConfWinBottomOffset = b.UE()
	}
	s.BitDepthLumaMinus8 = b.UE()
	s.BitDepthChromaMinus8 = b.UE()
	s.Log2MaxPicOrderCntLsbMinus4 = b.UE()
	if s.Log2MaxPicOrderCntLsbMinus4 > 12 {
		return s, errors.New("h265: sps log2_max_pic_order_cnt_lsb_minus4")
	}
	s.SubLayerOrderingInfoPresentFlag = b.U(1) == 1
	nSub := s.MaxSubLayersMinus1 + 1
	s.MaxDecPicBufferingMinus1 = make([]uint32, nSub)
	s.MaxNumReorderPics = make([]uint32, nSub)
	s.MaxLatencyIncreasePlus1 = make([]uint32, nSub)
	start := s.MaxSubLayersMinus1
	if s.SubLayerOrderingInfoPresentFlag {
		start = 0
	}
	for i := start; i < nSub; i++ {
		s.MaxDecPicBufferingMinus1[i] = b.UE()
		s.MaxNumReorderPics[i] = b.UE()
		s.MaxLatencyIncreasePlus1[i] = b.UE()
	}
	// Values for layers below the highest are inferred from the highest when the flag is 0.
	for i := uint32(0); i < start; i++ {
		s.MaxDecPicBufferingMinus1[i] = s.MaxDecPicBufferingMinus1[s.MaxSubLayersMinus1]
		s.MaxNumReorderPics[i] = s.MaxNumReorderPics[s.MaxSubLayersMinus1]
		s.MaxLatencyIncreasePlus1[i] = s.MaxLatencyIncreasePlus1[s.MaxSubLayersMinus1]
	}
	s.Log2MinLumaCodingBlockSizeMinus3 = b.UE()
	s.Log2DiffMaxMinLumaCodingBlockSize = b.UE()
	s.Log2MinLumaTransformBlockSizeMinus2 = b.UE()
	s.Log2DiffMaxMinLumaTransformBlockSize = b.UE()
	s.MaxTransformHierarchyDepthInter = b.UE()
	s.MaxTransformHierarchyDepthIntra = b.UE()
	s.ScalingListEnabledFlag = b.U(1) == 1
	if s.ScalingListEnabledFlag {
		s.ScalingListDataPresentFlag = b.U(1) == 1
		if s.ScalingListDataPresentFlag {
			s.ScalingList = scalingListData(b)
		}
	}
	s.AmpEnabledFlag = b.U(1) == 1
	s.SampleAdaptiveOffsetEnabledFlag = b.U(1) == 1
	s.PcmEnabledFlag = b.U(1) == 1
	if s.PcmEnabledFlag {
		s.PcmSampleBitDepthLumaMinus1 = b.U(4)
		s.PcmSampleBitDepthChromaMinus1 = b.U(4)
		s.Log2MinPcmLumaCodingBlockSizeMinus3 = b.UE()
		s.Log2DiffMaxMinPcmLumaCodingBlockSize = b.UE()
		s.PcmLoopFilterDisabledFlag = b.U(1) == 1
	}
	numSets := b.UE()
	if numSets > 64 {
		return s, errors.New("h265: sps num_short_term_ref_pic_sets")
	}
	s.ShortTermRefPicSet = make([]ShortTermRefPicSet, numSets)
	prev := make([]pocSet, numSets)
	for i := uint32(0); i < numSets; i++ {
		set, poc, err := stRefPicSet(b, i, numSets, prev)
		if err != nil {
			return s, err
		}
		s.ShortTermRefPicSet[i] = set
		prev[i] = poc
	}
	s.LongTermRefPicsPresentFlag = b.U(1) == 1
	if s.LongTermRefPicsPresentFlag {
		n := b.UE()
		if n > 32 {
			return s, errors.New("h265: sps num_long_term_ref_pics_sps")
		}
		pocBits := s.Log2MaxPicOrderCntLsbMinus4 + 4
		s.LtRefPicPocLsbSps = make([]uint32, n)
		s.UsedByCurrPicLtSpsFlag = make([]bool, n)
		for i := uint32(0); i < n; i++ {
			s.LtRefPicPocLsbSps[i] = b.U(int(pocBits))
			s.UsedByCurrPicLtSpsFlag[i] = b.U(1) == 1
		}
	}
	s.TemporalMvpEnabledFlag = b.U(1) == 1
	s.StrongIntraSmoothingEnabledFlag = b.U(1) == 1
	s.VuiParametersPresentFlag = b.U(1) == 1
	if s.VuiParametersPresentFlag {
		s.Vui = vuiParameters(b, s.MaxSubLayersMinus1)
	}
	s.ExtensionPresentFlag = b.U(1) == 1
	if s.ExtensionPresentFlag {
		s.RangeExtensionFlag = b.U(1) == 1
		s.MultilayerExtensionFlag = b.U(1) == 1
		s.Extension3DFlag = b.U(1) == 1
		s.SCCExtensionFlag = b.U(1) == 1
		s.Extension4Bits = b.U(4)
	}
	if s.MultilayerExtensionFlag || s.Extension3DFlag || s.SCCExtensionFlag {
		return s, errors.New("h265: sps extension")
	}
	if s.RangeExtensionFlag {
		s.Range = rangeExtension(b)
	}
	if s.Extension4Bits != 0 {
		for b.More() {
			s.ExtensionData = append(s.ExtensionData, b.U(1) == 1)
		}
	}
	if b.Err() != nil {
		return s, b.Err()
	}
	if b.U(1) != 1 {
		if b.Err() != nil {
			return s, b.Err()
		}
		return s, errors.New("h265: sps rbsp stop bit")
	}
	for !b.Aligned() {
		if b.U(1) != 0 {
			if b.Err() != nil {
				return s, b.Err()
			}
			return s, errors.New("h265: sps rbsp alignment")
		}
	}
	if b.Err() != nil {
		return s, b.Err()
	}
	if !b.Empty() {
		return s, errors.New("h265: sps trailing data")
	}
	return s, nil
}

func profileTierLevel(b *bits.Reader, maxSub uint32) ProfileTierLevel {
	p := readProfile(b)
	p.LevelIDC = byte(b.U(8))
	if maxSub > 6 {
		b.Fail(errors.New("h265: sps max_sub_layers"))
		return p
	}
	p.SubLayer = make([]SubLayer, maxSub)
	for i := uint32(0); i < maxSub; i++ {
		p.SubLayer[i].ProfilePresent = b.U(1) == 1
		p.SubLayer[i].LevelPresent = b.U(1) == 1
	}
	if maxSub > 0 {
		for i := maxSub; i < 8; i++ {
			b.U(2)
		}
	}
	for i := uint32(0); i < maxSub; i++ {
		if p.SubLayer[i].ProfilePresent {
			p.SubLayer[i].Profile = readProfile(b)
		}
		if p.SubLayer[i].LevelPresent {
			p.SubLayer[i].Profile.LevelIDC = byte(b.U(8))
		}
	}
	return p
}

func readProfile(b *bits.Reader) ProfileTierLevel {
	var p ProfileTierLevel
	p.ProfileSpace = byte(b.U(2))
	p.TierFlag = b.U(1) == 1
	p.ProfileIDC = byte(b.U(5))
	for j := 0; j < 32; j++ {
		p.ProfileCompatibility[j] = b.U(1) == 1
	}
	p.ProgressiveSourceFlag = b.U(1) == 1
	p.InterlacedSourceFlag = b.U(1) == 1
	p.NonPackedConstraintFlag = b.U(1) == 1
	p.FrameOnlyConstraintFlag = b.U(1) == 1
	compat := func(id byte) bool {
		return p.ProfileIDC == id || p.ProfileCompatibility[id]
	}
	switch {
	case compat(4) || compat(5) || compat(6) || compat(7) || compat(8) || compat(9) || compat(10) || compat(11):
		p.Max12bitConstraintFlag = b.U(1) == 1
		p.Max10bitConstraintFlag = b.U(1) == 1
		p.Max8bitConstraintFlag = b.U(1) == 1
		p.Max422ChromaConstraintFlag = b.U(1) == 1
		p.Max420ChromaConstraintFlag = b.U(1) == 1
		p.MaxMonochromeConstraintFlag = b.U(1) == 1
		p.IntraConstraintFlag = b.U(1) == 1
		p.OnePictureOnlyConstraintFlag = b.U(1) == 1
		p.LowerBitRateConstraintFlag = b.U(1) == 1
		if compat(5) || compat(9) || compat(10) || compat(11) {
			p.Max14bitConstraintFlag = b.U(1) == 1
			b.U(32)
			b.U(1)
		} else {
			b.U(32)
			b.U(2)
		}
	case compat(2):
		b.U(7)
		p.OnePictureOnlyConstraintFlag = b.U(1) == 1
		b.U(32)
		b.U(3)
	default:
		b.U(32)
		b.U(11)
	}
	if compat(1) || compat(2) || compat(3) || compat(4) || compat(5) || compat(9) || compat(11) {
		p.InbldFlag = b.U(1) == 1
	} else {
		b.U(1)
	}
	return p
}

func scalingListData(b *bits.Reader) ScalingListData {
	var s ScalingListData
	for sizeID := 0; sizeID < 4; sizeID++ {
		step := 1
		if sizeID == 3 {
			step = 3
		}
		for matrixID := 0; matrixID < 6; matrixID += step {
			s.PredModeFlag[sizeID][matrixID] = b.U(1) == 1
			if !s.PredModeFlag[sizeID][matrixID] {
				s.PredMatrixIDDelta[sizeID][matrixID] = b.UE()
				continue
			}
			next := int32(8)
			coefNum := 1 << (4 + sizeID*2)
			if coefNum > 64 {
				coefNum = 64
			}
			if sizeID > 1 {
				s.DCCoefMinus8[sizeID-2][matrixID] = b.SE()
				next = s.DCCoefMinus8[sizeID-2][matrixID] + 8
			}
			coef := make([]byte, coefNum)
			for i := 0; i < coefNum; i++ {
				next = (next + b.SE() + 256) % 256
				coef[i] = byte(next)
			}
			s.Coef[sizeID][matrixID] = coef
		}
	}
	return s
}

func stRefPicSet(b *bits.Reader, idx, numSets uint32, prev []pocSet) (ShortTermRefPicSet, pocSet, error) {
	var set ShortTermRefPicSet
	var poc pocSet
	if idx != 0 {
		set.InterRefPicSetPredictionFlag = b.U(1) == 1
	}
	if set.InterRefPicSetPredictionFlag {
		if idx == numSets {
			set.DeltaIdxMinus1 = b.UE()
		}
		set.DeltaRpsSign = b.U(1) == 1
		set.AbsDeltaRpsMinus1 = b.UE()
		refIdx := int(idx - (set.DeltaIdxMinus1 + 1))
		if refIdx < 0 || refIdx >= len(prev) {
			return set, poc, errors.New("h265: sps st_ref_pic_set")
		}
		ref := prev[refIdx]
		n := len(ref.neg) + len(ref.pos)
		set.UsedByCurrPic = make([]bool, n+1)
		set.UseDelta = make([]bool, n+1)
		for j := 0; j <= n; j++ {
			set.UsedByCurrPic[j] = b.U(1) == 1
			if set.UsedByCurrPic[j] {
				set.UseDelta[j] = true
			} else {
				set.UseDelta[j] = b.U(1) == 1
			}
		}
		delta := int(set.AbsDeltaRpsMinus1 + 1)
		if set.DeltaRpsSign {
			delta = -delta
		}
		for j := len(ref.pos) - 1; j >= 0; j-- {
			d := ref.pos[j] + delta
			if d < 0 && set.UseDelta[len(ref.neg)+j] {
				poc.neg = append(poc.neg, d)
			}
		}
		if delta < 0 && set.UseDelta[n] {
			poc.neg = append(poc.neg, delta)
		}
		for j := 0; j < len(ref.neg); j++ {
			d := ref.neg[j] + delta
			if d < 0 && set.UseDelta[j] {
				poc.neg = append(poc.neg, d)
			}
		}
		for j := len(ref.neg) - 1; j >= 0; j-- {
			d := ref.neg[j] + delta
			if d > 0 && set.UseDelta[j] {
				poc.pos = append(poc.pos, d)
			}
		}
		if delta > 0 && set.UseDelta[n] {
			poc.pos = append(poc.pos, delta)
		}
		for j := 0; j < len(ref.pos); j++ {
			d := ref.pos[j] + delta
			if d > 0 && set.UseDelta[len(ref.neg)+j] {
				poc.pos = append(poc.pos, d)
			}
		}
		return set, poc, b.Err()
	}
	set.NumNegativePics = b.UE()
	set.NumPositivePics = b.UE()
	if set.NumNegativePics > 16 || set.NumPositivePics > 16 {
		return set, poc, errors.New("h265: sps st_ref_pic_set")
	}
	set.DeltaPocS0Minus1 = make([]uint32, set.NumNegativePics)
	set.UsedByCurrPicS0 = make([]bool, set.NumNegativePics)
	poc.neg = make([]int, set.NumNegativePics)
	for i := uint32(0); i < set.NumNegativePics; i++ {
		set.DeltaPocS0Minus1[i] = b.UE()
		set.UsedByCurrPicS0[i] = b.U(1) == 1
		poc.neg[i] = -int(set.DeltaPocS0Minus1[i] + 1)
		if i > 0 {
			poc.neg[i] += poc.neg[i-1]
		}
	}
	set.DeltaPocS1Minus1 = make([]uint32, set.NumPositivePics)
	set.UsedByCurrPicS1 = make([]bool, set.NumPositivePics)
	poc.pos = make([]int, set.NumPositivePics)
	for i := uint32(0); i < set.NumPositivePics; i++ {
		set.DeltaPocS1Minus1[i] = b.UE()
		set.UsedByCurrPicS1[i] = b.U(1) == 1
		poc.pos[i] = int(set.DeltaPocS1Minus1[i] + 1)
		if i > 0 {
			poc.pos[i] += poc.pos[i-1]
		}
	}
	return set, poc, b.Err()
}

func vuiParameters(b *bits.Reader, maxSub uint32) VuiParameters {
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
			v.MatrixCoeffs = byte(b.U(8))
		}
	}
	v.ChromaLocInfoPresentFlag = b.U(1) == 1
	if v.ChromaLocInfoPresentFlag {
		v.ChromaSampleLocTypeTopField = b.UE()
		v.ChromaSampleLocTypeBottomField = b.UE()
	}
	v.NeutralChromaIndicationFlag = b.U(1) == 1
	v.FieldSeqFlag = b.U(1) == 1
	v.FrameFieldInfoPresentFlag = b.U(1) == 1
	v.DefaultDisplayWindowFlag = b.U(1) == 1
	if v.DefaultDisplayWindowFlag {
		v.DefDispWinLeftOffset = b.UE()
		v.DefDispWinRightOffset = b.UE()
		v.DefDispWinTopOffset = b.UE()
		v.DefDispWinBottomOffset = b.UE()
	}
	v.TimingInfoPresentFlag = b.U(1) == 1
	if v.TimingInfoPresentFlag {
		v.NumUnitsInTick = b.U(32)
		v.TimeScale = b.U(32)
		v.PocProportionalToTimingFlag = b.U(1) == 1
		if v.PocProportionalToTimingFlag {
			v.NumTicksPocDiffOneMinus1 = b.UE()
		}
		v.HrdParametersPresentFlag = b.U(1) == 1
		if v.HrdParametersPresentFlag {
			h := hrdParameters(b, maxSub)
			v.Hrd = &h
		}
	}
	v.BitstreamRestrictionFlag = b.U(1) == 1
	if v.BitstreamRestrictionFlag {
		v.TilesFixedStructureFlag = b.U(1) == 1
		v.MotionVectorsOverPicBoundariesFlag = b.U(1) == 1
		v.RestrictedRefPicListsFlag = b.U(1) == 1
		v.MinSpatialSegmentationIDC = b.UE()
		v.MaxBytesPerPicDenom = b.UE()
		v.MaxBitsPerMinCuDenom = b.UE()
		v.Log2MaxMvLengthHorizontal = b.UE()
		v.Log2MaxMvLengthVertical = b.UE()
	}
	return v
}

func hrdParameters(b *bits.Reader, maxSub uint32) HrdParameters {
	var h HrdParameters
	h.NalHrdParametersPresentFlag = b.U(1) == 1
	h.VclHrdParametersPresentFlag = b.U(1) == 1
	if h.NalHrdParametersPresentFlag || h.VclHrdParametersPresentFlag {
		h.SubPicHrdParamsPresentFlag = b.U(1) == 1
		if h.SubPicHrdParamsPresentFlag {
			h.TickDivisorMinus2 = b.U(8)
			h.DuCpbRemovalDelayIncrementLengthMinus1 = b.U(5)
			h.SubPicCpbParamsInPicTimingSEIFlag = b.U(1) == 1
			h.DpbOutputDelayDuLengthMinus1 = b.U(5)
		}
		h.BitRateScale = b.U(4)
		h.CpbSizeScale = b.U(4)
		if h.SubPicHrdParamsPresentFlag {
			h.CpbSizeDuScale = b.U(4)
		}
		h.InitialCpbRemovalDelayLengthMinus1 = b.U(5)
		h.AuCpbRemovalDelayLengthMinus1 = b.U(5)
		h.DpbOutputDelayLengthMinus1 = b.U(5)
	}
	n := maxSub + 1
	h.FixedPicRateGeneralFlag = make([]bool, n)
	h.FixedPicRateWithinCvsFlag = make([]bool, n)
	h.ElementalDurationInTcMinus1 = make([]uint32, n)
	h.LowDelayHrdFlag = make([]bool, n)
	h.CpbCntMinus1 = make([]uint32, n)
	h.NalSubLayer = make([]SubLayerHrd, n)
	h.VclSubLayer = make([]SubLayerHrd, n)
	for i := uint32(0); i < n; i++ {
		h.FixedPicRateGeneralFlag[i] = b.U(1) == 1
		h.FixedPicRateWithinCvsFlag[i] = true
		if !h.FixedPicRateGeneralFlag[i] {
			h.FixedPicRateWithinCvsFlag[i] = b.U(1) == 1
		}
		if h.FixedPicRateWithinCvsFlag[i] {
			h.ElementalDurationInTcMinus1[i] = b.UE()
		} else {
			h.LowDelayHrdFlag[i] = b.U(1) == 1
		}
		if !h.LowDelayHrdFlag[i] {
			h.CpbCntMinus1[i] = b.UE()
			if h.CpbCntMinus1[i] > 31 {
				b.Fail(errors.New("h265: hrd cpb_cnt"))
			}
		}
		if h.NalHrdParametersPresentFlag {
			h.NalSubLayer[i] = subLayerHrd(b, h.CpbCntMinus1[i], h.SubPicHrdParamsPresentFlag)
		}
		if h.VclHrdParametersPresentFlag {
			h.VclSubLayer[i] = subLayerHrd(b, h.CpbCntMinus1[i], h.SubPicHrdParamsPresentFlag)
		}
	}
	return h
}

func subLayerHrd(b *bits.Reader, cpbCnt uint32, subPic bool) SubLayerHrd {
	n := cpbCnt + 1
	var s SubLayerHrd
	s.BitRateValueMinus1 = make([]uint32, n)
	s.CpbSizeValueMinus1 = make([]uint32, n)
	s.CbrFlag = make([]bool, n)
	if subPic {
		s.BitRateDuValueMinus1 = make([]uint32, n)
		s.CpbSizeDuValueMinus1 = make([]uint32, n)
	}
	for i := uint32(0); i < n; i++ {
		s.BitRateValueMinus1[i] = b.UE()
		s.CpbSizeValueMinus1[i] = b.UE()
		if subPic {
			s.BitRateDuValueMinus1[i] = b.UE()
			s.CpbSizeDuValueMinus1[i] = b.UE()
		}
		s.CbrFlag[i] = b.U(1) == 1
	}
	return s
}

func rangeExtension(b *bits.Reader) RangeExtension {
	return RangeExtension{
		TransformSkipRotationEnabledFlag:    b.U(1) == 1,
		TransformSkipContextEnabledFlag:     b.U(1) == 1,
		ImplicitRdpcmEnabledFlag:            b.U(1) == 1,
		ExplicitRdpcmEnabledFlag:            b.U(1) == 1,
		ExtendedPrecisionProcessingFlag:     b.U(1) == 1,
		IntraSmoothingDisabledFlag:          b.U(1) == 1,
		HighPrecisionOffsetsEnabledFlag:     b.U(1) == 1,
		PersistentRiceAdaptationEnabledFlag: b.U(1) == 1,
		CabacBypassAlignmentEnabledFlag:     b.U(1) == 1,
	}
}

// FrameSize is the conformance-window display size.
func (s SeqParameterSet) FrameSize() (uint16, uint16, error) {
	subW, subH := uint32(1), uint32(1)
	switch s.ChromaFormatIDC {
	case 1:
		subW, subH = 2, 2
	case 2:
		subW, subH = 2, 1
	}
	width, height := s.PicWidthInLumaSamples, s.PicHeightInLumaSamples
	if s.ConformanceWindowFlag {
		dw := (s.ConfWinLeftOffset + s.ConfWinRightOffset) * subW
		dh := (s.ConfWinTopOffset + s.ConfWinBottomOffset) * subH
		if dw >= width || dh >= height {
			return 0, 0, errors.New("h265: sps crop exceeds picture")
		}
		width -= dw
		height -= dh
	}
	if width == 0 || height == 0 || width > 0xffff || height > 0xffff {
		return 0, 0, errors.New("h265: sps size out of range")
	}
	return uint16(width), uint16(height), nil
}

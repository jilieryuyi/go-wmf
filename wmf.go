package wmf

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"sort"
	"strings"

	"golang.org/x/image/bmp"
)

const (
	META_EOF                   = 0x0000 // 0
	META_REALIZEPALETTE        = 0x0035 // 53
	META_SETPALENTRIES         = 0x0037 // 55
	META_SETBKMODE             = 0x0102 // 258
	META_SETMAPMODE            = 0x0103 // 259
	META_SETROP2               = 0x0104 // 260
	META_SETRELABS             = 0x0105 // 261
	META_SETPOLYFILLMODE       = 0x0106 // 262
	META_SETSTRETCHBLTMODE     = 0x0107 // 263
	META_SETTEXTCHAREXTRA      = 0x0108 // 264
	META_RESTOREDC             = 0x0127 // 295
	META_RESIZEPALETTE         = 0x0139 // 313
	META_DIBCREATEPATTERNBRUSH = 0x0142 // 322
	META_SETLAYOUT             = 0x0149 // 329
	META_SETBKCOLOR            = 0x0201 // 513
	META_SETTEXTCOLOR          = 0x0209 // 521
	META_OFFSETVIEWPORTORG     = 0x0211 // 529
	META_LINETO                = 0x0213 // 531
	META_MOVETO                = 0x0214 //532
	META_OFFSETCLIPRGN         = 0x0220 // 544
	META_FILLREGION            = 0x0228 // 552
	META_SETMAPPERFLAGS        = 0x0231 //561
	META_SELECTPALETTE         = 0x0234 //564
	META_POLYGON               = 0x0324 //804
	META_POLYLINE              = 0x0325 //805
	META_SETTEXTJUSTIFICATION  = 0x020A //522
	META_SETWINDOWORG          = 0x020B // 523
	META_SETWINDOWEXT          = 0x020C // 524
	META_SETVIEWPORTORG        = 0x020D //525
	META_SETVIEWPORTEXT        = 0x020E // 526
	META_OFFSETWINDOWORG       = 0x020F //527
	META_SCALEWINDOWEXT        = 0x0410 //1040
	META_SCALEVIEWPORTEXT      = 0x0412 //1042
	META_EXCLUDECLIPRECT       = 0x0415 //1045
	META_INTERSECTCLIPRECT     = 0x0416 //1046
	META_ELLIPSE               = 0x0418 //1048
	META_FLOODFILL             = 0x0419 //1049
	META_FRAMEREGION           = 0x0429 //1065
	META_ANIMATEPALETTE        = 0x0436 //1078
	META_TEXTOUT               = 0x0521 //1313
	META_POLYPOLYGON           = 0x0538 // 1336
	META_EXTFLOODFILL          = 0x0548 // 1352
	META_RECTANGLE             = 0x041B // 1051
	META_SETPIXEL              = 0x041F // 1055
	META_ROUNDRECT             = 0x061C // 1564
	META_PATBLT                = 0x061D //1565
	META_SAVEDC                = 0x001E // 30
	META_PIE                   = 0x081A //2074
	META_STRETCHBLT            = 0x0B23 // 2851
	META_ESCAPE                = 0x0626 // 1574
	META_INVERTREGION          = 0x012A // 298
	META_PAINTREGION           = 0x012B // 299
	META_SELECTCLIPREGION      = 0x012C // 300
	META_SELECTOBJECT          = 0x012D //301
	META_SETTEXTALIGN          = 0x012E //302
	META_ARC                   = 0x0817 //2071
	META_CHORD                 = 0x0830 //2096
	META_BITBLT                = 0x0922 //2338
	META_EXTTEXTOUT            = 0x0a32 //2610
	META_SETDIBTODEV           = 0x0d33 //3379
	META_DIBBITBLT             = 0x0940 //2368
	META_DIBSTRETCHBLT         = 0x0b41 //2881
	META_STRETCHDIB            = 0x0f43 //3907
	META_DELETEOBJECT          = 0x01f0 //496
	META_CREATEPALETTE         = 0x00f7 //247
	META_CREATEPATTERNBRUSH    = 0x01F9 //505
	META_CREATEPENINDIRECT     = 0x02FA //762
	META_CREATEFONTINDIRECT    = 0x02FB //763
	META_CREATEBRUSHINDIRECT   = 0x02FC //764
	META_CREATEREGION          = 0x06FF //1791
)

// type MixMode uint16
const (
	TRANSPARENT uint16 = 0x0001 // 透明
	OPAQUE      uint16 = 0x0002 // 在绘制文本、阴影画笔或笔之前，背景将填充当前在播放设备上下文中定义的背景颜色。
)

const (
	MEMORYMETAFILE = 0x0001
	DISKMETAFILE   = 0x0002
)

const (
	// 文本水平对齐
	/* Text Alignment Options */
	// https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2cf0d802-5db7-42f6-bb75-50ff195a6c7c
	TA_NOUPDATECP = 0x0000 //The drawing position in the playback device context MUST NOT be updated after each text output call. The reference point MUST be passed to the text output function.
	TA_LEFT       = 0x0000
	TA_UPDATECP   = 0x0001
	TA_TOP        = 0x0000
	TA_RIGHT      = 0x0002
	TA_CENTER     = 0x0006 //The reference point MUST be aligned horizontally with the center of the bounding rectangle.
	TA_BOTTOM     = 0x0008 //The reference point MUST be on the bottom edge of the bounding rectangle.
	TA_BASELINE   = 0x0018 //The reference point MUST be on the baseline of the text.
	TA_RTLREADING = 0x0100 //The text MUST be laid out in right-to-left reading order, instead of the default left-to-right order. This SHOULD be applied only when the font that is defined in the playback device context is either Hebrew or Arabic.<39>

	// 文本垂直对齐
	//https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2475d008-f5ff-4c93-b28b-3953818b8827
	VTA_TOP      = 0x0000 //The reference point MUST be on the top edge of the bounding rectangle.
	VTA_RIGHT    = 0x0000 //The reference point MUST be on the right edge of the bounding rectangle.
	VTA_BOTTOM   = 0x0002 //The reference point MUST be on the bottom edge of the bounding rectangle.
	VTA_CENTER   = 0x0006 //The reference point MUST be aligned vertically with the center of the bounding rectangle.
	VTA_LEFT     = 0x0008 //The reference point MUST be on the left edge of the bounding rectangle.
	VTA_BASELINE = 0x0018

	/* Modes for WmfSetMapMode
	 */
	MM_TEXT        uint16 = 1
	MM_LOMETRIC    uint16 = 2
	MM_HIMETRIC    uint16 = 3
	MM_LOENGLISH   uint16 = 4
	MM_HIENGLISH   uint16 = 5
	MM_TWIPS       uint16 = 6
	MM_ISOTROPIC   uint16 = 7
	MM_ANISOTROPIC uint16 = 8
	MM_DPI         uint16 = 9
)

const (
	ALTERNATE = 1
	WINDING   = 2

	R2_COPYPEN = 13

	PS_SOLID       = 0
	PS_DASH        = 1 /* -------  */
	PS_DOT         = 2 /* .......  */
	PS_DASHDOT     = 3 /* _._._._  */
	PS_DASHDOTDOT  = 4 /* _.._.._  */
	PS_NULL        = 5
	PS_INSIDEFRAME = 6
	PS_USERSTYLE   = 7
	PS_ALTERNATE   = 8
	PS_STYLE_MASK  = 0x0000000F

	PS_ENDCAP_ROUND  = 0x00000000
	PS_ENDCAP_SQUARE = 0x00000100
	PS_ENDCAP_FLAT   = 0x00000200
	PS_ENDCAP_MASK   = 0x00000F00

	PS_JOIN_ROUND = 0x00000000
	PS_JOIN_BEVEL = 0x00001000
	PS_JOIN_MITER = 0x00002000
	PS_JOIN_MASK  = 0x0000F000

	PS_COSMETIC  = 0x00000000
	PS_GEOMETRIC = 0x00010000
	PS_TYPE_MASK = 0x000F0000

	/* Brush Styles */
	BS_SOLID         = 0
	BS_NULL          = 1
	BS_HOLLOW        = BS_NULL
	BS_HATCHED       = 2
	BS_PATTERN       = 3
	BS_INDEXED       = 4
	BS_DIBPATTERN    = 5
	BS_DIBPATTERNPT  = 6
	BS_PATTERN8X8    = 7
	BS_DIBPATTERN8X8 = 8

	/* Hatch Styles */
	HS_HORIZONTAL = 0 /* ----- */
	HS_VERTICAL   = 1 /* ||||| */
	HS_FDIAGONAL  = 2 /* \\\\\ */
	HS_BDIAGONAL  = 3 /* ///// */
	HS_CROSS      = 4 /* +++++ */
	HS_DIAGCROSS  = 5 /* xxxxx */
)

// Metafile Structure
// https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ba5458c6-e885-41e6-b5d7-d54ef9e1065f
// https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3ccb757b-5eaa-460c-9269-6b638484640f
type Rect struct {
	Left   int16 // (2 bytes: A 16-bit signed integer that defines the x-coordinate, in logical coordinates, of the upper-left corner of the rectangle
	Top    int16 //(2 bytes: A 16-bit signed integer that defines the y-coordinate, in logical coordinates, of the upper-left corner of the rectangle.
	Right  int16 //(2 bytes: A 16-bit signed integer that defines the x-coordinate, in logical coordinates, of the lower-right corner of the rectangle.
	Bottom int16 //(2 bytes: A 16-bit signed integer that defines the y-coordinate, in logical coordinates, of the lower-right corner of the rectangle.
}

type Header struct {
	// META_PLACEABLE Record
	Key         uint32
	HWmf        uint16
	BoundingBox Rect
	Inch        uint16
	Reserved    uint32
	Checksum    uint16

	// META_HEADER Record
	Type            uint16
	HeaderSize      uint16
	Version         uint16
	SizeLow         uint16
	SizeHigh        uint16
	NumberOfObjects uint16
	MaxRecord       uint32
	NumberOfMembers uint16
}

type wmfDc struct {
	mapMode uint16
	font    wmfFont // 当前字体
	//width, height uint16  // 宽高

	// DC window
	wx, wy, ww, wh int

	// DC window offset
	wox, woy int

	// DC window scale
	wsx, wsy float64

	// DC mapping scale
	mx, my float64

	textColor          string   // = "#000";
	fillMode           uint16   // 填充模式，透明或者按设置填充
	fillColor          ColorRef // 填充颜色、背景颜色, rgb 颜色， 如#000000
	textAlign          string   // 文本水平对齐方式
	verticalAlign      string   // 文本垂直对齐方式
	textAlignMode      uint16
	brush              LogBrush
	polyfillmode       uint16
	pen                Pen
	currentX, currentY float64

	// viewport (device units)
	vx, vy, vw, vh int

	palette    *Palette
	breakExtra uint16
	breakCount uint16

	// 前景 ROP2、位图拉伸模式与字符间距（P2）
	rop2        uint16
	stretchMode uint16
	charExtra   uint16

	// 当前选中的对象槽位；-1 表示未选择（P2）
	selectedBrush   int
	selectedPen     int
	selectedFont    int
	selectedPalette int

	// 剪裁区域（设备坐标，半开区间）；nil 表示未设置剪裁（P4）
	clip           *p4Region
	selectedRegion int
}

type Record interface {
	getSize() uint32
}

type WMF struct {
	r      *bytes.Reader
	parser map[uint16]func() (Record, error)

	device       Device // svg 绘制驱动
	Header       Header
	dc           wmfDc
	dcStack      []wmfDc
	dcStackIndex int

	// https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/aeab62b8-03ab-48c0-8176-09c392f3c9da
	// META_CREATEBRUSHINDIRECT 	2.3.4.1		Creates a Brush Object (section 2.2.1.11) from a LogBrush Object (section 2.2.2.10).
	// META_CREATEFONTINDIRECT 		2.3.4.2 	Creates a Font Object (section 2.2.1.2).
	// META_CREATEPALETTE 			2.3.4.3 	Creates a Palette Object (section 2.2.1.3).
	// META_CREATEPATTERNBRUSH 		2.3.4.4 	Creates a Brush Object with a pattern specified by a bitmap.
	// META_CREATEPENINDIRECT 		2.3.4.5 	Creates a Pen Object (section 2.2.1.4).
	// META_CREATEREGION 			2.3.4.6 	Creates a Region Object (section 2.2.1.5).
	// META_DELETEOBJECT 			2.3.4.7 	Deletes an existing object.
	// META_DIBCREATEPATTERNBRUSH 	2.3.4.8 	Creates a Brush Object with a pattern specified by a DIB.
	// META_SELECTCLIPREGION 		2.3.4.9 	Specifies the clipping region in the playback device context with a specified Region Object.
	// META_SELECTOBJECT 			2.3.4.10 	Specifies a graphics object in the playback device context.
	// META_SELECTPALETTE 			2.3.4.11 	Specifies the palette in the playback device context with a specified Palette Object.
	objects []interface{}

	Texts Texts
	scan  bool

	scale  float64
	safety wmfSafety
}

type Text struct {
	Str string
	X   int16
	Y   int16
}

type Texts []Text

func (a Texts) Len() int           { return len(a) }
func (a Texts) Less(i, j int) bool { return a[i].X < a[j].X }
func (a Texts) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

// 根据x坐标进行排序，这里没有根据y坐标进行分组，多行的文本会有问题
// 如果需要分组，这里需要对文本本身进行宽高的计算，暂时不支持
func (a Texts) String() string {
	sort.Sort(a)

	var str strings.Builder
	for _, t := range a {
		str.WriteString(t.Str)
	}

	return str.String()
}

type Option func(w *WMF)

func WithDevice(d Device) Option {
	return func(w *WMF) {
		w.device = d
	}
}

func NewWMF(data []byte, opts ...Option) (*WMF, error) {
	w := &WMF{
		r:      bytes.NewReader(data),
		parser: make(map[uint16]func() (Record, error)),
		device: &emptyDevice{},
		safety: wmfSafety{limits: defaultLimits()},
	}

	for _, opt := range opts {
		opt(w)
	}

	if len(data) > w.safety.limits.MaxInputBytes {
		return nil, fmt.Errorf("wmf: input size %d exceeds limit %d", len(data), w.safety.limits.MaxInputBytes)
	}

	// DC window
	w.dc.wx = 0
	w.dc.wy = 0
	w.dc.ww = 0
	w.dc.wh = 0

	// DC window offset
	w.dc.wox = 0
	w.dc.woy = 0

	// DC window scale
	w.dc.wsx = 1.0
	w.dc.wsy = 1.0

	// DC mapping scale
	w.dc.mx = 1.0
	w.dc.my = 1.0

	w.dc.textColor = "#000"
	w.dc.fillMode = OPAQUE //TRANSPARENT //"evenodd"
	w.dc.textAlign = "left"
	w.dc.verticalAlign = "top"
	w.dc.brush.BrushStyle = BS_NULL
	w.dc.polyfillmode = ALTERNATE

	w.dc.pen.PenStyle = uint16((int32(w.dc.pen.PenStyle) & int32(0-PS_STYLE_MASK-1)) | int32(PS_SOLID&PS_STYLE_MASK))
	w.dc.pen.PenStyle = uint16((int32(w.dc.pen.PenStyle) & int32(0-PS_ENDCAP_MASK-1)) | int32((PS_ENDCAP_ROUND)&PS_ENDCAP_MASK))
	w.dc.pen.PenStyle = uint16((int32(w.dc.pen.PenStyle) & int32(0-PS_JOIN_MASK-1)) | int32(PS_JOIN_ROUND&PS_JOIN_MASK))
	w.dc.pen.PenStyle = uint16((int32(w.dc.pen.PenStyle) & int32(0-PS_TYPE_MASK-1)) | int32(PS_COSMETIC&PS_TYPE_MASK))
	w.dc.pen.Width.X = 1

	w.p2InitDC()

	err := w.parseHeader()
	if err != nil {
		return nil, err
	}

	if int(w.Header.NumberOfObjects) > w.safety.limits.MaxObjects {
		return nil, fmt.Errorf("wmf: object count %d exceeds limit %d", w.Header.NumberOfObjects, w.safety.limits.MaxObjects)
	}

	w.objects = make([]interface{}, w.Header.NumberOfObjects)
	for i := 0; i < int(w.Header.NumberOfObjects); i++ {
		w.objects[i] = nil
	}

	if w.Header.Type != MEMORYMETAFILE && w.Header.Type != DISKMETAFILE {
		return w, errors.New("Invalid file format.")
	}

	w.parser[META_SETBKMODE] = w.parseMETA_SETBKMODE_Record       // 设置了背景模式
	w.parser[META_SETBKCOLOR] = w.parseMETA_SETBKCOLOR_Record     // 设置了背景颜色
	w.parser[META_SETTEXTALIGN] = w.parseMETA_SETTEXTALIGN_Record // 文本对齐方式
	w.parser[META_SETWINDOWORG] = w.parseMETA_SETWINDOWORG_Record // 定义了播放设备上下文中的输出窗口原点。
	w.parser[META_SETWINDOWEXT] = w.parseMETA_SETWINDOWEXT_Record // 宽高，META _ SETWINDOWEXT Record 定义了回放设备上下文中输出窗口的水平和垂直范围。

	// META _ ESCAPE Record 指定了 WMF 功能的扩展，这些扩展不能通过 RecordType
	//枚举中定义的其他记录直接获得(2.1.1.1节)。
	//MetafileEscapes 枚举(2.1.1.17节)列出了这些扩展。
	w.parser[META_ESCAPE] = w.parseMETA_ESCAPE_Record

	// META _ SETTEXTCHAREXTRA 记录定义了回放设备上下文中文本对齐的字符间距。
	//当输出一行对齐的文本时，每个字符(包括中断字符)之间的空格被添加到空格中。
	w.parser[META_SETTEXTCHAREXTRA] = w.parseMETA_SETTEXTCHAREXTRA_Record

	w.parser[META_EXTTEXTOUT] = w.parseMETA_EXTTEXTOUT_Record
	w.parser[META_TEXTOUT] = w.parseMETA_TEXTOUT_Record

	w.parser[META_SETTEXTCOLOR] = w.parseMETA_SETTEXTCOLOR_Record
	w.parser[META_MOVETO] = w.parseMETA_MOVETO_Record
	w.parser[META_CREATEFONTINDIRECT] = w.parseMETA_CREATEFONTINDIRECT_Record
	w.parser[META_SELECTOBJECT] = w.parseMETA_SELECTOBJECT_Record
	w.parser[META_DELETEOBJECT] = w.parseMETA_DELETEOBJECT_Record
	w.parser[META_SAVEDC] = w.parseMETA_SAVEDC_Record
	w.parser[META_SETMAPMODE] = w.parseMETA_SETMAPMODE_Record

	// META _ SETSTRETCHBLTMODE Record 在回放设备上下文中定义位图拉伸模式。
	w.parser[META_SETSTRETCHBLTMODE] = w.parseMETA_SETSTRETCHBLTMODE_Record

	//META _ SETROP2 Record 在回放设备上下文中定义前台光栅操作混合模式。
	//前景混合模式是将钢笔和填充对象的内部与输出表面上的前景色相结合的模式。
	w.parser[META_SETROP2] = w.parseMETA_SETROP2_Record
	w.parser[META_SETPOLYFILLMODE] = w.parseMETA_SETPOLYFILLMODE_Record
	w.parser[META_CREATEBRUSHINDIRECT] = w.parseMETA_CREATEBRUSHINDIRECT_Record
	w.parser[META_CREATEPENINDIRECT] = w.parseMETA_CREATEPENINDIRECT_Record

	// The META_RESTOREDC Record restores the playback device context from a previously saved device context.
	w.parser[META_RESTOREDC] = w.parseMETA_RESTOREDC_Record
	w.parser[META_POLYGON] = w.parseMETA_POLYGON_Record
	w.parser[META_ELLIPSE] = w.parseMETA_ELLIPSE_Record
	w.parser[META_POLYLINE] = w.parseMETA_POLYLINE_Record
	w.parser[META_RECTANGLE] = w.parseMETA_RECTANGLE_Record
	w.parser[META_SETVIEWPORTORG] = w.parseMETA_SETVIEWPORTORG_Record
	w.parser[META_SETVIEWPORTEXT] = w.parseMETA_SETVIEWPORTEXT_Record
	w.parser[META_OFFSETWINDOWORG] = w.parseMETA_OFFSETWINDOWORG_Record
	w.parser[META_OFFSETVIEWPORTORG] = w.parseMETA_OFFSETVIEWPORTORG_Record
	w.parser[META_SCALEWINDOWEXT] = w.parseMETA_SCALEWINDOWEXT_Record
	w.parser[META_SCALEVIEWPORTEXT] = w.parseMETA_SCALEVIEWPORTEXT_Record
	w.parser[META_FLOODFILL] = w.parseMETA_FLOODFILL_Record
	w.parser[META_CREATEPALETTE] = w.parseMETA_CREATEPALETTE_Record
	w.parser[META_POLYPOLYGON] = w.parseMETA_POLYPOLYGON_Record
	w.parser[META_LINETO] = w.parseMETA_LINETO_Record
	w.parser[META_STRETCHDIB] = w.parseMETA_STRETCHDIB_Record

	w.parser[META_ARC] = w.parseMETA_ARC_Record
	w.parser[META_CHORD] = w.parseMETA_CHORD_Record
	w.parser[META_PIE] = w.parseMETA_PIE_Record
	w.parser[META_ROUNDRECT] = w.parseMETA_ROUNDRECT_Record
	w.parser[META_SETPIXEL] = w.parseMETA_SETPIXEL_Record
	w.parser[META_PATBLT] = w.parseMETA_PATBLT_Record
	w.parser[META_DIBSTRETCHBLT] = w.parseMETA_DIBSTRETCHBLT_Record
	w.parser[META_DIBBITBLT] = w.parseMETA_DIBBITBLT_Record
	w.parser[META_SELECTPALETTE] = w.parseMETA_SELECTPALETTE_Record
	w.parser[META_INTERSECTCLIPRECT] = w.parseMETA_INTERSECTCLIPRECT_Record
	w.parser[META_EXCLUDECLIPRECT] = w.parseMETA_EXCLUDECLIPRECT_Record
	w.parser[META_SETTEXTJUSTIFICATION] = w.parseMETA_SETTEXTJUSTIFICATION_Record
	w.p4RegisterParsers()

	if w.device.GetMaxWidth() <= 0 || w.device.GetMaxHeight() <= 0 {
		width, height := w.Size()
		w.device.SetMaxWidth(float64(width))
		w.device.SetMaxHeight(float64(height))
	}

	offset, err := w.r.Seek(0, io.SeekCurrent)
	if err != nil {
		return nil, err
	}

	w.scan = true
	w.resetRecordState()

	err = w.parseRecords()
	if err != nil {
		return nil, err
	}

	w.scale = fitScaleFor(w.device, w.dc.ww, w.dc.wh)

	w.scan = false
	if _, err = w.r.Seek(offset, io.SeekStart); err != nil {
		return nil, err
	}
	w.resetRecordState()

	w.device.deviceBegin(w)

	err = w.parseRecords()
	if err != nil {
		return nil, err
	}

	w.device.deviceEnd()

	return w, nil
}

func (w *WMF) Text() string {
	return w.Texts.String()
}

func (w *WMF) readByte(c int) error {
	if c <= 0 {
		return nil
	}
	if int64(c) > int64(w.r.Len()) {
		return io.ErrUnexpectedEOF
	}
	for i := 0; i < c; i++ {
		_, err := w.r.ReadByte()
		if err != nil {
			return err
		}
	}

	return nil
}

func (w *WMF) unreadCount(c int) error {
	if c <= 0 {
		return nil
	}
	pos := int64(w.r.Size()) - int64(w.r.Len())
	if int64(c) > pos {
		return io.ErrUnexpectedEOF
	}
	for i := 0; i < c; i++ {
		err := w.r.UnreadByte()
		if err != nil {
			return err
		}
	}

	return nil
}

func (w *WMF) parseHeader() error {
	err := binary.Read(w.r, binary.LittleEndian, &w.Header.Key)
	if err != nil {
		return err
	}

	if w.Header.Key == 0x9AC6CDD7 {
		w.safety.hasPlaceable = true
		err = binary.Read(w.r, binary.LittleEndian, &w.Header.HWmf)
		if err != nil {
			return err
		}

		err = binary.Read(w.r, binary.LittleEndian, &w.Header.BoundingBox)
		if err != nil {
			return err
		}

		err = binary.Read(w.r, binary.LittleEndian, &w.Header.Inch)
		if err != nil {
			return err
		}

		err = binary.Read(w.r, binary.LittleEndian, &w.Header.Reserved)
		if err != nil {
			return err
		}

		err = binary.Read(w.r, binary.LittleEndian, &w.Header.Checksum)
		if err != nil {
			return err
		}

		err = binary.Read(w.r, binary.LittleEndian, &w.Header.Type)
		if err != nil {
			return err
		}

		err = binary.Read(w.r, binary.LittleEndian, &w.Header.HeaderSize)
		if err != nil {
			return err
		}
	} else {
		err = w.unreadCount(4)
		if err != nil {
			return err
		}

		err = binary.Read(w.r, binary.LittleEndian, &w.Header.Type)
		if err != nil {
			return err
		}

		err = binary.Read(w.r, binary.LittleEndian, &w.Header.HeaderSize)
		if err != nil {
			return err
		}
	}

	if w.Header.HeaderSize != 9 {
		return errors.New("invalid wmf fail")
	}

	err = binary.Read(w.r, binary.LittleEndian, &w.Header.Version)
	if err != nil {
		return err
	}

	err = binary.Read(w.r, binary.LittleEndian, &w.Header.SizeLow)
	if err != nil {
		return err
	}

	err = binary.Read(w.r, binary.LittleEndian, &w.Header.SizeHigh)
	if err != nil {
		return err
	}

	err = binary.Read(w.r, binary.LittleEndian, &w.Header.NumberOfObjects)
	if err != nil {
		return err
	}

	err = binary.Read(w.r, binary.LittleEndian, &w.Header.MaxRecord)
	if err != nil {
		return err
	}

	err = binary.Read(w.r, binary.LittleEndian, &w.Header.NumberOfMembers)
	if err != nil {
		return err
	}

	return w.validateHeader()
}

type baseRecord struct {
	RecordSize     uint32
	RecordFunction uint16
}

func (r baseRecord) getSize() uint32 {
	return r.RecordSize
}

// META _ SETBKMODE Record 在回放设备上下文中定义背景光栅操作混合模式。
// 背景混合模式是用于将钢笔、文本、阴影笔刷和填充对象的内部与输出表面上的背景颜色组合在一起的模式。
type META_SETBKMODE_Record struct {
	baseRecord
	BkMode   uint16 // 只能是 https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9433d37e-aa70-4438-8f0b-47c25e8723a9
	Reserved uint16 // 坑：<58> Section 2.3.5.15: Windows NT 3.1, Windows NT 3.5, and Windows NT 3.51 implementations do not write this field to WMF metafiles.
}

// 设置背景模式
func (w *WMF) parseMETA_SETBKMODE_Record() (Record, error) {
	var record META_SETBKMODE_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	maxSize := (int64(record.RecordSize) - 3) * 2
	if maxSize < 2 {
		if err := w.recordInvalid("record too small for META_SETBKMODE"); err != nil {
			return nil, err
		}
		return record, nil
	}
	err = binary.Read(w.r, binary.LittleEndian, &record.BkMode)
	if err != nil {
		return nil, err
	}
	maxSize -= 2

	if maxSize > 0 {
		err = binary.Read(w.r, binary.LittleEndian, &record.Reserved)
		if err != nil {
			return nil, err
		}
	}

	if record.BkMode != TRANSPARENT && record.BkMode != OPAQUE {
		return nil, errors.New("invalid bk mode")
	}

	if !w.scan {
		w.dc.fillMode = record.BkMode
	}

	return record, nil
}

type ColorRef struct {
	Red      uint8 //(1 byte: An 8-bit unsigned integer that defines the relative intensity of red.
	Green    uint8 //(1 byte: An 8-bit unsigned integer that defines the relative intensity of green.
	Blue     uint8 //(1 byte: An 8-bit unsigned integer that defines the relative intensity of blue.
	Reserved uint8 //(1 byte: An 8-bit unsigned integer that MUST be 0x00.
}

func (c ColorRef) Color() string {
	return Int32ToHexColor(c)
}

type META_SETBKCOLOR_Record struct {
	baseRecord
	ColorRef ColorRef
}

// META _ SETBKCOLOR Record 将播放设备上下文中的背景颜色设置为指定的颜色，如果设备不能表示指定的颜色，则设置为最近的物理颜色。
func (w *WMF) parseMETA_SETBKCOLOR_Record() (Record, error) {
	var record META_SETBKCOLOR_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		w.dc.fillColor = record.ColorRef //Int32ToHexColor(record.ColorRef)
	}

	return record, nil
}

// META _ SETTEXTALIGN Record 在回放设备上下文中定义文本对齐值。
type META_SETTEXTALIGN_Record struct {
	baseRecord
	// TextAlignmentMode（2字节）：一个定义文本对齐的16位无符号整数。
	//对于具有水平基线的文本，此值必须是一个或多个TextAlignmentMode标志（第2.1.2.3节）的组合，
	//对于具有垂直基线的文本必须是VerticalTextAlignment模式标志（第2.1.2节）的结合。
	TextAlignmentMode uint16
	Reserved          uint16
}

func (w *WMF) parseMETA_SETTEXTALIGN_Record() (Record, error) {
	var record META_SETTEXTALIGN_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	//text-align: start;
	//text-align: end;
	//text-align: left;
	//text-align: right;
	//text-align: center;
	//text-align: justify;
	//text-align: justify-all;
	//text-align: match-parent;

	//vertical-align: baseline;
	//vertical-align: sub;
	//vertical-align: super;
	//vertical-align: text-top;
	//vertical-align: text-bottom;
	//vertical-align: middle;
	//vertical-align: top;
	//vertical-align: bottom;

	//textAlign     string // 文本水平对齐方式
	//verticalAlign string // 文本垂直对齐方式

	if !w.scan {
		// TA_CENTER(0x0006) 含 TA_RIGHT(0x0002) 位，必须先判 center。
		switch {
		case record.TextAlignmentMode&TA_CENTER == TA_CENTER:
			w.dc.textAlign = "center"
		case record.TextAlignmentMode&TA_RIGHT != 0:
			w.dc.textAlign = "right"
		default:
			w.dc.textAlign = "left"
		}

		// TA_BOTTOM(0x0008) 与 TA_BASELINE(0x0018) 共享垂直对齐位。
		switch record.TextAlignmentMode & (TA_BOTTOM | TA_BASELINE) {
		case TA_BOTTOM:
			w.dc.verticalAlign = "bottom"
		case TA_BASELINE:
			w.dc.verticalAlign = "baseline"
		default:
			w.dc.verticalAlign = "top"
		}

		w.dc.textAlignMode = record.TextAlignmentMode
	}

	return record, nil
}

type META_SETWINDOWORG_Record struct {
	baseRecord
	Y int16
	X int16
}

// META SETWINDOWORG Record 定义了播放设备上下文中的输出窗口原点。
func (w *WMF) parseMETA_SETWINDOWORG_Record() (Record, error) {
	var record META_SETWINDOWORG_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		w.dc.wy = int(record.Y)
		w.dc.wx = int(record.X)
	}

	return record, nil
}

// META _ SETWINDOWEXT Record 定义了回放设备上下文中输出窗口的水平和垂直范围。
// 可以简单理解为就是宽高
type META_SETWINDOWEXT_Record struct {
	baseRecord
	Y int16
	X int16
}

func (w *WMF) parseMETA_SETWINDOWEXT_Record() (Record, error) {
	var record META_SETWINDOWEXT_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	w.dc.ww = int(record.X)
	w.dc.wh = int(record.Y)
	if !w.scan {
		w.p2SyncMapping()
	}

	return record, nil
}

// https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/55961a7b-f6f6-4f0b-a76b-b4cf652bc86b
// META _ ESCAPE Record 指定了 WMF 功能的扩展，这些扩展不能通过 RecordType 枚举中定义的其他记录直接获得(2.1.1.1节)。
// MetafileEscapes 枚举(2.1.1.17节)列出了这些扩展。
// MetafileEscapes 枚举指定了打印机驱动程序功能，这些功能可能不能通过 RecordType 枚举中定义的 WMF 记录直接访问(2.1.1.1节)。
type META_ESCAPE_Record struct {
	baseRecord
	EscapeFunction uint16
	ByteCount      uint16
	EscapeData     []byte //(variable: An array of bytes of size ByteCount.
}

func (w *WMF) parseMETA_ESCAPE_Record() (Record, error) {
	var record META_ESCAPE_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.EscapeFunction)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.ByteCount)
	if err != nil {
		return nil, err
	}

	rem := int64(record.RecordSize-3)*2 - 4
	need := int64(record.ByteCount)
	if record.ByteCount&1 > 0 {
		need++
	}
	if rem < 0 || need > rem || int64(record.ByteCount) > int64(w.r.Len()) || need > int64(w.r.Len()) {
		if err := w.recordInvalid(fmt.Sprintf("META_ESCAPE data (ByteCount=%d) does not fit in record payload %d", record.ByteCount, rem)); err != nil {
			return nil, err
		}
		return record, nil
	}
	if int(record.ByteCount) > w.safety.limits.MaxEscapeBytes {
		if err := w.recordInvalid(fmt.Sprintf("META_ESCAPE ByteCount %d exceeds limit %d", record.ByteCount, w.safety.limits.MaxEscapeBytes)); err != nil {
			return nil, err
		}
		return record, nil
	}

	record.EscapeData = make([]byte, record.ByteCount)
	if err = w.readFull(record.EscapeData); err != nil {
		return nil, err
	}

	if record.ByteCount&1 > 0 {
		_, err = w.r.ReadByte()
		if err != nil {
			return nil, err
		}
	}

	return record, nil
}

// META _ SETTEXTCHAREXTRA 记录定义了回放设备上下文中文本对齐的字符间距。
// 当输出一行对齐的文本时，每个字符(包括中断字符)之间的空格被添加到空格中。
type META_SETTEXTCHAREXTRA_Record struct {
	baseRecord
	CharExtra uint16
}

func (w *WMF) parseMETA_SETTEXTCHAREXTRA_Record() (Record, error) {
	var record META_SETTEXTCHAREXTRA_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		w.p2SetCharExtra(record.CharExtra)
	}

	return record, nil
}

// META _ EXTTEXTOUT Record 通过使用在回放设备上下文中定义的字体、背景颜色和文本颜色来输出文本。
// 可以选择提供裁剪、不透明或两者兼而有之的尺寸。
type META_EXTTEXTOUT_Record struct {
	baseRecord

	Y            int16  // (2 bytes: A 16-bit signed integer that defines the y-coordinate, in logical units, where the text string is to be located.
	X            int16  // (2 bytes: A 16-bit signed integer that defines the x-coordinate, in logical units, where the text string is to be located.
	StringLength int16  // (2 bytes: A 16-bit signed integer that defines the length of the string.
	fwOpts       uint16 // (2 bytes: A 16-bit unsigned integer that defines the use of the application-defined rectangle. This member can be a combination of one or more values in the ExtTextOutOptions Flags (section 2.1.2.2).
	Rectangle    *Rect  // (8 bytes: An optional 8-byte Rect Object (section 2.2.2.18).) When either ETO_CLIPPED, ETO_OPAQUE, or both are specified, the rectangle defines the dimensions, in logical coordinates, used for clipping, opaquing, or both. When neither ETO_CLIPPED nor ETO_OPAQUE is specified, the coordinates in Rectangle are ignored.

	//(variable: A variable-length string that specifies the text to be drawn.
	//The string does not need to be null-terminated,
	//because StringLength specifies the length of the string.
	//If the length is odd, an extra byte is placed after it so that the
	//following member (optional Dx) is aligned on a 16-bit boundary.
	//The string will be decoded based on the font object currently selected into
	//the playback device context. If a font matching the font object’s specification
	//is not found, the decoding is undefined. If a matching font is found that matches
	//the charset specified in the font object, the string should be decoded with
	//the codepages in the following table.
	//CharSet 				CodePage ID
	//ANSI_CHARSET 			1252
	//OEM_CHARSET			437
	//SHIFTJIS_CHARSET		932
	//HANGEUL_CHARSET		949
	//JOHAB_CHARSET			1361
	//GB2312_CHARSET		936
	//CHINESEBIG5_CHARSET	950
	//HEBREW_CHARSET		1255
	//ARABIC_CHARSET		1256
	//GREEK_CHARSET			1253
	//TURKISH_CHARSET		1254
	//BALTIC_CHARSET		1257
	//EASTEUROPE_CHARSET	1250
	//RUSSIAN_CHARSET		1251
	//THAI_CHARSET			874
	//VIETNAMESE_CHARSET	1258
	//SYMBOL_CHARSET		42
	String string

	//一个可选的16位有符号整数数组，指示相邻字符单元格起点之间的距离。
	//例如，Dx [ i ]逻辑单元分隔字符单元 i 和字符单元 i + 1的起点。
	//如果该字段存在，则必须与字符串中的字符数相同。
	Dx []int16 //(variable: An optional array of 16-bit signed integers that indicate the distance between origins of adjacent character cells. For example, Dx[i] logical units separate the origins of character cell i and character cell i + 1. If this field is present, there MUST be the same number of values as there are characters in the string.
}

func (w *WMF) parseMETA_EXTTEXTOUT_Record() (Record, error) {
	var record META_EXTTEXTOUT_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	maxSize := int64(record.RecordSize-3) * 2
	if maxSize < 8 {
		return nil, fmt.Errorf("META_EXTTEXTOUT record too small: payload %d", maxSize)
	}
	err = binary.Read(w.r, binary.LittleEndian, &record.Y)
	if err != nil {
		return nil, err
	}
	maxSize -= 2
	err = binary.Read(w.r, binary.LittleEndian, &record.X)
	if err != nil {
		return nil, err
	}
	maxSize -= 2
	err = binary.Read(w.r, binary.LittleEndian, &record.StringLength)
	if err != nil {
		return nil, err
	}
	maxSize -= 2
	err = binary.Read(w.r, binary.LittleEndian, &record.fwOpts)
	if err != nil {
		return nil, err
	}
	maxSize -= 2
	if record.fwOpts&0x0002 > 0 || record.fwOpts&0x0004 > 0 {
		if maxSize < 8 {
			return nil, fmt.Errorf("META_EXTTEXTOUT rectangle exceeds record payload")
		}
		record.Rectangle = &Rect{}
		err = binary.Read(w.r, binary.LittleEndian, record.Rectangle)
		if err != nil {
			return nil, err
		}
		maxSize -= 8
	}
	if record.StringLength < 0 {
		return nil, fmt.Errorf("META_EXTTEXTOUT negative string length %d", record.StringLength)
	}
	if int(record.StringLength) > w.safety.limits.MaxStringLength {
		return nil, fmt.Errorf("META_EXTTEXTOUT string length %d exceeds limit %d", record.StringLength, w.safety.limits.MaxStringLength)
	}
	if int64(record.StringLength) > maxSize || int64(record.StringLength) > int64(w.r.Len()) {
		return nil, fmt.Errorf("META_EXTTEXTOUT string length %d exceeds record payload %d", record.StringLength, maxSize)
	}
	var str = make([]byte, record.StringLength)
	err = w.readFull(str)
	if err != nil {
		return nil, err
	}
	maxSize -= int64(record.StringLength)
	charset := getCharset(w.dc.font.CharSet)

	str, err = ToUTF8(charset, str)
	if err != nil {
		return nil, err
	}
	record.String = string(str)
	if record.StringLength&1 > 0 {
		if maxSize < 1 {
			return nil, fmt.Errorf("META_EXTTEXTOUT padding exceeds record payload")
		}
		_, err = w.r.ReadByte()
		if err != nil {
			return nil, err
		}
		maxSize -= 1
	}

	if maxSize > 0 {
		if needDx := int64(record.StringLength) * 2; needDx <= maxSize {
			for i := 0; i < int(record.StringLength); i++ {
				var t int16
				err = binary.Read(w.r, binary.LittleEndian, &t)
				maxSize -= 2
				if err != nil {
					return nil, err
				}

				record.Dx = append(record.Dx, t)
			}
		} else if needDx > 0 {
			if err := w.recordInvalid(fmt.Sprintf("META_EXTTEXTOUT Dx array (%d bytes) exceeds remaining payload %d", needDx, maxSize)); err != nil {
				return nil, err
			}
		}
	}

	if !w.scan {
		w.device.drawText(w, record)
		w.Texts = append(w.Texts, Text{
			Str: record.String,
			X:   record.X,
			Y:   record.Y,
		})
	}

	if maxSize > 0 {
		skip := maxSize
		if skip > int64(w.r.Len()) {
			skip = int64(w.r.Len())
		}
		if skip > 0 {
			if err := w.readByte(int(skip)); err != nil {
				return nil, err
			}
		}
	}

	return record, nil
}

type META_TEXTOUT_Record struct {
	baseRecord
	StringLength int16  // (2 bytes): length of the string, in bytes
	String       string // (variable): text to draw; padded to WORD boundary when length is odd
	YStart       int16  // (2 bytes): y-coordinate, in logical units
	XStart       int16  // (2 bytes): x-coordinate, in logical units
}

// META _ SETTEXTCOLOR Record 在回放设备上下文中定义文本前景色。
type META_SETTEXTCOLOR_Record struct {
	baseRecord

	ColorRef ColorRef
}

func (w *WMF) parseMETA_SETTEXTCOLOR_Record() (Record, error) {
	var record META_SETTEXTCOLOR_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		w.dc.textColor = Int32ToHexColor(record.ColorRef)
	}

	return record, nil
}

// META _ MOVETO Record 将回放设备上下文中的输出位置设置为指定的点。
type META_MOVETO_Record struct {
	baseRecord

	Y int16
	X int16
}

func (w *WMF) parseMETA_MOVETO_Record() (Record, error) {
	var record META_MOVETO_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		w.dc.currentX = float64(record.X) //w.toAbsoluteY(float64(record.X))
		w.dc.currentY = float64(record.Y) //w.toAbsoluteY(float64(record.Y))
	}

	return record, nil
}

type wmfFont struct {
	Height         int16
	Width          int16
	Escapement     int16
	Orientation    int16
	Weight         int16
	Italic         int8
	Underline      int8
	StrikeOut      int8
	CharSet        uint8
	OutPrecision   uint8
	ClipPrecision  uint8
	Quality        uint8
	PitchAndFamily int8
	Facename       [32]byte
}

// Facename (32 bytes): A null-terminated string of up to 32 8-bit Latin-1 [ISO/IEC-8859-1] ANSI characters
// that specifies the typeface name of the font. Any characters following the terminating null are ignored.
func (f wmfFont) GetName() string {
	for i, v := range f.Facename {
		if v == 0 {
			o, _ := DecodeAnsi(f.Facename[:i])
			return string(o)
		}
	}

	return ""
}

// META CREATEFONTINDIRECT 记录创建一个字体对象(2.2.1.2节)
type META_CREATEFONTINDIRECT_Record struct {
	baseRecord
	Font wmfFont
}

func (w *WMF) parseMETA_CREATEFONTINDIRECT_Record() (Record, error) {
	var record META_CREATEFONTINDIRECT_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.Font)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		w.addObj(record)
		w.dc.font = record.Font
	}

	return record, nil
}

type META_SELECTOBJECT_Record struct {
	baseRecord
	ObjectIndex uint16
}

func (w *WMF) parseMETA_SELECTOBJECT_Record() (Record, error) {
	var record META_SELECTOBJECT_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		idx := int(record.ObjectIndex)
		if idx >= len(w.objects) {
			if err := w.recordInvalid(fmt.Sprintf("META_SELECTOBJECT index %d out of range (%d objects)", record.ObjectIndex, len(w.objects))); err != nil {
				return nil, err
			}
			return record, nil
		}
		obj := w.objects[idx]
		switch obj.(type) {

		case META_CREATEFONTINDIRECT_Record:
			w.dc.font = obj.(META_CREATEFONTINDIRECT_Record).Font
			w.p2MarkSelectedFont(idx)
			break

		case META_CREATEPENINDIRECT_Record:
			w.dc.pen = obj.(META_CREATEPENINDIRECT_Record).Pen
			w.dc.pen.PenStyle = uint16((int32(w.dc.pen.PenStyle) & int32(0-PS_STYLE_MASK-1)) | int32(w.dc.pen.PenStyle&PS_STYLE_MASK))
			w.dc.pen.PenStyle = uint16((int32(w.dc.pen.PenStyle) & int32(0-PS_ENDCAP_MASK-1)) | int32((w.dc.pen.PenStyle)&PS_ENDCAP_MASK))
			w.dc.pen.PenStyle = uint16((int32(w.dc.pen.PenStyle) & int32(0-PS_JOIN_MASK-1)) | int32(w.dc.pen.PenStyle&PS_JOIN_MASK))
			w.dc.pen.PenStyle = uint16((int32(w.dc.pen.PenStyle) & int32(0-PS_TYPE_MASK-1)) | int32(int(w.dc.pen.PenStyle)&PS_TYPE_MASK))
			w.p2MarkSelectedPen(idx)

			break

		case META_CREATEBRUSHINDIRECT_Record:
			w.dc.brush = obj.(META_CREATEBRUSHINDIRECT_Record).LogBrush
			w.p2MarkSelectedBrush(idx)
			break

		default:
			if err := w.recordInvalid(fmt.Sprintf("META_SELECTOBJECT index %d is not a selectable object", record.ObjectIndex)); err != nil {
				return nil, err
			}
		}
	}

	return record, nil
}

type META_DELETEOBJECT_Record struct {
	baseRecord
	ObjectIndex uint16
}

func (w *WMF) parseMETA_DELETEOBJECT_Record() (Record, error) {
	var record META_DELETEOBJECT_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		idx := int(record.ObjectIndex)
		if idx >= len(w.objects) {
			if err := w.recordInvalid(fmt.Sprintf("META_DELETEOBJECT index %d out of range (%d objects)", record.ObjectIndex, len(w.objects))); err != nil {
				return nil, err
			}
			return record, nil
		}
		if w.objects[idx] == nil {
			if err := w.recordInvalid(fmt.Sprintf("META_DELETEOBJECT index %d is not a valid object", record.ObjectIndex)); err != nil {
				return nil, err
			}
			return record, nil
		}
		if w.p2ObjectSelected(idx) {
			if err := w.recordInvalid(fmt.Sprintf("META_DELETEOBJECT index %d is currently selected", record.ObjectIndex)); err != nil {
				return nil, err
			}
			return record, nil
		}
		w.objects[idx] = nil
	}

	return record, nil
}

type META_SAVEDC_Record struct {
	baseRecord
}

func (w *WMF) parseMETA_SAVEDC_Record() (Record, error) {
	var record META_SAVEDC_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		if w.dcStackIndex >= w.safety.limits.MaxDCStack || len(w.dcStack) >= w.safety.limits.MaxDCStack {
			if err := w.recordInvalid(fmt.Sprintf("META_SAVEDC DC stack depth %d exceeds limit %d", w.dcStackIndex, w.safety.limits.MaxDCStack)); err != nil {
				return nil, err
			}
			return record, nil
		}
		w.dcStack = append(w.dcStack, w.dc)
		w.dcStackIndex++
	}

	return record, nil
}

type META_SETMAPMODE_Record struct {
	baseRecord
	MapMode uint16
}

func (w *WMF) parseMETA_SETMAPMODE_Record() (Record, error) {
	var record META_SETMAPMODE_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		w.p2SetMapMode(record.MapMode)
	}

	return record, nil
}

// 位图拉伸模式
// https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b839b18a-a47c-4a44-b365-ef17d3c89e9a
const (
	BLACKONWHITE = 0x0001
	WHITEONBLACK = 0x0002
	COLORONCOLOR = 0x0003
	HALFTONE     = 0x0004
)

// META _ SETSTRETCHBLTMODE Record 在回放设备上下文中定义位图拉伸模式。
type META_SETSTRETCHBLTMODE_Record struct {
	baseRecord
	StretchMode uint16
	//<62> Section 2.3.5.23: Windows NT 3.1, Windows NT 3.5, and Windows NT 3.51 implementations do not write this field to WMF metafiles.
	Reserved uint16
}

func (w *WMF) parseMETA_SETSTRETCHBLTMODE_Record() (Record, error) {
	var record META_SETSTRETCHBLTMODE_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	maxSize := (int64(record.RecordSize) - 3) * 2
	if maxSize < 2 {
		if err := w.recordInvalid("record too small for META_SETSTRETCHBLTMODE"); err != nil {
			return nil, err
		}
		return record, nil
	}
	err = binary.Read(w.r, binary.LittleEndian, &record.StretchMode)
	if err != nil {
		return nil, err
	}
	maxSize -= 2

	if maxSize > 0 {
		err = binary.Read(w.r, binary.LittleEndian, &record.Reserved)
		if err != nil {
			return nil, err
		}
	}

	if !w.scan {
		w.p2SetStretchMode(record.StretchMode)
	}

	return record, nil
}

// https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/781a06bd-af9b-48b7-8e7d-d922de0f9c26
// META _ SETROP2 Record 在回放设备上下文中定义前台光栅操作混合模式。
// 前景混合模式是将钢笔和填充对象的内部与输出表面上的前景色相结合的模式。
type META_SETROP2_Record struct {
	baseRecord

	DrawMode uint16
	Reserved uint16 // <61> Section 2.3.5.22: Windows NT 3.1, Windows NT 3.5, and Windows NT 3.51 implementations do not write this field to WMF metafiles.
}

func (w *WMF) parseMETA_SETROP2_Record() (Record, error) {
	var record META_SETROP2_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	maxSize := (int64(record.RecordSize) - 3) * 2
	if maxSize < 2 {
		if err := w.recordInvalid("record too small for META_SETROP2"); err != nil {
			return nil, err
		}
		return record, nil
	}
	err = binary.Read(w.r, binary.LittleEndian, &record.DrawMode)
	if err != nil {
		return nil, err
	}
	maxSize -= 2

	if maxSize > 0 {
		err = binary.Read(w.r, binary.LittleEndian, &record.Reserved)
		if err != nil {
			return nil, err
		}
	}

	if !w.scan {
		w.p2SetROP2(record.DrawMode)
	}

	return record, nil
}

// META_SETPOLYFILMODE记录在播放设备上下文中为填充多边形的图形操作设置多边形填充模式。
type META_SETPOLYFILLMODE_Record struct {
	baseRecord

	PolyFillMode uint16
	Reserved     uint16 //<60> Section 2.3.5.20: Windows NT 3.1, Windows NT 3.5, and Windows NT 3.51 implementations do not write this field to WMF metafiles.
}

func (w *WMF) parseMETA_SETPOLYFILLMODE_Record() (Record, error) {
	var record META_SETPOLYFILLMODE_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	maxSize := (int64(record.RecordSize) - 3) * 2
	if maxSize < 2 {
		if err := w.recordInvalid("record too small for META_SETPOLYFILLMODE"); err != nil {
			return nil, err
		}
		return record, nil
	}
	err = binary.Read(w.r, binary.LittleEndian, &record.PolyFillMode)
	if err != nil {
		return nil, err
	}
	maxSize -= 2

	if maxSize > 0 {
		err = binary.Read(w.r, binary.LittleEndian, &record.Reserved)
		if err != nil {
			return nil, err
		}
	}

	//ALTERNATE = 0x0001,
	//WINDING = 0x0002
	if !w.scan {
		w.dc.polyfillmode = record.PolyFillMode //"evenodd" fillMode
	}

	return record, nil
}

type LogBrush struct {
	BrushStyle uint16
	ColorRef   ColorRef
	BrushHatch uint16
}

type META_CREATEBRUSHINDIRECT_Record struct {
	baseRecord
	LogBrush LogBrush
}

func (w *WMF) parseMETA_CREATEBRUSHINDIRECT_Record() (Record, error) {
	var record META_CREATEBRUSHINDIRECT_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		w.addObj(record)
		w.dc.brush = record.LogBrush
	}

	return record, nil
}

type Pen struct {
	PenStyle uint16 //https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2af5f7e4-9abb-4fb4-b428-d739c8b23829
	Width    PointS
	ColorRef ColorRef
}

type META_CREATEPENINDIRECT_Record struct {
	baseRecord
	Pen Pen
}

func (w *WMF) parseMETA_CREATEPENINDIRECT_Record() (Record, error) {
	var record META_CREATEPENINDIRECT_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.Pen)
	if err != nil {
		return nil, err
	}

	// P3：保留原始 Width.X（<=0 时由后端解释为 1 设备单位的发丝线），不再强制 clamp 到 1。
	if !w.scan {
		w.addObj(record)
		w.dc.pen = record.Pen
		w.dc.pen.PenStyle = uint16((int32(w.dc.pen.PenStyle) & int32(0-PS_STYLE_MASK-1)) | int32(record.Pen.PenStyle&PS_STYLE_MASK))
		w.dc.pen.PenStyle = uint16((int32(w.dc.pen.PenStyle) & int32(0-PS_ENDCAP_MASK-1)) | int32((record.Pen.PenStyle)&PS_ENDCAP_MASK))
		w.dc.pen.PenStyle = uint16((int32(w.dc.pen.PenStyle) & int32(0-PS_JOIN_MASK-1)) | int32(record.Pen.PenStyle&PS_JOIN_MASK))
		w.dc.pen.PenStyle = uint16((int32(w.dc.pen.PenStyle) & int32(0-PS_TYPE_MASK-1)) | int32(int(record.Pen.PenStyle)&PS_TYPE_MASK))
	}

	return record, nil
}

type META_RESTOREDC_Record struct {
	baseRecord
	NSavedDC uint16
}

func (w *WMF) parseMETA_RESTOREDC_Record() (Record, error) {
	var record META_RESTOREDC_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		if err := w.p2RestoreDC(record.NSavedDC); err != nil {
			return nil, err
		}
	}

	return record, nil
}

type PointS struct {
	X int16
	Y int16
}

// META _ POLYON 记录绘制一个由两个或多个顶点通过直线连接的多边形。
// 使用钢笔勾勒出多边形的轮廓，并使用在回放设备上下文中定义的画笔和多边形填充模式进行填充。
type META_POLYGON_Record struct {
	baseRecord
	NumberOfPoints uint16
	APoints        []PointS
}

func (w *WMF) parseMETA_POLYGON_Record() (Record, error) {
	var record META_POLYGON_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.NumberOfPoints)
	if err != nil {
		return nil, err
	}

	if int(record.NumberOfPoints) > w.safety.limits.MaxPoints {
		if err := w.recordInvalid(fmt.Sprintf("META_POLYGON point count %d exceeds limit %d", record.NumberOfPoints, w.safety.limits.MaxPoints)); err != nil {
			return nil, err
		}
		return record, nil
	}
	rem := int64(record.RecordSize-3)*2 - 2
	need := int64(record.NumberOfPoints) * 4
	if rem < 0 || need > rem || need > int64(w.r.Len()) {
		if err := w.recordInvalid(fmt.Sprintf("META_POLYGON points (%d bytes) exceed record payload %d", need, rem)); err != nil {
			return nil, err
		}
		return record, nil
	}

	record.APoints = make([]PointS, record.NumberOfPoints)

	for i := 0; i < int(record.NumberOfPoints); i++ {
		var p PointS
		err = binary.Read(w.r, binary.LittleEndian, &p)
		if err != nil {
			return nil, err
		}

		record.APoints[i] = p
	}

	if !w.scan {
		w.device.drawPolygon(w, record)
	}

	return record, nil
}

// META _ ELLIPSE Record 绘制一个椭圆。椭圆的中心是指定边框的中心。
// 椭圆是通过使用钢笔勾勒出来的，并通过使用画笔填充; 这些是在回放设备上下文中定义的。
type META_ELLIPSE_Record struct {
	baseRecord

	BottomRect int16
	RightRect  int16
	TopRect    int16
	LeftRect   int16
}

func (w *WMF) parseMETA_ELLIPSE_Record() (Record, error) {
	var record META_ELLIPSE_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		w.device.drawEllipse(w, record)
	}

	return record, nil
}

type META_POLYLINE_Record struct {
	baseRecord
	NumberOfPoints uint16
	APoints        []PointS
}

func (w *WMF) parseMETA_POLYLINE_Record() (Record, error) {
	var record META_POLYLINE_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.NumberOfPoints)
	if err != nil {
		return nil, err
	}

	if int(record.NumberOfPoints) > w.safety.limits.MaxPoints {
		if err := w.recordInvalid(fmt.Sprintf("META_POLYLINE point count %d exceeds limit %d", record.NumberOfPoints, w.safety.limits.MaxPoints)); err != nil {
			return nil, err
		}
		return record, nil
	}
	rem := int64(record.RecordSize-3)*2 - 2
	need := int64(record.NumberOfPoints) * 4
	if rem < 0 || need > rem || need > int64(w.r.Len()) {
		if err := w.recordInvalid(fmt.Sprintf("META_POLYLINE points (%d bytes) exceed record payload %d", need, rem)); err != nil {
			return nil, err
		}
		return record, nil
	}

	record.APoints = make([]PointS, record.NumberOfPoints)
	for i := 0; i < int(record.NumberOfPoints); i++ {
		var p PointS
		err = binary.Read(w.r, binary.LittleEndian, &p)
		if err != nil {
			return nil, err
		}

		record.APoints[i] = p
	}

	if !w.scan {
		w.device.polyline(w, record)
	}

	return record, nil
}

type META_RECTANGLE_Record struct {
	baseRecord
	BottomRect int16 // (2 bytes: A 16-bit signed integer that defines the y-coordinate, in logical units, of the lower-right corner of the rectangle.
	RightRect  int16 // (2 bytes: A 16-bit signed integer that defines the x-coordinate, in logical units, of the lower-right corner of the rectangle.
	TopRect    int16 // (2 bytes: A 16-bit signed integer that defines the y-coordinate, in logical units, of the upper-left corner of the rectangle.
	LeftRect   int16 // (2 bytes: A 16-bit signed integer that defines the x-coordinate, in logical units, of the upper-left corner of the rectangle.
}

func (w *WMF) parseMETA_RECTANGLE_Record() (Record, error) {
	var record META_RECTANGLE_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		w.device.drawRectangle(w, record)
	}

	return record, nil
}

type META_SETVIEWPORTORG_Record struct {
	baseRecord
	Y int16
	X int16
}

func (w *WMF) parseMETA_SETVIEWPORTORG_Record() (Record, error) {
	var record META_SETVIEWPORTORG_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}
	if !w.scan {
		w.dc.vy = int(record.Y)
		w.dc.vx = int(record.X)
	}
	return record, nil
}

type META_SETVIEWPORTEXT_Record struct {
	baseRecord
	Y int16
	X int16
}

func (w *WMF) parseMETA_SETVIEWPORTEXT_Record() (Record, error) {
	var record META_SETVIEWPORTEXT_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}
	w.dc.vw = int(record.X)
	w.dc.vh = int(record.Y)
	if !w.scan {
		w.dc.mx = w.p2RatioX()
		w.dc.my = w.p2RatioY()
	}
	return record, nil
}

type META_OFFSETWINDOWORG_Record struct {
	baseRecord
	YOffset int16
	XOffset int16
}

func (w *WMF) parseMETA_OFFSETWINDOWORG_Record() (Record, error) {
	var record META_OFFSETWINDOWORG_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}
	if !w.scan {
		w.dc.woy += int(record.YOffset)
		w.dc.wox += int(record.XOffset)
	}
	return record, nil
}

type META_OFFSETVIEWPORTORG_Record struct {
	baseRecord
	YOffset int16
	XOffset int16
}

func (w *WMF) parseMETA_OFFSETVIEWPORTORG_Record() (Record, error) {
	var record META_OFFSETVIEWPORTORG_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}
	if !w.scan {
		w.dc.vy += int(record.YOffset)
		w.dc.vx += int(record.XOffset)
	}
	return record, nil
}

type META_SCALEWINDOWEXT_Record struct {
	baseRecord
	yDenom int16
	yNum   int16
	xDenom int16
	xNum   int16
}

// 缩放
func (w *WMF) parseMETA_SCALEWINDOWEXT_Record() (Record, error) {
	var record META_SCALEWINDOWEXT_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord); err != nil {
		return nil, err
	}
	// 未导出字段无法由 binary.Read 反射写入，逐字段读取。
	if err := binary.Read(w.r, binary.LittleEndian, &record.yDenom); err != nil {
		return nil, err
	}
	if err := binary.Read(w.r, binary.LittleEndian, &record.yNum); err != nil {
		return nil, err
	}
	if err := binary.Read(w.r, binary.LittleEndian, &record.xDenom); err != nil {
		return nil, err
	}
	if err := binary.Read(w.r, binary.LittleEndian, &record.xNum); err != nil {
		return nil, err
	}

	if !w.scan {
		if record.xDenom != 0 && record.xNum != 0 {
			w.dc.wsx = (w.dc.wsx * float64(record.xNum)) / float64(record.xDenom)
		}
		if record.yDenom != 0 && record.yNum != 0 {
			w.dc.wsy = (w.dc.wsy * float64(record.yNum)) / float64(record.yDenom)
		}
		w.p2SyncMapping()
	}

	return record, nil
}

type META_SCALEVIEWPORTEXT_Record struct {
	baseRecord
	yDenom int16
	yNum   int16
	xDenom int16
	xNum   int16
}

func (w *WMF) parseMETA_SCALEVIEWPORTEXT_Record() (Record, error) {
	var record META_SCALEVIEWPORTEXT_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord); err != nil {
		return nil, err
	}
	// 未导出字段无法由 binary.Read 反射写入，逐字段读取。
	if err := binary.Read(w.r, binary.LittleEndian, &record.yDenom); err != nil {
		return nil, err
	}
	if err := binary.Read(w.r, binary.LittleEndian, &record.yNum); err != nil {
		return nil, err
	}
	if err := binary.Read(w.r, binary.LittleEndian, &record.xDenom); err != nil {
		return nil, err
	}
	if err := binary.Read(w.r, binary.LittleEndian, &record.xNum); err != nil {
		return nil, err
	}
	if !w.scan {
		if record.xDenom != 0 && record.xNum != 0 {
			w.dc.vw = int(float64(w.dc.vw) * float64(record.xNum) / float64(record.xDenom))
		}
		if record.yDenom != 0 && record.yNum != 0 {
			w.dc.vh = int(float64(w.dc.vh) * float64(record.yNum) / float64(record.yDenom))
		}
		w.dc.mx = w.p2RatioX()
		w.dc.my = w.p2RatioY()
	}
	return record, nil
}

type META_FLOODFILL_Record struct {
	baseRecord
	ColorRef ColorRef
	YStart   int16
	XStart   int16
}

func (w *WMF) parseMETA_FLOODFILL_Record() (Record, error) {
	var record META_FLOODFILL_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}
	if !w.scan {
		w.device.floodFill(w, record)
	}

	return record, nil
}

type PaletteEntry struct {
	Red    byte
	Green  byte
	Blue   byte
	Values byte
}

type Palette struct {
	Start           uint16
	NumberOfEntries uint16
	aPaletteEntries []PaletteEntry
}

type META_CREATEPALETTE_Record struct {
	baseRecord
	Palette Palette
}

func (w *WMF) addObj(obj interface{}) {
	if w.scan {
		return
	}
	i := -1
	for j := range w.objects {
		if w.objects[j] == nil {
			i = j
			break
		}
	}
	if i < 0 {
		w.safety.pendingErr = fmt.Errorf("object table full (%d objects)", len(w.objects))
		return
	}

	w.objects[i] = obj
	w.p2NoteObjectCreated(i, obj)
}

func (w *WMF) parseMETA_CREATEPALETTE_Record() (Record, error) {
	var record META_CREATEPALETTE_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.Palette.Start)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.Palette.NumberOfEntries)
	if err != nil {
		return nil, err
	}

	if int(record.Palette.NumberOfEntries) > w.safety.limits.MaxPaletteEntries {
		if err := w.recordInvalid(fmt.Sprintf("META_CREATEPALETTE entries %d exceeds limit %d", record.Palette.NumberOfEntries, w.safety.limits.MaxPaletteEntries)); err != nil {
			return nil, err
		}
		return record, nil
	}
	rem := int64(record.RecordSize-3)*2 - 4
	need := int64(record.Palette.NumberOfEntries) * 4
	if rem < 0 || need > rem || need > int64(w.r.Len()) {
		if err := w.recordInvalid(fmt.Sprintf("META_CREATEPALETTE entries (%d bytes) exceed record payload %d", need, rem)); err != nil {
			return nil, err
		}
		return record, nil
	}

	for i := 0; i < int(record.Palette.NumberOfEntries); i++ {
		var e PaletteEntry
		err = binary.Read(w.r, binary.LittleEndian, &e)
		if err != nil {
			return nil, err
		}

		record.Palette.aPaletteEntries = append(record.Palette.aPaletteEntries, e)
	}

	if !w.scan {
		w.addObj(record)
	}

	return record, nil
}

// META _ POLYPOLYGON 记录绘制一系列封闭的多边形。使用钢笔勾勒出每个多边形的轮廓，
// 并使用画笔和多边形填充模式进行填充; 这些模式在回放设备上下文中定义。此函数绘制的多边形可以重叠。
type META_POLYPOLYGON_Record struct {
	baseRecord
	PolyPolygon PolyPolygon
}

type PolyPolygon struct {
	NumberOfPolygons uint16

	aPointsPerPolygon []uint16
	aPoints           [][]PointS
}

func (w *WMF) parseMETA_POLYPOLYGON_Record() (Record, error) {
	var record META_POLYPOLYGON_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.PolyPolygon.NumberOfPolygons)
	if err != nil {
		return nil, err
	}

	if int(record.PolyPolygon.NumberOfPolygons) > w.safety.limits.MaxPoints {
		if err := w.recordInvalid(fmt.Sprintf("META_POLYPOLYGON polygon count %d exceeds limit %d", record.PolyPolygon.NumberOfPolygons, w.safety.limits.MaxPoints)); err != nil {
			return nil, err
		}
		return record, nil
	}
	rem := int64(record.RecordSize-3)*2 - 2
	needCounts := int64(record.PolyPolygon.NumberOfPolygons) * 2
	if rem < needCounts || needCounts > int64(w.r.Len()) {
		if err := w.recordInvalid(fmt.Sprintf("META_POLYPOLYGON point counts (%d bytes) exceed record payload %d", needCounts, rem)); err != nil {
			return nil, err
		}
		return record, nil
	}
	rem -= needCounts
	record.PolyPolygon.aPointsPerPolygon = make([]uint16, 0, record.PolyPolygon.NumberOfPolygons)
	totalPoints := int64(0)
	for i := 0; i < int(record.PolyPolygon.NumberOfPolygons); i++ {
		var ui16 uint16
		err = binary.Read(w.r, binary.LittleEndian, &ui16)
		if err != nil {
			return nil, err
		}

		totalPoints += int64(ui16)
		if totalPoints > int64(w.safety.limits.MaxPoints) {
			if err := w.recordInvalid(fmt.Sprintf("META_POLYPOLYGON total point count %d exceeds limit %d", totalPoints, w.safety.limits.MaxPoints)); err != nil {
				return nil, err
			}
			return record, nil
		}
		record.PolyPolygon.aPointsPerPolygon = append(record.PolyPolygon.aPointsPerPolygon, ui16)
	}
	needPoints := totalPoints * 4
	if needPoints > rem || needPoints > int64(w.r.Len()) {
		if err := w.recordInvalid(fmt.Sprintf("META_POLYPOLYGON points (%d bytes) exceed record payload %d", needPoints, rem)); err != nil {
			return nil, err
		}
		return record, nil
	}

	for i := 0; i < int(record.PolyPolygon.NumberOfPolygons); i++ {
		var aPoints []PointS

		for j := 0; j < int(record.PolyPolygon.aPointsPerPolygon[i]); j++ {
			var s PointS
			err = binary.Read(w.r, binary.LittleEndian, &s)
			if err != nil {
				return nil, err
			}

			aPoints = append(aPoints, s)
		}

		record.PolyPolygon.aPoints = append(record.PolyPolygon.aPoints, aPoints)
	}

	if !w.scan {
		w.device.drawPolypolygon(w, record)
	}

	return record, nil
}

type META_LINETO_Record struct {
	baseRecord
	Y int16
	X int16
}

func (w *WMF) parseMETA_LINETO_Record() (Record, error) {
	var record META_LINETO_Record
	err := binary.Read(w.r, binary.LittleEndian, &record)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		w.device.drawLine(w, record)
		w.dc.currentX = float64(record.X)
		w.dc.currentY = float64(record.Y)
	}

	return record, nil
}

type META_STRETCHDIB_Record struct {
	baseRecord

	RasterOperation uint32 // (4 bytes): A 32-bit unsigned integer that defines how the source pixels, the current brush in the playback device context, and the destination pixels are to be combined to form the new image. This code MUST be one of the values in the Ternary Raster Operation Enumeration (section 2.1.1.31).
	ColorUsage      uint16 // (2 bytes): A 16-bit unsigned integer that defines whether the Colors field of the DIB contains explicit RGB values or indexes into a palette. This value MUST be in the ColorUsage Enumeration (section 2.1.1.6).

	SrcHeight int16 // (2 bytes): A 16-bit signed integer that defines the height, in logical units, of the source rectangle.

	SrcWidth int16 //(2 bytes): A 16-bit signed integer that defines the width, in logical units, of the source rectangle.

	YSrc int16 //(2 bytes): A 16-bit signed integer that defines the y-coordinate, in logical units, of the source rectangle.

	XSrc int16 //(2 bytes): A 16-bit signed integer that defines the x-coordinate, in logical units, of the source rectangle.

	DestHeight int16 // (2 bytes): A 16-bit signed integer that defines the height, in logical units, of the destination rectangle.

	DestWidth int16 // (2 bytes): A 16-bit signed integer that defines the width, in logical units, of the destination rectangle.

	yDst int16 // (2 bytes): A 16-bit signed integer that defines the y-coordinate, in logical units, of the upper-left corner of the destination rectangle.

	xDst int16 // (2 bytes): A 16-bit signed integer that defines the x-coordinate, in logical units, of the upper-left corner of the destination rectangle.

	dib []byte
	//DIB DeviceIndependentBitmap
	//(variable): A variable-sized DeviceIndependentBitmap Object (section 2.2.2.9) that is the source of the color data.
	//
	//The source image in the DIB is specified in one of the following formats:
	//
	//An array of pixels with a structure specified by the ColorUsage field and information in the DeviceIndependentBitmap header.
	//
	//A JPEG image [JFIF].<52>
	//
	//A PNG image [W3C-PNG].<53>
	//
	//If the image format is JPEG or PNG, the ColorUsage field in this record MUST be set to DIB_RGB_COLORS, and the RasterOperation field MUST be set to SRCCOPY.
}

const (
	BI_BITCOUNT_0 = 0x0000
	BI_BITCOUNT_1 = 0x0001
	BI_BITCOUNT_2 = 0x0004
	BI_BITCOUNT_3 = 0x0008
	BI_BITCOUNT_4 = 0x0010
	BI_BITCOUNT_5 = 0x0018
	BI_BITCOUNT_6 = 0x0020

	// ColorUsage Enumeration (section 2.1.1.6).
	DIB_RGB_COLORS  = 0x0000
	DIB_PAL_COLORS  = 0x0001
	DIB_PAL_INDICES = 0x0002
)

type BitmapCoreHeader struct {
	HeaderSize uint32 // (4 bytes): A 32-bit unsigned integer that defines the size of this object, in bytes.
	Width      uint16 // (2 bytes): A 16-bit unsigned integer that defines the width of the DIB, in pixels.
	Height     uint16 // (2 bytes): A 16-bit unsigned integer that defines the height of the DIB, in pixels.
	Planes     uint16 // (2 bytes): A 16-bit unsigned integer that defines the number of planes for the target device. This value MUST be 0x0001.
	BitCount   uint16 //(2 bytes): A 16-bit unsigned integer that defines the format of each pixel, and the maximum number of colors in the DIB. This value MUST be in the BitCount Enumeration (section 2.1.1.3).
}

type BitmapInfoHeader struct {
	HeaderSize uint32 // (4 bytes): A 32-bit unsigned integer that defines the size of this object, in bytes.

	//(4 bytes): A 32-bit signed integer that defines the width of the DIB, in pixels.
	//This value MUST be positive.
	//This field SHOULD specify the width of the decompressed image file,
	//if the Compression value specifies JPEG or PNG format.<44>
	Width int32

	Height int32 // (4 bytes): A 32-bit signed integer that defines the height of the DIB, in pixels. This value MUST NOT be zero.

	Planes uint16 // (2 bytes): A 16-bit unsigned integer that defines the number of planes for the target device. This value MUST be 0x0001.

	BitCount uint16 // (2 bytes): A 16-bit unsigned integer that defines the number of bits that define each pixel and the maximum number of colors in the DIB. This value MUST be in the BitCount Enumeration (section 2.1.1.3).

	// (4 bytes): A 32-bit unsigned integer that defines the compression mode of the DIB. This value MUST be in the Compression Enumeration (section 2.1.1.7).
	//This value MUST NOT specify a compressed format if the DIB is a top-down bitmap, as indicated by the Height value.
	Compression uint32

	// (4 bytes): A 32-bit unsigned integer that defines the size, in bytes, of the image.
	//If the Compression value is BI_RGB, this value SHOULD be zero and MUST be ignored.<45>
	//If the Compression value is BI_JPEG or BI_PNG, this value MUST specify the size of the
	//JPEG or PNG image buffer, respectively.
	ImageSize uint32

	XPelsPerMeter int32 // (4 bytes): A 32-bit signed integer that defines the horizontal resolution, in pixels-per-meter, of the target device for the DIB.

	YPelsPerMeter int32 // (4 bytes): A 32-bit signed integer that defines the vertical resolution, in pixels-per-meter, of the target device for the DIB.

	// (4 bytes): A 32-bit unsigned integer that specifies the number of indexes in the color
	//table used by the DIB, as follows:
	//If this value is zero, the DIB uses the maximum number of colors that correspond to the BitCount value.
	//If this value is nonzero and the BitCount value is less than 16, this value specifies the number of colors used by the DIB.
	//If this value is nonzero and the BitCount value is 16 or greater, this value specifies the size of the color table used to optimize performance of the system palette.
	//Note If this value is nonzero and greater than the maximum possible size of the color table based on the BitCount value, the maximum color table size SHOULD be assumed.
	ColorUsed uint32

	// (4 bytes): A 32-bit unsigned integer that defines the number of color
	//indexes that are required for displaying the DIB. If this value is zero,
	//all color indexes are required.
	//A DIB is specified by a DeviceIndependentBitmap Object (section 2.2.2.9).
	//When the array of pixels in the DIB immediately follows the BitmapInfoHeader,
	//the DIB is a packed bitmap. In a packed bitmap, the ColorUsed value
	//MUST be either 0x00000000 or the actual size of the color table.
	ColorImportant uint32
}

type DeviceIndependentBitmap struct {
	DIBHeaderInfo interface{} //BitmapCoreHeader
	Colors        []interface{}
}

type RGBQuad struct {
	Blue uint8 // (1 byte): An 8-bit unsigned integer that defines the relative intensity of blue.

	Green uint8 // (1 byte): An 8-bit unsigned integer that defines the relative intensity of green.

	Red uint8 //(1 byte): An 8-bit unsigned integer that defines the relative intensity of red.

	Reserved uint8 // (1 byte): An 8-bit unsigned integer that MUST be 0x00.
}

func (record META_STRETCHDIB_Record) decodeToBase64() string {
	img := dibToBmp(record.dib)
	if img == nil {
		return ""
	}
	//os.WriteFile("D:/xxx.png", img, 0777)
	return "data:image/bmp;base64," + base64.StdEncoding.EncodeToString(img)
}

// Bitmap decodes the embedded DIB in a STRETCHDIB record to an image.Image.
func (record META_STRETCHDIB_Record) Bitmap() (image.Image, error) {
	if len(record.dib) == 0 {
		return nil, errors.New("empty dib")
	}
	if len(record.dib) < 36 {
		return nil, fmt.Errorf("invalid DIB: %d bytes is smaller than BITMAPINFOHEADER", len(record.dib))
	}
	bmpData := dibToBmp(record.dib)
	if bmpData == nil {
		return nil, fmt.Errorf("invalid DIB: unable to build BMP header")
	}
	img, err := bmp.Decode(bytes.NewReader(bmpData))
	return img, err
}

func (w *WMF) parseMETA_STRETCHDIB_Record() (Record, error) {
	var record META_STRETCHDIB_Record
	err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord)
	if err != nil {
		return nil, err
	}

	payload := int64(record.RecordSize-3) * 2
	if payload < 26 {
		return nil, errors.New("invalid STRETCHDIB size")
	}
	if payload > int64(w.safety.limits.MaxRecordBytes) {
		return nil, fmt.Errorf("META_STRETCHDIB payload %d exceeds limit %d", payload, w.safety.limits.MaxRecordBytes)
	}
	if payload > int64(w.r.Len()) {
		return nil, fmt.Errorf("META_STRETCHDIB truncated: need %d bytes, have %d", payload, w.r.Len())
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.RasterOperation)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.ColorUsage)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.SrcHeight)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.SrcWidth)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.YSrc)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.XSrc)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.DestHeight)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.DestWidth)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.yDst)
	if err != nil {
		return nil, err
	}

	err = binary.Read(w.r, binary.LittleEndian, &record.xDst)
	if err != nil {
		return nil, err
	}

	var headerSize uint32
	err = binary.Read(w.r, binary.LittleEndian, &headerSize)
	if err != nil {
		return nil, err
	}

	err = w.unreadCount(4)
	if err != nil {
		return nil, err
	}

	size := int64(payload) - 22
	if size > int64(w.safety.limits.MaxDIBBytes) {
		return nil, fmt.Errorf("META_STRETCHDIB DIB size %d exceeds limit %d", size, w.safety.limits.MaxDIBBytes)
	}
	if size > int64(w.r.Len()) {
		return nil, fmt.Errorf("META_STRETCHDIB DIB truncated: need %d bytes, have %d", size, w.r.Len())
	}

	//The first 32 bits of this field is the HeaderSize value. If it is 0x0000000C,
	//then this is a BitmapCoreHeader; otherwise, this is a BitmapInfoHeader.
	if headerSize == 0x0000000C {
		// BitmapCoreHeader DIBs are uncommon; skip drawing but consume the payload.
		record.dib = make([]byte, size)
		if err = w.readFull(record.dib); err != nil {
			return nil, err
		}
		return record, nil
	}

	record.dib = make([]byte, size)
	err = w.readFull(record.dib)
	if err != nil {
		return nil, err
	}

	if !w.scan {
		ok, err := w.checkDIB(record.dib)
		if err != nil {
			return nil, err
		}
		if ok {
			w.device.bmpDraw(w, record)
		}
	}

	return record, nil
}

func dibToBmp(dib []byte) []byte {
	if len(dib) < 36 {
		return nil
	}
	var length = len(dib) // dib.length;
	// dibToBmp
	var bmpData = make([]byte, length+14)

	/* BitmapFileHeader */
	bmpData[0] = 0x42
	bmpData[1] = 0x4D
	bmpData[2] = byte(length & 0xff)
	bmpData[3] = byte((length >> 8) & 0xff)
	bmpData[4] = byte((length >> 16) & 0xff)
	bmpData[5] = byte((length >> 24) & 0xff)

	// reserved 1
	bmpData[6] = 0x00
	bmpData[7] = 0x00

	// reserved 2
	bmpData[8] = 0x00
	bmpData[9] = 0x00

	/* BitmapInfoHeader */
	var biSize = (uint32(dib[0]) & 0xFF) + ((uint32(dib[1]) & 0xFF) << 8) +
		((uint32(dib[2]) & 0xFF) << 16) + ((uint32(dib[3]) & 0xFF) << 24)
	// offset
	var bfOffBits = int64(biSize + 14)

	var biBitCount = (uint16(dib[14]) & 0xFF) + ((uint16(dib[15]) & 0xFF) << 8)

	var clrUsed = (uint32(dib[32]) & 0xFF) + ((uint32(dib[33]) & 0xFF) << 8) +
		((uint32(dib[34]) & 0xFF) << 16) + ((uint32(dib[35]) & 0xFF) << 24)

	switch biBitCount {
	case 1:
		bfOffBits += (0x1 + 1) * 4
		break
	case 4:
		bfOffBits += (0xF + 1) * 4
		break
	case 8:
		bfOffBits += (0xFF + 1) * 4
		break
	case 16:
		if clrUsed != 0 {
			bfOffBits += (0xFFFF + 1) * 4
		}

		break
	case 24:
		if clrUsed != 0 {
			bfOffBits += (0xFFFFFF + 1) * 4

		}
		break
	case 32:
		if clrUsed != 0 {
			bfOffBits += (0xFFFFFFFF + 1) * 4

		}
		break
	}

	bmpData[10] = byte(bfOffBits & 0xFF)
	bmpData[11] = byte((bfOffBits >> 8) & 0xFF)
	bmpData[12] = byte((bfOffBits >> 16) & 0xFF)
	bmpData[13] = byte((bfOffBits >> 24) & 0xFF)

	// Copy dib data
	for i := 0; i < length; i++ {
		bmpData[14+i] = dib[i]
	}

	return bmpData
}

func (w *WMF) parseRecords() error {
	eofSeen := false
	for {
		offset, err := w.r.Seek(0, io.SeekCurrent)
		if err != nil {
			return err
		}
		index := w.safety.recordsSeen
		if w.r.Len() < 6 {
			if w.r.Len() == 0 && eofSeen {
				return nil
			}
			msg := fmt.Errorf("unexpected end of metafile: %d bytes remaining", w.r.Len())
			if w.safety.strict {
				return w.newRecordError(offset, index, 0, msg)
			}
			w.addRecordDiag(offset, index, 0, msg.Error())
			return nil
		}
		if index >= w.safety.limits.MaxRecords {
			return fmt.Errorf("wmf: record count exceeds limit %d at offset %d", w.safety.limits.MaxRecords, offset)
		}

		var record baseRecord
		if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
			return w.newRecordError(offset, index, 0, err)
		}

		w.safety.curOffset = offset
		w.safety.curIndex = index
		w.safety.curFunction = record.RecordFunction
		w.safety.curRecordSize = record.RecordSize
		w.safety.pendingErr = nil

		if record.RecordFunction == META_EOF {
			eofSeen = true
			if record.RecordSize != 3 {
				if err := w.recordInvalid(fmt.Sprintf("invalid EOF record size %d", record.RecordSize)); err != nil {
					return w.newRecordError(offset, index, record.RecordFunction, err)
				}
			}
			eofEnd := offset + 6
			if record.RecordSize >= 3 {
				eofEnd = offset + int64(record.RecordSize)*2
			}
			if eofEnd != w.safety.declaredEnd {
				if err := w.recordInvalid(fmt.Sprintf("EOF ends at %d but header declares %d", eofEnd, w.safety.declaredEnd)); err != nil {
					return w.newRecordError(offset, index, record.RecordFunction, err)
				}
			}
			if w.r.Len() > 0 {
				if err := w.recordInvalid(fmt.Sprintf("trailing %d bytes after EOF", w.r.Len())); err != nil {
					return w.newRecordError(offset, index, record.RecordFunction, err)
				}
			}
			return nil
		}

		if record.RecordSize < 3 {
			return w.newRecordError(offset, index, record.RecordFunction, fmt.Errorf("invalid record size %d", record.RecordSize))
		}
		payload := int64(record.RecordSize-3) * 2
		if payload > int64(w.safety.limits.MaxRecordBytes) {
			return w.newRecordError(offset, index, record.RecordFunction, fmt.Errorf("record payload %d exceeds limit %d", payload, w.safety.limits.MaxRecordBytes))
		}
		if payload > int64(w.r.Len()) {
			return w.newRecordError(offset, index, record.RecordFunction, fmt.Errorf("truncated record payload: need %d bytes, have %d", payload, w.r.Len()))
		}
		if record.RecordSize > w.safety.maxRecordWords {
			w.safety.maxRecordWords = record.RecordSize
		}
		if w.Header.MaxRecord >= 3 && record.RecordSize > w.Header.MaxRecord {
			if err := w.recordInvalid(fmt.Sprintf("record size %d exceeds header MaxRecord %d", record.RecordSize, w.Header.MaxRecord)); err != nil {
				return w.newRecordError(offset, index, record.RecordFunction, err)
			}
		}

		parseFunc, ok := w.parser[record.RecordFunction]
		if !ok {
			if w.safety.strict {
				return w.newRecordError(offset, index, record.RecordFunction, fmt.Errorf("unsupported record function 0x%04X", record.RecordFunction))
			}
			w.addRecordDiag(offset, index, record.RecordFunction, fmt.Sprintf("unsupported record function; skipped %d bytes", payload))
			fmt.Println("not support func ", record.RecordFunction)
			if err := w.readByte(int(payload)); err != nil {
				return w.newRecordError(offset, index, record.RecordFunction, err)
			}
			w.safety.recordsSeen++
			continue
		}

		if err := w.unreadCount(6); err != nil {
			return w.newRecordError(offset, index, record.RecordFunction, err)
		}

		r, err := parseFunc()
		if err != nil {
			return w.newRecordError(offset, index, record.RecordFunction, err)
		}
		if perr := w.safety.pendingErr; perr != nil {
			w.safety.pendingErr = nil
			if w.safety.strict {
				return w.newRecordError(offset, index, record.RecordFunction, perr)
			}
			w.addRecordDiag(offset, index, record.RecordFunction, perr.Error())
		}
		if r != nil && r.getSize() != record.RecordSize {
			msg := fmt.Sprintf("record size mismatch: parsed %d, declared %d", r.getSize(), record.RecordSize)
			if w.safety.strict {
				return w.newRecordError(offset, index, record.RecordFunction, fmt.Errorf("%s", msg))
			}
			w.addRecordDiag(offset, index, record.RecordFunction, msg)
		}
		if rem := w.recordRemaining(); rem < 0 {
			msg := fmt.Sprintf("parser read %d bytes past record boundary", -rem)
			if w.safety.strict {
				return w.newRecordError(offset, index, record.RecordFunction, fmt.Errorf("%s", msg))
			}
			w.addRecordDiag(offset, index, record.RecordFunction, msg)
		}

		next := offset + int64(record.RecordSize)*2
		if _, err := w.r.Seek(next, io.SeekStart); err != nil {
			return w.newRecordError(offset, index, record.RecordFunction, err)
		}
		w.safety.recordsSeen++
	}
}

func (w *WMF) Size() (uint16, uint16) {
	var defaultWidth int16
	var defaultHeight int16

	defaultWidth = int16(w.Header.BoundingBox.Right) - int16(w.Header.BoundingBox.Left)
	defaultHeight = int16(w.Header.BoundingBox.Top) - int16(w.Header.BoundingBox.Bottom)

	defaultWidth = int16(math.Abs(float64(defaultWidth)))
	defaultHeight = int16(math.Abs(float64(defaultHeight)))

	if defaultWidth > 0 && defaultHeight > 0 {
		return uint16(defaultWidth), uint16(defaultHeight)
	}

	if w.dc.ww < 0 {
		defaultWidth = int16(0 - w.dc.ww)
	} else {
		defaultWidth = int16(w.dc.ww)
	}

	if w.dc.wh < 0 {
		defaultHeight = int16(0 - w.dc.wh)
	} else {
		defaultHeight = int16(w.dc.wh)
	}

	return uint16(defaultWidth), uint16(defaultHeight)
}

func (w *WMF) toAbsoluteY(y float64) float64 {
	_, dy := w.logicalToDevice(0, y)
	return dy
}

func (w *WMF) toAbsoluteX(x float64) float64 {
	dx, _ := w.logicalToDevice(x, 0)
	return dx
}

// fitScaledDevice 标记「把 DC 窗口坐标直接当像素画」的设备。
// 这类设备的画布由 maxW/maxH 推导，几何必须乘同一个缩放比，
// 否则超出画布的部分会被裁掉（表现为「只显示局部」）。
// 自行按 dpi 缩放的后端（未实现 fitScaledDevice），因此拿到 scale = 1。
type fitScaledDevice interface {
	UsesFitScale() bool
}

// fitScaleFor 返回该设备应有的几何缩放比；不参与适配缩放的设备恒为 1。
func fitScaleFor(dev Device, ww, wh int) float64 {
	fs, ok := dev.(fitScaledDevice)
	if !ok || !fs.UsesFitScale() {
		return 1
	}
	return fitScale(float64(ww), float64(wh), dev.GetMaxWidth(), dev.GetMaxHeight())
}

// fitScale 是「画布尺寸」与「几何坐标」共用的唯一缩放比：
// 取宽高两个方向的较小值，永不放大（只缩不放）。
func fitScale(ww, wh, maxW, maxH float64) float64 {
	if math.IsNaN(ww) || math.IsInf(ww, 0) || ww < 0 {
		ww = 0
	}
	if math.IsNaN(wh) || math.IsInf(wh, 0) || wh < 0 {
		wh = 0
	}
	if ww < 1 {
		ww = 1
	}
	if wh < 1 {
		wh = 1
	}
	s := 1.0
	if maxW > 0 {
		s = math.Min(s, maxW/ww)
	}
	if maxH > 0 {
		s = math.Min(s, maxH/wh)
	}
	if s <= 0 || math.IsNaN(s) || math.IsInf(s, 0) {
		return 1
	}
	return s
}

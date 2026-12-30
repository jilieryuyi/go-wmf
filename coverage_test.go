package wmf

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var (
	covMetaConstRe  = regexp.MustCompile("^META_[A-Z0-9_]+$")
	covMetaRecRe    = regexp.MustCompile("^META_[A-Z0-9_]+_Record$")
	covMetaAnyRe    = regexp.MustCompile("^META_[A-Za-z0-9_]+$")
	covUUIDRe       = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")
	covDateRe       = regexp.MustCompile("^\\d{4}-\\d{2}-\\d{2}$")
	covHexRe        = regexp.MustCompile("^0x[0-9A-F]{4}$")
	covRecordSecRe  = regexp.MustCompile("^2\\.3\\.\\d+(\\.\\d+)*$")
	covTocSecRe     = regexp.MustCompile("^\\d+(\\.\\d+)*$")
	covEscapeRe     = regexp.MustCompile("^2\\.3\\.6\\.\\d+ [A-Z0-9_]+ Record$")
	covIntRe        = regexp.MustCompile("^-?(0|[1-9][0-9]*)$")
	covUpperModalRe = regexp.MustCompile("\\b(MUST|SHOULD|MAY)\\b")
	covLowerModalRe = regexp.MustCompile("\\b(must|should|may)\\b")
)

type covKind int

const (
	covKObject covKind = iota
	covKArray
	covKString
	covKNumber
	covKBool
	covKNull
)

type covNode struct {
	kind   covKind
	keys   []string
	fields map[string]*covNode
	elems  []*covNode
	str    string
	num    string
	b      bool
}

type covFieldBytes struct {
	Var string
	N   int
}

func (b *covFieldBytes) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if strings.HasPrefix(s, "\"") {
		var v string
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		b.Var = v
		return nil
	}
	var n int
	if err := json.Unmarshal(data, &n); err != nil {
		return err
	}
	b.N = n
	return nil
}

func (b covFieldBytes) String() string {
	if b.Var != "" {
		return b.Var
	}
	return strconv.Itoa(b.N)
}

type covField struct {
	Name        string        `json:"name"`
	Bytes       covFieldBytes `json:"bytes"`
	Optional    bool          `json:"optional"`
	Type        string        `json:"type"`
	Description string        `json:"description"`
}

type covRule struct {
	Record  string  `json:"record"`
	Section string  `json:"section"`
	Variant *string `json:"variant"`
	Field   string  `json:"field"`
	Text    string  `json:"text"`
}

type covVariant struct {
	Section       string     `json:"section"`
	Title         string     `json:"title"`
	UUID          string     `json:"uuid"`
	Link          string     `json:"link"`
	PageUpdatedAt string     `json:"pageUpdatedAt"`
	Lead          string     `json:"lead"`
	Fields        []covField `json:"fields"`
	Rules         []covRule  `json:"rules"`
}

type covAnalysis struct {
	Devs    []string `json:"devs"`
	Writes  []string `json:"writes"`
	Errs    []string `json:"errs"`
	Calls   []string `json:"calls"`
	Structs []string `json:"structs"`
}

type covTestRef struct {
	Test string `json:"test"`
	Via  string `json:"via"`
}

type covBackend struct {
	Raster string `json:"raster"`
	SVG    string `json:"svg"`
}

type covRecord struct {
	Name             string       `json:"name"`
	Value            uint16       `json:"value"`
	Hex              string       `json:"hex"`
	ConstLine        int          `json:"constLine"`
	ConstDeclared    bool         `json:"constDeclared"`
	SpecVersion      string       `json:"specVersion"`
	Section          string       `json:"section"`
	UUID             string       `json:"uuid"`
	Link             string       `json:"link"`
	Category         string       `json:"category"`
	Summary          string       `json:"summary"`
	Fields           []covField   `json:"fields"`
	Rules            []covRule    `json:"rules"`
	LowercaseModal   []covRule    `json:"lowercaseModal"`
	Variants         []covVariant `json:"variants"`
	Status           string       `json:"status"`
	StatusBasis      string       `json:"statusBasis"`
	ParserRegistered bool         `json:"parserRegistered"`
	RegisterLine     *int         `json:"registerLine"`
	ParseFunc        *string      `json:"parseFunc"`
	ParseFile        *string      `json:"parseFile"`
	ParseLine        *int         `json:"parseLine"`
	Analysis         *covAnalysis `json:"analysis"`
	TestRefs         []covTestRef `json:"testRefs"`
	Backend          covBackend   `json:"backend"`
	Gaps             []string     `json:"gaps"`
	PageUpdatedAt    string       `json:"pageUpdatedAt"`
	ParseNote        *string      `json:"parseNote"`
	IgnoreBasis      *string      `json:"ignoreBasis"`
	Note             *string      `json:"note"`
}

type covTocNode struct {
	Index     int     `json:"index"`
	Depth     int     `json:"depth"`
	Title     string  `json:"title"`
	Href      string  `json:"href"`
	UUID      *string `json:"uuid"`
	Kind      string  `json:"kind"`
	Section   *string `json:"section"`
	CoveredBy *string `json:"coveredBy"`
	Link      *string `json:"link"`
}

type covRevision struct {
	Date    string `json:"date"`
	Version string `json:"version"`
	Class   string `json:"class"`
}

type covCategory struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type covConventions struct {
	Language string `json:"language"`
	Status   string `json:"status"`
	Fields   string `json:"fields"`
	Rules    string `json:"rules"`
	TestRefs string `json:"testRefs"`
	Gaps     string `json:"gaps"`
	Backend  string `json:"backend"`
}

type covSources struct {
	SpecToc    string `json:"specToc"`
	RecordPage string `json:"recordPages"`
	RootPage   string `json:"rootPage"`
	Constants  string `json:"constants"`
	TestRefs   string `json:"testRefs"`
	Manifest   string `json:"manifest"`
}

type covSpec struct {
	Name              string         `json:"name"`
	Version           string         `json:"version"`
	RevisionClass     string         `json:"revisionClass"`
	RevisionDate      string         `json:"revisionDate"`
	RevisionLink      string         `json:"revisionLink"`
	RootUUID          string         `json:"rootUuid"`
	RootPageUpdatedAt string         `json:"rootPageUpdatedAt"`
	LinkTemplate      string         `json:"linkTemplate"`
	TocNodeCount      int            `json:"tocNodeCount"`
	Revisions         []covRevision  `json:"revisions"`
	PreviousRevisions []covRevision  `json:"previousRevisions"`
	StatusTerms       []string       `json:"statusTerms"`
	BackendTerms      []string       `json:"backendTerms"`
	Categories        []covCategory  `json:"categories"`
	Conventions       covConventions `json:"conventions"`
	Sources           covSources     `json:"sources"`
}

type covOptionalField struct {
	Record string `json:"record"`
	Field  string `json:"field"`
}

type covSummaries struct {
	Constants             int                `json:"constants"`
	RegisteredParsers     int                `json:"registeredParsers"`
	UnregisteredConstants []string           `json:"unregisteredConstants"`
	RecordPages           int                `json:"recordPages"`
	ConstantRecordPages   int                `json:"constantRecordPages"`
	SpecOnlyRecords       int                `json:"specOnlyRecords"`
	NonRecordEntries      int                `json:"nonRecordEntries"`
	TocNodes              int                `json:"tocNodes"`
	Fields                int                `json:"fields"`
	ConstantRecordFields  int                `json:"constantRecordFields"`
	SpecOnlyFields        int                `json:"specOnlyFields"`
	OptionalFields        int                `json:"optionalFields"`
	Rules                 int                `json:"rules"`
	LowercaseModal        int                `json:"lowercaseModal"`
	Variants              int                `json:"variants"`
	EscapeSubRecords      int                `json:"escapeSubRecords"`
	RevisionRows          int                `json:"revisionRows"`
	Samples               int                `json:"samples"`
	Tests                 int                `json:"tests"`
	StatusDistribution    map[string]int     `json:"statusDistribution"`
	CategoryDistribution  map[string]int     `json:"categoryDistribution"`
	TocKindDistribution   map[string]int     `json:"tocKindDistribution"`
	BackendDistribution   map[string]int     `json:"backendDistribution"`
	OptionalFieldList     []covOptionalField `json:"optionalFieldList"`
}

type covKnownGap struct {
	Records  []string `json:"records"`
	Phase    string   `json:"phase"`
	Category string   `json:"category"`
	Text     string   `json:"text"`
}

type covGlobalGap struct {
	ID          string `json:"id"`
	Phase       string `json:"phase"`
	Description string `json:"description"`
}

type covCoverage struct {
	SchemaVersion    int            `json:"schemaVersion"`
	GeneratedAt      string         `json:"generatedAt"`
	Spec             covSpec        `json:"spec"`
	Summaries        covSummaries   `json:"summaries"`
	SpecToc          []covTocNode   `json:"specToc"`
	NonRecordEntries []covTocNode   `json:"nonRecordEntries"`
	Records          []covRecord    `json:"records"`
	SpecOnlyRecords  []covRecord    `json:"specOnlyRecords"`
	KnownGaps        []covKnownGap  `json:"knownGaps"`
	GlobalGaps       []covGlobalGap `json:"globalGaps"`
}

type covManifestPlaceable struct {
	Key           string          `json:"key"`
	HmfHandle     int             `json:"hmfHandle"`
	Bbox          covManifestBbox `json:"bbox"`
	Inch          int             `json:"inch"`
	Reserved      uint32          `json:"reserved"`
	Checksum      string          `json:"checksum"`
	ChecksumValid bool            `json:"checksumValid"`
}

type covManifestBbox struct {
	Left   int `json:"left"`
	Top    int `json:"top"`
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
}

type covManifestHeader struct {
	Type            int    `json:"type"`
	HeaderSize      int    `json:"headerSize"`
	Version         string `json:"version"`
	SizeLow         int    `json:"sizeLow"`
	SizeHigh        int    `json:"sizeHigh"`
	NumberOfObjects int    `json:"numberOfObjects"`
	MaxRecordWords  int    `json:"maxRecordWords"`
	NumberOfMembers int    `json:"numberOfMembers"`
}

type covManifestSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type covManifestSample struct {
	File               string               `json:"file"`
	Bytes              int                  `json:"bytes"`
	SHA256             string               `json:"sha256"`
	SourceCommit       string               `json:"sourceCommit"`
	License            string               `json:"license"`
	Placeable          covManifestPlaceable `json:"placeable"`
	Header             covManifestHeader    `json:"header"`
	RecordCount        int                  `json:"recordCount"`
	RecordsEndOffset   int                  `json:"recordsEndOffset"`
	TrailingBytes      int                  `json:"trailingBytes"`
	RecordDistribution map[string]int       `json:"recordDistribution"`
	Size               covManifestSize      `json:"size"`
	Tests              []string             `json:"tests"`
}

type covManifestTest struct {
	File    string   `json:"file"`
	Kind    string   `json:"kind"`
	Samples []string `json:"samples"`
	Checks  string   `json:"checks"`
}

type covManifestTechnique struct {
	PlaceableMagic     string `json:"placeableMagic"`
	ChecksumRule       string `json:"checksumRule"`
	RecordsStartOffset int    `json:"recordsStartOffset"`
	RecordHeaderBytes  int    `json:"recordHeaderBytes"`
	WordBytes          int    `json:"wordBytes"`
}

type covManifest struct {
	Samples   []covManifestSample        `json:"samples"`
	Tests     map[string]covManifestTest `json:"tests"`
	Technique covManifestTechnique       `json:"technique"`
}

type covSigCount struct {
	path  string
	count int
}

type covPathCount struct {
	path  string
	count int
}

var covExpectedCoverageSigs = []covSigCount{
	{"$|schemaVersion,generatedAt,spec,summaries,specToc,nonRecordEntries,records,specOnlyRecords,knownGaps,globalGaps", 1},
	{"$.spec|name,version,revisionClass,revisionDate,revisionLink,rootUuid,rootPageUpdatedAt,linkTemplate,tocNodeCount,revisions,previousRevisions,statusTerms,backendTerms,categories,conventions,sources", 1},
	{"$.spec.revisions[*]|date,version,class", 58},
	{"$.spec.previousRevisions[*]|date,version,class", 57},
	{"$.spec.categories[*]|slug,title", 13},
	{"$.spec.conventions|language,status,fields,rules,testRefs,gaps,backend", 1},
	{"$.spec.sources|specToc,recordPages,rootPage,constants,testRefs,manifest", 1},
	{"$.summaries|constants,registeredParsers,unregisteredConstants,recordPages,constantRecordPages,specOnlyRecords,nonRecordEntries,tocNodes,fields,constantRecordFields,specOnlyFields,optionalFields,rules,lowercaseModal,variants,escapeSubRecords,revisionRows,samples,tests,statusDistribution,categoryDistribution,tocKindDistribution,backendDistribution,optionalFieldList", 1},
	{"$.summaries.statusDistribution|未实现,规范允许忽略,部分实现", 1},
	{"$.summaries.categoryDistribution|file-structure,object-management,dc-and-mapping,dc-stack,geometry,region-clip,pen-brush,text,palette,bitmap-dib,raster-op,escape,metadata-reserved", 1},
	{"$.summaries.tocKindDistribution|bitmap-variant,enumeration,escape-subrecord,flags,navigation,object,other,record,section,spec-only,structure", 1},
	{"$.summaries.backendDistribution|raster:不适用,raster:忽略,raster:支持,raster:降级,svg:不适用,svg:忽略,svg:支持,svg:降级,svg:未接入", 1},
	{"$.summaries.optionalFieldList[*]|record,field", 7},
	{"$.specToc[*]|index,depth,title,href,uuid,kind,section,coveredBy,link", 242},
	{"$.nonRecordEntries[*]|index,depth,title,href,uuid,kind,section,coveredBy,link", 165},
	{"$.records[*]|name,value,hex,constLine,specVersion,section,uuid,link,category,summary,fields,rules,lowercaseModal,variants,status,statusBasis,parserRegistered,registerLine,parseFunc,parseFile,parseLine,analysis,testRefs,backend,gaps,pageUpdatedAt,parseNote", 1},
	{"$.records[*].fields[*]|name,bytes,optional,type,description", 346},
	{"$.records[*].rules[*]|record,section,variant,field,text", 69},
	{"$.records[*].testRefs[*]|test,via", 140},
	{"$.records[*].backend|raster,svg", 70},
	{"$.records[*]|name,value,hex,constLine,specVersion,section,uuid,link,category,summary,fields,rules,lowercaseModal,variants,status,statusBasis,parserRegistered,registerLine,parseFunc,parseFile,parseLine,analysis,testRefs,backend,gaps,pageUpdatedAt", 68},
	{"$.records[*].analysis|devs,writes,errs,calls,structs", 57},
	{"$.records[*]|name,value,hex,constLine,specVersion,section,uuid,link,category,summary,fields,rules,lowercaseModal,variants,status,statusBasis,parserRegistered,registerLine,parseFunc,parseFile,parseLine,analysis,testRefs,backend,gaps,pageUpdatedAt,ignoreBasis", 1},
	{"$.records[*].lowercaseModal[*]|record,section,variant,field,text", 2},
	{"$.records[*].variants[*]|section,title,uuid,link,pageUpdatedAt,lead,fields,rules", 8},
	{"$.records[*].variants[*].fields[*]|name,bytes,optional,type,description", 16},
	{"$.records[*].variants[*].rules[*]|record,section,variant,field,text", 16},
	{"$.specOnlyRecords[*]|name,constDeclared,specVersion,section,uuid,link,category,summary,fields,rules,lowercaseModal,status,statusBasis,parserRegistered,registerLine,parseFunc,parseFile,parseLine,analysis,testRefs,backend,gaps,pageUpdatedAt", 2},
	{"$.specOnlyRecords[*].fields[*]|name,bytes,optional,type,description", 28},
	{"$.specOnlyRecords[*].rules[*]|record,section,variant,field,text", 18},
	{"$.specOnlyRecords[*].testRefs[*]|test,via", 14},
	{"$.specOnlyRecords[*].backend|raster,svg", 3},
	{"$.specOnlyRecords[*]|name,constDeclared,specVersion,section,uuid,link,category,summary,fields,rules,lowercaseModal,status,statusBasis,parserRegistered,registerLine,parseFunc,parseFile,parseLine,analysis,testRefs,backend,gaps,pageUpdatedAt,note", 1},
	{"$.knownGaps[*]|records,phase,category,text", 149},
	{"$.globalGaps[*]|id,phase,description", 13},
}

var covExpectedManifestSigs = []covSigCount{
	{"$|samples,tests,technique", 1},
	{"$.samples[*]|file,bytes,sha256,sourceCommit,license,placeable,header,recordCount,recordsEndOffset,trailingBytes,recordDistribution,size,tests", 3},
	{"$.samples[*].placeable|key,hmfHandle,bbox,inch,reserved,checksum,checksumValid", 3},
	{"$.samples[*].placeable.bbox|left,top,right,bottom", 3},
	{"$.samples[*].header|type,headerSize,version,sizeLow,sizeHigh,numberOfObjects,maxRecordWords,numberOfMembers", 3},
	{"$.samples[*].recordDistribution|0x0000,0x001E,0x0102,0x0103,0x0104,0x0106,0x0107,0x0127,0x012D,0x01F0,0x0201,0x0209,0x020B,0x020C,0x02FA,0x02FC,0x0324,0x0325,0x0418,0x041B,0x0626", 1},
	{"$.samples[*].size|width,height", 3},
	{"$.samples[*].recordDistribution|0x0000,0x0102,0x012D,0x012E,0x01F0,0x0201,0x0209,0x020B,0x020C,0x02FB,0x0626,0x0A32", 1},
	{"$.samples[*].recordDistribution|0x0000,0x0102,0x012D,0x012E,0x01F0,0x0201,0x0209,0x020B,0x020C,0x0213,0x0214,0x02FA,0x02FB,0x0626,0x0A32", 1},
	{"$.tests|TestNewWMFTestdata,TestNewWMFRejectsInvalidInput,TestDrawingRecordsRasterPlayback,TestRasterNullBrushDoesNotFill,TestRasterConcavePolygonNotOverFilled,TestRasterPolyPolygonAlternateCancels,TestRasterFrameOnlyRectangleDrawsNothing,TestRasterFitsWholePicture,TestPluginWMFSamplesRasterize,TestRenderToSVGTestdata,TestSVGDeviceWritesVectorPaths", 1},
	{"$.tests.TestNewWMFTestdata|file,kind,samples,checks", 1},
	{"$.tests.TestNewWMFRejectsInvalidInput|file,kind,samples,checks", 1},
	{"$.tests.TestDrawingRecordsRasterPlayback|file,kind,samples,checks", 1},
	{"$.tests.TestRasterNullBrushDoesNotFill|file,kind,samples,checks", 1},
	{"$.tests.TestRasterConcavePolygonNotOverFilled|file,kind,samples,checks", 1},
	{"$.tests.TestRasterPolyPolygonAlternateCancels|file,kind,samples,checks", 1},
	{"$.tests.TestRasterFrameOnlyRectangleDrawsNothing|file,kind,samples,checks", 1},
	{"$.tests.TestRasterFitsWholePicture|file,kind,samples,checks", 1},
	{"$.tests.TestPluginWMFSamplesRasterize|file,kind,samples,checks", 1},
	{"$.tests.TestRenderToSVGTestdata|file,kind,samples,checks", 1},
	{"$.tests.TestSVGDeviceWritesVectorPaths|file,kind,samples,checks", 1},
	{"$.technique|placeableMagic,checksumRule,recordsStartOffset,recordHeaderBytes,wordBytes", 1},
}

var covExpectedNullPaths = []covPathCount{
	{"$.nonRecordEntries[*].coveredBy", 157},
	{"$.nonRecordEntries[*].section", 1},
	{"$.records[*].analysis", 13},
	{"$.records[*].lowercaseModal[*].variant", 2},
	{"$.records[*].parseFile", 12},
	{"$.records[*].parseFunc", 13},
	{"$.records[*].parseLine", 12},
	{"$.records[*].registerLine", 13},
	{"$.records[*].rules[*].variant", 53},
	{"$.specOnlyRecords[*].analysis", 3},
	{"$.specOnlyRecords[*].parseFile", 1},
	{"$.specOnlyRecords[*].parseFunc", 1},
	{"$.specOnlyRecords[*].parseLine", 1},
	{"$.specOnlyRecords[*].registerLine", 3},
	{"$.specOnlyRecords[*].rules[*].variant", 18},
	{"$.specToc[*].coveredBy", 161},
	{"$.specToc[*].link", 4},
	{"$.specToc[*].section", 5},
	{"$.specToc[*].uuid", 4},
}

type covConstEntry struct {
	name  string
	value int
	line  int
}

var covExpectedConstants = []covConstEntry{
	{"META_EOF", 0x0000, 19},
	{"META_REALIZEPALETTE", 0x0035, 20},
	{"META_SETPALENTRIES", 0x0037, 21},
	{"META_SETBKMODE", 0x0102, 22},
	{"META_SETMAPMODE", 0x0103, 23},
	{"META_SETROP2", 0x0104, 24},
	{"META_SETRELABS", 0x0105, 25},
	{"META_SETPOLYFILLMODE", 0x0106, 26},
	{"META_SETSTRETCHBLTMODE", 0x0107, 27},
	{"META_SETTEXTCHAREXTRA", 0x0108, 28},
	{"META_RESTOREDC", 0x0127, 29},
	{"META_RESIZEPALETTE", 0x0139, 30},
	{"META_DIBCREATEPATTERNBRUSH", 0x0142, 31},
	{"META_SETLAYOUT", 0x0149, 32},
	{"META_SETBKCOLOR", 0x0201, 33},
	{"META_SETTEXTCOLOR", 0x0209, 34},
	{"META_OFFSETVIEWPORTORG", 0x0211, 35},
	{"META_LINETO", 0x0213, 36},
	{"META_MOVETO", 0x0214, 37},
	{"META_OFFSETCLIPRGN", 0x0220, 38},
	{"META_FILLREGION", 0x0228, 39},
	{"META_SETMAPPERFLAGS", 0x0231, 40},
	{"META_SELECTPALETTE", 0x0234, 41},
	{"META_POLYGON", 0x0324, 42},
	{"META_POLYLINE", 0x0325, 43},
	{"META_SETTEXTJUSTIFICATION", 0x020A, 44},
	{"META_SETWINDOWORG", 0x020B, 45},
	{"META_SETWINDOWEXT", 0x020C, 46},
	{"META_SETVIEWPORTORG", 0x020D, 47},
	{"META_SETVIEWPORTEXT", 0x020E, 48},
	{"META_OFFSETWINDOWORG", 0x020F, 49},
	{"META_SCALEWINDOWEXT", 0x0410, 50},
	{"META_SCALEVIEWPORTEXT", 0x0412, 51},
	{"META_EXCLUDECLIPRECT", 0x0415, 52},
	{"META_INTERSECTCLIPRECT", 0x0416, 53},
	{"META_ELLIPSE", 0x0418, 54},
	{"META_FLOODFILL", 0x0419, 55},
	{"META_FRAMEREGION", 0x0429, 56},
	{"META_ANIMATEPALETTE", 0x0436, 57},
	{"META_TEXTOUT", 0x0521, 58},
	{"META_POLYPOLYGON", 0x0538, 59},
	{"META_EXTFLOODFILL", 0x0548, 60},
	{"META_RECTANGLE", 0x041B, 61},
	{"META_SETPIXEL", 0x041F, 62},
	{"META_ROUNDRECT", 0x061C, 63},
	{"META_PATBLT", 0x061D, 64},
	{"META_SAVEDC", 0x001E, 65},
	{"META_PIE", 0x081A, 66},
	{"META_STRETCHBLT", 0x0B23, 67},
	{"META_ESCAPE", 0x0626, 68},
	{"META_INVERTREGION", 0x012A, 69},
	{"META_PAINTREGION", 0x012B, 70},
	{"META_SELECTCLIPREGION", 0x012C, 71},
	{"META_SELECTOBJECT", 0x012D, 72},
	{"META_SETTEXTALIGN", 0x012E, 73},
	{"META_ARC", 0x0817, 74},
	{"META_CHORD", 0x0830, 75},
	{"META_BITBLT", 0x0922, 76},
	{"META_EXTTEXTOUT", 0x0A32, 77},
	{"META_SETDIBTODEV", 0x0D33, 78},
	{"META_DIBBITBLT", 0x0940, 79},
	{"META_DIBSTRETCHBLT", 0x0B41, 80},
	{"META_STRETCHDIB", 0x0F43, 81},
	{"META_DELETEOBJECT", 0x01F0, 82},
	{"META_CREATEPALETTE", 0x00F7, 83},
	{"META_CREATEPATTERNBRUSH", 0x01F9, 84},
	{"META_CREATEPENINDIRECT", 0x02FA, 85},
	{"META_CREATEFONTINDIRECT", 0x02FB, 86},
	{"META_CREATEBRUSHINDIRECT", 0x02FC, 87},
	{"META_CREATEREGION", 0x06FF, 88},
}

type covParserEntry struct {
	name         string
	registerLine int
	parseFunc    string
	parseFile    string
	parseLine    int
}

var covExpectedParsers = []covParserEntry{
	{"META_SETBKMODE", 406, "parseMETA_SETBKMODE_Record", "wmf.go", 666},
	{"META_SETMAPMODE", 430, "parseMETA_SETMAPMODE_Record", "wmf.go", 1322},
	{"META_SETROP2", 437, "parseMETA_SETROP2_Record", "wmf.go", 1397},
	{"META_SETPOLYFILLMODE", 438, "parseMETA_SETPOLYFILLMODE_Record", "wmf.go", 1439},
	{"META_SETSTRETCHBLTMODE", 433, "parseMETA_SETSTRETCHBLTMODE_Record", "wmf.go", 1353},
	{"META_SETTEXTCHAREXTRA", 419, "parseMETA_SETTEXTCHAREXTRA_Record", "wmf.go", 914},
	{"META_RESTOREDC", 443, "parseMETA_RESTOREDC_Record", "wmf.go", 1542},
	{"META_SETBKCOLOR", 407, "parseMETA_SETBKCOLOR_Record", "wmf.go", 721},
	{"META_SETTEXTCOLOR", 424, "parseMETA_SETTEXTCOLOR_Record", "wmf.go", 1108},
	{"META_OFFSETVIEWPORTORG", 451, "parseMETA_OFFSETVIEWPORTORG_Record", "wmf.go", 1780},
	{"META_LINETO", 457, "parseMETA_LINETO_Record", "wmf.go", 2076},
	{"META_MOVETO", 425, "parseMETA_MOVETO_Record", "wmf.go", 1130},
	{"META_SELECTPALETTE", 468, "parseMETA_SELECTPALETTE_Record", "records_draw.go", 156},
	{"META_POLYGON", 444, "parseMETA_POLYGON_Record", "wmf.go", 1571},
	{"META_POLYLINE", 446, "parseMETA_POLYLINE_Record", "wmf.go", 1648},
	{"META_SETTEXTJUSTIFICATION", 471, "parseMETA_SETTEXTJUSTIFICATION_Record", "records_draw.go", 231},
	{"META_SETWINDOWORG", 409, "parseMETA_SETWINDOWORG_Record", "wmf.go", 807},
	{"META_SETWINDOWEXT", 410, "parseMETA_SETWINDOWEXT_Record", "wmf.go", 830},
	{"META_SETVIEWPORTORG", 448, "parseMETA_SETVIEWPORTORG_Record", "wmf.go", 1721},
	{"META_SETVIEWPORTEXT", 449, "parseMETA_SETVIEWPORTEXT_Record", "wmf.go", 1740},
	{"META_OFFSETWINDOWORG", 450, "parseMETA_OFFSETWINDOWORG_Record", "wmf.go", 1761},
	{"META_SCALEWINDOWEXT", 452, "parseMETA_SCALEWINDOWEXT_Record", "wmf.go", 1802},
	{"META_SCALEVIEWPORTEXT", 453, "parseMETA_SCALEVIEWPORTEXT_Record", "wmf.go", 1842},
	{"META_EXCLUDECLIPRECT", 470, "parseMETA_EXCLUDECLIPRECT_Record", "records_draw.go", 213},
	{"META_INTERSECTCLIPRECT", 469, "parseMETA_INTERSECTCLIPRECT_Record", "records_draw.go", 191},
	{"META_ELLIPSE", 445, "parseMETA_ELLIPSE_Record", "wmf.go", 1628},
	{"META_FLOODFILL", 454, "parseMETA_FLOODFILL_Record", "wmf.go", 1880},
	{"META_TEXTOUT", 422, "parseMETA_TEXTOUT_Record", "records_draw.go", 465},
	{"META_POLYPOLYGON", 456, "parseMETA_POLYPOLYGON_Record", "wmf.go", 1994},
	{"META_RECTANGLE", 447, "parseMETA_RECTANGLE_Record", "wmf.go", 1701},
	{"META_SETPIXEL", 464, "parseMETA_SETPIXEL_Record", "records_draw.go", 118},
	{"META_ROUNDRECT", 463, "parseMETA_ROUNDRECT_Record", "records_draw.go", 99},
	{"META_PATBLT", 465, "parseMETA_PATBLT_Record", "records_draw.go", 139},
	{"META_SAVEDC", 429, "parseMETA_SAVEDC_Record", "wmf.go", 1296},
	{"META_PIE", 462, "parseMETA_PIE_Record", "records_draw.go", 77},
	{"META_ESCAPE", 415, "parseMETA_ESCAPE_Record", "wmf.go", 857},
	{"META_SELECTOBJECT", 427, "parseMETA_SELECTOBJECT_Record", "wmf.go", 1206},
	{"META_SETTEXTALIGN", 408, "parseMETA_SETTEXTALIGN_Record", "wmf.go", 745},
	{"META_ARC", 460, "parseMETA_ARC_Record", "records_draw.go", 29},
	{"META_CHORD", 461, "parseMETA_CHORD_Record", "records_draw.go", 53},
	{"META_EXTTEXTOUT", 421, "parseMETA_EXTTEXTOUT_Record", "wmf.go", 975},
	{"META_DIBBITBLT", 467, "parseMETA_DIBBITBLT_Record", "records_draw.go", 367},
	{"META_DIBSTRETCHBLT", 466, "parseMETA_DIBSTRETCHBLT_Record", "records_draw.go", 275},
	{"META_STRETCHDIB", 458, "parseMETA_STRETCHDIB_Record", "wmf.go", 2239},
	{"META_DELETEOBJECT", 428, "parseMETA_DELETEOBJECT_Record", "wmf.go", 1259},
	{"META_CREATEPALETTE", 455, "parseMETA_CREATEPALETTE_Record", "wmf.go", 1931},
	{"META_CREATEPENINDIRECT", 440, "parseMETA_CREATEPENINDIRECT_Record", "wmf.go", 1512},
	{"META_CREATEFONTINDIRECT", 426, "parseMETA_CREATEFONTINDIRECT_Record", "wmf.go", 1181},
	{"META_CREATEBRUSHINDIRECT", 439, "parseMETA_CREATEBRUSHINDIRECT_Record", "wmf.go", 1486},
	{"META_OFFSETCLIPRGN", 583, "parseMETA_OFFSETCLIPRGN_Record", "p4_region.go", 600},
	{"META_FILLREGION", 584, "parseMETA_FILLREGION_Record", "p4_region.go", 618},
	{"META_FRAMEREGION", 585, "parseMETA_FRAMEREGION_Record", "p4_region.go", 648},
	{"META_EXTFLOODFILL", 586, "parseMETA_EXTFLOODFILL_Record", "p4_region.go", 678},
	{"META_INVERTREGION", 587, "parseMETA_INVERTREGION_Record", "p4_region.go", 701},
	{"META_PAINTREGION", 588, "parseMETA_PAINTREGION_Record", "p4_region.go", 724},
	{"META_SELECTCLIPREGION", 589, "parseMETA_SELECTCLIPREGION_Record", "p4_region.go", 747},
	{"META_CREATEREGION", 590, "parseMETA_CREATEREGION_Record", "p4_region.go", 777},
}

func covReadFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

func covParseOrderedValue(dec *json.Decoder) (*covNode, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch v := tok.(type) {
	case json.Delim:
		switch v {
		case '{':
			n := &covNode{kind: covKObject, fields: make(map[string]*covNode)}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k, ok := kt.(string)
				if !ok {
					return nil, fmt.Errorf("object key is not a string")
				}
				if _, dup := n.fields[k]; dup {
					return nil, fmt.Errorf("duplicate object key %q", k)
				}
				val, err := covParseOrderedValue(dec)
				if err != nil {
					return nil, err
				}
				n.keys = append(n.keys, k)
				n.fields[k] = val
			}
			end, err := dec.Token()
			if err != nil {
				return nil, err
			}
			if d, ok := end.(json.Delim); !ok || d != '}' {
				return nil, fmt.Errorf("expected '}'")
			}
			return n, nil
		case '[':
			n := &covNode{kind: covKArray}
			for dec.More() {
				val, err := covParseOrderedValue(dec)
				if err != nil {
					return nil, err
				}
				n.elems = append(n.elems, val)
			}
			end, err := dec.Token()
			if err != nil {
				return nil, err
			}
			if d, ok := end.(json.Delim); !ok || d != ']' {
				return nil, fmt.Errorf("expected ']'")
			}
			return n, nil
		default:
			return nil, fmt.Errorf("unexpected delimiter %v", v)
		}
	case string:
		return &covNode{kind: covKString, str: v}, nil
	case json.Number:
		return &covNode{kind: covKNumber, num: v.String()}, nil
	case bool:
		return &covNode{kind: covKBool, b: v}, nil
	case nil:
		return &covNode{kind: covKNull}, nil
	default:
		return nil, fmt.Errorf("unexpected token %T", tok)
	}
}

func covParseOrdered(t *testing.T, path string) *covNode {
	t.Helper()
	data := covReadFile(t, path)
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	n, err := covParseOrderedValue(dec)
	if err != nil {
		t.Fatalf("parse ordered %s: %v", path, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		t.Fatalf("%s: trailing content after top-level value: %v", path, err)
	}
	return n
}

func covCollectNode(n *covNode, path string, sigs, nulls map[string]int) {
	switch n.kind {
	case covKNull:
		nulls[path]++
	case covKObject:
		sigs[path+"|"+strings.Join(n.keys, ",")]++
		for _, k := range n.keys {
			covCollectNode(n.fields[k], path+"."+k, sigs, nulls)
		}
	case covKArray:
		for _, e := range n.elems {
			covCollectNode(e, path+"[*]", sigs, nulls)
		}
	}
}

func covCheckNumbers(t *testing.T, n *covNode, path string) {
	t.Helper()
	switch n.kind {
	case covKObject:
		for _, k := range n.keys {
			covCheckNumbers(t, n.fields[k], path+"."+k)
		}
	case covKArray:
		for i, e := range n.elems {
			covCheckNumbers(t, e, fmt.Sprintf("%s[%d]", path, i))
		}
	case covKNumber:
		if !covIntRe.MatchString(n.num) {
			t.Errorf("non-integer number at %s: %s", path, n.num)
		}
	}
}

func covCompareCounts(t *testing.T, label string, got, want map[string]int) {
	t.Helper()
	union := make(map[string]bool)
	for k := range got {
		union[k] = true
	}
	for k := range want {
		union[k] = true
	}
	keys := make([]string, 0, len(union))
	for k := range union {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if got[k] != want[k] {
			t.Errorf("%s[%s]: got %d, want %d", label, k, got[k], want[k])
		}
	}
}

func covCheckSigCounts(t *testing.T, label string, got map[string]int, want []covSigCount) {
	t.Helper()
	wantMap := make(map[string]int, len(want))
	for _, w := range want {
		if _, dup := wantMap[w.path]; dup {
			t.Fatalf("%s: duplicate expected signature %q", label, w.path)
		}
		wantMap[w.path] = w.count
	}
	covCompareCounts(t, label, got, wantMap)
}

func covCheckPathCounts(t *testing.T, label string, got map[string]int, want []covPathCount) {
	t.Helper()
	wantMap := make(map[string]int, len(want))
	for _, w := range want {
		if _, dup := wantMap[w.path]; dup {
			t.Fatalf("%s: duplicate expected null path %q", label, w.path)
		}
		wantMap[w.path] = w.count
	}
	covCompareCounts(t, label, got, wantMap)
}

func covUnmarshalStrict[T any](t *testing.T, data []byte, label string) T {
	t.Helper()
	var v T
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("decode %s: %v", label, err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("%s: trailing content after JSON value: %v", label, err)
	}
	return v
}

func covLoadCoverage(t *testing.T) (covCoverage, []byte) {
	t.Helper()
	data := covReadFile(t, filepath.Join("docs", "WMF-COVERAGE.json"))
	return covUnmarshalStrict[covCoverage](t, data, "WMF-COVERAGE.json"), data
}

func covLoadManifest(t *testing.T) (covManifest, []byte) {
	t.Helper()
	data := covReadFile(t, filepath.Join("testdata", "manifest.json"))
	return covUnmarshalStrict[covManifest](t, data, "manifest.json"), data
}

func covDerefStr(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func covDerefInt(p *int) int {
	if p == nil {
		return -1
	}
	return *p
}

func covSortedSet(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func covRecordMap(records []covRecord) map[string]*covRecord {
	out := make(map[string]*covRecord, len(records))
	for i := range records {
		out[records[i].Name] = &records[i]
	}
	return out
}

func covTocString(t *testing.T, label string, p *string) string {
	t.Helper()
	if p == nil {
		t.Fatalf("%s: unexpected nil string", label)
	}
	return *p
}

func covLinkFor(t *testing.T, template, uuid string) string {
	t.Helper()
	if !strings.Contains(template, "{}") {
		t.Fatalf("link template %q has no placeholder", template)
	}
	return strings.Replace(template, "{}", uuid, 1)
}

func covNewFieldMeta(f covField) covFieldMeta {
	return covFieldMeta{name: f.Name, bytes: f.Bytes, optional: f.Optional, typ: f.Type}
}

type covFieldMeta struct {
	name     string
	bytes    covFieldBytes
	optional bool
	typ      string
}

func covFieldMetas(fields []covField) []covFieldMeta {
	out := make([]covFieldMeta, len(fields))
	for i, f := range fields {
		out[i] = covFieldMeta{name: f.Name, bytes: f.Bytes, optional: f.Optional, typ: f.Type}
	}
	return out
}

func covCheckMarshalEqual(t *testing.T, label string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: mismatch\n got: %#v\nwant: %#v", label, got, want)
	}
}

func covStrPtr(s string) *string {
	v := s
	return &v
}

func covIntPtr(n int) *int {
	v := n
	return &v
}

type covBitmapParentExpect struct {
	name       string
	section    string
	summary    string
	fieldMetas []covFieldMeta
	xDestDesc  string
	rules      []covRule
}

var covExpectedBitmapParents = []covBitmapParentExpect{
	{
		name:    "META_STRETCHBLT",
		section: "2.3.1.5",
		summary: "The META_STRETCHBLT Record specifies the transfer of a block of pixels according to a raster operation, with possible expansion or contraction. The destination of the transfer is the current output region in the playback device context. There are two forms of META_STRETCHBLT, one which specifies a bitmap as the source, and the other which uses the playback device context as the source. Definitions follow for the fields that are the same in the two forms of META_STRETCHBLT are defined below. The subsections that follow specify the packet structures of the two forms of META_STRETCHBLT. The expansion or contraction is performed according to the stretching mode currently set in the playback device context, which MUST be a value from the StretchMode Enumeration (section 2.1.1.30).",
		fieldMetas: []covFieldMeta{
			{name: "RecordSize", bytes: covFieldBytes{N: 4}, optional: false, typ: "uint32"},
			{name: "RecordFunction", bytes: covFieldBytes{N: 2}, optional: false, typ: "uint16"},
			{name: "RasterOperation", bytes: covFieldBytes{N: 4}, optional: false, typ: "uint32"},
			{name: "SrcHeight", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "SrcWidth", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "YSrc", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "XSrc", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "DestHeight", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "DestWidth", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "YDest", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "XDest", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
		},
		xDestDesc: "16-bit signed integer that defines the x-coordinate, in logical units, of the upper-left corner of the destination rectangle. The RecordSize and RecordFunction fields SHOULD be used to differentiate between the two forms of META_STRETCHBLT. If the following Boolean expression is TRUE, a source bitmap is not specified in the record. RecordSize == ((RecordFunction >> 8) + 3)",
		rules: []covRule{
			{Record: "META_STRETCHBLT", Section: "2.3.1.5", Variant: nil, Field: "record", Text: "The expansion or contraction is performed according to the stretching mode currently set in the playback device context, which MUST be a value from the StretchMode Enumeration (section 2.1.1.30)."},
			{Record: "META_STRETCHBLT", Section: "2.3.1.5", Variant: nil, Field: "RasterOperation", Text: "This code MUST be one of the values in the Ternary Raster Operation Enumeration (section 2.1.1.31)."},
			{Record: "META_STRETCHBLT", Section: "2.3.1.5", Variant: nil, Field: "XDest", Text: "The RecordSize and RecordFunction fields SHOULD be used to differentiate between the two forms of META_STRETCHBLT."},
			{Record: "META_STRETCHBLT", Section: "2.3.1.5.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and Target fields."},
			{Record: "META_STRETCHBLT", Section: "2.3.1.5.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "This object MUST be specified, even if the raster operation does not require a source."},
			{Record: "META_STRETCHBLT", Section: "2.3.1.5.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and RecordFunction fields."},
			{Record: "META_STRETCHBLT", Section: "2.3.1.5.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "This field MUST be ignored."},
		},
	},
	{
		name:    "META_BITBLT",
		section: "2.3.1.1",
		summary: "The META_BITBLT Record specifies the transfer of a block of pixels according to a raster operation. The destination of the transfer is the current output region in the playback device context. There are two forms of META_BITBLT, one which specifies a bitmap as the source, and the other which uses the playback device context as the source. The fields that are the same in the two forms of META_BITBLT are defined below. The subsections that follow specify the packet structures of the two forms of META_BITBLT.",
		fieldMetas: []covFieldMeta{
			{name: "RecordSize", bytes: covFieldBytes{N: 4}, optional: false, typ: "uint32"},
			{name: "RecordFunction", bytes: covFieldBytes{N: 2}, optional: false, typ: "uint16"},
			{name: "RasterOperation", bytes: covFieldBytes{N: 4}, optional: false, typ: "uint32"},
			{name: "YSrc", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "XSrc", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "Height", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "Width", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "YDest", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "XDest", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
		},
		xDestDesc: "16-bit signed integer that defines the x-coordinate, in logical units, of the upper-left corner of the destination rectangle. The RecordSize and RecordFunction fields SHOULD be used to differentiate between the two forms of META_BITBLT. If the following Boolean expression is TRUE, a source bitmap is not specified in the record. RecordSize == ((RecordFunction >> 8) + 3)",
		rules: []covRule{
			{Record: "META_BITBLT", Section: "2.3.1.1", Variant: nil, Field: "RasterOperation", Text: "This code MUST be one of the values in the Ternary Raster Operation Enumeration (section 2.1.1.31)."},
			{Record: "META_BITBLT", Section: "2.3.1.1", Variant: nil, Field: "XDest", Text: "The RecordSize and RecordFunction fields SHOULD be used to differentiate between the two forms of META_BITBLT."},
			{Record: "META_BITBLT", Section: "2.3.1.1.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and Target fields."},
			{Record: "META_BITBLT", Section: "2.3.1.1.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "This object MUST be specified, even if the raster operation does not require a source."},
			{Record: "META_BITBLT", Section: "2.3.1.1.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and RecordFunction fields."},
			{Record: "META_BITBLT", Section: "2.3.1.1.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "This field MUST be ignored."},
		},
	},
	{
		name:    "META_DIBBITBLT",
		section: "2.3.1.2",
		summary: "The META_DIBBITBLT Record specifies the transfer of a block of pixels in device-independent format according to a raster operation. The destination of the transfer is the current output region in the playback device context. There are two forms of META_DIBBITBLT, one which specifies a device-independent bitmap (DIB) as the source, and the other which uses the playback device context as the source. Definitions follow for the fields that are the same in the two forms of META_DIBBITBLT. The subsections that follow specify the packet structures of the two forms of META_DIBBITBLT.",
		fieldMetas: []covFieldMeta{
			{name: "RecordSize", bytes: covFieldBytes{N: 4}, optional: false, typ: "uint32"},
			{name: "RecordFunction", bytes: covFieldBytes{N: 2}, optional: false, typ: "uint16"},
			{name: "RasterOperation", bytes: covFieldBytes{N: 4}, optional: false, typ: "uint32"},
			{name: "YSrc", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "XSrc", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "Height", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "Width", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "YDest", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "XDest", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
		},
		xDestDesc: "16-bit signed integer that defines the x-coordinate, in logical units, of the upper-left corner of the destination rectangle. The RecordSize and RecordFunction fields SHOULD be used to differentiate between the two forms of META_DIBBITBLT. If the following Boolean expression is TRUE, a source DIB is not specified in the record. RecordSize == ((RecordFunction >> 8) + 3)",
		rules: []covRule{
			{Record: "META_DIBBITBLT", Section: "2.3.1.2", Variant: nil, Field: "RasterOperation", Text: "This code MUST be one of the values in the Ternary Raster Operation Enumeration (section 2.1.1.31)."},
			{Record: "META_DIBBITBLT", Section: "2.3.1.2", Variant: nil, Field: "XDest", Text: "The RecordSize and RecordFunction fields SHOULD be used to differentiate between the two forms of META_DIBBITBLT."},
			{Record: "META_DIBBITBLT", Section: "2.3.1.2.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and Target fields."},
			{Record: "META_DIBBITBLT", Section: "2.3.1.2.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "This object MUST be specified, even if the raster operation does not require a source."},
			{Record: "META_DIBBITBLT", Section: "2.3.1.2.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and RecordFunction fields."},
			{Record: "META_DIBBITBLT", Section: "2.3.1.2.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "This field MUST be ignored."},
		},
	},
	{
		name:    "META_DIBSTRETCHBLT",
		section: "2.3.1.3",
		summary: "The META_DIBSTRETCHBLT Record specifies the transfer of a block of pixels in device-independent format according to a raster operation, with possible expansion or contraction. The destination of the transfer is the current output region in the playback device context. There are two forms of META_DIBSTRETCHBLT, one which specifies a device-independent bitmap (DIB) as the source, and the other which uses the playback device context as the source. Definitions follow for the fields that are the same in the two forms of META_DIBSTRETCHBLT. The subsections that follow specify the packet structures of the two forms of META_DIBSTRETCHBLT. The expansion or contraction is performed according to the stretching mode currently set in the playback device context, which MUST be a value from the StretchMode Enumeration (section 2.1.1.30).",
		fieldMetas: []covFieldMeta{
			{name: "RecordSize", bytes: covFieldBytes{N: 4}, optional: false, typ: "uint32"},
			{name: "RecordFunction", bytes: covFieldBytes{N: 2}, optional: false, typ: "uint16"},
			{name: "RasterOperation", bytes: covFieldBytes{N: 4}, optional: false, typ: "uint32"},
			{name: "SrcHeight", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "SrcWidth", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "YSrc", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "XSrc", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "DestHeight", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "DestWidth", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "YDest", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
			{name: "XDest", bytes: covFieldBytes{N: 2}, optional: false, typ: "int16"},
		},
		xDestDesc: "16-bit signed integer that defines the x-coordinate, in logical units, of the upper-left corner of the destination rectangle. The RecordSize and RecordFunction fields SHOULD be used to differentiate between the two forms of META_DIBSTRETCHBLT. If the following Boolean expression is TRUE, a source DIB is not specified in the record. RecordSize == ((RecordFunction >> 8) + 3)",
		rules: []covRule{
			{Record: "META_DIBSTRETCHBLT", Section: "2.3.1.3", Variant: nil, Field: "record", Text: "The expansion or contraction is performed according to the stretching mode currently set in the playback device context, which MUST be a value from the StretchMode Enumeration (section 2.1.1.30)."},
			{Record: "META_DIBSTRETCHBLT", Section: "2.3.1.3", Variant: nil, Field: "RasterOperation", Text: "This code MUST be one of the values in the Ternary Raster Operation Enumeration (section 2.1.1.31)."},
			{Record: "META_DIBSTRETCHBLT", Section: "2.3.1.3", Variant: nil, Field: "XDest", Text: "The RecordSize and RecordFunction fields SHOULD be used to differentiate between the two forms of META_DIBSTRETCHBLT."},
			{Record: "META_DIBSTRETCHBLT", Section: "2.3.1.3.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and Target fields."},
			{Record: "META_DIBSTRETCHBLT", Section: "2.3.1.3.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "This object MUST be specified, even if the raster operation does not require a source."},
			{Record: "META_DIBSTRETCHBLT", Section: "2.3.1.3.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and RecordFunction fields."},
			{Record: "META_DIBSTRETCHBLT", Section: "2.3.1.3.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "This field MUST be ignored."},
		},
	},
}

var covExpectedVariants = []covVariant{
	{
		Section:       "2.3.1.5.1",
		Title:         "With Bitmap",
		UUID:          "4839ba2c-dd96-4be1-aa3e-a313a988282b",
		Link:          "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4839ba2c-dd96-4be1-aa3e-a313a988282b",
		PageUpdatedAt: "2024-04-23",
		Lead:          "This section specifies the structure of the META_STRETCHBLT Record (section 2.3.1.5) when it contains an embedded bitmap. Fields not specified in this section are specified in the META_STRETCHBLT Record section.",
		Fields: []covField{
			{Name: "RecordFunction", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16", Description: "A 16-bit unsigned integer that defines this WMF record type. The low-order byte MUST match the low-order byte of the RecordType Enumeration (section 2.1.1.1) table value META_STRETCHBLT. The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and Target fields. That is: RecordSize - (2 + (sizeof(Target)/2))"},
			{Name: "Target", Bytes: covFieldBytes{Var: "variable"}, Optional: false, Type: "Bitmap16", Description: "A variable-sized Bitmap16 Object (section 2.2.2.1) that defines source image content. This object MUST be specified, even if the raster operation does not require a source."},
		},
		Rules: []covRule{
			{Record: "META_STRETCHBLT", Section: "2.3.1.5.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and Target fields."},
			{Record: "META_STRETCHBLT", Section: "2.3.1.5.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "This object MUST be specified, even if the raster operation does not require a source."},
		},
	},
	{
		Section:       "2.3.1.5.2",
		Title:         "Without Bitmap",
		UUID:          "daa4f021-6859-4f33-9e09-7f9d83c3bc7f",
		Link:          "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/daa4f021-6859-4f33-9e09-7f9d83c3bc7f",
		PageUpdatedAt: "2024-04-23",
		Lead:          "This section specifies the structure of the META_STRETCHBLT Record (section 2.3.1.5) when it does not contain an embedded source bitmap. The source for this operation is the current region in the playback device context. Fields not specified in this section are specified in the META_STRETCHBLT Record section.",
		Fields: []covField{
			{Name: "RecordFunction", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16", Description: "A 16-bit unsigned integer that defines this WMF record type. The low-order byte MUST match the low-order byte of the RecordType Enumeration (section 2.1.1.1) table value META_STRETCHBLT. The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and RecordFunction fields. That is: RecordSize - 3"},
			{Name: "Reserved", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16 (ignored)", Description: "This field MUST be ignored. If the raster operation specified in this record requires a source, the processing of this record fails."},
		},
		Rules: []covRule{
			{Record: "META_STRETCHBLT", Section: "2.3.1.5.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and RecordFunction fields."},
			{Record: "META_STRETCHBLT", Section: "2.3.1.5.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "This field MUST be ignored."},
		},
	},
	{
		Section:       "2.3.1.1.1",
		Title:         "With Bitmap",
		UUID:          "0d703ede-9633-47a0-a92d-c98b2bca6a2b",
		Link:          "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0d703ede-9633-47a0-a92d-c98b2bca6a2b",
		PageUpdatedAt: "2024-04-23",
		Lead:          "This section specifies the structure of the META_BITBLT Record (section 2.3.1.1) when it contains an embedded bitmap. Fields not specified in this section are specified in the META_BITBLT Record section.",
		Fields: []covField{
			{Name: "RecordFunction", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16", Description: "A 16-bit unsigned integer that defines this WMF record type. The low-order byte MUST match the low-order byte of the RecordType Enumeration (section 2.1.1.1) table value META_BITBLT. The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and Target fields. That is: RecordSize - (2 + (sizeof(Target)/2))"},
			{Name: "Target", Bytes: covFieldBytes{Var: "variable"}, Optional: false, Type: "Bitmap16", Description: "A variable-sized Bitmap16 Object (section 2.2.2.1) that defines source image content. This object MUST be specified, even if the raster operation does not require a source."},
		},
		Rules: []covRule{
			{Record: "META_BITBLT", Section: "2.3.1.1.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and Target fields."},
			{Record: "META_BITBLT", Section: "2.3.1.1.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "This object MUST be specified, even if the raster operation does not require a source."},
		},
	},
	{
		Section:       "2.3.1.1.2",
		Title:         "Without Bitmap",
		UUID:          "e6dd5312-c622-4fb9-9945-22297cee3ad4",
		Link:          "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e6dd5312-c622-4fb9-9945-22297cee3ad4",
		PageUpdatedAt: "2024-04-23",
		Lead:          "This section specifies the structure of the META_BITBLT Record (section 2.3.1.1) when it does not contain an embedded source bitmap. The source for this operation is the current region in the playback device context. Fields not specified in this section are specified in the META_BITBLT Record section.",
		Fields: []covField{
			{Name: "RecordFunction", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16", Description: "A 16-bit unsigned integer that defines this WMF record type. The low-order byte MUST match the low-order byte of the RecordType Enumeration (section 2.1.1.1) table value META_BITBLT. The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and RecordFunction fields. That is: RecordSize - 3"},
			{Name: "Reserved", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16 (ignored)", Description: "This field MUST be ignored. If the raster operation specified in this record requires a source, the processing of this record fails."},
		},
		Rules: []covRule{
			{Record: "META_BITBLT", Section: "2.3.1.1.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and RecordFunction fields."},
			{Record: "META_BITBLT", Section: "2.3.1.1.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "This field MUST be ignored."},
		},
	},
	{
		Section:       "2.3.1.2.1",
		Title:         "With Bitmap",
		UUID:          "c3a7b991-1e6f-4321-a514-f865c6ee67c1",
		Link:          "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c3a7b991-1e6f-4321-a514-f865c6ee67c1",
		PageUpdatedAt: "2024-04-23",
		Lead:          "This section specifies the structure of the META_DIBBITBLT Record (section 2.3.1.2) when it contains an embedded device-independent bitmap (DIB). Fields not specified in this section are specified in the META_DIBBITBLT Record section.",
		Fields: []covField{
			{Name: "RecordFunction", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16", Description: "A 16-bit unsigned integer that defines this WMF record type. The low-order byte MUST match the low-order byte of the RecordType Enumeration (section 2.1.1.1) table value META_DIBBITBLT. The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and Target fields. That is: RecordSize - (2 + (sizeof(Target)/2))"},
			{Name: "Target", Bytes: covFieldBytes{Var: "variable"}, Optional: false, Type: "DIB", Description: "A variable-sized DeviceIndependentBitmap Object (section 2.2.2.9) that defines image content. This object MUST be specified, even if the raster operation does not require a source."},
		},
		Rules: []covRule{
			{Record: "META_DIBBITBLT", Section: "2.3.1.2.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and Target fields."},
			{Record: "META_DIBBITBLT", Section: "2.3.1.2.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "This object MUST be specified, even if the raster operation does not require a source."},
		},
	},
	{
		Section:       "2.3.1.2.2",
		Title:         "Without Bitmap",
		UUID:          "2ed4212a-8054-4414-b3f8-d37aa7ee1355",
		Link:          "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2ed4212a-8054-4414-b3f8-d37aa7ee1355",
		PageUpdatedAt: "2024-04-23",
		Lead:          "This section specifies the structure of the META_DIBBITBLT Record (section 2.3.1.2) when it does not contain an embedded source device-independent bitmap (DIB). The source for this operation is the current region in the playback device context. Fields not specified in this section are specified in the META_DIBBITBLT Record section.",
		Fields: []covField{
			{Name: "RecordFunction", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16", Description: "A 16-bit unsigned integer that defines this WMF record type. The low-order byte MUST match the low-order byte of the RecordType Enumeration (section 2.1.1.1) table value META_DIBBITBLT. The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and RecordFunction fields. That is: RecordSize - 3"},
			{Name: "Reserved", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16 (ignored)", Description: "This field MUST be ignored. If the raster operation specified in this record requires a source, the processing of this record fails."},
		},
		Rules: []covRule{
			{Record: "META_DIBBITBLT", Section: "2.3.1.2.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and RecordFunction fields."},
			{Record: "META_DIBBITBLT", Section: "2.3.1.2.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "This field MUST be ignored."},
		},
	},
	{
		Section:       "2.3.1.3.1",
		Title:         "With Bitmap",
		UUID:          "3306ee6b-e7c1-4bef-af95-a75a040afadc",
		Link:          "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3306ee6b-e7c1-4bef-af95-a75a040afadc",
		PageUpdatedAt: "2024-04-23",
		Lead:          "This section specifies the structure of the META_DIBSTRETCHBLT Record (section 2.3.1.3) when it contains an embedded device-independent bitmap (DIB). Fields not specified in this section are specified in the META_DIBSTRETCHBLT Record section.",
		Fields: []covField{
			{Name: "RecordFunction", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16", Description: "A 16-bit unsigned integer that defines this WMF record type. The low-order byte MUST match the low-order byte of the RecordType Enumeration (section 2.1.1.1) table value META_DIBSTRETCHBLT. The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and Target fields. That is: RecordSize - (2 + (sizeof(Target)/2))"},
			{Name: "Target", Bytes: covFieldBytes{Var: "variable"}, Optional: false, Type: "DIB", Description: "A variable-sized DeviceIndependentBitmap Object (section 2.2.2.9) that defines image content. This object MUST be specified, even if the raster operation does not require a source."},
		},
		Rules: []covRule{
			{Record: "META_DIBSTRETCHBLT", Section: "2.3.1.3.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and Target fields."},
			{Record: "META_DIBSTRETCHBLT", Section: "2.3.1.3.1", Variant: covStrPtr("With Bitmap"), Field: "record", Text: "This object MUST be specified, even if the raster operation does not require a source."},
		},
	},
	{
		Section:       "2.3.1.3.2",
		Title:         "Without Bitmap",
		UUID:          "f183eeb7-98d7-4948-8b62-718600d5eee6",
		Link:          "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/f183eeb7-98d7-4948-8b62-718600d5eee6",
		PageUpdatedAt: "2024-04-23",
		Lead:          "This section specifies the structure of the META_DIBSTRETCHBLT Record (section 2.3.1.3) when it does not contain an embedded source device-independent bitmap (DIB). The source for this operation is the current region in the playback device context. Fields not specified in this section are specified in the META_DIBSTRETCHBLT Record section.",
		Fields: []covField{
			{Name: "RecordFunction", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16", Description: "A 16-bit unsigned integer that defines this WMF record type. The low-order byte MUST match the low-order byte of the RecordType Enumeration (section 2.1.1.1) table value META_DIBSTRETCHBLT. The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and RecordFunction fields. That is: RecordSize - 3"},
			{Name: "Reserved", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16 (ignored)", Description: "This field MUST be ignored. If the raster operation specified in this record requires a source, the processing of this record fails."},
		},
		Rules: []covRule{
			{Record: "META_DIBSTRETCHBLT", Section: "2.3.1.3.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "The high-order byte MUST contain a value equal to the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the record minus the number of WORDs in the RecordSize and RecordFunction fields."},
			{Record: "META_DIBSTRETCHBLT", Section: "2.3.1.3.2", Variant: covStrPtr("Without Bitmap"), Field: "record", Text: "This field MUST be ignored."},
		},
	},
}

var covExpectedLowercaseModal = []covRule{
	{Record: "META_POLYGON", Section: "2.3.3.15", Field: "NumberOfPoints", Text: "This value must be greater than or equal to 2."},
	{Record: "META_EXTTEXTOUT", Section: "2.3.3.5", Field: "String", Text: "If a matching font is found that matches the charset specified in the font object, the string should be decoded with the codepages in the following table."},
}

var covExpectedGlobalGaps = []covGlobalGap{
	{ID: "G1", Phase: "P1", Description: "parseRecords 定位下一条记录时忽略 w.r.Seek 错误，且错误不含记录索引/文件偏移"},
	{ID: "G2", Phase: "P1", Description: "未注册记录走 readByte(int((RecordSize-3)*2))，RecordSize<3 时 uint32 下溢；未知函数仅 fmt.Println 无诊断聚合"},
	{ID: "G3", Phase: "P1", Description: "缺少输入大小/记录数/对象数/DIB 解码尺寸等资源限制；make([]byte, StringLength/ByteCount/payload) 可导致大内存或 panic"},
	{ID: "G4", Phase: "P1", Description: "无严格/兼容模式；截断、零/过小记录、尾随字节未统一校验"},
	{ID: "G5", Phase: "P2", Description: "addObj 在对象表满时 w.objects[i] 越界 panic；无槽位复用与类型约束"},
	{ID: "G6", Phase: "P2", Description: "toAbsoluteX/Y 未使用 vx/vy/vw/vh；映射模式与视口语义不完整"},
	{ID: "G7", Phase: "P3", Description: "几何/画笔/画刷语义大量简化（Raster 椭圆/弧/圆角矩形退化、isFrameRect 特例、样式/阴影/图案不支持）"},
	{ID: "G8", Phase: "P4", Description: "Region/Clip 已实现水平带区域几何与后端剪裁；仍为轴对齐区域近似，Raster 像素反转/漫水填充在 SVG 未接入，畸形 Region 头部字段校验不完整"},
	{ID: "G9", Phase: "P5", Description: "字体度量/字符集/对齐/RTL/间距不完整"},
	{ID: "G10", Phase: "P6", Description: "调色板未实现/未消费；DIB 位深/掩码/压缩/行对齐；ROP2/ROP3 不完整"},
	{ID: "G11", Phase: "P7", Description: "Escape 扩展机制缺失（handler 注册、未知策略、增强元文件未实现）"},
	{ID: "G12", Phase: "P8", Description: "parser 直接写 DC 并调用设备接口，与 Raster/SVG 后端耦合；公开 API/错误类型/资源限制契约未稳定"},
	{ID: "G13", Phase: "P9", Description: "缺少 Golden/差分/fuzz/跨平台测试与语料"},
}

type covRuleCountExpect struct {
	name  string
	count int
}

var covExpectedRecordRuleCounts = []covRuleCountExpect{
	{"META_EOF", 1},
	{"META_SETPALENTRIES", 1},
	{"META_SETBKMODE", 2},
	{"META_SETMAPMODE", 1},
	{"META_SETROP2", 2},
	{"META_SETPOLYFILLMODE", 2},
	{"META_SETSTRETCHBLTMODE", 2},
	{"META_DIBCREATEPATTERNBRUSH", 7},
	{"META_SETLAYOUT", 2},
	{"META_ANIMATEPALETTE", 2},
	{"META_TEXTOUT", 2},
	{"META_EXTFLOODFILL", 1},
	{"META_PATBLT", 1},
	{"META_STRETCHBLT", 7},
	{"META_ESCAPE", 3},
	{"META_SELECTOBJECT", 1},
	{"META_SETTEXTALIGN", 2},
	{"META_BITBLT", 6},
	{"META_EXTTEXTOUT", 1},
	{"META_SETDIBTODEV", 1},
	{"META_DIBBITBLT", 6},
	{"META_DIBSTRETCHBLT", 7},
	{"META_STRETCHDIB", 3},
	{"META_CREATEPALETTE", 1},
	{"META_CREATEPATTERNBRUSH", 3},
	{"META_CREATEBRUSHINDIRECT", 2},
}

var covExpectedPhaseOfCategory = map[string]string{
	"file-structure":    "P1",
	"object-management": "P2",
	"dc-and-mapping":    "P2",
	"dc-stack":          "P2",
	"geometry":          "P3",
	"region-clip":       "P4",
	"pen-brush":         "P3",
	"text":              "P5",
	"palette":           "P6",
	"bitmap-dib":        "P6",
	"raster-op":         "P6",
	"escape":            "P7",
	"metadata-reserved": "P7",
}

var covExpectedSpecOnlyNames = []string{
	"META_HEADER",
	"META_PLACEABLE",
	"META_ESCAPE_ENHANCED_METAFILE",
}

var covExpectedEscapeSubRecords = []covTocNode{
	{Index: 174, Depth: 8, Title: "2.3.6.2 ABORTDOC Record", Href: "b49a160b-ae4b-49e9-944b-b11cf5d6cf20", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.2")},
	{Index: 175, Depth: 8, Title: "2.3.6.3 BEGIN_PATH Record", Href: "ac6c557a-db07-43e7-8054-bbcac49be22c", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.3")},
	{Index: 176, Depth: 8, Title: "2.3.6.4 CHECKJPEGFORMAT Record", Href: "e400a122-a1ce-4d21-a317-8562cdbebcdb", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.4")},
	{Index: 177, Depth: 8, Title: "2.3.6.5 CHECKPNGFORMAT Record", Href: "81d4f468-4a8a-4565-a556-c795d2404551", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.5")},
	{Index: 178, Depth: 8, Title: "2.3.6.6 CLIP_TO_PATH Record", Href: "4f55db44-5e85-42d7-aa78-0529270d4631", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.6")},
	{Index: 179, Depth: 8, Title: "2.3.6.7 CLOSECHANNEL Record", Href: "e45db47c-d6b3-4830-a89c-40ba385dbbc7", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.7")},
	{Index: 180, Depth: 8, Title: "2.3.6.8 DOWNLOADFACE Record", Href: "5c6d7a7c-51a8-4221-9491-f2e9c9303333", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.8")},
	{Index: 181, Depth: 8, Title: "2.3.6.9 DOWNLOADHEADER Record", Href: "b9d0b1fd-90f3-4e7a-bd33-9c2f13f76f5a", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.9")},
	{Index: 182, Depth: 8, Title: "2.3.6.10 DRAWPATTERNRECT Record", Href: "f8294b86-f8f8-4d32-a1b7-8f35f4890341", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.10")},
	{Index: 183, Depth: 8, Title: "2.3.6.11 ENCAPSULATED_POSTSCRIPT Record", Href: "a7ee8fe3-f4c7-4a89-ba74-0d73651fa5a0", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.11")},
	{Index: 184, Depth: 8, Title: "2.3.6.12 END_PATH Record", Href: "403d5b60-970d-41fc-835d-da9cbcc35ab0", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.12")},
	{Index: 185, Depth: 8, Title: "2.3.6.13 ENDDOC Record", Href: "2ec22537-3a15-4aa7-aa4b-39b62a12452c", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.13")},
	{Index: 186, Depth: 8, Title: "2.3.6.14 EPSPRINTING Record", Href: "91e797ef-c408-4bb1-8b3f-f0ffa46c1923", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.14")},
	{Index: 187, Depth: 8, Title: "2.3.6.15 EXTTEXTOUT Record", Href: "3479aa6a-49ee-4f7f-883b-f9bf50affa0d", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.15")},
	{Index: 188, Depth: 8, Title: "2.3.6.16 GETCOLORTABLE Record", Href: "7b11d007-0c8c-4bc7-af80-721e0bb7990f", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.16")},
	{Index: 189, Depth: 8, Title: "2.3.6.17 GETDEVICEUNITS Record", Href: "98a00c4b-c2d2-42b8-acb4-f72ce38b0dae", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.17")},
	{Index: 190, Depth: 8, Title: "2.3.6.18 GETEXTENDEDTEXTMETRICS Record", Href: "3c8fb8c3-050b-4cff-afb1-00661fd89faf", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.18")},
	{Index: 191, Depth: 8, Title: "2.3.6.19 GETFACENAME Record", Href: "3204f004-3743-40d3-ad33-6ee450bc4316", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.19")},
	{Index: 192, Depth: 8, Title: "2.3.6.20 GETPAIRKERNTABLE Record", Href: "e0cb14e3-f589-4d4d-824b-08ede3d48735", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.20")},
	{Index: 193, Depth: 8, Title: "2.3.6.21 GETPHYSPAGESIZE Record", Href: "73800aba-d2e6-4b81-86aa-0a99eb020a31", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.21")},
	{Index: 194, Depth: 8, Title: "2.3.6.22 GETPRINTINGOFFSET Record", Href: "dbc16e95-07a6-4a86-80e6-0f287c222d0f", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.22")},
	{Index: 195, Depth: 8, Title: "2.3.6.23 GET_PS_FEATURESETTING Record", Href: "476ccc25-5209-4090-811c-2f5a0f2cc188", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.23")},
	{Index: 196, Depth: 8, Title: "2.3.6.24 GETSCALINGFACTOR Record", Href: "c6974c10-c442-4493-83f3-3ba9d1f42ea1", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.24")},
	{Index: 198, Depth: 8, Title: "2.3.6.26 METAFILE_DRIVER Record", Href: "965669ef-e3c1-4516-951f-624ff396ecaa", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.26")},
	{Index: 199, Depth: 8, Title: "2.3.6.27 NEWFRAME Record", Href: "4810f00f-110d-4d9a-b811-20c65d7f8e56", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.27")},
	{Index: 200, Depth: 8, Title: "2.3.6.28 NEXTBAND Record", Href: "a9034be0-1c9a-4f4d-8c75-39d21bc13b2c", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.28")},
	{Index: 201, Depth: 8, Title: "2.3.6.29 PASSTHROUGH Record", Href: "08743c1d-590b-468e-ae4d-7791ed174612", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.29")},
	{Index: 202, Depth: 8, Title: "2.3.6.30 POSTSCRIPT_DATA Record", Href: "76ba4ab1-cdde-4ad8-86d0-90479d8688a0", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.30")},
	{Index: 203, Depth: 8, Title: "2.3.6.31 POSTSCRIPT_IDENTIFY Record", Href: "722be3fe-efff-42af-8622-f5cee7b6deb0", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.31")},
	{Index: 204, Depth: 8, Title: "2.3.6.32 POSTSCRIPT_IGNORE Record", Href: "d9245500-1fbd-460d-92d5-ea5b06805863", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.32")},
	{Index: 205, Depth: 8, Title: "2.3.6.33 POSTSCRIPT_INJECTION Record", Href: "02eac78c-7a9c-49fc-91e3-471181b0a0e6", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.33")},
	{Index: 206, Depth: 8, Title: "2.3.6.34 POSTSCRIPT_PASSTHROUGH Record", Href: "3b4c46f8-def6-4604-b078-9be340c29508", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.34")},
	{Index: 207, Depth: 8, Title: "2.3.6.35 OPENCHANNEL Record", Href: "d09608dc-b169-48c2-896a-968cdbfb8223", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.35")},
	{Index: 208, Depth: 8, Title: "2.3.6.36 QUERYDIBSUPPORT Record", Href: "61e48729-e5ba-40d1-a2cc-683365016972", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.36")},
	{Index: 209, Depth: 8, Title: "2.3.6.37 QUERYESCSUPPORT Record", Href: "2dfcdfe7-c2c3-45e6-acf0-806cf83b78c8", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.37")},
	{Index: 210, Depth: 8, Title: "2.3.6.38 SETCOLORTABLE Record", Href: "7a1bd9de-3410-4b12-aa4b-7e86c3566d7a", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.38")},
	{Index: 211, Depth: 8, Title: "2.3.6.39 SETCOPYCOUNT Record", Href: "0f85aa75-6d0f-4fd7-b552-c823e2acbacb", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.39")},
	{Index: 212, Depth: 8, Title: "2.3.6.40 SETLINECAP Record", Href: "72537436-53ba-41be-bdf8-53af06c26a4a", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.40")},
	{Index: 213, Depth: 8, Title: "2.3.6.41 SETLINEJOIN Record", Href: "cdcf0632-0ed4-4783-9658-7f5bb3aea3da", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.41")},
	{Index: 214, Depth: 8, Title: "2.3.6.42 SETMITERLIMIT Record", Href: "d3e10163-14c6-4e7c-8315-e125450944d8", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.42")},
	{Index: 215, Depth: 8, Title: "2.3.6.43 SPCLPASSTHROUGH2 Record", Href: "052e24a7-a584-447e-8413-281a15a687cc", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.43")},
	{Index: 216, Depth: 8, Title: "2.3.6.44 STARTDOC Record", Href: "38dcdad9-30d8-4633-84f0-472903c06fa9", Kind: "escape-subrecord", Section: covStrPtr("2.3.6.44")},
}

var covExpectedBitmapVariants = []covTocNode{
	{Index: 90, Depth: 9, Title: "2.3.1.1.1 With Bitmap", Href: "0d703ede-9633-47a0-a92d-c98b2bca6a2b", UUID: covStrPtr("0d703ede-9633-47a0-a92d-c98b2bca6a2b"), Kind: "bitmap-variant", Section: covStrPtr("2.3.1.1.1"), CoveredBy: covStrPtr("META_BITBLT")},
	{Index: 91, Depth: 9, Title: "2.3.1.1.2 Without Bitmap", Href: "e6dd5312-c622-4fb9-9945-22297cee3ad4", UUID: covStrPtr("e6dd5312-c622-4fb9-9945-22297cee3ad4"), Kind: "bitmap-variant", Section: covStrPtr("2.3.1.1.2"), CoveredBy: covStrPtr("META_BITBLT")},
	{Index: 93, Depth: 9, Title: "2.3.1.2.1 With Bitmap", Href: "c3a7b991-1e6f-4321-a514-f865c6ee67c1", UUID: covStrPtr("c3a7b991-1e6f-4321-a514-f865c6ee67c1"), Kind: "bitmap-variant", Section: covStrPtr("2.3.1.2.1"), CoveredBy: covStrPtr("META_DIBBITBLT")},
	{Index: 94, Depth: 9, Title: "2.3.1.2.2 Without Bitmap", Href: "2ed4212a-8054-4414-b3f8-d37aa7ee1355", UUID: covStrPtr("2ed4212a-8054-4414-b3f8-d37aa7ee1355"), Kind: "bitmap-variant", Section: covStrPtr("2.3.1.2.2"), CoveredBy: covStrPtr("META_DIBBITBLT")},
	{Index: 96, Depth: 9, Title: "2.3.1.3.1 With Bitmap", Href: "3306ee6b-e7c1-4bef-af95-a75a040afadc", UUID: covStrPtr("3306ee6b-e7c1-4bef-af95-a75a040afadc"), Kind: "bitmap-variant", Section: covStrPtr("2.3.1.3.1"), CoveredBy: covStrPtr("META_DIBSTRETCHBLT")},
	{Index: 97, Depth: 9, Title: "2.3.1.3.2 Without Bitmap", Href: "f183eeb7-98d7-4948-8b62-718600d5eee6", UUID: covStrPtr("f183eeb7-98d7-4948-8b62-718600d5eee6"), Kind: "bitmap-variant", Section: covStrPtr("2.3.1.3.2"), CoveredBy: covStrPtr("META_DIBSTRETCHBLT")},
	{Index: 100, Depth: 9, Title: "2.3.1.5.1 With Bitmap", Href: "4839ba2c-dd96-4be1-aa3e-a313a988282b", UUID: covStrPtr("4839ba2c-dd96-4be1-aa3e-a313a988282b"), Kind: "bitmap-variant", Section: covStrPtr("2.3.1.5.1"), CoveredBy: covStrPtr("META_STRETCHBLT")},
	{Index: 101, Depth: 9, Title: "2.3.1.5.2 Without Bitmap", Href: "daa4f021-6859-4f33-9e09-7f9d83c3bc7f", UUID: covStrPtr("daa4f021-6859-4f33-9e09-7f9d83c3bc7f"), Kind: "bitmap-variant", Section: covStrPtr("2.3.1.5.2"), CoveredBy: covStrPtr("META_STRETCHBLT")},
}

var covExpectedKeyToc = []covTocNode{
	{Index: 0, Depth: 0, Title: "Open Specifications", Href: "/openspecs/", UUID: nil, Kind: "navigation", Section: nil, CoveredBy: nil, Link: nil},
	{Index: 1, Depth: 1, Title: "Protocols", Href: "/openspecs/protocols/ms-protocolslp/9a3ae8a2-02e5-4d05-874a-b3551405d8f9", UUID: nil, Kind: "navigation", Section: nil, CoveredBy: nil, Link: nil},
	{Index: 2, Depth: 2, Title: "Windows Protocols", Href: "/openspecs/windows_protocols/MS-WINPROTLP/92b33e19-6fff-496b-86c3-d168206f9845", UUID: nil, Kind: "navigation", Section: nil, CoveredBy: nil, Link: nil},
	{Index: 3, Depth: 3, Title: "Technical Documents", Href: "/openspecs/windows_protocols/MS-WINPROTLP/e36c976a-6263-42a8-b119-7a3cc41ddd2a", UUID: nil, Kind: "navigation", Section: nil, CoveredBy: nil, Link: nil},
	{Index: 4, Depth: 4, Title: "[MS-WMF]: Windows Metafile Format", Href: "4813e7fd-52d0-4f42-965f-228c8b7488d2", UUID: covStrPtr("4813e7fd-52d0-4f42-965f-228c8b7488d2"), Kind: "other", Section: nil, CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4813e7fd-52d0-4f42-965f-228c8b7488d2")},
	{Index: 5, Depth: 5, Title: "1 Introduction", Href: "6be1caae-0768-4814-aaa2-0e356a45eb97", UUID: covStrPtr("6be1caae-0768-4814-aaa2-0e356a45eb97"), Kind: "section", Section: covStrPtr("1"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6be1caae-0768-4814-aaa2-0e356a45eb97")},
	{Index: 6, Depth: 6, Title: "1.1 Glossary", Href: "bd05c35c-3eb1-49cc-90df-651b1f73f15a", UUID: covStrPtr("bd05c35c-3eb1-49cc-90df-651b1f73f15a"), Kind: "section", Section: covStrPtr("1.1"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/bd05c35c-3eb1-49cc-90df-651b1f73f15a")},
	{Index: 40, Depth: 8, Title: "2.1.1.20 MixMode Enumeration", Href: "9433d37e-aa70-4438-8f0b-47c25e8723a9", UUID: covStrPtr("9433d37e-aa70-4438-8f0b-47c25e8723a9"), Kind: "enumeration", Section: covStrPtr("2.1.1.20"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9433d37e-aa70-4438-8f0b-47c25e8723a9")},
	{Index: 86, Depth: 8, Title: "2.2.2.22 SizeL Object", Href: "17b541c5-f8ee-4111-b1f2-012128f35871", UUID: covStrPtr("17b541c5-f8ee-4111-b1f2-012128f35871"), Kind: "structure", Section: covStrPtr("2.2.2.22"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/17b541c5-f8ee-4111-b1f2-012128f35871")},
	{Index: 87, Depth: 6, Title: "2.3 WMF Records", Href: "33c95db8-eff2-44d3-b2ce-23d0ebdca5c2", UUID: covStrPtr("33c95db8-eff2-44d3-b2ce-23d0ebdca5c2"), Kind: "section", Section: covStrPtr("2.3"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/33c95db8-eff2-44d3-b2ce-23d0ebdca5c2")},
	{Index: 88, Depth: 7, Title: "2.3.1 Bitmap Record Types", Href: "41ff061a-abdd-4db1-9b7b-417983092d32", UUID: covStrPtr("41ff061a-abdd-4db1-9b7b-417983092d32"), Kind: "section", Section: covStrPtr("2.3.1"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/41ff061a-abdd-4db1-9b7b-417983092d32")},
	{Index: 89, Depth: 8, Title: "2.3.1.1 META_BITBLT Record", Href: "1aa8c9f6-13f7-40c0-be47-b52ab3d3a649", UUID: covStrPtr("1aa8c9f6-13f7-40c0-be47-b52ab3d3a649"), Kind: "record", Section: covStrPtr("2.3.1.1"), CoveredBy: covStrPtr("META_BITBLT"), Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/1aa8c9f6-13f7-40c0-be47-b52ab3d3a649")},
	{Index: 92, Depth: 8, Title: "2.3.1.2 META_DIBBITBLT Record", Href: "524aa748-f274-4bd3-a4c1-f280bd6cac09", UUID: covStrPtr("524aa748-f274-4bd3-a4c1-f280bd6cac09"), Kind: "record", Section: covStrPtr("2.3.1.2"), CoveredBy: covStrPtr("META_DIBBITBLT"), Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/524aa748-f274-4bd3-a4c1-f280bd6cac09")},
	{Index: 95, Depth: 8, Title: "2.3.1.3 META_DIBSTRETCHBLT Record", Href: "e666a66f-b29d-4adb-82da-e00eaf032ea6", UUID: covStrPtr("e666a66f-b29d-4adb-82da-e00eaf032ea6"), Kind: "record", Section: covStrPtr("2.3.1.3"), CoveredBy: covStrPtr("META_DIBSTRETCHBLT"), Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e666a66f-b29d-4adb-82da-e00eaf032ea6")},
	{Index: 98, Depth: 8, Title: "2.3.1.4 META_SETDIBTODEV Record", Href: "d0e77d4d-653f-4535-a4db-1496af84acdc", UUID: covStrPtr("d0e77d4d-653f-4535-a4db-1496af84acdc"), Kind: "record", Section: covStrPtr("2.3.1.4"), CoveredBy: covStrPtr("META_SETDIBTODEV"), Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d0e77d4d-653f-4535-a4db-1496af84acdc")},
	{Index: 99, Depth: 8, Title: "2.3.1.5 META_STRETCHBLT Record", Href: "61370adb-d37d-48c4-b5dd-7f7a64e0a9ea", UUID: covStrPtr("61370adb-d37d-48c4-b5dd-7f7a64e0a9ea"), Kind: "record", Section: covStrPtr("2.3.1.5"), CoveredBy: covStrPtr("META_STRETCHBLT"), Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/61370adb-d37d-48c4-b5dd-7f7a64e0a9ea")},
	{Index: 105, Depth: 8, Title: "2.3.2.2 META_HEADER Record", Href: "d169108a-e3fe-436a-bb44-bea61a46ce56", UUID: covStrPtr("d169108a-e3fe-436a-bb44-bea61a46ce56"), Kind: "spec-only", Section: covStrPtr("2.3.2.2"), CoveredBy: covStrPtr("META_HEADER"), Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d169108a-e3fe-436a-bb44-bea61a46ce56")},
	{Index: 106, Depth: 8, Title: "2.3.2.3 META_PLACEABLE Record", Href: "828e1864-7fe7-42d8-ab0a-1de161b32f27", UUID: covStrPtr("828e1864-7fe7-42d8-ab0a-1de161b32f27"), Kind: "spec-only", Section: covStrPtr("2.3.2.3"), CoveredBy: covStrPtr("META_PLACEABLE"), Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/828e1864-7fe7-42d8-ab0a-1de161b32f27")},
	{Index: 173, Depth: 8, Title: "2.3.6.1 META_ESCAPE Record", Href: "a2f3ad96-e655-4f24-a371-d968aeb53852", UUID: covStrPtr("a2f3ad96-e655-4f24-a371-d968aeb53852"), Kind: "record", Section: covStrPtr("2.3.6.1"), CoveredBy: covStrPtr("META_ESCAPE"), Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a2f3ad96-e655-4f24-a371-d968aeb53852")},
	{Index: 174, Depth: 8, Title: "2.3.6.2 ABORTDOC Record", Href: "b49a160b-ae4b-49e9-944b-b11cf5d6cf20", UUID: covStrPtr("b49a160b-ae4b-49e9-944b-b11cf5d6cf20"), Kind: "escape-subrecord", Section: covStrPtr("2.3.6.2"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b49a160b-ae4b-49e9-944b-b11cf5d6cf20")},
	{Index: 175, Depth: 8, Title: "2.3.6.3 BEGIN_PATH Record", Href: "ac6c557a-db07-43e7-8054-bbcac49be22c", UUID: covStrPtr("ac6c557a-db07-43e7-8054-bbcac49be22c"), Kind: "escape-subrecord", Section: covStrPtr("2.3.6.3"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ac6c557a-db07-43e7-8054-bbcac49be22c")},
	{Index: 196, Depth: 8, Title: "2.3.6.24 GETSCALINGFACTOR Record", Href: "c6974c10-c442-4493-83f3-3ba9d1f42ea1", UUID: covStrPtr("c6974c10-c442-4493-83f3-3ba9d1f42ea1"), Kind: "escape-subrecord", Section: covStrPtr("2.3.6.24"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c6974c10-c442-4493-83f3-3ba9d1f42ea1")},
	{Index: 197, Depth: 8, Title: "2.3.6.25 META_ESCAPE_ENHANCED_METAFILE Record", Href: "cfc88064-d86d-4b52-9374-3ce27d456179", UUID: covStrPtr("cfc88064-d86d-4b52-9374-3ce27d456179"), Kind: "spec-only", Section: covStrPtr("2.3.6.25"), CoveredBy: covStrPtr("META_ESCAPE_ENHANCED_METAFILE"), Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/cfc88064-d86d-4b52-9374-3ce27d456179")},
	{Index: 198, Depth: 8, Title: "2.3.6.26 METAFILE_DRIVER Record", Href: "965669ef-e3c1-4516-951f-624ff396ecaa", UUID: covStrPtr("965669ef-e3c1-4516-951f-624ff396ecaa"), Kind: "escape-subrecord", Section: covStrPtr("2.3.6.26"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/965669ef-e3c1-4516-951f-624ff396ecaa")},
	{Index: 215, Depth: 8, Title: "2.3.6.43 SPCLPASSTHROUGH2 Record", Href: "052e24a7-a584-447e-8413-281a15a687cc", UUID: covStrPtr("052e24a7-a584-447e-8413-281a15a687cc"), Kind: "escape-subrecord", Section: covStrPtr("2.3.6.43"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/052e24a7-a584-447e-8413-281a15a687cc")},
	{Index: 216, Depth: 8, Title: "2.3.6.44 STARTDOC Record", Href: "38dcdad9-30d8-4633-84f0-472903c06fa9", UUID: covStrPtr("38dcdad9-30d8-4633-84f0-472903c06fa9"), Kind: "escape-subrecord", Section: covStrPtr("2.3.6.44"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/38dcdad9-30d8-4633-84f0-472903c06fa9")},
	{Index: 217, Depth: 5, Title: "3 Structure Examples", Href: "9eb547b8-e620-46e7-a627-37b1b2f6cccf", UUID: covStrPtr("9eb547b8-e620-46e7-a627-37b1b2f6cccf"), Kind: "section", Section: covStrPtr("3"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9eb547b8-e620-46e7-a627-37b1b2f6cccf")},
	{Index: 241, Depth: 5, Title: "7 Index", Href: "49dfca64-3a5a-4ac4-9106-27c3bb7e158d", UUID: covStrPtr("49dfca64-3a5a-4ac4-9106-27c3bb7e158d"), Kind: "section", Section: covStrPtr("7"), CoveredBy: nil, Link: covStrPtr("https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/49dfca64-3a5a-4ac4-9106-27c3bb7e158d")},
}

var covExpectedSpecOnlyRecords = []covRecord{
	{
		Name:          "META_HEADER",
		ConstDeclared: false,
		SpecVersion:   "18.0",
		Section:       "2.3.2.2",
		UUID:          "d169108a-e3fe-436a-bb44-bea61a46ce56",
		Link:          "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d169108a-e3fe-436a-bb44-bea61a46ce56",
		Category:      "file-structure",
		Summary:       "The META_HEADER Record is the first record in a standard (nonplaceable) WMF metafile.",
		Fields: []covField{
			{Name: "Type", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "16-bit unsigned integer", Description: "A 16-bit unsigned integer that defines the type of metafile. It MUST be a value in the MetafileType Enumeration (section 2.1.1.18)."},
			{Name: "HeaderSize", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "16-bit unsigned integer", Description: "A 16-bit unsigned integer that defines the number of 16-bit WORD structures, defined in [MS-DTYP] section 2.2.61, in the header."},
			{Name: "Version", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "16-bit unsigned integer", Description: "A 16-bit unsigned integer that defines the metafile version. It MUST be a value in the MetafileVersion Enumeration (section 2.1.1.19)."},
			{Name: "SizeLow", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "16-bit unsigned integer", Description: "A 16-bit unsigned integer that defines the low-order word of the number of 16-bit WORD structures in the entire metafile."},
			{Name: "SizeHigh", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "16-bit unsigned integer", Description: "A 16-bit unsigned integer that defines the high-order word of the number of 16-bit WORD structures in the entire metafile."},
			{Name: "NumberOfObjects", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "16-bit unsigned integer", Description: "A 16-bit unsigned integer that specifies the number of graphics objects that are defined in the entire metafile. These objects include brushes, pens, and the other objects specified in section 2.2.1."},
			{Name: "MaxRecord", Bytes: covFieldBytes{N: 4}, Optional: false, Type: "32-bit unsigned integer", Description: "A 32-bit unsigned integer that specifies the size of the largest record used in the metafile (in 16-bit elements)."},
			{Name: "NumberOfMembers", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "16-bit unsigned integer", Description: "A 16-bit unsigned integer that is not used. It SHOULD be 0x0000."},
		},
		Rules: []covRule{
			{Record: "META_HEADER", Section: "2.3.2.2", Variant: nil, Field: "Type", Text: "It MUST be a value in the MetafileType Enumeration (section 2.1.1.18)."},
			{Record: "META_HEADER", Section: "2.3.2.2", Variant: nil, Field: "Version", Text: "It MUST be a value in the MetafileVersion Enumeration (section 2.1.1.19)."},
			{Record: "META_HEADER", Section: "2.3.2.2", Variant: nil, Field: "NumberOfMembers", Text: "It SHOULD be 0x0000."},
		},
		LowercaseModal:   []covRule{},
		Status:           "部分实现",
		StatusBasis:      "由 parseHeader (wmf.go:548) 按位置读取，未注册到 parser 映射；缺少规范要求的部分校验（见 gaps）。",
		ParserRegistered: false,
		RegisterLine:     nil,
		ParseFunc:        covStrPtr("parseHeader"),
		ParseFile:        covStrPtr("wmf.go"),
		ParseLine:        covIntPtr(548),
		Analysis:         nil,
		TestRefs: []covTestRef{
			{Test: "TestNewWMFTestdata", Via: "sample:testdata/2doorvan.wmf"},
			{Test: "TestNewWMFTestdata", Via: "sample:testdata/image1.wmf"},
			{Test: "TestNewWMFTestdata", Via: "sample:testdata/image4.wmf"},
			{Test: "TestPluginWMFSamplesRasterize", Via: "sample:testdata/2doorvan.wmf"},
			{Test: "TestPluginWMFSamplesRasterize", Via: "sample:testdata/image1.wmf"},
			{Test: "TestPluginWMFSamplesRasterize", Via: "sample:testdata/image4.wmf"},
			{Test: "TestRenderToSVGTestdata", Via: "sample:testdata/image1.wmf"},
		},
		Backend: covBackend{Raster: "支持", SVG: "支持"},
		Gaps: []string{
			"parseHeader 除 HeaderSize != 9 外未校验 Type/Version/SizeLow/SizeHigh/NumberOfObjects/MaxRecord 的取值与范围",
			"未校验标准 META_HEADER 与 Placeable 组合、SizeLow/SizeHigh 与实际记录流长度的一致性",
		},
		PageUpdatedAt: "2019-02-14",
	},
	{
		Name:          "META_PLACEABLE",
		ConstDeclared: false,
		SpecVersion:   "18.0",
		Section:       "2.3.2.3",
		UUID:          "828e1864-7fe7-42d8-ab0a-1de161b32f27",
		Link:          "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/828e1864-7fe7-42d8-ab0a-1de161b32f27",
		Category:      "file-structure",
		Summary:       "The META_PLACEABLE Record is the first record in a placeable WMF metafile, which is an extension to the WMF metafile format. The information in this extension allows the specification of the placement and size of the target image, which makes it adaptable to different output devices. The META_PLACEABLE MUST be the first record of the metafile, located immediately before the META_HEADER Record (section 2.3.2.2).",
		Fields: []covField{
			{Name: "Key", Bytes: covFieldBytes{N: 4}, Optional: false, Type: "uint32", Description: "Identification value that indicates the presence of a placeable metafile header. This value MUST be 0x9AC6CDD7."},
			{Name: "HWmf", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16", Description: "The resource handle to the metafile, when the metafile is in memory. When the metafile is on disk, this field MUST contain 0x0000. This attribute of the metafile is specified in the Type field of the META_HEADER Record."},
			{Name: "BoundingBox", Bytes: covFieldBytes{N: 8}, Optional: false, Type: "Rect (8 bytes)", Description: "The rectangle in the playback context (or simply the destination rectangle), measured in logical units, for displaying the metafile. The size of a logical unit is specified by the Inch field. See section 2.2.2.18 for details about the structure of the BoundingBox field."},
			{Name: "Inch", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16", Description: "The number of logical units per inch used to represent the image. This value can be used to scale an image. By convention, an image is considered to be recorded at 1440 logical units (twips) per inch. Thus, a value of 720 specifies that the image SHOULD be rendered at twice its normal size, and a value of 2880 specifies that the image SHOULD be rendered at half its normal size."},
			{Name: "Reserved", Bytes: covFieldBytes{N: 4}, Optional: false, Type: "uint32", Description: "A field that is not used and MUST be set to 0x00000000."},
			{Name: "Checksum", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "uint16", Description: "A checksum for the previous 10 16-bit values in the header. This value can be used to determine whether the metafile has become corrupted. The value is calculated by initializing the checksum to zero and then XORing it one at a time with the 10 16-bit values in the header."},
		},
		Rules: []covRule{
			{Record: "META_PLACEABLE", Section: "2.3.2.3", Variant: nil, Field: "record", Text: "The META_PLACEABLE MUST be the first record of the metafile, located immediately before the META_HEADER Record (section 2.3.2.2)."},
			{Record: "META_PLACEABLE", Section: "2.3.2.3", Variant: nil, Field: "Key", Text: "This value MUST be 0x9AC6CDD7."},
			{Record: "META_PLACEABLE", Section: "2.3.2.3", Variant: nil, Field: "HWmf", Text: "When the metafile is on disk, this field MUST contain 0x0000."},
			{Record: "META_PLACEABLE", Section: "2.3.2.3", Variant: nil, Field: "Inch", Text: "Thus, a value of 720 specifies that the image SHOULD be rendered at twice its normal size, and a value of 2880 specifies that the image SHOULD be rendered at half its normal size."},
			{Record: "META_PLACEABLE", Section: "2.3.2.3", Variant: nil, Field: "Reserved", Text: "A field that is not used and MUST be set to 0x00000000."},
		},
		LowercaseModal:   []covRule{},
		Status:           "部分实现",
		StatusBasis:      "由 parseHeader (wmf.go:548) 通过 Key==0x9AC6CDD7 识别并读取，未注册到 parser 映射；未校验 Checksum 与部分字段约束（见 gaps）。",
		ParserRegistered: false,
		RegisterLine:     nil,
		ParseFunc:        covStrPtr("parseHeader"),
		ParseFile:        covStrPtr("wmf.go"),
		ParseLine:        covIntPtr(548),
		Analysis:         nil,
		TestRefs: []covTestRef{
			{Test: "TestNewWMFTestdata", Via: "sample:testdata/2doorvan.wmf"},
			{Test: "TestNewWMFTestdata", Via: "sample:testdata/image1.wmf"},
			{Test: "TestNewWMFTestdata", Via: "sample:testdata/image4.wmf"},
			{Test: "TestPluginWMFSamplesRasterize", Via: "sample:testdata/2doorvan.wmf"},
			{Test: "TestPluginWMFSamplesRasterize", Via: "sample:testdata/image1.wmf"},
			{Test: "TestPluginWMFSamplesRasterize", Via: "sample:testdata/image4.wmf"},
			{Test: "TestRenderToSVGTestdata", Via: "sample:testdata/image1.wmf"},
		},
		Backend: covBackend{Raster: "支持", SVG: "支持"},
		Gaps: []string{
			"parseHeader 未校验 Key 之后 10 个 WORD 的 XOR 校验和；HWmf 非 0、Inch/Reserved 约束未校验",
			"Placeable 头截断时返回的错误未带偏移；BoundingBox 仅用于 Size() 计算",
		},
		PageUpdatedAt: "2024-04-23",
	},
	{
		Name:          "META_ESCAPE_ENHANCED_METAFILE",
		ConstDeclared: false,
		SpecVersion:   "18.0",
		Section:       "2.3.6.25",
		UUID:          "cfc88064-d86d-4b52-9374-3ce27d456179",
		Link:          "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/cfc88064-d86d-4b52-9374-3ce27d456179",
		Category:      "escape",
		Summary:       "The META_ESCAPE_ENHANCED_METAFILE Record is used to embed an EMF metafile within a WMF metafile. The EMF metafile is broken up into sections, each represented by one META_ESCAPE_ENHANCED_METAFILE.",
		Fields: []covField{
			{Name: "RecordSize", Bytes: covFieldBytes{N: 4}, Optional: false, Type: "32-bit unsigned integer", Description: "A 32-bit unsigned integer that defines the number of WORD structures, defined in [MS-DTYP] section 2.2.61, in the record."},
			{Name: "RecordFunction", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "16-bit unsigned integer", Description: "A 16-bit unsigned integer that defines this record type. The lower byte MUST match the lower byte of the RecordType Enumeration (section 2.1.1.1) table value META_ESCAPE."},
			{Name: "EscapeFunction", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "16-bit unsigned integer", Description: "A 16-bit unsigned integer that defines the escape function. The value MUST be 0x000F (META_ESCAPE_ENHANCED_METAFILE) from the MetafileEscapes Enumeration (section 2.1.1.17)."},
			{Name: "ByteCount", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "16-bit unsigned integer", Description: "A 16-bit unsigned integer that specifies the size, in bytes, of the record data that follows. This value MUST be 34 plus the value of the EnhancedMetafileDataSize field."},
			{Name: "CommentIdentifier", Bytes: covFieldBytes{N: 4}, Optional: false, Type: "32-bit unsigned integer", Description: "A 32-bit unsigned integer that defines this record as a WMF Comment record. This value MUST be 0x43464D57."},
			{Name: "CommentType", Bytes: covFieldBytes{N: 4}, Optional: false, Type: "32-bit unsigned integer", Description: "A 32-bit unsigned integer that identifies the type of comment in this record. This value MUST be 0x00000001."},
			{Name: "Version", Bytes: covFieldBytes{N: 4}, Optional: false, Type: "32-bit unsigned integer", Description: "A 32-bit unsigned integer that specifies EMF metafile interoperability. This SHOULD be 0x00010000."},
			{Name: "Checksum", Bytes: covFieldBytes{N: 2}, Optional: false, Type: "16-bit unsigned integer", Description: "A 16-bit unsigned integer used to validate the correctness of the embedded EMF stream. This value MUST be the one's-complement of the result of applying an XOR operation to all WORD structures, defined in [MS-DTYP] section 2.2.61, in the EMF stream."},
			{Name: "Flags", Bytes: covFieldBytes{N: 4}, Optional: false, Type: "uint32", Description: "This 32-bit unsigned integer is unused and MUST be set to zero."},
			{Name: "CommentRecordCount", Bytes: covFieldBytes{N: 4}, Optional: false, Type: "32-bit unsigned integer", Description: "A 32-bit unsigned integer that specifies the total number of consecutive META_ESCAPE_ENHANCED_METAFILE records that contain the embedded EMF metafile."},
			{Name: "CurrentRecordSize", Bytes: covFieldBytes{N: 4}, Optional: false, Type: "32-bit unsigned integer", Description: "A 32-bit unsigned integer that specifies the size, in bytes, of the EnhancedMetafileData field. This value MUST be less than or equal to 8,192."},
			{Name: "RemainingBytes", Bytes: covFieldBytes{N: 4}, Optional: false, Type: "32-bit unsigned integer", Description: "A 32-bit unsigned integer that specifies the number of bytes in the EMF stream that remain to be processed after this record. Those additional EMF bytes MUST follow in the EnhancedMetafileData fields of subsequent META_ESCAPE_ENHANDED_METAFILE escape records."},
			{Name: "EnhancedMetafileDataSize", Bytes: covFieldBytes{N: 4}, Optional: false, Type: "32-bit unsigned integer", Description: "A 32-bit unsigned integer that specifies the total size of the EMF stream embedded in this sequence of META_ESCAPE_ENHANCED_METAFILE records."},
			{Name: "EnhancedMetafileData", Bytes: covFieldBytes{Var: "variable"}, Optional: false, Type: "byte array", Description: "A segment of an EMF file. The bytes in consecutive META_ESCAPE_ENHANCED_METAFILE records MUST be concatenated to represent the entire embedded EMF file."},
		},
		Rules: []covRule{
			{Record: "META_ESCAPE_ENHANCED_METAFILE", Section: "2.3.6.25", Variant: nil, Field: "EscapeFunction", Text: "The value MUST be 0x000F (META_ESCAPE_ENHANCED_METAFILE) from the MetafileEscapes Enumeration (section 2.1.1.17)."},
			{Record: "META_ESCAPE_ENHANCED_METAFILE", Section: "2.3.6.25", Variant: nil, Field: "ByteCount", Text: "This value MUST be 34 plus the value of the EnhancedMetafileDataSize field."},
			{Record: "META_ESCAPE_ENHANCED_METAFILE", Section: "2.3.6.25", Variant: nil, Field: "CommentIdentifier", Text: "This value MUST be 0x43464D57."},
			{Record: "META_ESCAPE_ENHANCED_METAFILE", Section: "2.3.6.25", Variant: nil, Field: "CommentType", Text: "This value MUST be 0x00000001."},
			{Record: "META_ESCAPE_ENHANCED_METAFILE", Section: "2.3.6.25", Variant: nil, Field: "Version", Text: "This SHOULD be 0x00010000."},
			{Record: "META_ESCAPE_ENHANCED_METAFILE", Section: "2.3.6.25", Variant: nil, Field: "Checksum", Text: "This value MUST be the one's-complement of the result of applying an XOR operation to all WORD structures, defined in [MS-DTYP] section 2.2.61, in the EMF stream."},
			{Record: "META_ESCAPE_ENHANCED_METAFILE", Section: "2.3.6.25", Variant: nil, Field: "Flags", Text: "This 32-bit unsigned integer is unused and MUST be set to zero."},
			{Record: "META_ESCAPE_ENHANCED_METAFILE", Section: "2.3.6.25", Variant: nil, Field: "CurrentRecordSize", Text: "This value MUST be less than or equal to 8,192."},
			{Record: "META_ESCAPE_ENHANCED_METAFILE", Section: "2.3.6.25", Variant: nil, Field: "RemainingBytes", Text: "Those additional EMF bytes MUST follow in the EnhancedMetafileData fields of subsequent META_ESCAPE_ENHANDED_METAFILE escape records."},
			{Record: "META_ESCAPE_ENHANCED_METAFILE", Section: "2.3.6.25", Variant: nil, Field: "EnhancedMetafileData", Text: "The bytes in consecutive META_ESCAPE_ENHANCED_METAFILE records MUST be concatenated to represent the entire embedded EMF file."},
		},
		LowercaseModal:   []covRule{},
		Status:           "未实现",
		StatusBasis:      "规范 2.3.6.25 定义；源码无常量声明、无 parser；META_ESCAPE 记录仅按通用 payload 跳过，未解析 EscapeFunction 0x000F 的增强元文件数据。",
		ParserRegistered: false,
		RegisterLine:     nil,
		ParseFunc:        nil,
		ParseFile:        nil,
		ParseLine:        nil,
		Analysis:         nil,
		TestRefs:         []covTestRef{},
		Backend:          covBackend{Raster: "忽略", SVG: "忽略"},
		Gaps: []string{
			"未实现：规范 2.3.6.25 定义，源码无常量/parser，也未解析 META_ESCAPE 0x000F 的增强元文件 payload（P7）",
			"无直接或样本测试证据",
		},
		PageUpdatedAt: "2019-02-14",
		Note:          covStrPtr("作为 META_ESCAPE (0x0626) 的 EscapeFunction 0x000F 载体；源码未声明该常量与 parser。"),
	},
}

var covExpectedOptionalFields = []covOptionalField{
	{Record: "META_EXTTEXTOUT", Field: "Rectangle"},
	{Record: "META_EXTTEXTOUT", Field: "Dx"},
	{Record: "META_SETBKMODE", Field: "Reserved"},
	{Record: "META_SETPOLYFILLMODE", Field: "Reserved"},
	{Record: "META_SETROP2", Field: "Reserved"},
	{Record: "META_SETSTRETCHBLTMODE", Field: "Reserved"},
	{Record: "META_SETTEXTALIGN", Field: "Reserved"},
}

var covExpectedManifest = covManifest{
	Samples: []covManifestSample{
		{
			File:             "testdata/2doorvan.wmf",
			Bytes:            7798,
			SHA256:           "df08c30f4123c4e27bba19fc11029ce3744859326bede0352e762b7c4b8ce0d8",
			SourceCommit:     "68bbfec",
			License:          "unknown",
			Placeable:        covManifestPlaceable{Key: "0x9AC6CDD7", HmfHandle: 0, Bbox: covManifestBbox{Left: -8, Top: -8, Right: 1897, Bottom: 684}, Inch: 575, Reserved: 0, Checksum: "0x50EB", ChecksumValid: true},
			Header:           covManifestHeader{Type: 1, HeaderSize: 9, Version: "0x0300", SizeLow: 3865, SizeHigh: 0, NumberOfObjects: 4, MaxRecordWords: 306, NumberOfMembers: 0},
			RecordCount:      320,
			RecordsEndOffset: 7752,
			TrailingBytes:    46,
			RecordDistribution: map[string]int{
				"0x0000": 1,
				"0x001E": 2,
				"0x0102": 1,
				"0x0103": 1,
				"0x0104": 1,
				"0x0106": 1,
				"0x0107": 1,
				"0x0127": 2,
				"0x012D": 31,
				"0x01F0": 23,
				"0x0201": 1,
				"0x0209": 1,
				"0x020B": 1,
				"0x020C": 1,
				"0x02FA": 9,
				"0x02FC": 16,
				"0x0324": 33,
				"0x0325": 26,
				"0x0418": 16,
				"0x041B": 7,
				"0x0626": 145,
			},
			Size:  covManifestSize{Width: 1905, Height: 692},
			Tests: []string{"TestNewWMFTestdata", "TestPluginWMFSamplesRasterize"},
		},
		{
			File:             "testdata/image1.wmf",
			Bytes:            1544,
			SHA256:           "cd927ed80349dce4d2170a6385f68fa3a797e72386b2062f9f277b8c19b830ce",
			SourceCommit:     "68bbfec",
			License:          "unknown",
			Placeable:        covManifestPlaceable{Key: "0x9AC6CDD7", HmfHandle: 0, Bbox: covManifestBbox{Left: 0, Top: 0, Right: 12135, Bottom: 740}, Inch: 2540, Reserved: 0, Checksum: "0x737E", ChecksumValid: true},
			Header:           covManifestHeader{Type: 1, HeaderSize: 9, Version: "0x0300", SizeLow: 761, SizeHigh: 0, NumberOfObjects: 2, MaxRecordWords: 28, NumberOfMembers: 0},
			RecordCount:      81,
			RecordsEndOffset: 1544,
			TrailingBytes:    0,
			RecordDistribution: map[string]int{
				"0x0000": 1,
				"0x0102": 1,
				"0x012D": 9,
				"0x012E": 1,
				"0x01F0": 8,
				"0x0201": 1,
				"0x0209": 1,
				"0x020B": 1,
				"0x020C": 1,
				"0x02FB": 9,
				"0x0626": 3,
				"0x0A32": 45,
			},
			Size:  covManifestSize{Width: 12135, Height: 740},
			Tests: []string{"TestNewWMFTestdata", "TestPluginWMFSamplesRasterize", "TestRenderToSVGTestdata"},
		},
		{
			File:             "testdata/image4.wmf",
			Bytes:            908,
			SHA256:           "6c0cb9083d98fbc9f469aab48771cac8ab6edda650bff4f5b1de58dd33d60679",
			SourceCommit:     "68bbfec",
			License:          "unknown",
			Placeable:        covManifestPlaceable{Key: "0x9AC6CDD7", HmfHandle: 0, Bbox: covManifestBbox{Left: 0, Top: 0, Right: 2752, Bottom: 1664}, Inch: 2301, Reserved: 0, Checksum: "0x53AC", ChecksumValid: true},
			Header:           covManifestHeader{Type: 1, HeaderSize: 9, Version: "0x0300", SizeLow: 443, SizeHigh: 0, NumberOfObjects: 3, MaxRecordWords: 28, NumberOfMembers: 0},
			RecordCount:      50,
			RecordsEndOffset: 908,
			TrailingBytes:    0,
			RecordDistribution: map[string]int{
				"0x0000": 1,
				"0x0102": 1,
				"0x012D": 5,
				"0x012E": 1,
				"0x01F0": 3,
				"0x0201": 1,
				"0x0209": 1,
				"0x020B": 1,
				"0x020C": 1,
				"0x0213": 1,
				"0x0214": 1,
				"0x02FA": 1,
				"0x02FB": 4,
				"0x0626": 3,
				"0x0A32": 25,
			},
			Size:  covManifestSize{Width: 2752, Height: 1664},
			Tests: []string{"TestNewWMFTestdata", "TestPluginWMFSamplesRasterize"},
		},
	},
	Tests: map[string]covManifestTest{
		"TestNewWMFTestdata":                       {File: "wmf_test.go", Kind: "parse", Samples: []string{"testdata/2doorvan.wmf", "testdata/image1.wmf", "testdata/image4.wmf"}, Checks: "NewWMF accepts each bundled sample"},
		"TestNewWMFRejectsInvalidInput":            {File: "wmf_test.go", Kind: "parse", Samples: []string{}, Checks: "NewWMF rejects non-WMF input"},
		"TestDrawingRecordsRasterPlayback":         {File: "records_draw_test.go", Kind: "synthetic-raster", Samples: []string{}, Checks: "synthetic WMF exercising geometry/text/bitblt records renders to a raster image"},
		"TestRasterNullBrushDoesNotFill":           {File: "raster_device_bsnull_test.go", Kind: "synthetic-raster", Samples: []string{}, Checks: "BS_NULL brush does not fill a rectangle or polygon"},
		"TestRasterConcavePolygonNotOverFilled":    {File: "raster_device_fill_test.go", Kind: "synthetic-raster", Samples: []string{}, Checks: "concave polygon fill respects the even-odd interior"},
		"TestRasterPolyPolygonAlternateCancels":    {File: "raster_device_fill_test.go", Kind: "synthetic-raster", Samples: []string{}, Checks: "overlapping sub-polygons cancel in ALTERNATE fill mode"},
		"TestRasterFrameOnlyRectangleDrawsNothing": {File: "raster_device_fill_test.go", Kind: "synthetic-raster", Samples: []string{}, Checks: "null-brush full-canvas rectangle draws nothing"},
		"TestRasterFitsWholePicture":               {File: "raster_device_fit_test.go", Kind: "synthetic-raster", Samples: []string{}, Checks: "raster output fits the metafile extent and keeps aspect ratio"},
		"TestPluginWMFSamplesRasterize":            {File: "records_draw_test.go", Kind: "sample-raster", Samples: []string{"testdata/2doorvan.wmf", "testdata/image1.wmf", "testdata/image4.wmf"}, Checks: "bundled samples rasterize without error"},
		"TestRenderToSVGTestdata":                  {File: "device_render_test.go", Kind: "sample-svg", Samples: []string{"testdata/image1.wmf"}, Checks: "bundled sample renders to a well-formed SVG document"},
		"TestSVGDeviceWritesVectorPaths":           {File: "device_render_test.go", Kind: "device", Samples: []string{}, Checks: "SVG device writes vector path elements directly"},
	},
	Technique: covManifestTechnique{PlaceableMagic: "0x9AC6CDD7", ChecksumRule: "XOR of the 10 WORDs Key..Reserved must equal Checksum; equivalently, the XOR of all 11 WORDs including Checksum is 0", RecordsStartOffset: 40, RecordHeaderBytes: 6, WordBytes: 2},
}

var covExpectedManifestTestOrder = []string{
	"TestNewWMFTestdata",
	"TestNewWMFRejectsInvalidInput",
	"TestDrawingRecordsRasterPlayback",
	"TestRasterNullBrushDoesNotFill",
	"TestRasterConcavePolygonNotOverFilled",
	"TestRasterPolyPolygonAlternateCancels",
	"TestRasterFrameOnlyRectangleDrawsNothing",
	"TestRasterFitsWholePicture",
	"TestPluginWMFSamplesRasterize",
	"TestRenderToSVGTestdata",
	"TestSVGDeviceWritesVectorPaths",
}

func covCheckTextFile(t *testing.T, label string, data []byte) {
	t.Helper()
	if bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		t.Errorf("%s: has UTF-8 BOM", label)
	}
	if bytes.Contains(data, []byte{'\r'}) {
		t.Errorf("%s: contains CR", label)
	}
	if !bytes.HasSuffix(data, []byte("\n")) {
		t.Errorf("%s: missing trailing LF", label)
	}
	if bytes.HasSuffix(data, []byte("\n\n")) {
		t.Errorf("%s: multiple trailing LF", label)
	}
}

type covEmptyInventory struct {
	emptyArrays  map[string]int
	emptyObjects map[string]int
	nulls        map[string]int
}

func covNewEmptyInventory() *covEmptyInventory {
	return &covEmptyInventory{
		emptyArrays:  map[string]int{},
		emptyObjects: map[string]int{},
		nulls:        map[string]int{},
	}
}

func (inv *covEmptyInventory) walk(n *covNode, path string) {
	switch n.kind {
	case covKNull:
		inv.nulls[path]++
	case covKObject:
		if len(n.keys) == 0 {
			inv.emptyObjects[path]++
		}
		for _, k := range n.keys {
			inv.walk(n.fields[k], path+"."+k)
		}
	case covKArray:
		if len(n.elems) == 0 {
			inv.emptyArrays[path]++
		}
		for _, e := range n.elems {
			inv.walk(e, path+"[*]")
		}
	}
}

func covSumCounts(m map[string]int) int {
	total := 0
	for _, v := range m {
		total += v
	}
	return total
}

func TestCoverageOrderedJSON(t *testing.T) {
	_, covData := covLoadCoverage(t)
	_, manData := covLoadManifest(t)
	covCheckTextFile(t, "docs/WMF-COVERAGE.json", covData)
	covCheckTextFile(t, "testdata/manifest.json", manData)

	covRoot := covParseOrdered(t, filepath.Join("docs", "WMF-COVERAGE.json"))
	covCheckNumbers(t, covRoot, "$")
	wantCoverageRootKeys := []string{
		"schemaVersion", "generatedAt", "spec", "summaries", "specToc",
		"nonRecordEntries", "records", "specOnlyRecords", "knownGaps", "globalGaps",
	}
	if !reflect.DeepEqual(covRoot.keys, wantCoverageRootKeys) {
		t.Errorf("coverage root keys: got %v, want %v", covRoot.keys, wantCoverageRootKeys)
	}
	if covRoot.fields["schemaVersion"].num != "1" {
		t.Errorf("schemaVersion: got %s, want 1", covRoot.fields["schemaVersion"].num)
	}
	genAt := covRoot.fields["generatedAt"].str
	if !covDateRe.MatchString(genAt) {
		t.Errorf("generatedAt %q does not match date pattern", genAt)
	}
	sigs := map[string]int{}
	nulls := map[string]int{}
	covCollectNode(covRoot, "$", sigs, nulls)
	covCheckSigCounts(t, "coverage sigs", sigs, covExpectedCoverageSigs)
	covCheckPathCounts(t, "coverage nulls", nulls, covExpectedNullPaths)

	inv := covNewEmptyInventory()
	inv.walk(covRoot, "$")
	wantEmptyArrays := map[string]int{
		"$.records[*].analysis.calls":         50,
		"$.records[*].analysis.devs":          34,
		"$.records[*].analysis.errs":          55,
		"$.records[*].analysis.writes":        35,
		"$.records[*].lowercaseModal":         68,
		"$.records[*].rules":                  44,
		"$.records[*].testRefs":               37,
		"$.records[*].variants":               66,
		"$.specOnlyRecords[*].lowercaseModal": 3,
		"$.specOnlyRecords[*].testRefs":       1,
	}
	covCompareCounts(t, "coverage empty arrays", inv.emptyArrays, wantEmptyArrays)
	if got := covSumCounts(inv.emptyArrays); got != 393 {
		t.Errorf("coverage empty arrays total: got %d, want 393", got)
	}
	covCompareCounts(t, "coverage empty objects", inv.emptyObjects, map[string]int{})
	if got := covSumCounts(inv.nulls); got != 477 {
		t.Errorf("coverage null total: got %d, want 477", got)
	}
	if got := covSumCounts(nulls); got != 477 {
		t.Errorf("coverage collected null total: got %d, want 477", got)
	}

	manRoot := covParseOrdered(t, filepath.Join("testdata", "manifest.json"))
	covCheckNumbers(t, manRoot, "$")
	wantManifestRootKeys := []string{"samples", "tests", "technique"}
	if !reflect.DeepEqual(manRoot.keys, wantManifestRootKeys) {
		t.Errorf("manifest root keys: got %v, want %v", manRoot.keys, wantManifestRootKeys)
	}
	msigs := map[string]int{}
	mnulls := map[string]int{}
	covCollectNode(manRoot, "$", msigs, mnulls)
	covCheckSigCounts(t, "manifest sigs", msigs, covExpectedManifestSigs)
	covCompareCounts(t, "manifest nulls", mnulls, map[string]int{})
	invMan := covNewEmptyInventory()
	invMan.walk(manRoot, "$")
	wantManifestEmptyArrays := map[string]int{}
	for _, name := range []string{
		"TestNewWMFRejectsInvalidInput",
		"TestDrawingRecordsRasterPlayback",
		"TestRasterNullBrushDoesNotFill",
		"TestRasterConcavePolygonNotOverFilled",
		"TestRasterPolyPolygonAlternateCancels",
		"TestRasterFrameOnlyRectangleDrawsNothing",
		"TestRasterFitsWholePicture",
		"TestSVGDeviceWritesVectorPaths",
	} {
		wantManifestEmptyArrays["$.tests."+name+".samples"] = 1
	}
	covCompareCounts(t, "manifest empty arrays", invMan.emptyArrays, wantManifestEmptyArrays)
	covCompareCounts(t, "manifest empty objects", invMan.emptyObjects, map[string]int{})
	testsNode := manRoot.fields["tests"]
	if testsNode == nil || testsNode.kind != covKObject {
		t.Fatalf("manifest $.tests is not an object")
	}
	if !reflect.DeepEqual(testsNode.keys, covExpectedManifestTestOrder) {
		t.Errorf("manifest $.tests key order: got %v, want %v", testsNode.keys, covExpectedManifestTestOrder)
	}
}

func TestCoverageSummaries(t *testing.T) {
	cov, _ := covLoadCoverage(t)
	man, _ := covLoadManifest(t)

	unregistered := make([]string, 0)
	fieldsTotal, constantFields, optionalFields, rulesTotal, lowerModal, variantsTotal := 0, 0, 0, 0, 0, 0
	for _, r := range cov.Records {
		if !r.ParserRegistered {
			unregistered = append(unregistered, r.Name)
		}
		fieldsTotal += len(r.Fields)
		constantFields += len(r.Fields)
		for _, f := range r.Fields {
			if f.Optional {
				optionalFields++
			}
		}
		rulesTotal += len(r.Rules)
		lowerModal += len(r.LowercaseModal)
		variantsTotal += len(r.Variants)
	}
	specOnlyFields := 0
	for _, r := range cov.SpecOnlyRecords {
		fieldsTotal += len(r.Fields)
		specOnlyFields += len(r.Fields)
		for _, f := range r.Fields {
			if f.Optional {
				optionalFields++
			}
		}
		rulesTotal += len(r.Rules)
		lowerModal += len(r.LowercaseModal)
	}
	escapeSub := 0
	tocKinds := map[string]int{}
	for _, n := range cov.SpecToc {
		tocKinds[n.Kind]++
		if n.Kind == "escape-subrecord" {
			escapeSub++
		}
	}
	statusDist := map[string]int{}
	categoryDist := map[string]int{}
	backendDist := map[string]int{}
	for _, r := range cov.Records {
		statusDist[r.Status]++
		categoryDist[r.Category]++
		backendDist["raster:"+r.Backend.Raster]++
		backendDist["svg:"+r.Backend.SVG]++
	}
	for _, r := range cov.SpecOnlyRecords {
		statusDist[r.Status]++
		categoryDist[r.Category]++
		backendDist["raster:"+r.Backend.Raster]++
		backendDist["svg:"+r.Backend.SVG]++
	}
	registered := 0
	for _, r := range cov.Records {
		if r.ParserRegistered {
			registered++
		}
	}

	want := covSummaries{
		Constants:             70,
		RegisteredParsers:     57,
		UnregisteredConstants: unregistered,
		RecordPages:           73,
		ConstantRecordPages:   70,
		SpecOnlyRecords:       3,
		NonRecordEntries:      165,
		TocNodes:              242,
		Fields:                374,
		ConstantRecordFields:  346,
		SpecOnlyFields:        28,
		OptionalFields:        7,
		Rules:                 87,
		LowercaseModal:        2,
		Variants:              8,
		EscapeSubRecords:      42,
		RevisionRows:          58,
		Samples:               3,
		Tests:                 11,
		StatusDistribution:    map[string]int{"未实现": 12, "规范允许忽略": 1, "部分实现": 60},
		CategoryDistribution: map[string]int{
			"file-structure": 3, "object-management": 7, "dc-and-mapping": 19, "dc-stack": 2,
			"geometry": 13, "region-clip": 7, "pen-brush": 4, "text": 2, "palette": 4,
			"bitmap-dib": 7, "raster-op": 2, "escape": 2, "metadata-reserved": 1,
		},
		TocKindDistribution: map[string]int{
			"bitmap-variant": 8, "enumeration": 32, "escape-subrecord": 42, "flags": 5,
			"navigation": 4, "object": 6, "other": 1, "record": 70, "section": 48,
			"spec-only": 3, "structure": 23,
		},
		BackendDistribution: map[string]int{
			"raster:不适用": 12, "raster:忽略": 11, "raster:支持": 31, "raster:降级": 19,
			"svg:不适用": 12, "svg:忽略": 11, "svg:支持": 34, "svg:降级": 13, "svg:未接入": 3,
		},
		OptionalFieldList: covExpectedOptionalFields,
	}
	if !reflect.DeepEqual(cov.Summaries, want) {
		t.Errorf("summaries mismatch\n got: %#v\nwant: %#v", cov.Summaries, want)
	}

	got := cov.Summaries
	if got.Constants != len(cov.Records) {
		t.Errorf("constants: got %d, records %d", got.Constants, len(cov.Records))
	}
	if got.RegisteredParsers != registered {
		t.Errorf("registeredParsers: got %d, recomputed %d", got.RegisteredParsers, registered)
	}
	if len(got.UnregisteredConstants) != 13 {
		t.Errorf("unregisteredConstants len: got %d, want 13", len(got.UnregisteredConstants))
	}
	if !reflect.DeepEqual(got.UnregisteredConstants, unregistered) {
		t.Errorf("unregisteredConstants mismatch\n got: %v\nwant: %v", got.UnregisteredConstants, unregistered)
	}
	if got.RecordPages != len(cov.Records)+len(cov.SpecOnlyRecords) {
		t.Errorf("recordPages: got %d", got.RecordPages)
	}
	if got.ConstantRecordPages != len(cov.Records) || got.SpecOnlyRecords != len(cov.SpecOnlyRecords) {
		t.Errorf("constantRecordPages/specOnlyRecords mismatch")
	}
	if got.NonRecordEntries != len(cov.NonRecordEntries) || got.TocNodes != len(cov.SpecToc) {
		t.Errorf("nonRecordEntries/tocNodes mismatch")
	}
	if got.Fields != fieldsTotal || got.ConstantRecordFields != constantFields || got.SpecOnlyFields != specOnlyFields {
		t.Errorf("fields counts mismatch: got %d/%d/%d, recomputed %d/%d/%d", got.Fields, got.ConstantRecordFields, got.SpecOnlyFields, fieldsTotal, constantFields, specOnlyFields)
	}
	if got.OptionalFields != optionalFields {
		t.Errorf("optionalFields: got %d, recomputed %d", got.OptionalFields, optionalFields)
	}
	if got.Rules != rulesTotal || got.LowercaseModal != lowerModal || got.Variants != variantsTotal {
		t.Errorf("rules/lowercaseModal/variants mismatch: got %d/%d/%d, recomputed %d/%d/%d", got.Rules, got.LowercaseModal, got.Variants, rulesTotal, lowerModal, variantsTotal)
	}
	if got.EscapeSubRecords != escapeSub {
		t.Errorf("escapeSubRecords: got %d, recomputed %d", got.EscapeSubRecords, escapeSub)
	}
	if got.RevisionRows != len(cov.Spec.Revisions) {
		t.Errorf("revisionRows: got %d, revisions %d", got.RevisionRows, len(cov.Spec.Revisions))
	}
	if got.Samples != len(man.Samples) {
		t.Errorf("samples: got %d, manifest %d", got.Samples, len(man.Samples))
	}
	if got.Tests != len(man.Tests) {
		t.Errorf("tests: got %d, manifest %d", got.Tests, len(man.Tests))
	}
	if !reflect.DeepEqual(got.StatusDistribution, statusDist) {
		t.Errorf("statusDistribution mismatch: got %v, want %v", got.StatusDistribution, statusDist)
	}
	if !reflect.DeepEqual(got.CategoryDistribution, categoryDist) {
		t.Errorf("categoryDistribution mismatch: got %v, want %v", got.CategoryDistribution, categoryDist)
	}
	if !reflect.DeepEqual(got.TocKindDistribution, tocKinds) {
		t.Errorf("tocKindDistribution mismatch: got %v, want %v", got.TocKindDistribution, tocKinds)
	}
	if !reflect.DeepEqual(got.BackendDistribution, backendDist) {
		t.Errorf("backendDistribution mismatch: got %v, want %v", got.BackendDistribution, backendDist)
	}
	if !reflect.DeepEqual(got.OptionalFieldList, covExpectedOptionalFields) {
		t.Errorf("optionalFieldList mismatch")
	}
}

func TestCoverageRecords(t *testing.T) {
	cov, _ := covLoadCoverage(t)
	if len(cov.Records) != len(covExpectedConstants) {
		t.Fatalf("records len: got %d, want %d", len(cov.Records), len(covExpectedConstants))
	}
	seenValues := map[uint16]string{}
	seenSection := map[string]string{}
	seenUUID := map[string]string{}
	seenLink := map[string]string{}
	seenSummary := map[string]string{}
	constTemplate := "已注册 parser %s(%s)（wmf.go:%d），但字段/语义与后端能力仅部分覆盖；差异见 gaps。"
	eofBasis := "常量已声明；parseRecords (wmf.go:2461) 以 record.RecordFunction == META_EOF 直接 break，未注册 parser；未校验 RecordSize==3 与尾随字节。"
	setrelabsBasis := "规范 2.3.5.21 META_SETRELABS Record 摘要：The META_SETRELABS Record is reserved and not supported.；源码声明常量但未注册 parser，记录流走通用跳过路径；仍需按 P1 安全边界解析并测试。"
	genericBasis := "常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。"
	eofNote := "parseRecords 内 `record.RecordFunction == META_EOF` 特判 break"
	setrelabsIgnore := "MS-WMF 2.3.5.21 META_SETRELABS Record: The META_SETRELABS Record is reserved and not supported."

	parserByName := map[string]covParserEntry{}
	for _, p := range covExpectedParsers {
		parserByName[p.name] = p
	}
	parentNames := map[string]covBitmapParentExpect{}
	for _, p := range covExpectedBitmapParents {
		parentNames[p.name] = p
	}

	registeredCount, parseFileCount, parseFuncCount, parseLineCount := 0, 0, 0, 0
	statusCounts := map[string]int{}
	backendPairs := map[string]int{}
	regularPrefix, parentPrefix := 0, 0
	for i := range cov.Records {
		r := &cov.Records[i]
		exp := covExpectedConstants[i]
		if r.Name != exp.name || int(r.Value) != exp.value || r.ConstLine != exp.line {
			t.Errorf("record[%d]: got (%s, 0x%04X, %d), want (%s, 0x%04X, %d)", i, r.Name, r.Value, r.ConstLine, exp.name, exp.value, exp.line)
		}
		if want := fmt.Sprintf("0x%04X", r.Value); r.Hex != want {
			t.Errorf("%s: hex got %s, want %s", r.Name, r.Hex, want)
		}
		if !covHexRe.MatchString(r.Hex) {
			t.Errorf("%s: hex %q does not match pattern", r.Name, r.Hex)
		}
		if prev, dup := seenValues[r.Value]; dup {
			t.Errorf("duplicate record value 0x%04X: %s and %s", r.Value, prev, r.Name)
		}
		seenValues[r.Value] = r.Name

		if r.SpecVersion != "18.0" {
			t.Errorf("%s: specVersion got %q, want 18.0", r.Name, r.SpecVersion)
		}
		if !covRecordSecRe.MatchString(r.Section) {
			t.Errorf("%s: section %q invalid", r.Name, r.Section)
		}
		if !covUUIDRe.MatchString(r.UUID) {
			t.Errorf("%s: uuid %q invalid", r.Name, r.UUID)
		}
		if want := covLinkFor(t, cov.Spec.LinkTemplate, r.UUID); r.Link != want {
			t.Errorf("%s: link got %s, want %s", r.Name, r.Link, want)
		}
		if !covDateRe.MatchString(r.PageUpdatedAt) {
			t.Errorf("%s: pageUpdatedAt %q invalid", r.Name, r.PageUpdatedAt)
		}
		if prev, dup := seenSection[r.Section]; dup {
			t.Errorf("duplicate section %s: %s and %s", r.Section, prev, r.Name)
		}
		seenSection[r.Section] = r.Name
		if prev, dup := seenUUID[r.UUID]; dup {
			t.Errorf("duplicate uuid %s: %s and %s", r.UUID, prev, r.Name)
		}
		seenUUID[r.UUID] = r.Name
		if prev, dup := seenLink[r.Link]; dup {
			t.Errorf("duplicate link %s: %s and %s", r.Link, prev, r.Name)
		}
		seenLink[r.Link] = r.Name
		if prev, dup := seenSummary[r.Summary]; dup {
			t.Errorf("duplicate summary: %s and %s", prev, r.Name)
		}
		seenSummary[r.Summary] = r.Name
		if strings.TrimSpace(r.Summary) == "" {
			t.Errorf("%s: empty summary", r.Name)
		}

		if !containsString(cov.Spec.StatusTerms, r.Status) {
			t.Errorf("%s: unknown status %q", r.Name, r.Status)
		}
		if !containsString(cov.Spec.BackendTerms, r.Backend.Raster) {
			t.Errorf("%s: unknown raster backend %q", r.Name, r.Backend.Raster)
		}
		if !containsString(cov.Spec.BackendTerms, r.Backend.SVG) {
			t.Errorf("%s: unknown svg backend %q", r.Name, r.Backend.SVG)
		}
		statusCounts[r.Status]++
		backendPairs[r.Backend.Raster+"/"+r.Backend.SVG]++

		switch {
		case r.Name == "META_EOF":
			if r.Status != "部分实现" {
				t.Errorf("%s: status got %q, want 部分实现", r.Name, r.Status)
			}
			if r.StatusBasis != eofBasis {
				t.Errorf("%s: statusBasis mismatch\n got: %s\nwant: %s", r.Name, r.StatusBasis, eofBasis)
			}
			if r.ParserRegistered {
				t.Errorf("%s: parserRegistered should be false", r.Name)
			}
			if r.RegisterLine != nil || r.Analysis != nil || r.ParseFunc != nil {
				t.Errorf("%s: register/analysis/parseFunc should be nil", r.Name)
			}
			if r.ParseNote == nil || *r.ParseNote != eofNote {
				t.Errorf("%s: parseNote got %v, want %q", r.Name, r.ParseNote, eofNote)
			}
			if r.ParseFile == nil || *r.ParseFile != "wmf.go" || r.ParseLine == nil || *r.ParseLine != 2461 {
				t.Errorf("%s: parseFile/parseLine got %v/%v, want wmf.go/2461", r.Name, covDerefStr(r.ParseFile), covDerefInt(r.ParseLine))
			}
			if r.IgnoreBasis != nil || r.Note != nil {
				t.Errorf("%s: ignoreBasis/note should be nil", r.Name)
			}
		case r.Name == "META_SETRELABS":
			if r.Status != "规范允许忽略" {
				t.Errorf("%s: status got %q, want 规范允许忽略", r.Name, r.Status)
			}
			if r.StatusBasis != setrelabsBasis {
				t.Errorf("%s: statusBasis mismatch\n got: %s\nwant: %s", r.Name, r.StatusBasis, setrelabsBasis)
			}
			if r.ParserRegistered {
				t.Errorf("%s: parserRegistered should be false", r.Name)
			}
			if r.IgnoreBasis == nil || *r.IgnoreBasis != setrelabsIgnore {
				t.Errorf("%s: ignoreBasis got %v, want %q", r.Name, r.IgnoreBasis, setrelabsIgnore)
			}
			if r.ParseNote != nil || r.Note != nil || r.RegisterLine != nil || r.Analysis != nil || r.ParseFunc != nil || r.ParseFile != nil || r.ParseLine != nil {
				t.Errorf("%s: parse*/note fields should be nil", r.Name)
			}
			if r.Backend.Raster != "忽略" || r.Backend.SVG != "忽略" {
				t.Errorf("%s: backend got %+v, want 忽略/忽略", r.Name, r.Backend)
			}
			if len(r.Gaps) != 2 || r.Gaps[0] != "规范允许忽略（2.3.5.21 摘要）；常量未注册 parser，跳过路径缺少安全边界解析与独立测试（P1/P7）" || r.Gaps[1] != "无直接或样本测试证据" {
				t.Errorf("%s: gaps got %v", r.Name, r.Gaps)
			}
		case r.ParserRegistered:
			if r.Status != "部分实现" {
				t.Errorf("%s: status got %q, want 部分实现", r.Name, r.Status)
			}
			wantBasis := fmt.Sprintf(constTemplate, covDerefStr(r.ParseFunc), covDerefStr(r.ParseFile), covDerefInt(r.RegisterLine))
			if r.StatusBasis != wantBasis {
				t.Errorf("%s: statusBasis mismatch\n got: %s\nwant: %s", r.Name, r.StatusBasis, wantBasis)
			}
			if r.ParseNote != nil || r.IgnoreBasis != nil || r.Note != nil {
				t.Errorf("%s: parseNote/ignoreBasis/note should be nil", r.Name)
			}
			if r.RegisterLine == nil || r.ParseFunc == nil || r.ParseFile == nil || r.ParseLine == nil || r.Analysis == nil {
				t.Errorf("%s: registered record missing parse metadata", r.Name)
			}
			entry, ok := parserByName[r.Name]
			if !ok {
				t.Errorf("%s: registered record missing from expected parsers", r.Name)
				break
			}
			if covDerefInt(r.RegisterLine) != entry.registerLine || covDerefStr(r.ParseFunc) != entry.parseFunc || covDerefStr(r.ParseFile) != entry.parseFile || covDerefInt(r.ParseLine) != entry.parseLine {
				t.Errorf("%s: parser metadata got (%d,%s,%s,%d), want (%d,%s,%s,%d)", r.Name,
					covDerefInt(r.RegisterLine), covDerefStr(r.ParseFunc), covDerefStr(r.ParseFile), covDerefInt(r.ParseLine),
					entry.registerLine, entry.parseFunc, entry.parseFile, entry.parseLine)
			}
			if !strings.HasPrefix(covDerefStr(r.ParseFunc), "parseMETA_"+strings.TrimPrefix(r.Name, "META_")+"_Record") {
				t.Errorf("%s: unexpected parseFunc %q", r.Name, covDerefStr(r.ParseFunc))
			}
			registeredCount++
		default:
			if r.Status != "未实现" {
				t.Errorf("%s: status got %q, want 未实现", r.Name, r.Status)
			}
			if r.StatusBasis != genericBasis {
				t.Errorf("%s: statusBasis mismatch\n got: %s\nwant: %s", r.Name, r.StatusBasis, genericBasis)
			}
			if r.ParseNote != nil || r.IgnoreBasis != nil || r.Note != nil || r.RegisterLine != nil || r.Analysis != nil || r.ParseFunc != nil || r.ParseFile != nil || r.ParseLine != nil {
				t.Errorf("%s: unregistered record parse*/analysis should be nil", r.Name)
			}
			if r.Backend.Raster != "不适用" || r.Backend.SVG != "不适用" {
				t.Errorf("%s: backend got %+v, want 不适用/不适用", r.Name, r.Backend)
			}
			if len(r.Gaps) == 0 || !strings.HasPrefix(r.Gaps[0], "未实现：") {
				t.Errorf("%s: first gap should start with 未实现：, got %v", r.Name, r.Gaps)
			}
		}
		if r.ParseFile != nil {
			parseFileCount++
		}
		if r.ParseLine != nil {
			parseLineCount++
		}
		if r.ParseFunc != nil {
			parseFuncCount++
		}

		if len(r.Gaps) == 0 {
			t.Errorf("%s: empty gaps", r.Name)
		} else {
			wantLast := "无直接或样本测试证据"
			if len(r.TestRefs) == 0 {
				if r.Gaps[len(r.Gaps)-1] != wantLast {
					t.Errorf("%s: no test refs but last gap %q", r.Name, r.Gaps[len(r.Gaps)-1])
				}
			} else if r.Gaps[len(r.Gaps)-1] == wantLast {
				t.Errorf("%s: has test refs but last gap is 无直接或样本测试证据", r.Name)
			}
		}

		first := r.Fields[0]
		second := r.Fields[1]
		if _, isParent := parentNames[r.Name]; isParent {
			if first.Type != "uint32" || second.Type != "uint16" {
				t.Errorf("%s: parent field types got (%s,%s), want (uint32,uint16)", r.Name, first.Type, second.Type)
			}
			parentPrefix++
		} else {
			if first.Type != "32-bit unsigned integer" || second.Type != "16-bit unsigned integer" {
				t.Errorf("%s: field types got (%s,%s), want standard prefix types", r.Name, first.Type, second.Type)
			}
			regularPrefix++
		}
		if first.Name != "RecordSize" || second.Name != "RecordFunction" {
			t.Errorf("%s: first fields got (%s,%s), want RecordSize/RecordFunction", r.Name, first.Name, second.Name)
		}
		if first.Bytes.Var != "" || first.Bytes.N != 4 || second.Bytes.Var != "" || second.Bytes.N != 2 {
			t.Errorf("%s: first field sizes got (%s,%s), want 4/2", r.Name, first.Bytes.String(), second.Bytes.String())
		}

		if len(r.Variants) > 0 {
			if _, isParent := parentNames[r.Name]; !isParent {
				t.Errorf("%s: unexpected variants", r.Name)
			} else if len(r.Variants) != 2 {
				t.Errorf("%s: variants len got %d, want 2", r.Name, len(r.Variants))
			}
		} else if r.Variants == nil {
			t.Errorf("%s: variants should be non-nil empty slice", r.Name)
		}
	}

	if registeredCount != 57 || len(covExpectedParsers) != 57 {
		t.Errorf("registered count got %d (expected table %d), want 57", registeredCount, len(covExpectedParsers))
	}
	if parseFuncCount != 57 {
		t.Errorf("parseFunc non-nil count got %d, want 57", parseFuncCount)
	}
	if parseFileCount != 58 || parseLineCount != 58 {
		t.Errorf("parseFile/parseLine non-nil got %d/%d, want 58/58", parseFileCount, parseLineCount)
	}
	// each expected parser must map to a registered record
	recByName := covRecordMap(cov.Records)
	for _, p := range covExpectedParsers {
		r, ok := recByName[p.name]
		if !ok {
			t.Errorf("expected parser %s has no record", p.name)
			continue
		}
		if !r.ParserRegistered {
			t.Errorf("expected parser %s record is not registered", p.name)
		}
	}

	wantRecordStatus := map[string]int{"未实现": 11, "规范允许忽略": 1, "部分实现": 58}
	covCompareCounts(t, "records status", statusCounts, wantRecordStatus)
	wantPairsRecordsOnly := map[string]int{"不适用/不适用": 12, "忽略/忽略": 10, "支持/支持": 26, "降级/降级": 13, "降级/支持": 6, "支持/未接入": 3}
	covCompareCounts(t, "records backend pairs", backendPairs, wantPairsRecordsOnly)

	if regularPrefix != 66 || parentPrefix != 4 {
		t.Errorf("prefix type split got regular=%d parent=%d, want 66/4", regularPrefix, parentPrefix)
	}

	for _, p := range covExpectedBitmapParents {
		r, ok := recByName[p.name]
		if !ok {
			t.Fatalf("bitmap parent %s missing from records", p.name)
		}
		if r.Section != p.section {
			t.Errorf("%s: section got %s, want %s", p.name, r.Section, p.section)
		}
		if r.Summary != p.summary {
			t.Errorf("%s: summary mismatch", p.name)
		}
		if !reflect.DeepEqual(covFieldMetas(r.Fields), p.fieldMetas) {
			t.Errorf("%s: field metas mismatch\n got: %#v\nwant: %#v", p.name, covFieldMetas(r.Fields), p.fieldMetas)
		}
		if !reflect.DeepEqual(r.Rules, p.rules) {
			t.Errorf("%s: rules mismatch", p.name)
		}
		foundXDest := false
		for _, f := range r.Fields {
			if f.Name == "XDest" {
				foundXDest = true
				if !strings.Contains(f.Description, p.xDestDesc) {
					t.Errorf("%s: XDest description does not contain expected suffix", p.name)
				}
				if len(f.Description) < len(p.xDestDesc) {
					t.Errorf("%s: XDest description too short", p.name)
				}
			}
		}
		if !foundXDest {
			t.Errorf("%s: XDest field missing", p.name)
		}
	}

	unregistered := make([]string, 0)
	for _, r := range cov.Records {
		if !r.ParserRegistered {
			unregistered = append(unregistered, r.Name)
		}
	}
	if !reflect.DeepEqual(cov.Summaries.UnregisteredConstants, unregistered) {
		t.Errorf("unregisteredConstants mismatch\n got: %v\nwant: %v", cov.Summaries.UnregisteredConstants, unregistered)
	}
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func TestCoverageSpecOnly(t *testing.T) {
	cov, _ := covLoadCoverage(t)
	if len(cov.SpecOnlyRecords) != 3 {
		t.Fatalf("specOnlyRecords len: got %d, want 3", len(cov.SpecOnlyRecords))
	}
	names := make([]string, 0, len(cov.SpecOnlyRecords))
	for i := range cov.SpecOnlyRecords {
		r := &cov.SpecOnlyRecords[i]
		names = append(names, r.Name)
		if i >= len(covExpectedSpecOnlyRecords) {
			t.Fatalf("unexpected extra spec-only record %s", r.Name)
		}
		exp := covExpectedSpecOnlyRecords[i]
		if !reflect.DeepEqual(*r, exp) {
			t.Errorf("%s: spec-only record mismatch\n got: %#v\nwant: %#v", r.Name, *r, exp)
		}
		if r.ConstDeclared {
			t.Errorf("%s: constDeclared should be false", r.Name)
		}
		if r.ParserRegistered {
			t.Errorf("%s: parserRegistered should be false", r.Name)
		}
		if r.RegisterLine != nil || r.Analysis != nil {
			t.Errorf("%s: registerLine/analysis should be nil", r.Name)
		}
		if r.Variants != nil {
			t.Errorf("%s: variants should be nil", r.Name)
		}
		if r.LowercaseModal == nil || len(r.LowercaseModal) != 0 {
			t.Errorf("%s: lowercaseModal should be non-nil empty", r.Name)
		}
		if len(r.Gaps) != 2 {
			t.Errorf("%s: gaps len got %d, want 2", r.Name, len(r.Gaps))
		}
		if r.TestRefs == nil {
			t.Errorf("%s: testRefs should be non-nil", r.Name)
		}
		if len(r.Fields) < 6 {
			t.Errorf("%s: fields len got %d, want >= 6", r.Name, len(r.Fields))
		}
		if !covRecordSecRe.MatchString(r.Section) || !covUUIDRe.MatchString(r.UUID) || !covDateRe.MatchString(r.PageUpdatedAt) {
			t.Errorf("%s: section/uuid/date invalid: %q %q %q", r.Name, r.Section, r.UUID, r.PageUpdatedAt)
		}
		if r.Link != covLinkFor(t, cov.Spec.LinkTemplate, r.UUID) {
			t.Errorf("%s: link mismatch", r.Name)
		}
		lastGap := r.Gaps[len(r.Gaps)-1]
		if r.Status == "未实现" {
			if !strings.HasPrefix(r.Gaps[0], "未实现：") {
				t.Errorf("%s: first gap should start with 未实现：", r.Name)
			}
			if lastGap != "无直接或样本测试证据" {
				t.Errorf("%s: last gap got %q", r.Name, lastGap)
			}
			if len(r.TestRefs) != 0 {
				t.Errorf("%s: unimplemented spec-only should have no test refs", r.Name)
			}
			if r.Backend.Raster != "忽略" || r.Backend.SVG != "忽略" {
				t.Errorf("%s: backend got %+v", r.Name, r.Backend)
			}
		} else {
			if lastGap == "无直接或样本测试证据" {
				t.Errorf("%s: implemented spec-only should not have 无直接或样本测试证据 gap", r.Name)
			}
			if len(r.TestRefs) == 0 {
				t.Errorf("%s: expected sample test refs", r.Name)
			}
			if r.Backend.Raster != "支持" || r.Backend.SVG != "支持" {
				t.Errorf("%s: backend got %+v", r.Name, r.Backend)
			}
			if r.Note != nil {
				t.Errorf("%s: note should be nil", r.Name)
			}
			if r.ParseFunc == nil || *r.ParseFunc != "parseHeader" || r.ParseFile == nil || *r.ParseFile != "wmf.go" || r.ParseLine == nil || *r.ParseLine != 548 {
				t.Errorf("%s: parse metadata got (%v,%v,%v)", r.Name, covDerefStr(r.ParseFunc), covDerefStr(r.ParseFile), covDerefInt(r.ParseLine))
			}
		}
	}
	if !reflect.DeepEqual(names, covExpectedSpecOnlyNames) {
		t.Errorf("spec-only order: got %v, want %v", names, covExpectedSpecOnlyNames)
	}
	byName := map[string]*covRecord{}
	for i := range cov.SpecOnlyRecords {
		byName[cov.SpecOnlyRecords[i].Name] = &cov.SpecOnlyRecords[i]
	}
	enh := byName["META_ESCAPE_ENHANCED_METAFILE"]
	if enh == nil {
		t.Fatalf("missing enhanced metafile spec-only record")
	}
	wantNote := "作为 META_ESCAPE (0x0626) 的 EscapeFunction 0x000F 载体；源码未声明该常量与 parser。"
	if enh.Note == nil || *enh.Note != wantNote {
		t.Errorf("enhanced note got %v, want %q", enh.Note, wantNote)
	}
	if enh.ParseFunc != nil || enh.ParseFile != nil || enh.ParseLine != nil {
		t.Errorf("enhanced parse metadata should be nil")
	}
	if enh.Status != "未实现" || enh.Category != "escape" || enh.Section != "2.3.6.25" {
		t.Errorf("enhanced status/category/section got %s/%s/%s", enh.Status, enh.Category, enh.Section)
	}
	hdr := byName["META_HEADER"]
	if hdr == nil || hdr.Status != "部分实现" || hdr.Category != "file-structure" || hdr.Section != "2.3.2.2" {
		t.Errorf("header spec-only record unexpected")
	}
	plac := byName["META_PLACEABLE"]
	if plac == nil || plac.Status != "部分实现" || plac.Category != "file-structure" || plac.Section != "2.3.2.3" {
		t.Errorf("placeable spec-only record unexpected")
	}
}

func TestCoverageVariants(t *testing.T) {
	cov, _ := covLoadCoverage(t)
	parentOrder := make([]string, 0, len(covExpectedBitmapParents))
	parentSet := map[string]bool{}
	for _, p := range covExpectedBitmapParents {
		parentOrder = append(parentOrder, p.name)
		parentSet[p.name] = true
	}

	collected := make([]covVariant, 0, len(covExpectedVariants))
	nonParentEmpty := 0
	recByName := covRecordMap(cov.Records)
	for i := range cov.Records {
		r := &cov.Records[i]
		if parentSet[r.Name] {
			if len(r.Variants) != 2 {
				t.Errorf("%s: variants len got %d, want 2", r.Name, len(r.Variants))
			} else if r.Variants[0].Section >= r.Variants[1].Section {
				t.Errorf("%s: variants not ordered by section: %s, %s", r.Name, r.Variants[0].Section, r.Variants[1].Section)
			}
		} else {
			if r.Variants == nil || len(r.Variants) != 0 {
				t.Errorf("%s: non-parent variants should be non-nil empty", r.Name)
			}
			nonParentEmpty++
		}
		collected = append(collected, r.Variants...)
	}
	if nonParentEmpty != 66 {
		t.Errorf("non-parent records: got %d, want 66", nonParentEmpty)
	}
	if len(collected) != 8 {
		t.Fatalf("collected variants: got %d, want 8", len(collected))
	}
	if !reflect.DeepEqual(collected, covExpectedVariants) {
		t.Errorf("variants mismatch\n got: %#v\nwant: %#v", collected, covExpectedVariants)
	}
	for i := range collected {
		v := &collected[i]
		if !covUUIDRe.MatchString(v.UUID) {
			t.Errorf("variant %s: invalid uuid %q", v.Section, v.UUID)
		}
		if want := covLinkFor(t, cov.Spec.LinkTemplate, v.UUID); v.Link != want {
			t.Errorf("variant %s: link got %s, want %s", v.Section, v.Link, want)
		}
		if v.PageUpdatedAt != "2024-04-23" || !covDateRe.MatchString(v.PageUpdatedAt) {
			t.Errorf("variant %s: pageUpdatedAt got %q", v.Section, v.PageUpdatedAt)
		}
		if strings.TrimSpace(v.Lead) == "" {
			t.Errorf("variant %s: empty lead", v.Section)
		}
		if len(v.Fields) != 2 {
			t.Errorf("variant %s: fields len got %d, want 2", v.Section, len(v.Fields))
		}
		if len(v.Rules) != 2 {
			t.Errorf("variant %s: rules len got %d, want 2", v.Section, len(v.Rules))
		}
	}

	orderIdx := map[string]int{}
	for i := range cov.Records {
		orderIdx[cov.Records[i].Name] = i
	}
	for i := 1; i < len(parentOrder); i++ {
		if orderIdx[parentOrder[i-1]] >= orderIdx[parentOrder[i]] {
			t.Errorf("parents not in constLine order: %s before %s", parentOrder[i-1], parentOrder[i])
		}
	}

	wantBitmapVariants := make([]covTocNode, 0, len(covExpectedBitmapVariants))
	for _, e := range covExpectedBitmapVariants {
		if e.UUID == nil {
			t.Fatalf("expected bitmap variant %d missing uuid", e.Index)
		}
		cp := e
		cp.Link = covStrPtr(covLinkFor(t, cov.Spec.LinkTemplate, *e.UUID))
		wantBitmapVariants = append(wantBitmapVariants, cp)
	}
	wantIdx := map[int]covTocNode{}
	for _, e := range wantBitmapVariants {
		wantIdx[e.Index] = e
	}
	gotBitmapVariants := make([]covTocNode, 0, 8)
	for _, n := range cov.SpecToc {
		if n.Kind == "bitmap-variant" {
			gotBitmapVariants = append(gotBitmapVariants, n)
		}
	}
	if len(gotBitmapVariants) != 8 {
		t.Fatalf("toc bitmap-variant nodes: got %d, want 8", len(gotBitmapVariants))
	}
	gotIdx := map[int]covTocNode{}
	for _, n := range gotBitmapVariants {
		gotIdx[n.Index] = n
	}
	if !reflect.DeepEqual(gotIdx, wantIdx) {
		t.Errorf("bitmap variant toc nodes mismatch")
	}
	tocPerParent := map[string]int{}
	for _, n := range gotBitmapVariants {
		if n.Depth != 9 {
			t.Errorf("toc[%d]: depth got %d, want 9", n.Index, n.Depth)
		}
		if n.UUID == nil || n.Section == nil || n.CoveredBy == nil || n.Link == nil {
			t.Errorf("toc[%d]: missing uuid/section/coveredBy/link", n.Index)
			continue
		}
		if n.Href != *n.UUID {
			t.Errorf("toc[%d]: href %s != uuid %s", n.Index, n.Href, *n.UUID)
		}
		if !covUUIDRe.MatchString(*n.UUID) {
			t.Errorf("toc[%d]: invalid uuid %q", n.Index, *n.UUID)
		}
		if *n.Link != covLinkFor(t, cov.Spec.LinkTemplate, *n.UUID) {
			t.Errorf("toc[%d]: link mismatch", n.Index)
		}
		parent, ok := recByName[*n.CoveredBy]
		if !ok {
			t.Errorf("toc[%d]: coveredBy %s not a record", n.Index, *n.CoveredBy)
			continue
		}
		tocPerParent[*n.CoveredBy]++
		matched := false
		for _, v := range parent.Variants {
			if v.Section == *n.Section {
				matched = true
				if n.Title != v.Section+" "+v.Title {
					t.Errorf("toc[%d]: title got %q, want %q", n.Index, n.Title, v.Section+" "+v.Title)
				}
				if v.UUID != *n.UUID || v.Link != *n.Link {
					t.Errorf("toc[%d]: variant uuid/link mismatch with record", n.Index)
				}
			}
		}
		if !matched {
			t.Errorf("toc[%d]: no matching variant for %s in %s", n.Index, *n.Section, *n.CoveredBy)
		}
	}
	for _, name := range parentOrder {
		if tocPerParent[name] != 2 {
			t.Errorf("%s: toc bitmap variants got %d, want 2", name, tocPerParent[name])
		}
	}
}

func TestCoverageRules(t *testing.T) {
	cov, _ := covLoadCoverage(t)
	ruleKey := func(r covRule) string {
		v := ""
		if r.Variant != nil {
			v = *r.Variant
		}
		return r.Record + "\x00" + r.Section + "\x00" + v + "\x00" + r.Field + "\x00" + r.Text
	}

	wantCounts := map[string]int{}
	for _, e := range covExpectedRecordRuleCounts {
		if _, dup := wantCounts[e.name]; dup {
			t.Fatalf("duplicate expected rule count for %s", e.name)
		}
		wantCounts[e.name] = e.count
	}
	parentSet := map[string]bool{}
	for _, p := range covExpectedBitmapParents {
		parentSet[p.name] = true
	}

	seenRuleKeys := map[string]bool{}
	ruleTexts := map[string]bool{}
	recordRuleTotal := 0
	nonEmptyRecords := 0
	nonVariantRuleCount, variantRuleCount := 0, 0
	definedCounts := map[string]int{}
	for i := range cov.Records {
		r := &cov.Records[i]
		n := len(r.Rules)
		recordRuleTotal += n
		if want, ok := wantCounts[r.Name]; ok {
			if n != want {
				t.Errorf("%s: rules len got %d, want %d", r.Name, n, want)
			}
			definedCounts[r.Name]++
		} else if n != 0 || r.Rules == nil {
			t.Errorf("%s: unlisted record should have non-nil empty rules, got len %d nil=%v", r.Name, n, r.Rules == nil)
		}
		if n > 0 {
			nonEmptyRecords++
		}
		fieldNames := map[string]bool{"record": true}
		for _, f := range r.Fields {
			fieldNames[f.Name] = true
		}
		for _, rule := range r.Rules {
			key := ruleKey(rule)
			if seenRuleKeys[key] {
				t.Errorf("%s: duplicate rule key", r.Name)
			}
			seenRuleKeys[key] = true
			ruleTexts[rule.Text] = true
			if rule.Record != r.Name {
				t.Errorf("%s: rule record got %s", r.Name, rule.Record)
			}
			if !covUpperModalRe.MatchString(rule.Text) {
				t.Errorf("%s: rule text lacks modal keyword: %q", r.Name, rule.Text)
			}
			if !fieldNames[rule.Field] {
				t.Errorf("%s: rule field %q not in record fields", r.Name, rule.Field)
			}
			if rule.Variant == nil {
				nonVariantRuleCount++
				if rule.Section != r.Section {
					t.Errorf("%s: rule section got %s, want %s", r.Name, rule.Section, r.Section)
				}
				continue
			}
			variantRuleCount++
			if !parentSet[r.Name] {
				t.Errorf("%s: variant rule on non-parent record", r.Name)
			}
			if rule.Field != "record" {
				t.Errorf("%s: variant rule field got %q, want record", r.Name, rule.Field)
			}
			matched := ""
			for _, v := range r.Variants {
				if v.Section == rule.Section {
					matched = v.Title
				}
			}
			if matched == "" {
				t.Errorf("%s: variant rule section %s not among variants", r.Name, rule.Section)
			} else if *rule.Variant != matched {
				t.Errorf("%s: variant rule variant got %q, want %q", r.Name, *rule.Variant, matched)
			}
		}
		expectedLower := map[string]bool{}
		for _, e := range covExpectedLowercaseModal {
			expectedLower[e.Record] = true
		}
		if expectedLower[r.Name] {
			if len(r.LowercaseModal) == 0 || r.LowercaseModal == nil {
				t.Errorf("%s: expected lowercaseModal entries", r.Name)
			}
		} else if len(r.LowercaseModal) > 0 {
			t.Errorf("%s: unexpected lowercaseModal entries", r.Name)
		} else if r.LowercaseModal == nil {
			t.Errorf("%s: lowercaseModal should be non-nil empty", r.Name)
		}
	}
	if len(definedCounts) != len(covExpectedRecordRuleCounts) {
		t.Errorf("expected rule count table entries: got %d, want %d", len(definedCounts), len(covExpectedRecordRuleCounts))
	}
	for name := range wantCounts {
		if definedCounts[name] != 1 {
			t.Errorf("expected rule count %s not matched to exactly one record", name)
		}
	}
	if nonEmptyRecords != 26 {
		t.Errorf("records with rules: got %d, want 26", nonEmptyRecords)
	}
	if recordRuleTotal != 69 {
		t.Errorf("records rule total: got %d, want 69", recordRuleTotal)
	}

	wantLayouts := map[string][3]int{
		"META_STRETCHBLT":    {3, 2, 2},
		"META_BITBLT":        {2, 2, 2},
		"META_DIBBITBLT":     {2, 2, 2},
		"META_DIBSTRETCHBLT": {3, 2, 2},
	}
	recByName := covRecordMap(cov.Records)
	variantRuleTotal := 0
	for _, parent := range covExpectedBitmapParents {
		r, ok := recByName[parent.name]
		if !ok {
			t.Fatalf("missing parent record %s", parent.name)
		}
		if !reflect.DeepEqual(r.Rules, parent.rules) {
			t.Errorf("%s: rules differ from expected parent rules", parent.name)
		}
		counts := [3]int{}
		seenWith, seenWithout := false, false
		for _, rule := range r.Rules {
			switch {
			case rule.Variant == nil:
				if seenWith || seenWithout {
					t.Errorf("%s: nil-variant rule must precede variant rules", parent.name)
				}
				counts[0]++
			case *rule.Variant == "With Bitmap":
				if seenWithout {
					t.Errorf("%s: With Bitmap rule after Without Bitmap", parent.name)
				}
				seenWith = true
				counts[1]++
			case *rule.Variant == "Without Bitmap":
				seenWithout = true
				counts[2]++
			default:
				t.Errorf("%s: unexpected rule variant %q", parent.name, *rule.Variant)
			}
		}
		if counts != wantLayouts[parent.name] {
			t.Errorf("%s: rule layout got %v, want %v", parent.name, counts, wantLayouts[parent.name])
		}
		for _, v := range r.Variants {
			variantRuleTotal += len(v.Rules)
			title := v.Title
			filtered := make([]covRule, 0, len(v.Rules))
			for _, rule := range r.Rules {
				if rule.Variant != nil && *rule.Variant == title {
					filtered = append(filtered, rule)
				}
			}
			if !reflect.DeepEqual(filtered, v.Rules) {
				t.Errorf("%s %s: variant rules differ from filtered parent rules\n got: %#v\nwant: %#v", parent.name, v.Section, v.Rules, filtered)
			}
			for _, rule := range v.Rules {
				if !covUpperModalRe.MatchString(rule.Text) {
					t.Errorf("%s %s: variant rule text lacks modal keyword: %q", parent.name, v.Section, rule.Text)
				}
				key := ruleKey(rule)
				if !seenRuleKeys[key] {
					t.Errorf("%s %s: variant rule key not present in parent rules", parent.name, v.Section)
				}
				if rule.Record != parent.name || rule.Section != v.Section || rule.Variant == nil || *rule.Variant != v.Title || rule.Field != "record" {
					t.Errorf("%s %s: variant rule metadata mismatch: %+v", parent.name, v.Section, rule)
				}
			}
		}
	}
	if variantRuleTotal != 16 {
		t.Errorf("variant rules total: got %d, want 16", variantRuleTotal)
	}
	if variantRuleCount != 16 {
		t.Errorf("variant rules inside parent records: got %d, want 16", variantRuleCount)
	}
	if nonVariantRuleCount+16 != 69 {
		t.Errorf("non-variant rule count got %d, want 53 (69-16)", nonVariantRuleCount)
	}

	specOnlyWantRules := map[string]int{"META_HEADER": 3, "META_PLACEABLE": 5, "META_ESCAPE_ENHANCED_METAFILE": 10}
	specOnlyRuleTotal := 0
	for i := range cov.SpecOnlyRecords {
		r := &cov.SpecOnlyRecords[i]
		want, ok := specOnlyWantRules[r.Name]
		if !ok {
			t.Errorf("unexpected spec-only record %s", r.Name)
			continue
		}
		if len(r.Rules) != want {
			t.Errorf("%s: rules len got %d, want %d", r.Name, len(r.Rules), want)
		}
		specOnlyRuleTotal += len(r.Rules)
		fieldNames := map[string]bool{"record": true}
		for _, f := range r.Fields {
			fieldNames[f.Name] = true
		}
		for _, rule := range r.Rules {
			key := ruleKey(rule)
			if seenRuleKeys[key] {
				t.Errorf("%s: duplicate spec-only rule key", r.Name)
			}
			seenRuleKeys[key] = true
			ruleTexts[rule.Text] = true
			if rule.Record != r.Name || rule.Section != r.Section || rule.Variant != nil {
				t.Errorf("%s: spec-only rule metadata mismatch: %+v", r.Name, rule)
			}
			if !fieldNames[rule.Field] {
				t.Errorf("%s: spec-only rule field %q not in fields", r.Name, rule.Field)
			}
			if !covUpperModalRe.MatchString(rule.Text) {
				t.Errorf("%s: spec-only rule text lacks modal keyword: %q", r.Name, rule.Text)
			}
		}
		if r.LowercaseModal == nil || len(r.LowercaseModal) != 0 {
			t.Errorf("%s: spec-only lowercaseModal should be non-nil empty", r.Name)
		}
	}
	if specOnlyRuleTotal != 18 {
		t.Errorf("spec-only rules total: got %d, want 18", specOnlyRuleTotal)
	}
	if total := recordRuleTotal + specOnlyRuleTotal; total != 87 {
		t.Errorf("total rules: got %d, want 87", total)
	}
	if len(seenRuleKeys) != 87 {
		t.Errorf("unique rule keys: got %d, want 87", len(seenRuleKeys))
	}
	if cov.Summaries.Rules != 87 {
		t.Errorf("summaries.rules: got %d, want 87", cov.Summaries.Rules)
	}

	lowerCollected := make([]covRule, 0, 2)
	for i := range cov.Records {
		r := &cov.Records[i]
		for _, rule := range r.LowercaseModal {
			lowerCollected = append(lowerCollected, rule)
			if rule.Record != r.Name || rule.Section != r.Section || rule.Variant != nil {
				t.Errorf("%s: lowercase rule metadata mismatch: %+v", r.Name, rule)
			}
			if !covLowerModalRe.MatchString(rule.Text) {
				t.Errorf("%s: lowercase rule text does not match lowercase modal pattern: %q", r.Name, rule.Text)
			}
			if covUpperModalRe.MatchString(rule.Text) {
				t.Errorf("%s: lowercase rule text should not match uppercase modal pattern: %q", r.Name, rule.Text)
			}
			if ruleTexts[rule.Text] {
				t.Errorf("%s: lowercase text duplicated in rules: %q", r.Name, rule.Text)
			}
			validField := rule.Field == "record"
			for _, f := range r.Fields {
				if f.Name == rule.Field {
					validField = true
				}
			}
			if !validField {
				t.Errorf("%s: lowercase rule field %q not in fields", r.Name, rule.Field)
			}
		}
	}
	if len(lowerCollected) != 2 {
		t.Errorf("lowercaseModal total: got %d, want 2", len(lowerCollected))
	}
	if !reflect.DeepEqual(lowerCollected, covExpectedLowercaseModal) {
		t.Errorf("lowercaseModal mismatch\n got: %#v\nwant: %#v", lowerCollected, covExpectedLowercaseModal)
	}
	for _, e := range covExpectedLowercaseModal {
		rec, ok := recByName[e.Record]
		if !ok {
			t.Errorf("missing lowercase record %s", e.Record)
			continue
		}
		if rec.Section != e.Section {
			t.Errorf("%s: section got %s, want %s", e.Record, rec.Section, e.Section)
		}
	}
}

func TestCoverageSpecAndToc(t *testing.T) {
	cov, _ := covLoadCoverage(t)
	spec := cov.Spec

	if spec.Name != "MS-WMF: Windows Metafile Format" || spec.Version != "18.0" || spec.RevisionClass != "Major" || spec.RevisionDate != "2024-04-23" {
		t.Errorf("spec metadata got %q/%q/%q/%q", spec.Name, spec.Version, spec.RevisionClass, spec.RevisionDate)
	}
	const rootUUID = "4813e7fd-52d0-4f42-965f-228c8b7488d2"
	const linkTemplate = "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/{}"
	const revisionLink = "https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4813e7fd-52d0-4f42-965f-228c8b7488d2"
	if spec.RootUUID != rootUUID || spec.LinkTemplate != linkTemplate || spec.RevisionLink != revisionLink {
		t.Errorf("spec uuid/template/link got %q/%q/%q", spec.RootUUID, spec.LinkTemplate, spec.RevisionLink)
	}
	if spec.RootPageUpdatedAt != "2024-10-30" || spec.TocNodeCount != 242 {
		t.Errorf("spec rootPageUpdatedAt/tocNodeCount got %q/%d", spec.RootPageUpdatedAt, spec.TocNodeCount)
	}
	if covLinkFor(t, spec.LinkTemplate, spec.RootUUID) != spec.RevisionLink {
		t.Errorf("revisionLink does not equal template applied to rootUuid")
	}
	if len(spec.Revisions) != 58 || len(spec.PreviousRevisions) != 57 {
		t.Fatalf("revisions len got %d, previousRevisions %d", len(spec.Revisions), len(spec.PreviousRevisions))
	}
	if !reflect.DeepEqual(spec.PreviousRevisions, spec.Revisions[1:]) {
		t.Errorf("previousRevisions should equal revisions[1:]")
	}
	firstRev := covRevision{Date: "2024-04-23", Version: "18.0", Class: "Major"}
	if spec.Revisions[0] != firstRev {
		t.Errorf("revisions[0] got %+v, want %+v", spec.Revisions[0], firstRev)
	}
	lastRev := spec.Revisions[len(spec.Revisions)-1]
	if lastRev.Date != "2007-02-22" || lastRev.Version != "0.01" || lastRev.Class != "New" {
		t.Errorf("revisions[last] got %+v", lastRev)
	}
	classCounts := map[string]int{}
	classSet := map[string]bool{}
	for i, rev := range spec.Revisions {
		if !covDateRe.MatchString(rev.Date) {
			t.Errorf("revisions[%d]: invalid date %q", i, rev.Date)
		}
		if i > 0 && spec.Revisions[i-1].Date <= rev.Date {
			t.Errorf("revisions not strictly descending at %d: %s then %s", i, spec.Revisions[i-1].Date, rev.Date)
		}
		if rev.Version == "" || rev.Class == "" {
			t.Errorf("revisions[%d]: empty version/class", i)
		}
		classCounts[rev.Class]++
		classSet[rev.Class] = true
	}
	if !reflect.DeepEqual(covSortedSet(classSet), []string{"Editorial", "Major", "Minor", "New", "None"}) {
		t.Errorf("revision class set got %v", covSortedSet(classSet))
	}
	covCompareCounts(t, "revision classes", classCounts, map[string]int{"Major": 18, "None": 15, "Minor": 15, "Editorial": 9, "New": 1})

	wantStatusTerms := []string{"未审计", "未实现", "仅识别", "部分实现", "已实现待验证", "完整支持", "规范允许忽略", "扩展/厂商相关"}
	if !reflect.DeepEqual(spec.StatusTerms, wantStatusTerms) {
		t.Errorf("statusTerms got %v", spec.StatusTerms)
	}
	wantBackendTerms := []string{"支持", "降级", "忽略", "未接入", "不适用"}
	if !reflect.DeepEqual(spec.BackendTerms, wantBackendTerms) {
		t.Errorf("backendTerms got %v", spec.BackendTerms)
	}
	wantCategories := []covCategory{
		{Slug: "file-structure", Title: "文件结构"},
		{Slug: "object-management", Title: "对象管理"},
		{Slug: "dc-and-mapping", Title: "DC 与映射"},
		{Slug: "dc-stack", Title: "DC 栈"},
		{Slug: "geometry", Title: "几何"},
		{Slug: "region-clip", Title: "Region/Clip"},
		{Slug: "pen-brush", Title: "画笔/画刷"},
		{Slug: "text", Title: "文本"},
		{Slug: "palette", Title: "调色板"},
		{Slug: "bitmap-dib", Title: "位图/DIB"},
		{Slug: "raster-op", Title: "光栅运算"},
		{Slug: "escape", Title: "Escape/扩展"},
		{Slug: "metadata-reserved", Title: "元数据/保留项"},
	}
	if !reflect.DeepEqual(spec.Categories, wantCategories) {
		t.Errorf("categories mismatch\n got: %#v\nwant: %#v", spec.Categories, wantCategories)
	}
	wantConventions := covConventions{
		Language: "简体中文",
		Status:   "70 个常量记录中 57 个已注册 parser、META_EOF 由 parseRecords 特判、META_HEADER/META_PLACEABLE 由 parseHeader 解析；规范专有且未声明常量的 META_ESCAPE_ENHANCED_METAFILE 标为未实现；META_SETRELABS 按规范 2.3.5.21 标为规范允许忽略；其余未注册常量记录按未实现标注；无“完整支持”条目。",
		Fields:   "字段名/字节数/类型/描述来自 MS-WMF 2.3 页面；字节数 int 表示固定字节，\"variable\" 表示可变长；optional 依据字段描述以大小写敏感前缀 `An optional ` 判定。",
		Rules:    "规则为页面正文中含 MUST/SHOULD/MAY 的句子（去掉 RecordFunction 生成句），变体子页规则归入父记录并以 variant 标注；lowercaseModal 为小写 must/should/may 句子。",
		TestRefs: "testRefs 的 direct-identifier 来自 go/ast 扫描 *_test.go 中 Test 函数体内 META_* 标识符；sample:<file> 表示该测试的 manifest samples 与该记录在样本 recordDistribution 中同时出现（HEADER/PLACEABLE 与带 samples 的测试关联）。",
		Gaps:     "gaps 为当前代码与规范/路线图要求的已知差异；顶层 globalGaps 汇总跨记录问题，knownGaps 为记录级差距展开。",
		Backend:  "Raster/SVG 后端状态取值：支持/降级/忽略/未接入/不适用。",
	}
	if !reflect.DeepEqual(spec.Conventions, wantConventions) {
		t.Errorf("conventions mismatch\n got: %#v\nwant: %#v", spec.Conventions, wantConventions)
	}
	wantSources := covSources{
		SpecToc:    "MS-WMF 18.0 目录快照（242 节点）",
		RecordPage: "MS-WMF 2.3 记录页快照（129 页：73 记录/容器 + 8 位图变体 + 42 Escape 子记录 + 6 容器）",
		RootPage:   "MS-WMF 根页修订历史（58 行）",
		Constants:  "wmf.go 常量与 parser 注册/函数位置",
		TestRefs:   "testrefs.json（与 go/ast 扫描一致）",
		Manifest:   "testdata/manifest.json",
	}
	if !reflect.DeepEqual(spec.Sources, wantSources) {
		t.Errorf("sources mismatch\n got: %#v\nwant: %#v", spec.Sources, wantSources)
	}

	toc := cov.SpecToc
	if len(toc) != 242 {
		t.Fatalf("specToc len got %d, want 242", len(toc))
	}
	for i, n := range toc {
		if n.Index != i {
			t.Errorf("specToc[%d]: index got %d", i, n.Index)
		}
	}
	wantDepth := map[string]map[int]bool{
		"navigation":       {0: true, 1: true, 2: true, 3: true},
		"other":            {4: true},
		"section":          {5: true, 6: true, 7: true, 8: true},
		"enumeration":      {7: true, 8: true},
		"flags":            {7: true, 8: true},
		"object":           {7: true, 8: true},
		"structure":        {7: true, 8: true},
		"record":           {8: true},
		"spec-only":        {8: true},
		"bitmap-variant":   {9: true},
		"escape-subrecord": {8: true},
	}
	firstSix := []struct{ idx, depth int }{{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}}
	for _, want := range firstSix {
		if toc[want.idx].Depth != want.depth {
			t.Errorf("specToc[%d]: depth got %d, want %d", want.idx, toc[want.idx].Depth, want.depth)
		}
	}
	if toc[4].Title != "[MS-WMF]: Windows Metafile Format" || toc[4].Kind != "other" || toc[4].UUID == nil || *toc[4].UUID != rootUUID {
		t.Errorf("specToc[4] root node unexpected: %+v", toc[4])
	}

	tocKinds := map[string]int{}
	seenHref := map[string]bool{}
	seenUUID := map[string]bool{}
	seenTitle := map[string]bool{}
	seenSection := map[string]bool{}
	coveredNames := map[string]bool{}
	coveredCount := 0
	sectionRegexCount := 0
	recordSecRegexCount := 0
	for _, n := range toc {
		if allowed, ok := wantDepth[n.Kind]; !ok {
			t.Errorf("specToc[%d]: unknown kind %q", n.Index, n.Kind)
		} else if !allowed[n.Depth] {
			t.Errorf("specToc[%d]: depth %d invalid for kind %s", n.Index, n.Depth, n.Kind)
		}
		tocKinds[n.Kind]++
		if n.Href == "" || !seenHref[n.Href] {
			if seenHref[n.Href] {
				t.Errorf("specToc[%d]: duplicate href %q", n.Index, n.Href)
			}
		}
		seenHref[n.Href] = true
		if !seenTitle[n.Title] {
			seenTitle[n.Title] = true
		} else {
			t.Errorf("specToc[%d]: duplicate title %q", n.Index, n.Title)
		}
		if n.Index < 4 {
			if n.UUID != nil || n.Link != nil {
				t.Errorf("specToc[%d]: uuid/link should be nil", n.Index)
			}
		} else {
			if n.UUID == nil {
				t.Errorf("specToc[%d]: uuid should be non-nil", n.Index)
				continue
			}
			if n.Link == nil {
				t.Errorf("specToc[%d]: link should be non-nil", n.Index)
				continue
			}
			if !covUUIDRe.MatchString(*n.UUID) {
				t.Errorf("specToc[%d]: invalid uuid %q", n.Index, *n.UUID)
			}
			if n.Href != *n.UUID {
				t.Errorf("specToc[%d]: href %q != uuid %q", n.Index, n.Href, *n.UUID)
			}
			if want := covLinkFor(t, spec.LinkTemplate, *n.UUID); *n.Link != want {
				t.Errorf("specToc[%d]: link got %s, want %s", n.Index, *n.Link, want)
			}
			if seenUUID[*n.UUID] {
				t.Errorf("specToc[%d]: duplicate uuid %q", n.Index, *n.UUID)
			}
			seenUUID[*n.UUID] = true
		}
		if n.Index <= 4 {
			if n.Section != nil {
				t.Errorf("specToc[%d]: section should be nil", n.Index)
			}
			if n.CoveredBy != nil {
				t.Errorf("specToc[%d]: coveredBy should be nil", n.Index)
			}
			continue
		}
		if n.Section == nil {
			t.Errorf("specToc[%d]: section should be non-nil", n.Index)
			continue
		}
		if !covTocSecRe.MatchString(*n.Section) {
			t.Errorf("specToc[%d]: invalid section %q", n.Index, *n.Section)
		}
		sectionRegexCount++
		if covRecordSecRe.MatchString(*n.Section) {
			recordSecRegexCount++
		}
		if seenSection[*n.Section] {
			t.Errorf("specToc[%d]: duplicate section %q", n.Index, *n.Section)
		}
		seenSection[*n.Section] = true
		if !strings.HasPrefix(n.Title, *n.Section+" ") {
			t.Errorf("specToc[%d]: title %q does not start with section %q", n.Index, n.Title, *n.Section)
		}
		if n.CoveredBy != nil {
			coveredCount++
			coveredNames[*n.CoveredBy] = true
			if n.Kind != "record" && n.Kind != "spec-only" && n.Kind != "bitmap-variant" {
				t.Errorf("specToc[%d]: coveredBy on kind %s", n.Index, n.Kind)
			}
		}
	}
	if sectionRegexCount != 237 {
		t.Errorf("sections matching pattern: got %d, want 237", sectionRegexCount)
	}
	if recordSecRegexCount != 129 {
		t.Errorf("sections matching 2.3 pattern: got %d, want 129", recordSecRegexCount)
	}
	if coveredCount != 81 {
		t.Errorf("covered toc nodes: got %d, want 81", coveredCount)
	}
	if len(coveredNames) != 73 {
		t.Errorf("distinct coveredBy names: got %d, want 73", len(coveredNames))
	}
	if !reflect.DeepEqual(tocKinds, cov.Summaries.TocKindDistribution) {
		t.Errorf("toc kind distribution mismatch: got %v, want %v", tocKinds, cov.Summaries.TocKindDistribution)
	}

	for _, e := range covExpectedKeyToc {
		if e.Index < 0 || e.Index >= len(toc) {
			t.Errorf("expected key toc index %d out of range", e.Index)
			continue
		}
		if !reflect.DeepEqual(toc[e.Index], e) {
			t.Errorf("specToc[%d] mismatch\n got: %+v\nwant: %+v", e.Index, toc[e.Index], e)
		}
	}

	wantEscapes := make([]covTocNode, 0, len(covExpectedEscapeSubRecords))
	for _, e := range covExpectedEscapeSubRecords {
		cp := e
		cp.UUID = covStrPtr(e.Href)
		cp.Link = covStrPtr(covLinkFor(t, spec.LinkTemplate, e.Href))
		wantEscapes = append(wantEscapes, cp)
	}
	gotEscapes := make([]covTocNode, 0, 42)
	for _, n := range toc {
		if n.Kind == "escape-subrecord" {
			gotEscapes = append(gotEscapes, n)
		}
	}
	if len(gotEscapes) != 42 {
		t.Fatalf("escape-subrecord nodes: got %d, want 42", len(gotEscapes))
	}
	if !reflect.DeepEqual(gotEscapes, wantEscapes) {
		t.Errorf("escape-subrecord nodes mismatch")
	}
	wantEscapeNums := make([]int, 0, 42)
	expectedEscapeNums := make([]int, 0, 42)
	for n := 2; n <= 44; n++ {
		if n != 25 {
			expectedEscapeNums = append(expectedEscapeNums, n)
		}
	}
	prevEscape := 0
	for _, n := range gotEscapes {
		if n.Section == nil {
			t.Errorf("escape toc[%d]: nil section", n.Index)
			continue
		}
		if !covEscapeRe.MatchString(n.Title) {
			t.Errorf("escape toc[%d]: title %q does not match escape pattern", n.Index, n.Title)
		}
		if n.CoveredBy != nil {
			t.Errorf("escape toc[%d]: coveredBy should be nil", n.Index)
		}
		if n.UUID == nil || *n.UUID != n.Href || n.Link == nil {
			t.Errorf("escape toc[%d]: uuid/href/link invalid", n.Index)
		}
		parts := strings.Split(*n.Section, ".")
		if len(parts) != 4 || parts[0] != "2" || parts[1] != "3" || parts[2] != "6" {
			t.Errorf("escape toc[%d]: unexpected section %q", n.Index, *n.Section)
			continue
		}
		num, err := strconv.Atoi(parts[3])
		if err != nil {
			t.Errorf("escape toc[%d]: bad section number %q", n.Index, *n.Section)
			continue
		}
		if num <= prevEscape {
			t.Errorf("escape sections not strictly increasing at toc[%d]: %d after %d", n.Index, num, prevEscape)
		}
		prevEscape = num
		wantEscapeNums = append(wantEscapeNums, num)
	}
	if !reflect.DeepEqual(wantEscapeNums, expectedEscapeNums) {
		t.Errorf("escape section numbers got %v, want 2..44 except 25", wantEscapeNums)
	}

	rangeKinds := map[string]int{}
	for i := 89; i <= 173; i++ {
		rangeKinds[toc[i].Kind]++
	}
	covCompareCounts(t, "specToc[89..173] kinds", rangeKinds, map[string]int{"record": 70, "bitmap-variant": 8, "section": 5, "spec-only": 2})
	wantSections := map[int]string{
		103: "2.3.2 Control Record Types",
		107: "2.3.3 Drawing Record Types",
		128: "2.3.4 Object Record Types",
		140: "2.3.5 State Record Types",
		172: "2.3.6 Escape Record Types",
	}
	for idx, title := range wantSections {
		if toc[idx].Kind != "section" || toc[idx].Title != title {
			t.Errorf("specToc[%d]: got (%s, %q), want (section, %q)", idx, toc[idx].Kind, toc[idx].Title, title)
		}
	}
	sectionNum := func(s string) []int {
		parts := strings.Split(s, ".")
		out := make([]int, 0, len(parts))
		for _, p := range parts {
			v, err := strconv.Atoi(p)
			if err != nil {
				t.Fatalf("bad section part %q", p)
			}
			out = append(out, v)
		}
		return out
	}
	less := func(a, b []int) bool {
		for i := 0; i < len(a) && i < len(b); i++ {
			if a[i] != b[i] {
				return a[i] < b[i]
			}
		}
		return len(a) < len(b)
	}
	prevRange := []int(nil)
	rangeCovered := 0
	for i := 89; i <= 173; i++ {
		if toc[i].CoveredBy == nil {
			continue
		}
		rangeCovered++
		if toc[i].Section == nil {
			t.Errorf("specToc[%d]: covered node with nil section", i)
			continue
		}
		cur := sectionNum(*toc[i].Section)
		if prevRange != nil && !less(prevRange, cur) {
			t.Errorf("specToc[%d]: section not strictly increasing: %v after %v", i, cur, prevRange)
		}
		prevRange = cur
	}
	if rangeCovered != 80 {
		t.Errorf("specToc[89..173] covered nodes: got %d, want 80", rangeCovered)
	}

	byname := map[string]covTocNode{}
	for _, n := range toc {
		if n.CoveredBy != nil && (n.Kind == "record" || n.Kind == "spec-only") {
			if _, dup := byname[*n.CoveredBy]; dup {
				t.Errorf("duplicate record toc node for %s", *n.CoveredBy)
			}
			byname[*n.CoveredBy] = n
		}
	}
	if len(byname) != 73 {
		t.Fatalf("record/spec-only toc nodes: got %d, want 73", len(byname))
	}
	prevRec := []int(nil)
	recordSections := 0
	checkRecord := func(r *covRecord) {
		n, ok := byname[r.Name]
		if !ok {
			t.Errorf("%s: no toc node", r.Name)
			return
		}
		recordSections++
		if n.Section == nil || *n.Section != r.Section {
			t.Errorf("%s: toc section %v != record section %s", r.Name, n.Section, r.Section)
		}
		if n.UUID == nil || *n.UUID != r.UUID {
			t.Errorf("%s: toc uuid mismatch", r.Name)
		}
		if n.Link == nil || *n.Link != r.Link {
			t.Errorf("%s: toc link mismatch", r.Name)
		}
		if n.Title != r.Section+" "+r.Name+" Record" {
			t.Errorf("%s: toc title got %q, want %q", r.Name, n.Title, r.Section+" "+r.Name+" Record")
		}
		cur := sectionNum(r.Section)
		if prevRec != nil && !less(prevRec, cur) {
			t.Errorf("%s: record toc sections not strictly increasing: %v after %v", r.Name, cur, prevRec)
		}
		prevRec = cur
	}
	inTocOrder := make([]*covRecord, 0, len(cov.Records)+len(cov.SpecOnlyRecords))
	for i := range cov.Records {
		inTocOrder = append(inTocOrder, &cov.Records[i])
	}
	for i := range cov.SpecOnlyRecords {
		inTocOrder = append(inTocOrder, &cov.SpecOnlyRecords[i])
	}
	sort.Slice(inTocOrder, func(i, j int) bool {
		ni, oki := byname[inTocOrder[i].Name]
		nj, okj := byname[inTocOrder[j].Name]
		if !oki || !okj {
			return inTocOrder[i].Name < inTocOrder[j].Name
		}
		return ni.Index < nj.Index
	})
	for _, r := range inTocOrder {
		checkRecord(r)
	}
	if recordSections != 73 {
		t.Errorf("record toc sections: got %d, want 73", recordSections)
	}

	wantNonRecord := make([]covTocNode, 0, len(cov.NonRecordEntries))
	for _, n := range toc {
		switch n.Kind {
		case "navigation", "record", "spec-only":
			continue
		}
		wantNonRecord = append(wantNonRecord, n)
	}
	if len(cov.NonRecordEntries) != 165 || len(wantNonRecord) != 165 {
		t.Fatalf("nonRecordEntries len got %d (filtered %d), want 165", len(cov.NonRecordEntries), len(wantNonRecord))
	}
	if !reflect.DeepEqual(cov.NonRecordEntries, wantNonRecord) {
		t.Errorf("nonRecordEntries mismatch with filtered specToc")
	}
	if cov.NonRecordEntries[0].Index != 4 || cov.NonRecordEntries[len(cov.NonRecordEntries)-1].Index != 241 {
		t.Errorf("nonRecordEntries bounds got %d..%d, want 4..241", cov.NonRecordEntries[0].Index, cov.NonRecordEntries[len(cov.NonRecordEntries)-1].Index)
	}
	nonRecKinds := map[string]int{}
	nonRecCovered, nonRecNullSection := 0, 0
	for _, n := range cov.NonRecordEntries {
		nonRecKinds[n.Kind]++
		if n.CoveredBy != nil {
			nonRecCovered++
			if n.Kind != "bitmap-variant" {
				t.Errorf("nonRecordEntries[%d]: coveredBy on kind %s", n.Index, n.Kind)
			}
		}
		if n.Section == nil {
			nonRecNullSection++
		}
		if n.UUID == nil || *n.UUID == "" || n.Link == nil || *n.Link == "" {
			t.Errorf("nonRecordEntries[%d]: uuid/link should be non-empty", n.Index)
		}
	}
	covCompareCounts(t, "nonRecordEntries kinds", nonRecKinds, map[string]int{
		"section": 48, "escape-subrecord": 42, "enumeration": 32, "structure": 23,
		"bitmap-variant": 8, "object": 6, "flags": 5, "other": 1,
	})
	if nonRecCovered != 8 {
		t.Errorf("nonRecordEntries coveredBy: got %d, want 8", nonRecCovered)
	}
	if nonRecNullSection != 1 {
		t.Errorf("nonRecordEntries nil section: got %d, want 1", nonRecNullSection)
	}
}

func TestCoverageFieldsAndGaps(t *testing.T) {
	cov, _ := covLoadCoverage(t)
	specOnlySet := map[string]bool{}
	for _, r := range cov.SpecOnlyRecords {
		specOnlySet[r.Name] = true
	}
	all := make([]*covRecord, 0, len(cov.Records)+len(cov.SpecOnlyRecords))
	for i := range cov.Records {
		all = append(all, &cov.Records[i])
	}
	for i := range cov.SpecOnlyRecords {
		all = append(all, &cov.SpecOnlyRecords[i])
	}

	fieldCount, constantFieldCount, specOnlyFieldCount, optionalCount := 0, 0, 0, 0
	bytesDist := map[string]int{}
	variantFieldCount := 0
	variantBytesDist := map[string]int{}
	variableNames := make([]string, 0)
	variantVariable := make([]string, 0)
	variantOptional := 0
	specOnlyOptional := 0
	collectedOptional := make([]covOptionalField, 0)
	for _, r := range all {
		isSpecOnly := specOnlySet[r.Name]
		names := map[string]bool{}
		for _, f := range r.Fields {
			fieldCount++
			if isSpecOnly {
				specOnlyFieldCount++
			} else {
				constantFieldCount++
			}
			bytesDist[f.Bytes.String()]++
			if f.Bytes.Var != "" {
				if f.Bytes.Var != "variable" {
					t.Errorf("%s.%s: unexpected string bytes %q", r.Name, f.Name, f.Bytes.Var)
				}
				variableNames = append(variableNames, r.Name+"."+f.Name)
			} else if f.Bytes.N <= 0 {
				t.Errorf("%s.%s: fixed bytes got %d, want > 0", r.Name, f.Name, f.Bytes.N)
			}
			if strings.TrimSpace(f.Name) == "" || f.Name != strings.TrimSpace(f.Name) {
				t.Errorf("%s: invalid field name %q", r.Name, f.Name)
			}
			if names[f.Name] {
				t.Errorf("%s: duplicate field name %q", r.Name, f.Name)
			}
			names[f.Name] = true
			if strings.TrimSpace(f.Type) == "" || f.Type != strings.TrimSpace(f.Type) {
				t.Errorf("%s.%s: invalid type %q", r.Name, f.Name, f.Type)
			}
			if strings.TrimSpace(f.Description) == "" || f.Description != strings.TrimSpace(f.Description) {
				t.Errorf("%s.%s: description should be non-empty and trimmed", r.Name, f.Name)
			}
			if f.Optional != strings.HasPrefix(f.Description, "An optional ") {
				t.Errorf("%s.%s: optional flag %v disagrees with description prefix", r.Name, f.Name, f.Optional)
			}
			if f.Optional {
				optionalCount++
				if isSpecOnly {
					specOnlyOptional++
				}
				collectedOptional = append(collectedOptional, covOptionalField{Record: r.Name, Field: f.Name})
			}
		}
		for _, v := range r.Variants {
			vnames := map[string]bool{}
			for _, f := range v.Fields {
				variantFieldCount++
				variantBytesDist[f.Bytes.String()]++
				if f.Bytes.Var != "" {
					if f.Bytes.Var != "variable" {
						t.Errorf("%s %s: unexpected string bytes %q", r.Name, v.Section, f.Bytes.Var)
					}
					variantVariable = append(variantVariable, r.Name+"/"+v.Title+"/"+f.Name+"/"+f.Type)
				} else if f.Bytes.N <= 0 {
					t.Errorf("%s %s.%s: fixed bytes got %d, want > 0", r.Name, v.Section, f.Name, f.Bytes.N)
				}
				if strings.TrimSpace(f.Name) == "" || f.Name != strings.TrimSpace(f.Name) {
					t.Errorf("%s %s: invalid field name %q", r.Name, v.Section, f.Name)
				}
				if vnames[f.Name] {
					t.Errorf("%s %s: duplicate field name %q", r.Name, v.Section, f.Name)
				}
				vnames[f.Name] = true
				if strings.TrimSpace(f.Type) == "" || f.Type != strings.TrimSpace(f.Type) {
					t.Errorf("%s %s.%s: invalid type %q", r.Name, v.Section, f.Name, f.Type)
				}
				if strings.TrimSpace(f.Description) == "" || f.Description != strings.TrimSpace(f.Description) {
					t.Errorf("%s %s.%s: description should be non-empty and trimmed", r.Name, v.Section, f.Name)
				}
				if f.Optional != strings.HasPrefix(f.Description, "An optional ") {
					t.Errorf("%s %s.%s: optional flag disagrees with description prefix", r.Name, v.Section, f.Name)
				}
				if f.Optional {
					variantOptional++
				}
			}
		}
	}
	if fieldCount != 374 || constantFieldCount != 346 || specOnlyFieldCount != 28 {
		t.Errorf("field counts got %d/%d/%d, want 374/346/28", fieldCount, constantFieldCount, specOnlyFieldCount)
	}
	if variantFieldCount != 16 {
		t.Errorf("variant fields got %d, want 16", variantFieldCount)
	}
	if total := fieldCount + variantFieldCount; total != 390 {
		t.Errorf("fields incl variants got %d, want 390", total)
	}
	covCompareCounts(t, "record+specOnly field bytes", bytesDist, map[string]int{"2": 256, "4": 95, "8": 3, "10": 1, "14": 1, "18": 1, "variable": 17})
	covCompareCounts(t, "variant field bytes", variantBytesDist, map[string]int{"2": 12, "variable": 4})

	sort.Strings(variableNames)
	wantVariable := []string{
		"META_ANIMATEPALETTE.Palette",
		"META_CREATEFONTINDIRECT.Font",
		"META_CREATEPALETTE.Palette",
		"META_CREATEPATTERNBRUSH.Pattern",
		"META_CREATEREGION.Region",
		"META_DIBCREATEPATTERNBRUSH.Target",
		"META_ESCAPE.EscapeData",
		"META_ESCAPE_ENHANCED_METAFILE.EnhancedMetafileData",
		"META_EXTTEXTOUT.Dx",
		"META_EXTTEXTOUT.String",
		"META_POLYGON.aPoints",
		"META_POLYLINE.aPoints",
		"META_POLYPOLYGON.PolyPolygon",
		"META_SETDIBTODEV.DIB",
		"META_SETPALENTRIES.Palette",
		"META_STRETCHDIB.DIB",
		"META_TEXTOUT.String",
	}
	if !reflect.DeepEqual(variableNames, wantVariable) {
		t.Errorf("variable fields mismatch\n got: %v\nwant: %v", variableNames, wantVariable)
	}
	sort.Strings(variantVariable)
	wantVariantVariable := []string{
		"META_STRETCHBLT/With Bitmap/Target/Bitmap16",
		"META_BITBLT/With Bitmap/Target/Bitmap16",
		"META_DIBBITBLT/With Bitmap/Target/DIB",
		"META_DIBSTRETCHBLT/With Bitmap/Target/DIB",
	}
	sort.Strings(wantVariantVariable)
	if !reflect.DeepEqual(variantVariable, wantVariantVariable) {
		t.Errorf("variant variable fields mismatch\n got: %v\nwant: %v", variantVariable, wantVariantVariable)
	}

	if optionalCount != 7 || specOnlyOptional != 0 || variantOptional != 0 {
		t.Errorf("optional counts got total=%d specOnly=%d variant=%d, want 7/0/0", optionalCount, specOnlyOptional, variantOptional)
	}
	gotSorted := make([]covOptionalField, len(collectedOptional))
	copy(gotSorted, collectedOptional)
	sort.Slice(gotSorted, func(i, j int) bool {
		if gotSorted[i].Record != gotSorted[j].Record {
			return gotSorted[i].Record < gotSorted[j].Record
		}
		return gotSorted[i].Field < gotSorted[j].Field
	})
	wantSorted := make([]covOptionalField, len(covExpectedOptionalFields))
	copy(wantSorted, covExpectedOptionalFields)
	sort.Slice(wantSorted, func(i, j int) bool {
		if wantSorted[i].Record != wantSorted[j].Record {
			return wantSorted[i].Record < wantSorted[j].Record
		}
		return wantSorted[i].Field < wantSorted[j].Field
	})
	if !reflect.DeepEqual(gotSorted, wantSorted) {
		t.Errorf("optional fields mismatch\n got: %v\nwant: %v", gotSorted, wantSorted)
	}
	if !reflect.DeepEqual(cov.Summaries.OptionalFieldList, covExpectedOptionalFields) {
		t.Errorf("summaries.optionalFieldList mismatch")
	}
	if cov.Summaries.Fields != fieldCount || cov.Summaries.ConstantRecordFields != constantFieldCount || cov.Summaries.SpecOnlyFields != specOnlyFieldCount || cov.Summaries.OptionalFields != optionalCount {
		t.Errorf("summaries field counters mismatch")
	}

	wantGaps := make([]covKnownGap, 0, 149)
	phaseDist := map[string]int{}
	bigGapNames := make([]string, 0)
	emptyRefs := make([]string, 0)
	recordGapDist := map[string]int{}
	specOnlyGapDist := map[string]int{}
	unimplemented := 0
	for _, r := range all {
		phase, ok := covExpectedPhaseOfCategory[r.Category]
		if !ok {
			t.Errorf("%s: category %q not in phase table", r.Name, r.Category)
		}
		if len(r.Gaps) == 0 {
			t.Errorf("%s: empty gaps", r.Name)
		}
		if !specOnlySet[r.Name] {
			recordGapDist[strconv.Itoa(len(r.Gaps))]++
		} else {
			specOnlyGapDist[strconv.Itoa(len(r.Gaps))]++
		}
		if len(r.Gaps) > 2 {
			bigGapNames = append(bigGapNames, r.Name)
		}
		if len(r.TestRefs) == 0 {
			emptyRefs = append(emptyRefs, r.Name)
		}
		if r.Status == "未实现" {
			unimplemented++
			if !strings.HasPrefix(r.Gaps[0], "未实现：") {
				t.Errorf("%s: unimplemented record first gap should start with 未实现：", r.Name)
			}
			if specOnlySet[r.Name] {
				if r.Backend.Raster != "忽略" || r.Backend.SVG != "忽略" {
					t.Errorf("%s: unimplemented spec-only record backend should be 忽略/忽略, got %s/%s", r.Name, r.Backend.Raster, r.Backend.SVG)
				}
			} else if r.Backend.Raster != "不适用" || r.Backend.SVG != "不适用" {
				t.Errorf("%s: unimplemented record backend should be 不适用/不适用", r.Name)
			}
		}
		for _, g := range r.Gaps {
			wantGaps = append(wantGaps, covKnownGap{Records: []string{r.Name}, Phase: phase, Category: r.Category, Text: g})
			phaseDist[phase]++
		}
		if len(r.Gaps) > 0 {
			last := r.Gaps[len(r.Gaps)-1]
			if (len(r.TestRefs) == 0) != (last == "无直接或样本测试证据") {
				t.Errorf("%s: last gap %q inconsistent with testRefs len %d", r.Name, last, len(r.TestRefs))
			}
		}
	}
	if unimplemented != 12 {
		t.Errorf("unimplemented records: got %d, want 12", unimplemented)
	}
	covCompareCounts(t, "record gaps len", recordGapDist, map[string]int{"2": 49, "1": 10, "3": 10, "5": 1})
	covCompareCounts(t, "specOnly gaps len", specOnlyGapDist, map[string]int{"2": 3})
	wantBig := []string{
		"META_SETVIEWPORTEXT", "META_SCALEWINDOWEXT", "META_SCALEVIEWPORTEXT", "META_TEXTOUT",
		"META_POLYPOLYGON", "META_PATBLT", "META_EXTTEXTOUT", "META_DIBBITBLT",
		"META_DIBSTRETCHBLT", "META_STRETCHDIB", "META_CREATEPALETTE",
	}
	if !reflect.DeepEqual(bigGapNames, wantBig) {
		t.Errorf("records with >2 gaps mismatch\n got: %v\nwant: %v", bigGapNames, wantBig)
	}
	if len(cov.KnownGaps) != 149 || len(wantGaps) != 149 {
		t.Fatalf("knownGaps len got %d (recomputed %d), want 149", len(cov.KnownGaps), len(wantGaps))
	}
	for i := range cov.KnownGaps {
		g := cov.KnownGaps[i]
		if len(g.Records) != 1 {
			t.Errorf("knownGaps[%d]: records len got %d, want 1", i, len(g.Records))
		}
		if g.Phase != wantGaps[i].Phase || g.Category != wantGaps[i].Category || g.Text != wantGaps[i].Text || len(g.Records) != 1 || g.Records[0] != wantGaps[i].Records[0] {
			t.Errorf("knownGaps[%d] mismatch: got %+v, want %+v", i, g, wantGaps[i])
		}
	}
	seenPair := map[string]bool{}
	seenRec := map[string]bool{}
	for _, g := range cov.KnownGaps {
		key := g.Records[0] + "\x00" + g.Text
		if seenPair[key] {
			t.Errorf("duplicate knownGap pair: %s / %q", g.Records[0], g.Text)
		}
		seenPair[key] = true
		seenRec[g.Records[0]] = true
	}
	if len(seenPair) != 149 {
		t.Errorf("unique knownGap pairs got %d, want 149", len(seenPair))
	}
	if len(seenRec) != 73 {
		t.Errorf("distinct knownGap records got %d, want 73", len(seenRec))
	}
	covCompareCounts(t, "knownGaps phase", phaseDist, map[string]int{"P1": 6, "P2": 57, "P3": 30, "P4": 14, "P5": 6, "P6": 30, "P7": 6})
	if !reflect.DeepEqual(cov.GlobalGaps, covExpectedGlobalGaps) {
		t.Errorf("globalGaps mismatch\n got: %#v\nwant: %#v", cov.GlobalGaps, covExpectedGlobalGaps)
	}
	if len(cov.GlobalGaps) != 13 {
		t.Errorf("globalGaps len got %d, want 13", len(cov.GlobalGaps))
	}
	wantGlobalPhases := []string{"P1", "P1", "P1", "P1", "P2", "P2", "P3", "P4", "P5", "P6", "P7", "P8", "P9"}
	for i, g := range cov.GlobalGaps {
		if g.ID != fmt.Sprintf("G%d", i+1) {
			t.Errorf("globalGaps[%d]: id got %s, want G%d", i, g.ID, i+1)
		}
		if i < len(wantGlobalPhases) && g.Phase != wantGlobalPhases[i] {
			t.Errorf("globalGaps[%d]: phase got %s, want %s", i, g.Phase, wantGlobalPhases[i])
		}
		if strings.TrimSpace(g.Description) == "" {
			t.Errorf("globalGaps[%d]: empty description", i)
		}
	}
	wantEmptyRefs := []string{
		"META_REALIZEPALETTE", "META_SETPALENTRIES", "META_SETRELABS", "META_SETTEXTCHAREXTRA",
		"META_RESIZEPALETTE", "META_DIBCREATEPATTERNBRUSH", "META_SETLAYOUT", "META_OFFSETVIEWPORTORG",
		"META_OFFSETCLIPRGN", "META_FILLREGION", "META_SETMAPPERFLAGS", "META_SELECTPALETTE",
		"META_SETTEXTJUSTIFICATION", "META_SETVIEWPORTORG", "META_SETVIEWPORTEXT", "META_OFFSETWINDOWORG",
		"META_SCALEWINDOWEXT", "META_SCALEVIEWPORTEXT", "META_EXCLUDECLIPRECT", "META_INTERSECTCLIPRECT",
		"META_FLOODFILL", "META_FRAMEREGION", "META_ANIMATEPALETTE", "META_POLYPOLYGON",
		"META_EXTFLOODFILL", "META_STRETCHBLT", "META_INVERTREGION", "META_PAINTREGION",
		"META_SELECTCLIPREGION", "META_BITBLT", "META_SETDIBTODEV", "META_DIBBITBLT",
		"META_DIBSTRETCHBLT", "META_STRETCHDIB", "META_CREATEPALETTE", "META_CREATEPATTERNBRUSH",
		"META_CREATEREGION", "META_ESCAPE_ENHANCED_METAFILE",
	}
	if !reflect.DeepEqual(emptyRefs, wantEmptyRefs) {
		t.Errorf("empty testRefs records mismatch\n got: %v\nwant: %v", emptyRefs, wantEmptyRefs)
	}
	if len(emptyRefs) != 38 {
		t.Errorf("empty testRefs count got %d, want 38", len(emptyRefs))
	}
}

func covScanTestDirect(t *testing.T) map[string][]string {
	t.Helper()
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatalf("glob *_test.go: %v", err)
	}
	if len(files) == 0 {
		t.Fatalf("no *_test.go files in package directory")
	}
	out := map[string][]string{}
	for _, fn := range files {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, fn, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", fn, err)
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || fd.Body == nil {
				continue
			}
			name := fd.Name.Name
			if !strings.HasPrefix(name, "Test") {
				continue
			}
			if _, dup := out[name]; dup {
				t.Errorf("duplicate top-level test function %s", name)
			}
			set := map[string]bool{}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && covMetaConstRe.MatchString(id.Name) {
					set[id.Name] = true
				}
				return true
			})
			out[name] = covSortedSet(set)
		}
	}
	return out
}

func TestCoverageTestRefs(t *testing.T) {
	cov, _ := covLoadCoverage(t)
	man, _ := covLoadManifest(t)

	direct := covScanTestDirect(t)
	wantDirect := map[string][]string{
		"TestDrawingRecordsRasterPlayback": {
			"META_ARC", "META_CHORD", "META_CREATEBRUSHINDIRECT", "META_CREATEPENINDIRECT",
			"META_PATBLT", "META_PIE", "META_RECTANGLE", "META_ROUNDRECT", "META_SELECTOBJECT",
			"META_SETPIXEL", "META_SETWINDOWEXT", "META_SETWINDOWORG", "META_TEXTOUT",
		},
		"TestRasterConcavePolygonNotOverFilled": {
			"META_SELECTOBJECT", "META_SETWINDOWEXT", "META_SETWINDOWORG",
		},
		"TestRasterPolyPolygonAlternateCancels": {
			"META_SELECTOBJECT", "META_SETPOLYFILLMODE", "META_SETWINDOWEXT", "META_SETWINDOWORG",
		},
		"TestRasterFitsWholePicture": {
			"META_RECTANGLE", "META_SELECTOBJECT", "META_SETWINDOWEXT", "META_SETWINDOWORG",
		},
		"TestRasterFrameOnlyRectangleDrawsNothing": {
			"META_RECTANGLE", "META_SELECTOBJECT", "META_SETWINDOWEXT", "META_SETWINDOWORG",
		},
		"TestRasterNullBrushDoesNotFill": {
			"META_RECTANGLE", "META_SELECTOBJECT", "META_SETWINDOWEXT", "META_SETWINDOWORG",
		},
	}
	totalDirect := 0
	for name, refs := range direct {
		totalDirect += len(refs)
		want := wantDirect[name]
		if want == nil {
			want = []string{}
		}
		if !reflect.DeepEqual(refs, want) {
			t.Errorf("%s direct META identifiers mismatch\n got: %v\nwant: %v", name, refs, want)
		}
		if len(refs) > 0 {
			if _, ok := man.Tests[name]; !ok {
				t.Errorf("test %s not in manifest references %v", name, refs)
			}
		}
	}
	if totalDirect != 32 {
		t.Errorf("total direct identifiers: got %d, want 32", totalDirect)
	}
	for name := range man.Tests {
		if _, ok := direct[name]; !ok {
			t.Errorf("manifest test %s not found as a Test function", name)
		}
	}

	all := make([]*covRecord, 0, len(cov.Records)+len(cov.SpecOnlyRecords))
	for i := range cov.Records {
		all = append(all, &cov.Records[i])
	}
	for i := range cov.SpecOnlyRecords {
		all = append(all, &cov.SpecOnlyRecords[i])
	}
	recByName := covRecordMap(cov.Records)
	for testName, names := range direct {
		for _, n := range names {
			if _, ok := recByName[n]; !ok {
				t.Errorf("direct identifier %s in %s is not a constant record", n, testName)
			}
		}
	}

	jsonDirect := map[string]map[string]bool{}
	viaCounts := map[string]int{}
	perTest := map[string]int{}
	totalRefs := 0
	for _, r := range all {
		seen := map[[2]string]bool{}
		for _, tr := range r.TestRefs {
			key := [2]string{tr.Test, tr.Via}
			if seen[key] {
				t.Errorf("%s: duplicate testRef (%s, %s)", r.Name, tr.Test, tr.Via)
			}
			seen[key] = true
			viaCounts[tr.Via]++
			perTest[tr.Test]++
			totalRefs++
			if tr.Via == "direct-identifier" {
				if jsonDirect[tr.Test] == nil {
					jsonDirect[tr.Test] = map[string]bool{}
				}
				jsonDirect[tr.Test][r.Name] = true
				if !containsString(direct[tr.Test], r.Name) {
					t.Errorf("%s: JSON direct ref to %s absent from AST scan", r.Name, tr.Test)
				}
			}
		}
	}
	for testName, names := range direct {
		for _, n := range names {
			if !jsonDirect[testName][n] {
				t.Errorf("AST direct %s in %s missing from JSON testRefs", n, testName)
			}
		}
	}
	for testName := range jsonDirect {
		if _, ok := direct[testName]; !ok {
			t.Errorf("JSON direct test %s not found in *_test.go", testName)
		}
	}

	wantVia := map[string]int{
		"direct-identifier":            32,
		"sample:testdata/2doorvan.wmf": 46,
		"sample:testdata/image1.wmf":   42,
		"sample:testdata/image4.wmf":   34,
	}
	covCompareCounts(t, "testRefs via", viaCounts, wantVia)
	if totalRefs != 154 {
		t.Errorf("total testRefs: got %d, want 154", totalRefs)
	}
	wantPerTest := map[string]int{
		"TestNewWMFTestdata":                       54,
		"TestNewWMFRejectsInvalidInput":            0,
		"TestDrawingRecordsRasterPlayback":         13,
		"TestRasterNullBrushDoesNotFill":           4,
		"TestRasterConcavePolygonNotOverFilled":    3,
		"TestRasterPolyPolygonAlternateCancels":    4,
		"TestRasterFrameOnlyRectangleDrawsNothing": 4,
		"TestRasterFitsWholePicture":               4,
		"TestPluginWMFSamplesRasterize":            54,
		"TestRenderToSVGTestdata":                  14,
		"TestSVGDeviceWritesVectorPaths":           0,
	}
	for name, want := range wantPerTest {
		if got := perTest[name]; got != want {
			t.Errorf("%s: testRef count got %d, want %d", name, got, want)
		}
	}
	for name, got := range perTest {
		if _, ok := wantPerTest[name]; !ok {
			t.Errorf("unexpected testRef test %s with %d refs", name, got)
		}
	}

	sampleFiles := map[string]*covManifestSample{}
	for i := range man.Samples {
		sampleFiles[man.Samples[i].File] = &man.Samples[i]
	}
	for _, r := range all {
		set := map[[2]string]bool{}
		for testName, names := range direct {
			if containsString(names, r.Name) {
				set[[2]string{testName, "direct-identifier"}] = true
			}
		}
		for testName, tm := range man.Tests {
			for _, sf := range tm.Samples {
				smp := sampleFiles[sf]
				if smp == nil {
					t.Errorf("manifest test %s references unknown sample %s", testName, sf)
					continue
				}
				if r.Name == "META_HEADER" || r.Name == "META_PLACEABLE" {
					set[[2]string{testName, "sample:" + sf}] = true
				} else if r.Hex != "" {
					if _, ok := smp.RecordDistribution[r.Hex]; ok {
						set[[2]string{testName, "sample:" + sf}] = true
					}
				}
			}
		}
		pairs := make([][2]string, 0, len(set))
		for k := range set {
			pairs = append(pairs, k)
		}
		sort.Slice(pairs, func(i, j int) bool {
			if pairs[i][0] != pairs[j][0] {
				return pairs[i][0] < pairs[j][0]
			}
			return pairs[i][1] < pairs[j][1]
		})
		got := make([]covTestRef, 0, len(pairs))
		for _, p := range pairs {
			got = append(got, covTestRef{Test: p[0], Via: p[1]})
		}
		if !reflect.DeepEqual(got, r.TestRefs) {
			t.Errorf("%s testRefs mismatch\n got: %v\nwant: %v", r.Name, got, r.TestRefs)
		}
		for i := 1; i < len(r.TestRefs); i++ {
			prev := r.TestRefs[i-1]
			cur := r.TestRefs[i]
			if prev.Test > cur.Test || (prev.Test == cur.Test && prev.Via >= cur.Via) {
				t.Errorf("%s testRefs not sorted/unique at %d: %v >= %v", r.Name, i, prev, cur)
			}
		}
	}
}

func TestCoverageManifest(t *testing.T) {
	man, manData := covLoadManifest(t)
	covCheckTextFile(t, "testdata/manifest.json", manData)
	if !reflect.DeepEqual(man, covExpectedManifest) {
		t.Errorf("manifest mismatch\n got: %#v\nwant: %#v", man, covExpectedManifest)
	}

	const (
		covPlaceableBytes = 22
		covHeaderBytes    = 18
		covMagicKey       = 0x9AC6CDD7
	)
	if man.Technique.RecordsStartOffset != covPlaceableBytes+covHeaderBytes {
		t.Errorf("technique.recordsStartOffset got %d, want %d", man.Technique.RecordsStartOffset, covPlaceableBytes+covHeaderBytes)
	}
	if man.Technique.RecordHeaderBytes != 6 {
		t.Errorf("technique.recordHeaderBytes got %d, want 6", man.Technique.RecordHeaderBytes)
	}
	if man.Technique.WordBytes != 2 {
		t.Errorf("technique.wordBytes got %d, want 2", man.Technique.WordBytes)
	}
	if want := fmt.Sprintf("0x%08X", uint32(covMagicKey)); man.Technique.PlaceableMagic != want {
		t.Errorf("technique.placeableMagic got %s, want %s", man.Technique.PlaceableMagic, want)
	}
	for _, sub := range []string{"XOR", "10", "11", "Checksum", "0"} {
		if !strings.Contains(man.Technique.ChecksumRule, sub) {
			t.Errorf("technique.checksumRule %q does not mention %q", man.Technique.ChecksumRule, sub)
		}
	}

	for i := 1; i < len(man.Samples); i++ {
		if man.Samples[i-1].File >= man.Samples[i].File {
			t.Errorf("samples not sorted by file: %q before %q", man.Samples[i-1].File, man.Samples[i].File)
		}
	}
	sampleFiles := map[string]*covManifestSample{}
	for i := range man.Samples {
		s := &man.Samples[i]
		sampleFiles[s.File] = s
		if strings.TrimSpace(s.SourceCommit) == "" {
			t.Errorf("%s: empty sourceCommit", s.File)
		}
		if strings.TrimSpace(s.License) == "" {
			t.Errorf("%s: empty license", s.File)
		}
	}

	validKinds := map[string]bool{
		"parse": true, "synthetic-raster": true, "sample-raster": true,
		"sample-svg": true, "device": true,
	}
	kindCounts := map[string]int{}
	wantTestsBySample := map[string][]string{}
	for name, tm := range man.Tests {
		if !validKinds[tm.Kind] {
			t.Errorf("%s: invalid kind %q", name, tm.Kind)
		}
		kindCounts[tm.Kind]++
		if tm.Checks != strings.TrimSpace(tm.Checks) || strings.TrimSpace(tm.Checks) == "" {
			t.Errorf("%s: checks must be non-empty and trimmed", name)
		}
		for i := 1; i < len(tm.Samples); i++ {
			if tm.Samples[i-1] >= tm.Samples[i] {
				t.Errorf("%s: tests samples not sorted/unique: %v", name, tm.Samples)
			}
		}
		for _, sf := range tm.Samples {
			if _, ok := sampleFiles[sf]; !ok {
				t.Errorf("%s: references unknown sample %s", name, sf)
			}
			wantTestsBySample[sf] = append(wantTestsBySample[sf], name)
		}
	}
	covCompareCounts(t, "manifest test kinds", kindCounts, map[string]int{
		"parse": 2, "synthetic-raster": 6, "sample-raster": 1, "sample-svg": 1, "device": 1,
	})
	for sf := range wantTestsBySample {
		sort.Strings(wantTestsBySample[sf])
	}
	for i := range man.Samples {
		s := &man.Samples[i]
		want := wantTestsBySample[s.File]
		if want == nil {
			want = []string{}
		}
		if !reflect.DeepEqual(s.Tests, want) {
			t.Errorf("%s: tests mismatch\n got: %v\nwant: %v", s.File, s.Tests, want)
		}
		for j := 1; j < len(s.Tests); j++ {
			if s.Tests[j-1] >= s.Tests[j] {
				t.Errorf("%s: tests not sorted/unique: %v", s.File, s.Tests)
			}
		}
	}

	recordHexToName := map[string]string{}
	for _, c := range covExpectedConstants {
		recordHexToName[fmt.Sprintf("0x%04X", c.value)] = c.name
	}
	for i := range man.Samples {
		s := &man.Samples[i]
		data, err := os.ReadFile(filepath.FromSlash(s.File))
		if err != nil {
			t.Fatalf("read %s: %v", s.File, err)
		}
		if len(data) != s.Bytes {
			t.Errorf("%s: file bytes got %d, want %d", s.File, len(data), s.Bytes)
		}
		sum := sha256.Sum256(data)
		if got := fmt.Sprintf("%x", sum); got != s.SHA256 {
			t.Errorf("%s: sha256 got %s, want %s", s.File, got, s.SHA256)
		}
		if len(data) < covPlaceableBytes+covHeaderBytes {
			t.Fatalf("%s: file too short (%d bytes)", s.File, len(data))
		}
		words := make([]uint16, 11)
		for j := range words {
			words[j] = binary.LittleEndian.Uint16(data[j*2:])
		}
		key := uint32(words[0]) | uint32(words[1])<<16
		if key != covMagicKey {
			t.Errorf("%s: placeable key got 0x%08X, want 0x%08X", s.File, key, uint32(covMagicKey))
		}
		if got := fmt.Sprintf("0x%04X", key); got != s.Placeable.Key {
			t.Errorf("%s: placeable.key got %s, want %s", s.File, s.Placeable.Key, got)
		}
		if s.Placeable.HmfHandle != int(words[2]) {
			t.Errorf("%s: hmfHandle got %d, want %d", s.File, s.Placeable.HmfHandle, words[2])
		}
		bbox := covManifestBbox{
			Left:   int(int16(words[3])),
			Top:    int(int16(words[4])),
			Right:  int(int16(words[5])),
			Bottom: int(int16(words[6])),
		}
		if s.Placeable.Bbox != bbox {
			t.Errorf("%s: bbox got %+v, want %+v", s.File, s.Placeable.Bbox, bbox)
		}
		if s.Placeable.Inch != int(words[7]) {
			t.Errorf("%s: inch got %d, want %d", s.File, s.Placeable.Inch, words[7])
		}
		reserved := uint32(words[8]) | uint32(words[9])<<16
		if s.Placeable.Reserved != reserved {
			t.Errorf("%s: reserved got %d, want %d", s.File, s.Placeable.Reserved, reserved)
		}
		checksum := words[10]
		if got := fmt.Sprintf("0x%04X", checksum); got != s.Placeable.Checksum {
			t.Errorf("%s: checksum got %s, want %s", s.File, s.Placeable.Checksum, got)
		}
		xor10 := uint16(0)
		for j := 0; j < 10; j++ {
			xor10 ^= words[j]
		}
		if xor10 != checksum {
			t.Errorf("%s: XOR of first 10 WORDs = 0x%04X, want checksum 0x%04X", s.File, xor10, checksum)
		}
		if xor10^checksum != 0 {
			t.Errorf("%s: XOR of all 11 WORDs = 0x%04X, want 0", s.File, xor10^checksum)
		}
		if !s.Placeable.ChecksumValid {
			t.Errorf("%s: checksumValid should be true", s.File)
		}

		h := data[covPlaceableBytes : covPlaceableBytes+covHeaderBytes]
		hdr := covManifestHeader{
			Type:            int(binary.LittleEndian.Uint16(h[0:2])),
			HeaderSize:      int(binary.LittleEndian.Uint16(h[2:4])),
			Version:         fmt.Sprintf("0x%04X", binary.LittleEndian.Uint16(h[4:6])),
			SizeLow:         int(binary.LittleEndian.Uint16(h[6:8])),
			SizeHigh:        int(binary.LittleEndian.Uint16(h[8:10])),
			NumberOfObjects: int(binary.LittleEndian.Uint16(h[10:12])),
			MaxRecordWords:  int(binary.LittleEndian.Uint32(h[12:16])),
			NumberOfMembers: int(binary.LittleEndian.Uint16(h[16:18])),
		}
		if hdr != s.Header {
			t.Errorf("%s: header got %+v, want %+v", s.File, hdr, s.Header)
		}
		if hdr.HeaderSize*man.Technique.WordBytes != covHeaderBytes {
			t.Errorf("%s: headerSize %d words != %d bytes", s.File, hdr.HeaderSize, covHeaderBytes)
		}

		off := man.Technique.RecordsStartOffset
		dist := map[string]int{}
		count := 0
		eofCount := 0
		eofSize := 0
		recordsEnd := -1
		maxSize := 0
		minSize := -1
		for off < len(data) {
			if off+man.Technique.RecordHeaderBytes > len(data) {
				t.Errorf("%s: truncated record header at offset %d", s.File, off)
				break
			}
			size := int(binary.LittleEndian.Uint32(data[off : off+4]))
			fn := binary.LittleEndian.Uint16(data[off+4 : off+6])
			if size < 3 {
				t.Errorf("%s: record at offset %d has size %d (< 3)", s.File, off, size)
				break
			}
			if off+size*man.Technique.WordBytes > len(data) {
				t.Errorf("%s: record at offset %d with size %d exceeds file", s.File, off, size)
				break
			}
			count++
			if size > maxSize {
				maxSize = size
			}
			if minSize < 0 || size < minSize {
				minSize = size
			}
			dist[fmt.Sprintf("0x%04X", fn)]++
			off += size * man.Technique.WordBytes
			if fn == 0 {
				eofCount++
				eofSize = size
				recordsEnd = off
				break
			}
		}
		if eofCount != 1 {
			t.Errorf("%s: EOF records got %d, want 1", s.File, eofCount)
		}
		if eofSize != 3 {
			t.Errorf("%s: EOF record size got %d, want 3", s.File, eofSize)
		}
		if count != s.RecordCount {
			t.Errorf("%s: recordCount got %d, want %d", s.File, count, s.RecordCount)
		}
		if recordsEnd != s.RecordsEndOffset || off != s.RecordsEndOffset {
			t.Errorf("%s: recordsEndOffset got %d (off %d), want %d", s.File, recordsEnd, off, s.RecordsEndOffset)
		}
		if s.TrailingBytes != len(data)-s.RecordsEndOffset {
			t.Errorf("%s: trailingBytes got %d, want %d", s.File, s.TrailingBytes, len(data)-s.RecordsEndOffset)
		}
		if s.RecordsEndOffset != s.Header.SizeLow*man.Technique.WordBytes+covPlaceableBytes {
			t.Errorf("%s: recordsEndOffset %d != sizeLow*2+22 (%d)", s.File, s.RecordsEndOffset, s.Header.SizeLow*man.Technique.WordBytes+covPlaceableBytes)
		}
		if maxSize != s.Header.MaxRecordWords {
			t.Errorf("%s: max record size got %d, want maxRecordWords %d", s.File, maxSize, s.Header.MaxRecordWords)
		}
		if minSize != 3 {
			t.Errorf("%s: min record size got %d, want 3", s.File, minSize)
		}
		if !reflect.DeepEqual(dist, s.RecordDistribution) {
			t.Errorf("%s: recordDistribution mismatch\n got: %v\nwant: %v", s.File, dist, s.RecordDistribution)
		}
		if covSumCounts(dist) != s.RecordCount {
			t.Errorf("%s: recordDistribution total %d != recordCount %d", s.File, covSumCounts(dist), s.RecordCount)
		}
		for k := range dist {
			if _, ok := recordHexToName[k]; !ok {
				t.Errorf("%s: recordDistribution key %s is not a constant record", s.File, k)
			}
		}
		if dist["0x0000"] != 1 {
			t.Errorf("%s: EOF count in recordDistribution got %d, want 1", s.File, dist["0x0000"])
		}
		wantW := bbox.Right - bbox.Left
		if wantW < 0 {
			wantW = -wantW
		}
		wantH := bbox.Bottom - bbox.Top
		if wantH < 0 {
			wantH = -wantH
		}
		if s.Size.Width != wantW || s.Size.Height != wantH {
			t.Errorf("%s: size got %dx%d, want %dx%d", s.File, s.Size.Width, s.Size.Height, wantW, wantH)
		}
		if s.RecordsEndOffset+s.TrailingBytes != len(data) {
			t.Errorf("%s: recordsEndOffset+trailingBytes = %d, want %d", s.File, s.RecordsEndOffset+s.TrailingBytes, len(data))
		}
	}

	const want2doorvanTrailing = "0500e4670701fe3e0600309c018000000000043f0600309c0980000000000a3f0900309c0a8000000000133f1100"
	found2doorvan := false
	for i := range man.Samples {
		s := &man.Samples[i]
		if s.File != "testdata/2doorvan.wmf" {
			continue
		}
		found2doorvan = true
		if s.TrailingBytes != 46 {
			t.Errorf("2doorvan trailingBytes got %d, want 46", s.TrailingBytes)
		}
		data, err := os.ReadFile(filepath.FromSlash(s.File))
		if err != nil {
			t.Fatalf("read %s: %v", s.File, err)
		}
		if got := fmt.Sprintf("%x", data[s.RecordsEndOffset:]); got != want2doorvanTrailing {
			t.Errorf("2doorvan trailing bytes got %s, want %s", got, want2doorvanTrailing)
		}
	}
	if !found2doorvan {
		t.Errorf("manifest missing testdata/2doorvan.wmf sample")
	}
}

var covParserAssignRe = regexp.MustCompile("^\\s*w\\.parser\\[(META_[A-Z0-9_]+)\\]\\s*=\\s*w\\.(\\w+)")

type covGoConstDecl struct {
	value int
	line  int
	file  string
}

type covGoFuncLoc struct {
	file string
	line int
}

type covGoRegister struct {
	line int
	fn   string
}

type covGoSourceInfo struct {
	consts    map[string]covGoConstDecl
	structs   map[string]string
	funcs     map[string]covGoFuncLoc
	register  map[string]covGoRegister
	analyses  map[string]covAnalysis
	testFuncs map[string]map[string]bool
}

func covAnalyzeParseFunc(fd *ast.FuncDecl) covAnalysis {
	devs := map[string]bool{}
	writes := map[string]bool{}
	errs := map[string]bool{}
	calls := map[string]bool{}
	structs := map[string]bool{}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if inner, ok := x.X.(*ast.SelectorExpr); ok {
				if id, ok := inner.X.(*ast.Ident); ok && id.Name == "w" && (inner.Sel.Name == "device" || inner.Sel.Name == "dev") {
					devs[x.Sel.Name] = true
				}
			}
		case *ast.AssignStmt:
			for _, lhs := range x.Lhs {
				if sel, ok := lhs.(*ast.SelectorExpr); ok {
					if inner, ok := sel.X.(*ast.SelectorExpr); ok {
						if id, ok := inner.X.(*ast.Ident); ok && id.Name == "w" && inner.Sel.Name == "dc" {
							writes[sel.Sel.Name] = true
						}
					}
				}
			}
		case *ast.IncDecStmt:
			if sel, ok := x.X.(*ast.SelectorExpr); ok {
				if inner, ok := sel.X.(*ast.SelectorExpr); ok {
					if id, ok := inner.X.(*ast.Ident); ok && id.Name == "w" && inner.Sel.Name == "dc" {
						writes[sel.Sel.Name] = true
					}
				}
			}
		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				if inner, ok := sel.X.(*ast.Ident); ok && inner.Name == "w" {
					switch sel.Sel.Name {
					case "addObj", "readByte", "unreadCount", "toStretchDIB", "decodeTextString", "lookup", "getCharset":
						calls["w."+sel.Sel.Name] = true
					}
				}
				if inner, ok := sel.X.(*ast.Ident); ok && inner.Name == "errors" && sel.Sel.Name == "New" && len(x.Args) == 1 {
					if bl, ok := x.Args[0].(*ast.BasicLit); ok && bl.Kind == token.STRING {
						if s, err := strconv.Unquote(bl.Value); err == nil {
							errs[s] = true
						}
					}
				}
			}
		case *ast.Ident:
			if covMetaRecRe.MatchString(x.Name) {
				structs[x.Name] = true
			}
		}
		return true
	})
	return covAnalysis{
		Devs:    covSortedSet(devs),
		Writes:  covSortedSet(writes),
		Errs:    covSortedSet(errs),
		Calls:   covSortedSet(calls),
		Structs: covSortedSet(structs),
	}
}

func covCollectGoSources(t *testing.T) covGoSourceInfo {
	t.Helper()
	out := covGoSourceInfo{
		consts:    map[string]covGoConstDecl{},
		structs:   map[string]string{},
		funcs:     map[string]covGoFuncLoc{},
		register:  map[string]covGoRegister{},
		analyses:  map[string]covAnalysis{},
		testFuncs: map[string]map[string]bool{},
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		fn := e.Name()
		raw, err := os.ReadFile(fn)
		if err != nil {
			t.Fatalf("read %s: %v", fn, err)
		}
		f, err := parser.ParseFile(fset, fn, raw, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", fn, err)
		}
		if strings.HasSuffix(fn, "_test.go") {
			set := map[string]bool{}
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if ok && fd.Recv == nil && fd.Body != nil && strings.HasPrefix(fd.Name.Name, "Test") {
					set[fd.Name.Name] = true
				}
			}
			out.testFuncs[fn] = set
			continue
		}
		for i, line := range strings.Split(string(raw), "\n") {
			m := covParserAssignRe.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			if _, dup := out.register[m[1]]; dup {
				t.Errorf("%s:%d: duplicate parser registration for %s", fn, i+1, m[1])
			}
			out.register[m[1]] = covGoRegister{line: i + 1, fn: m[2]}
		}
		for _, d := range f.Decls {
			switch decl := d.(type) {
			case *ast.GenDecl:
				switch decl.Tok {
				case token.CONST:
					for _, spec := range decl.Specs {
						vs, ok := spec.(*ast.ValueSpec)
						if !ok {
							continue
						}
						for i, ident := range vs.Names {
							if i >= len(vs.Values) || !covMetaConstRe.MatchString(ident.Name) {
								continue
							}
							lit, ok := vs.Values[i].(*ast.BasicLit)
							if !ok || lit.Kind != token.INT {
								t.Errorf("%s: const %s is not an int literal", fn, ident.Name)
								continue
							}
							v, err := strconv.ParseInt(lit.Value, 0, 64)
							if err != nil {
								t.Errorf("%s: const %s bad value %q: %v", fn, ident.Name, lit.Value, err)
								continue
							}
							if _, dup := out.consts[ident.Name]; dup {
								t.Errorf("%s: duplicate const %s", fn, ident.Name)
							}
							out.consts[ident.Name] = covGoConstDecl{value: int(v), line: fset.Position(ident.Pos()).Line, file: fn}
						}
					}
				case token.TYPE:
					for _, spec := range decl.Specs {
						ts, ok := spec.(*ast.TypeSpec)
						if !ok {
							continue
						}
						if _, isStruct := ts.Type.(*ast.StructType); isStruct && covMetaRecRe.MatchString(ts.Name.Name) {
							out.structs[ts.Name.Name] = fn
						}
					}
				}
			case *ast.FuncDecl:
				if decl.Recv == nil || decl.Body == nil {
					continue
				}
				name := decl.Name.Name
				if strings.HasPrefix(name, "parseMETA_") {
					trimmed := strings.TrimSuffix(strings.TrimPrefix(name, "parseMETA_"), "_Record")
					recName := "META_" + trimmed
					if _, dup := out.analyses[recName]; dup {
						t.Errorf("%s: duplicate parse method for %s", fn, recName)
					}
					out.analyses[recName] = covAnalyzeParseFunc(decl)
				}
				if _, dup := out.funcs[name]; dup && strings.HasPrefix(name, "parseMETA_") {
					t.Errorf("%s: duplicate method name %s", fn, name)
				}
				out.funcs[name] = covGoFuncLoc{file: fn, line: fset.Position(decl.Pos()).Line}
			}
		}
	}
	return out
}

func TestCoverageGoAST(t *testing.T) {
	cov, _ := covLoadCoverage(t)
	man, _ := covLoadManifest(t)
	info := covCollectGoSources(t)

	if len(info.consts) != 70 {
		t.Errorf("META constants: got %d, want 70", len(info.consts))
	}
	for _, e := range covExpectedConstants {
		c, ok := info.consts[e.name]
		if !ok {
			t.Errorf("%s: constant not declared", e.name)
			continue
		}
		if c.value != e.value || c.line != e.line || c.file != "wmf.go" {
			t.Errorf("%s: const got (%d, %s:%d), want (%d, wmf.go:%d)", e.name, c.value, c.file, c.line, e.value, e.line)
		}
	}
	for name := range info.consts {
		found := false
		for _, e := range covExpectedConstants {
			if e.name == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s: unexpected constant", name)
		}
	}
	for _, r := range cov.Records {
		c, ok := info.consts[r.Name]
		if !ok {
			t.Errorf("%s: record has no declared constant", r.Name)
			continue
		}
		if c.line != r.ConstLine || c.value != int(r.Value) {
			t.Errorf("%s: record const (line %d, value %d) != ast (line %d, value %d)", r.Name, r.ConstLine, r.Value, c.line, c.value)
		}
	}

	if len(info.register) != 57 {
		t.Errorf("parser registrations: got %d, want 57", len(info.register))
	}
	if len(info.analyses) != 57 {
		t.Errorf("parseMETA methods: got %d, want 57", len(info.analyses))
	}
	wantStructs := map[string]bool{}
	for _, e := range covExpectedParsers {
		wantStructs[e.name+"_Record"] = true
		reg, ok := info.register[e.name]
		if !ok {
			t.Errorf("%s: parser not registered", e.name)
			continue
		}
		if reg.line != e.registerLine || reg.fn != e.parseFunc {
			t.Errorf("%s: registration got (line %d, func %s), want (line %d, func %s)", e.name, reg.line, reg.fn, e.registerLine, e.parseFunc)
		}
		loc, ok := info.funcs[e.parseFunc]
		if !ok {
			t.Errorf("%s: parse func %s not declared", e.name, e.parseFunc)
			continue
		}
		if loc.file != e.parseFile || loc.line != e.parseLine {
			t.Errorf("%s: parse func %s got %s:%d, want %s:%d", e.name, e.parseFunc, loc.file, loc.line, e.parseFile, e.parseLine)
		}
	}
	for name := range info.register {
		found := false
		for _, e := range covExpectedParsers {
			if e.name == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s: unexpected parser registration", name)
		}
	}
	if len(info.structs) != len(wantStructs) {
		t.Errorf("record struct types: got %d, want %d", len(info.structs), len(wantStructs))
	}
	for name := range wantStructs {
		if _, ok := info.structs[name]; !ok {
			t.Errorf("missing struct type %s", name)
		}
	}
	for name := range info.structs {
		if !wantStructs[name] {
			t.Errorf("unexpected struct type %s", name)
		}
	}

	analyzed := 0
	for i := range cov.Records {
		r := &cov.Records[i]
		if !r.ParserRegistered {
			if r.Analysis != nil {
				t.Errorf("%s: unregistered record should have nil analysis", r.Name)
			}
			continue
		}
		analyzed++
		got, ok := info.analyses[r.Name]
		if !ok {
			t.Errorf("%s: no parse method found for analysis", r.Name)
			continue
		}
		if r.Analysis == nil {
			t.Errorf("%s: json analysis is nil", r.Name)
			continue
		}
		if !reflect.DeepEqual(got, *r.Analysis) {
			t.Errorf("%s: analysis mismatch\n got: %+v\nwant: %+v", r.Name, got, *r.Analysis)
		}
		own := r.Name + "_Record"
		if !containsString(got.Structs, own) {
			t.Errorf("%s: analysis structs %v missing %s", r.Name, got.Structs, own)
		}
		for _, s := range got.Structs {
			if _, ok := info.structs[s]; !ok {
				t.Errorf("%s: analysis references undeclared struct %s", r.Name, s)
			}
		}
	}
	for i := range cov.SpecOnlyRecords {
		r := &cov.SpecOnlyRecords[i]
		if r.Analysis != nil {
			t.Errorf("%s: spec-only record should have nil analysis", r.Name)
		}
	}
	if analyzed != 57 {
		t.Errorf("analyzed registered records: got %d, want 57", analyzed)
	}

	manByFile := map[string]map[string]bool{}
	for name, tm := range man.Tests {
		if manByFile[tm.File] == nil {
			manByFile[tm.File] = map[string]bool{}
		}
		manByFile[tm.File][name] = true
		actual, ok := info.testFuncs[tm.File]
		if !ok {
			t.Errorf("manifest test %s: file %s has no tests", name, tm.File)
			continue
		}
		if !actual[name] {
			t.Errorf("manifest test %s: not found in %s", name, tm.File)
		}
	}
	for fn, wantSet := range manByFile {
		gotSet := info.testFuncs[fn]
		if len(gotSet) != len(wantSet) {
			t.Errorf("%s: test functions got %d, want %d", fn, len(gotSet), len(wantSet))
		}
		for name := range wantSet {
			if !gotSet[name] {
				t.Errorf("%s: missing test %s", fn, name)
			}
		}
		for name := range gotSet {
			if !wantSet[name] {
				t.Errorf("%s: test %s not listed in manifest", fn, name)
			}
		}
	}
}

func TestCoverageDocsPresent(t *testing.T) {
	cov, _ := covLoadCoverage(t)
	man, _ := covLoadManifest(t)

	type docExpect struct {
		path        string
		header      string
		mustContain []string
		mustLink    []string
	}
	docs := []docExpect{
		{
			path:   filepath.Join("docs", "WMF-COVERAGE.md"),
			header: "# MS-WMF 18.0 覆盖矩阵",
			mustContain: []string{
				"docs/WMF-COVERAGE.json", "schemaVersion=1", "testdata/manifest.json",
				fmt.Sprintf("生成日期：%s", cov.GeneratedAt),
				"242", "149", "13", "73", "70", "57", "3", "8", "42", "374", "346", "28",
				"0x0000", "Raster", "SVG", "knownGaps", "globalGaps",
				cov.Spec.Name, cov.Spec.Version, cov.Spec.RevisionDate,
				"部分实现", "未实现", "规范允许忽略",
			},
			mustLink: []string{
				"./WMF-COVERAGE.json", "./WMF-SPEC-TRACEABILITY.md", "./WMF-COMPLETE-SUPPORT-ROADMAP.md", "../testdata/manifest.json",
			},
		},
		{
			path:   filepath.Join("docs", "WMF-SPEC-TRACEABILITY.md"),
			header: "# MS-WMF 18.0 规范反向追踪",
			mustContain: []string{
				"docs/WMF-COVERAGE.json", "schemaVersion=1", "testdata/manifest.json",
				fmt.Sprintf("生成日期：%s", cov.GeneratedAt),
				"242", "149", "73", "70", "57", "3", "58",
				"TestCoverageGoAST", "TestCoverageDocsPresent", "TestCoverageManifest",
				"go test ./... -count=1",
				cov.Spec.Name, cov.Spec.Version, cov.Spec.RevisionDate,
				"coverage_test.go", "WMF-COVERAGE.md",
			},
			mustLink: []string{
				"./WMF-COVERAGE.json", "./WMF-COVERAGE.md", "./WMF-COMPLETE-SUPPORT-ROADMAP.md", "../testdata/manifest.json", "../coverage_test.go",
			},
		},
	}

	seen := map[string]bool{}
	for _, doc := range docs {
		raw, err := os.ReadFile(doc.path)
		if err != nil {
			t.Errorf("%s: read: %v", doc.path, err)
			continue
		}
		if len(raw) == 0 {
			t.Errorf("%s: empty", doc.path)
			continue
		}
		covCheckTextFile(t, doc.path, raw)
		text := string(raw)
		lines := strings.Split(text, "\n")
		if lines[0] != doc.header {
			t.Errorf("%s: first line got %q, want %q", doc.path, lines[0], doc.header)
		}
		if !strings.Contains(text, "自动生成") {
			t.Errorf("%s: missing generated notice", doc.path)
		}
		for _, want := range doc.mustContain {
			if !strings.Contains(text, want) {
				t.Errorf("%s: missing text %q", doc.path, want)
			}
		}
		for _, want := range doc.mustLink {
			if !strings.Contains(text, "]("+want+")") {
				t.Errorf("%s: missing link target %q", doc.path, want)
			}
		}
		for _, link := range []string{"./WMF-COVERAGE.json", "../testdata/manifest.json"} {
			target := link
			if strings.HasPrefix(link, "./") {
				target = filepath.Join("docs", link[2:])
			} else if strings.HasPrefix(link, "../") {
				target = link[3:]
			}
			if _, err := os.Stat(target); err != nil {
				t.Errorf("%s: relative link target %s: %v", doc.path, target, err)
			}
		}
		seen[doc.path] = true
		if doc.path == filepath.Join("docs", "WMF-COVERAGE.md") {
			required := []string{
				"`" + cov.Records[0].Name + "`",
				"`" + cov.Records[len(cov.Records)-1].Name + "`",
				"`" + cov.SpecOnlyRecords[0].Name + "`",
				"`" + cov.SpecOnlyRecords[len(cov.SpecOnlyRecords)-1].Name + "`",
			}
			for _, v := range cov.Records {
				for i := range v.Variants {
					required = append(required, v.Variants[i].Section)
				}
			}
			for _, n := range cov.SpecToc {
				if n.Kind == "escape-subrecord" && n.Section != nil {
					required = append(required, *n.Section)
				}
			}
			for _, want := range required {
				if !strings.Contains(text, want) {
					t.Errorf("%s: missing entry %q", doc.path, want)
				}
			}
			for i := range cov.Records {
				if !strings.Contains(text, "`"+cov.Records[i].Name+"` | "+cov.Records[i].Hex) {
					t.Errorf("%s: missing record row for %s", doc.path, cov.Records[i].Name)
					break
				}
			}
			for _, g := range cov.GlobalGaps {
				if !strings.Contains(text, g.Description) {
					t.Errorf("%s: missing global gap %s", doc.path, g.ID)
				}
			}
		}
		if doc.path == filepath.Join("docs", "WMF-SPEC-TRACEABILITY.md") {
			for i := range cov.Records {
				r := &cov.Records[i]
				if !strings.Contains(text, "`"+r.Name+"`") {
					t.Errorf("%s: missing record %s", doc.path, r.Name)
				}
				if r.ParserRegistered && !strings.Contains(text, "`"+r.Name+"` | "+r.Hex) {
					t.Errorf("%s: missing constant row for %s", doc.path, r.Name)
					break
				}
				if r.ParserRegistered && !strings.Contains(text, "`"+*r.ParseFunc+"`") {
					t.Errorf("%s: missing parse func %s", doc.path, *r.ParseFunc)
					break
				}
				if r.Analysis != nil && !strings.Contains(text, "`"+r.Name+"` | `"+*r.ParseFunc+"`") {
					t.Errorf("%s: missing analysis row for %s", doc.path, r.Name)
					break
				}
			}
			for i := range cov.SpecOnlyRecords {
				if !strings.Contains(text, "`"+cov.SpecOnlyRecords[i].Name+"`") {
					t.Errorf("%s: missing spec-only record %s", doc.path, cov.SpecOnlyRecords[i].Name)
				}
			}
			for i := range man.Samples {
				if !strings.Contains(text, man.Samples[i].SHA256) {
					t.Errorf("%s: missing sample sha256 %s", doc.path, man.Samples[i].File)
				}
			}
			for i := range cov.SpecToc {
				n := cov.SpecToc[i]
				if n.CoveredBy != nil && n.Kind == "record" && !strings.Contains(text, " `"+*n.CoveredBy+"` | [") {
					t.Errorf("%s: missing toc row for %s", doc.path, *n.CoveredBy)
					break
				}
			}
		}
	}
	if len(seen) != len(docs) {
		t.Errorf("verified docs: got %d, want %d", len(seen), len(docs))
	}
}

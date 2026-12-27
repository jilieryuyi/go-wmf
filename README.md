# go-wmf

**go-wmf** 是一个使用 Go 语言实现的 Windows Metafile（WMF）解析与回放引擎，支持标准 WMF 和 Placeable WMF 文件。

## 特性

- **纯 Go 实现**：WMF 文件头、记录解析、图形处理和栅格回放均由 Go 实现，不依赖 cgo、C/C++ 代码或本地动态库。
- **WMF 记录解析**：读取 WMF 文件头并解析支持的图形、文本、对象、状态和位图记录。
- **栅格图像输出**：内置软件栅格设备，可将 WMF 回放为标准 Go `image.Image`。
- **文本与位图处理**：支持常见字符集文本解码及嵌入式 DIB 位图解码。
- **跨平台**：无需平台专属原生组件，可在 Go 支持的平台上构建。

## 安装

```bash
go get github.com/jilieryuyi/go-wmf
```

## 解析 WMF

```go
package main

import (
    "fmt"
    "os"

    wmf "github.com/jilieryuyi/go-wmf"
)

func main() {
    data, err := os.ReadFile("sample.wmf")
    if err != nil {
        panic(err)
    }

    doc, err := wmf.NewWMF(data)
    if err != nil {
        panic(err)
    }

    fmt.Println(doc.Text())
}
```

## 转换为 SVG 矢量图

```go
package main

import (
    "os"

    wmf "github.com/jilieryuyi/go-wmf"
)

func main() {
    data, err := os.ReadFile("sample.wmf")
    if err != nil { panic(err) }

    svg, err := wmf.RenderToSVG(data, 1024, 1024)
    if err != nil { panic(err) }

    if err := os.WriteFile("output.svg", svg, 0644); err != nil {
        panic(err)
    }
}
```

`RenderToSVG` 返回 SVG XML 字节；宽、高参数用于限制输出尺寸。SVG 后端以矢量路径输出常见图形记录，嵌入式 DIB 位图会作为 PNG 图像嵌入 SVG，因此包含位图的文件并非所有内容都保持矢量。

## 转换为栅格图像

```go
package main

import (
    "image/png"
    "os"

    wmf "github.com/jilieryuyi/go-wmf"
)

func main() {
    data, err := os.ReadFile("sample.wmf")
    if err != nil {
        panic(err)
    }

    img, err := wmf.RenderToImage(data, 1024, 1024)
    if err != nil {
        panic(err)
    }

    out, err := os.Create("output.png")
    if err != nil {
        panic(err)
    }
    defer out.Close()

    if err := png.Encode(out, img); err != nil {
        panic(err)
    }
}
```

## 支持范围

- 标准 WMF 与 Placeable WMF 文件头
- 常见图形记录：线段、多段线、多边形、矩形、圆角矩形、椭圆、圆弧、弦形、饼形和像素
- 常见绘图状态、画笔、画刷及字体对象
- 文本记录与常见字符集转换
- PATBLT、DIBSTRETCHBLT、DIBBITBLT 和嵌入式 DIB 位图
- 文本提取及软件栅格回放

对尚未实现的记录，解析器会按记录边界跳过或采用相应的简化处理；复杂图案画刷、部分光栅操作和完整字体度量仍有实现限制。

规范覆盖基线（MS-WMF 18.0，生成日期 2026-12-27）：

- 规范目录 242 节点；2.3 记录页 73 条（70 个常量记录 + 3 个规范专有记录）。
- 已声明 META 常量 70 个，其中 49 个已注册 parser；`META_EOF` 由 `parseRecords` 特判。
- 记录状态：部分实现 52、未实现 20、规范允许忽略 1（`META_SETRELABS`）；**无“完整支持”条目**。
- 已知差距 149 条（记录级）+ 13 条（跨记录级），按 P1–P9 路线图跟踪。

覆盖矩阵与追踪文档（由 [`docs/WMF-COVERAGE.json`](docs/WMF-COVERAGE.json) 生成并校验）：

- [覆盖矩阵](docs/WMF-COVERAGE.md)
- [规范反向追踪](docs/WMF-SPEC-TRACEABILITY.md)
- [完整支持路线图](docs/WMF-COMPLETE-SUPPORT-ROADMAP.md)
- [离线样本清单](testdata/manifest.json)

## English

**go-wmf** is a Go implementation of a Windows Metafile (WMF) parsing and playback engine. It supports standard WMF and Placeable WMF files.

### Features

- **Pure Go implementation**: WMF headers, record parsing, drawing operations, and raster playback are implemented in Go, without cgo, C/C++, or native shared libraries.
- **WMF record parsing**: Reads WMF headers and parses supported graphics, text, object, state, and bitmap records.
- **Raster image output**: Includes a software raster device that replays WMF content into a standard Go `image.Image`.
- **Text and bitmap support**: Supports common text encodings and embedded DIB bitmap decoding.
- **Cross-platform**: Builds on Go-supported platforms without platform-specific native components.

### Installation

```bash
go get github.com/jilieryuyi/go-wmf
```

### Parse a WMF file

```go
package main

import (
    "fmt"
    "os"

    wmf "github.com/jilieryuyi/go-wmf"
)

func main() {
    data, err := os.ReadFile("sample.wmf")
    if err != nil {
        panic(err)
    }

    doc, err := wmf.NewWMF(data)
    if err != nil {
        panic(err)
    }

    fmt.Println(doc.Text())
}
```

### Convert to SVG

```go
package main

import (
    "os"

    wmf "github.com/jilieryuyi/go-wmf"
)

func main() {
    data, err := os.ReadFile("sample.wmf")
    if err != nil { panic(err) }

    svg, err := wmf.RenderToSVG(data, 1024, 1024)
    if err != nil { panic(err) }

    if err := os.WriteFile("output.svg", svg, 0644); err != nil {
        panic(err)
    }
}
```

`RenderToSVG` returns SVG XML bytes; the width and height arguments cap the output dimensions. Common drawing records are emitted as vector paths. Embedded DIB bitmaps are embedded as PNG images, so files containing bitmaps are not entirely vector-based.

### Convert to a raster image

```go
package main

import (
    "image/png"
    "os"

    wmf "github.com/jilieryuyi/go-wmf"
)

func main() {
    data, err := os.ReadFile("sample.wmf")
    if err != nil {
        panic(err)
    }

    img, err := wmf.RenderToImage(data, 1024, 1024)
    if err != nil {
        panic(err)
    }

    out, err := os.Create("output.png")
    if err != nil {
        panic(err)
    }
    defer out.Close()

    if err := png.Encode(out, img); err != nil {
        panic(err)
    }
}
```

### Supported areas

- Standard WMF and Placeable WMF headers
- Common drawing records, including lines, polylines, polygons, rectangles, rounded rectangles, ellipses, arcs, chords, pies, and pixels
- Common drawing states, pen, brush, and font objects
- Text records and common character-set conversions
- PATBLT, DIBSTRETCHBLT, DIBBITBLT, and embedded DIB bitmaps
- Text extraction and software raster playback

Unsupported records are skipped at their record boundaries or handled with simplified behavior. Advanced pattern brushes, some raster operations, and full font metrics remain limited.

Spec coverage baseline (MS-WMF 18.0, generated 2026-12-27):

- Spec table of contents: 242 nodes; 73 record pages in section 2.3 (70 constant records + 3 spec-only records).
- 70 declared META constants, 49 with a registered parser; `META_EOF` is special-cased in `parseRecords`.
- Record status: partially implemented 52, unimplemented 20, ignored as allowed by spec 1 (`META_SETRELABS`); **no record is marked fully supported**.
- 149 record-level known gaps + 13 cross-record gaps, tracked across the P1–P9 roadmap.

Coverage and traceability documents (generated from and validated against [`docs/WMF-COVERAGE.json`](docs/WMF-COVERAGE.json)):

- [Coverage matrix](docs/WMF-COVERAGE.md)
- [Spec traceability](docs/WMF-SPEC-TRACEABILITY.md)
- [Complete support roadmap](docs/WMF-COMPLETE-SUPPORT-ROADMAP.md)
- [Sample manifest](testdata/manifest.json)

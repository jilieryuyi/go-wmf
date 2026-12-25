# go-wmf

**go-wmf** 是一个使用 Go 语言原生实现的 Windows Metafile（WMF）解析引擎，支持标准 WMF 与 Placeable WMF 文件。

## 特性

- **纯 Go 实现**：解析、记录处理和栅格回放逻辑均由 Go 编写，不依赖 C/C++ 代码、cgo 或本地动态库。
- **WMF 记录解析**：读取 WMF 文件头并解析支持的图形、文本、对象、状态和位图记录。
- **图形回放**：提供可扩展的绘制设备接口，以及内置的软件栅格设备。
- **文本与位图处理**：支持常见字符集文本解码及嵌入式 DIB 位图解码。
- **跨平台**：无需平台专属原生组件，可在 Go 支持的平台上构建。

本项目的 WMF 解析与回放引擎由 Go 实现。当前字符集转换和 BMP/DIB 辅助处理使用纯 Go 的 Go modules；不使用 cgo 或原生 C/C++ 依赖。

## 安装

```bash
go get github.com/jilieryuyi/go-wmf
```

## 快速开始

```go
package main

import (
    "fmt"
    "os"

    "github.com/jilieryuyi/go-wmf"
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

## 栅格回放

```go
img, err := wmf.RenderToImage(data, 1024, 1024)
if err != nil {
    panic(err)
}
if img != nil {
    // img 是标准库 image.Image，可交给 image/png 等包编码。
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

## English

**go-wmf** is a native Go implementation of a Windows Metafile (WMF) parsing engine. It supports standard WMF and Placeable WMF files.

### Features

- **Pure Go implementation**: Parsing, record processing, and raster playback are implemented in Go, without C/C++, cgo, or native shared libraries.
- **WMF record parsing**: Reads WMF headers and parses supported graphics, text, object, state, and bitmap records.
- **Graphic playback**: Provides an extensible device interface and a built-in software raster device.
- **Text and bitmap support**: Supports common text encodings and embedded DIB bitmap decoding.
- **Cross-platform**: Builds on Go-supported platforms without platform-specific native components.

The WMF parsing and playback engine is implemented in Go. Character-set conversion and BMP/DIB helpers currently use pure-Go Go modules; no cgo or native C/C++ dependencies are used.

### Installation

```bash
go get github.com/jilieryuyi/go-wmf
```

### Quick start

```go
package main

import (
    "fmt"
    "os"

    "github.com/jilieryuyi/go-wmf"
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

### Supported areas

- Standard WMF and Placeable WMF headers
- Common drawing records, including lines, polylines, polygons, rectangles, ellipses, arcs, chords, pies, and pixels
- Common drawing states, pen, brush, and font objects
- Text records and common character-set conversions
- PATBLT, DIBSTRETCHBLT, DIBBITBLT, and embedded DIB bitmaps
- Text extraction and software raster playback

Unsupported records are skipped at their record boundaries or handled with simplified behavior. Advanced pattern brushes, some raster operations, and full font metrics remain limited.

# MS-WMF 18.0 规范反向追踪

> 本文档由 [`docs/WMF-COVERAGE.json`](./WMF-COVERAGE.json) 自动生成（生成日期：2026-12-27，schemaVersion=1）；
> 请勿手工编辑。覆盖矩阵见 [`WMF-COVERAGE.md`](./WMF-COVERAGE.md)，
> 推进计划见 [`WMF-COMPLETE-SUPPORT-ROADMAP.md`](./WMF-COMPLETE-SUPPORT-ROADMAP.md)，离线样本见 [`testdata/manifest.json`](../testdata/manifest.json)。

| 规范 | 版本 | 修订日期 | 目录节点 | 记录页 | 常量 | 已注册 parser | 规范专有记录 |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| MS-WMF: Windows Metafile Format | 18.0 | 2024-04-23 | 242 | 73 | 70 | 57 | 3 |

## 1. 常量 ↔ parser ↔ 注册行 ↔ 声明位置（70 个常量）

| 常量 | 值 | 常量行 | Section | 类别 | 状态 | Parser 注册行 | parse 函数 | 声明位置 | AST 分析 | 后端(R/S) | 测试 |
| --- | --- | ---: | --- | --- | --- | ---: | --- | --- | --- | --- | ---: |
| `META_EOF` | 0x0000 | 19 | 2.3.2.1 | 文件结构 | 部分实现 | — | 特判 | wmf.go:2461 | — | 不适用/不适用 | 7 |
| `META_REALIZEPALETTE` | 0x0035 | 20 | 2.3.5.8 | 调色板 | 未实现 | — | — | — | — | 不适用/不适用 | 0 |
| `META_SETPALENTRIES` | 0x0037 | 21 | 2.3.5.19 | 调色板 | 未实现 | — | — | — | — | 不适用/不适用 | 0 |
| `META_SETBKMODE` | 0x0102 | 22 | 2.3.5.15 | DC 与映射 | 部分实现 | 406 | `parseMETA_SETBKMODE_Record` | wmf.go:666 | devs=0 writes=1 errs=1 calls=0 structs=1 | 忽略/忽略 | 7 |
| `META_SETMAPMODE` | 0x0103 | 23 | 2.3.5.17 | DC 与映射 | 部分实现 | 430 | `parseMETA_SETMAPMODE_Record` | wmf.go:1322 | devs=0 writes=0 errs=0 calls=0 structs=1 | 忽略/忽略 | 2 |
| `META_SETROP2` | 0x0104 | 24 | 2.3.5.22 | 光栅运算 | 部分实现 | 437 | `parseMETA_SETROP2_Record` | wmf.go:1397 | devs=0 writes=0 errs=0 calls=0 structs=1 | 忽略/忽略 | 2 |
| `META_SETRELABS` | 0x0105 | 25 | 2.3.5.21 | 元数据/保留项 | 规范允许忽略 | — | — | — | — | 忽略/忽略 | 0 |
| `META_SETPOLYFILLMODE` | 0x0106 | 26 | 2.3.5.20 | DC 与映射 | 部分实现 | 438 | `parseMETA_SETPOLYFILLMODE_Record` | wmf.go:1439 | devs=0 writes=1 errs=0 calls=0 structs=1 | 支持/支持 | 3 |
| `META_SETSTRETCHBLTMODE` | 0x0107 | 27 | 2.3.5.23 | 光栅运算 | 部分实现 | 433 | `parseMETA_SETSTRETCHBLTMODE_Record` | wmf.go:1353 | devs=0 writes=0 errs=0 calls=0 structs=1 | 忽略/忽略 | 2 |
| `META_SETTEXTCHAREXTRA` | 0x0108 | 28 | 2.3.5.25 | DC 与映射 | 部分实现 | 419 | `parseMETA_SETTEXTCHAREXTRA_Record` | wmf.go:914 | devs=0 writes=0 errs=0 calls=0 structs=1 | 忽略/忽略 | 0 |
| `META_RESTOREDC` | 0x0127 | 29 | 2.3.5.10 | DC 栈 | 部分实现 | 443 | `parseMETA_RESTOREDC_Record` | wmf.go:1542 | devs=0 writes=0 errs=0 calls=0 structs=1 | 支持/支持 | 2 |
| `META_RESIZEPALETTE` | 0x0139 | 30 | 2.3.5.9 | 调色板 | 未实现 | — | — | — | — | 不适用/不适用 | 0 |
| `META_DIBCREATEPATTERNBRUSH` | 0x0142 | 31 | 2.3.4.8 | 画笔/画刷 | 未实现 | — | — | — | — | 不适用/不适用 | 0 |
| `META_SETLAYOUT` | 0x0149 | 32 | 2.3.5.16 | DC 与映射 | 未实现 | — | — | — | — | 不适用/不适用 | 0 |
| `META_SETBKCOLOR` | 0x0201 | 33 | 2.3.5.14 | DC 与映射 | 部分实现 | 407 | `parseMETA_SETBKCOLOR_Record` | wmf.go:721 | devs=0 writes=1 errs=0 calls=0 structs=1 | 降级/降级 | 7 |
| `META_SETTEXTCOLOR` | 0x0209 | 34 | 2.3.5.26 | DC 与映射 | 部分实现 | 424 | `parseMETA_SETTEXTCOLOR_Record` | wmf.go:1108 | devs=0 writes=1 errs=0 calls=0 structs=1 | 支持/支持 | 7 |
| `META_OFFSETVIEWPORTORG` | 0x0211 | 35 | 2.3.5.6 | DC 与映射 | 部分实现 | 451 | `parseMETA_OFFSETVIEWPORTORG_Record` | wmf.go:1780 | devs=0 writes=2 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_LINETO` | 0x0213 | 36 | 2.3.3.10 | 几何 | 部分实现 | 457 | `parseMETA_LINETO_Record` | wmf.go:2076 | devs=1 writes=2 errs=0 calls=0 structs=1 | 降级/降级 | 2 |
| `META_MOVETO` | 0x0214 | 37 | 2.3.5.4 | DC 与映射 | 部分实现 | 425 | `parseMETA_MOVETO_Record` | wmf.go:1130 | devs=0 writes=2 errs=0 calls=0 structs=1 | 降级/降级 | 2 |
| `META_OFFSETCLIPRGN` | 0x0220 | 38 | 2.3.5.5 | Region/Clip | 部分实现 | 583 | `parseMETA_OFFSETCLIPRGN_Record` | p4_region.go:600 | devs=0 writes=0 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_FILLREGION` | 0x0228 | 39 | 2.3.3.6 | Region/Clip | 部分实现 | 584 | `parseMETA_FILLREGION_Record` | p4_region.go:618 | devs=1 writes=0 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_SETMAPPERFLAGS` | 0x0231 | 40 | 2.3.5.18 | DC 与映射 | 未实现 | — | — | — | — | 不适用/不适用 | 0 |
| `META_SELECTPALETTE` | 0x0234 | 41 | 2.3.4.11 | 对象管理 | 部分实现 | 468 | `parseMETA_SELECTPALETTE_Record` | records_draw.go:156 | devs=0 writes=1 errs=0 calls=0 structs=2 | 忽略/忽略 | 0 |
| `META_POLYGON` | 0x0324 | 42 | 2.3.3.15 | 几何 | 部分实现 | 444 | `parseMETA_POLYGON_Record` | wmf.go:1571 | devs=1 writes=0 errs=0 calls=0 structs=1 | 降级/降级 | 2 |
| `META_POLYLINE` | 0x0325 | 43 | 2.3.3.14 | 几何 | 部分实现 | 446 | `parseMETA_POLYLINE_Record` | wmf.go:1648 | devs=1 writes=0 errs=0 calls=0 structs=1 | 降级/支持 | 2 |
| `META_SETTEXTJUSTIFICATION` | 0x020A | 44 | 2.3.5.27 | DC 与映射 | 部分实现 | 471 | `parseMETA_SETTEXTJUSTIFICATION_Record` | records_draw.go:231 | devs=0 writes=2 errs=0 calls=0 structs=1 | 忽略/忽略 | 0 |
| `META_SETWINDOWORG` | 0x020B | 45 | 2.3.5.31 | DC 与映射 | 部分实现 | 409 | `parseMETA_SETWINDOWORG_Record` | wmf.go:807 | devs=0 writes=2 errs=0 calls=0 structs=1 | 支持/支持 | 13 |
| `META_SETWINDOWEXT` | 0x020C | 46 | 2.3.5.30 | DC 与映射 | 部分实现 | 410 | `parseMETA_SETWINDOWEXT_Record` | wmf.go:830 | devs=0 writes=2 errs=0 calls=0 structs=1 | 支持/支持 | 13 |
| `META_SETVIEWPORTORG` | 0x020D | 47 | 2.3.5.29 | DC 与映射 | 部分实现 | 448 | `parseMETA_SETVIEWPORTORG_Record` | wmf.go:1721 | devs=0 writes=2 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_SETVIEWPORTEXT` | 0x020E | 48 | 2.3.5.28 | DC 与映射 | 部分实现 | 449 | `parseMETA_SETVIEWPORTEXT_Record` | wmf.go:1740 | devs=0 writes=4 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_OFFSETWINDOWORG` | 0x020F | 49 | 2.3.5.7 | DC 与映射 | 部分实现 | 450 | `parseMETA_OFFSETWINDOWORG_Record` | wmf.go:1761 | devs=0 writes=2 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_SCALEWINDOWEXT` | 0x0410 | 50 | 2.3.5.13 | DC 与映射 | 部分实现 | 452 | `parseMETA_SCALEWINDOWEXT_Record` | wmf.go:1802 | devs=0 writes=2 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_SCALEVIEWPORTEXT` | 0x0412 | 51 | 2.3.5.12 | DC 与映射 | 部分实现 | 453 | `parseMETA_SCALEVIEWPORTEXT_Record` | wmf.go:1842 | devs=0 writes=4 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_EXCLUDECLIPRECT` | 0x0415 | 52 | 2.3.5.2 | Region/Clip | 部分实现 | 470 | `parseMETA_EXCLUDECLIPRECT_Record` | records_draw.go:213 | devs=0 writes=0 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_INTERSECTCLIPRECT` | 0x0416 | 53 | 2.3.5.3 | Region/Clip | 部分实现 | 469 | `parseMETA_INTERSECTCLIPRECT_Record` | records_draw.go:191 | devs=0 writes=0 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_ELLIPSE` | 0x0418 | 54 | 2.3.3.3 | 几何 | 部分实现 | 445 | `parseMETA_ELLIPSE_Record` | wmf.go:1628 | devs=1 writes=0 errs=0 calls=0 structs=1 | 降级/支持 | 2 |
| `META_FLOODFILL` | 0x0419 | 55 | 2.3.3.7 | 几何 | 部分实现 | 454 | `parseMETA_FLOODFILL_Record` | wmf.go:1880 | devs=1 writes=0 errs=0 calls=0 structs=1 | 支持/未接入 | 0 |
| `META_FRAMEREGION` | 0x0429 | 56 | 2.3.3.8 | Region/Clip | 部分实现 | 585 | `parseMETA_FRAMEREGION_Record` | p4_region.go:648 | devs=1 writes=0 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_ANIMATEPALETTE` | 0x0436 | 57 | 2.3.5.1 | 调色板 | 未实现 | — | — | — | — | 不适用/不适用 | 0 |
| `META_TEXTOUT` | 0x0521 | 58 | 2.3.3.20 | 文本 | 部分实现 | 422 | `parseMETA_TEXTOUT_Record` | records_draw.go:465 | devs=1 writes=0 errs=0 calls=0 structs=2 | 降级/降级 | 1 |
| `META_POLYPOLYGON` | 0x0538 | 59 | 2.3.3.16 | 几何 | 部分实现 | 456 | `parseMETA_POLYPOLYGON_Record` | wmf.go:1994 | devs=1 writes=0 errs=0 calls=0 structs=1 | 降级/降级 | 0 |
| `META_EXTFLOODFILL` | 0x0548 | 60 | 2.3.3.4 | 几何 | 部分实现 | 586 | `parseMETA_EXTFLOODFILL_Record` | p4_region.go:678 | devs=1 writes=0 errs=0 calls=0 structs=1 | 支持/未接入 | 0 |
| `META_RECTANGLE` | 0x041B | 61 | 2.3.3.17 | 几何 | 部分实现 | 447 | `parseMETA_RECTANGLE_Record` | wmf.go:1701 | devs=1 writes=0 errs=0 calls=0 structs=1 | 降级/降级 | 6 |
| `META_SETPIXEL` | 0x041F | 62 | 2.3.3.19 | 几何 | 部分实现 | 464 | `parseMETA_SETPIXEL_Record` | records_draw.go:118 | devs=1 writes=0 errs=0 calls=0 structs=1 | 降级/降级 | 1 |
| `META_ROUNDRECT` | 0x061C | 63 | 2.3.3.18 | 几何 | 部分实现 | 463 | `parseMETA_ROUNDRECT_Record` | records_draw.go:99 | devs=1 writes=0 errs=0 calls=0 structs=1 | 降级/支持 | 1 |
| `META_PATBLT` | 0x061D | 64 | 2.3.3.12 | 位图/DIB | 部分实现 | 465 | `parseMETA_PATBLT_Record` | records_draw.go:139 | devs=1 writes=0 errs=0 calls=0 structs=1 | 降级/降级 | 1 |
| `META_SAVEDC` | 0x001E | 65 | 2.3.5.11 | DC 栈 | 部分实现 | 429 | `parseMETA_SAVEDC_Record` | wmf.go:1296 | devs=0 writes=0 errs=0 calls=0 structs=1 | 支持/支持 | 2 |
| `META_PIE` | 0x081A | 66 | 2.3.3.13 | 几何 | 部分实现 | 462 | `parseMETA_PIE_Record` | records_draw.go:77 | devs=1 writes=0 errs=0 calls=0 structs=1 | 降级/支持 | 1 |
| `META_STRETCHBLT` | 0x0B23 | 67 | 2.3.1.5 | 位图/DIB | 未实现 | — | — | — | — | 不适用/不适用 | 0 |
| `META_ESCAPE` | 0x0626 | 68 | 2.3.6.1 | Escape/扩展 | 部分实现 | 415 | `parseMETA_ESCAPE_Record` | wmf.go:857 | devs=0 writes=0 errs=0 calls=0 structs=1 | 忽略/忽略 | 7 |
| `META_INVERTREGION` | 0x012A | 69 | 2.3.3.9 | Region/Clip | 部分实现 | 587 | `parseMETA_INVERTREGION_Record` | p4_region.go:701 | devs=1 writes=0 errs=0 calls=0 structs=1 | 支持/未接入 | 0 |
| `META_PAINTREGION` | 0x012B | 70 | 2.3.3.11 | Region/Clip | 部分实现 | 588 | `parseMETA_PAINTREGION_Record` | p4_region.go:724 | devs=1 writes=0 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_SELECTCLIPREGION` | 0x012C | 71 | 2.3.4.9 | 对象管理 | 部分实现 | 589 | `parseMETA_SELECTCLIPREGION_Record` | p4_region.go:747 | devs=0 writes=1 errs=0 calls=0 structs=1 | 支持/支持 | 0 |
| `META_SELECTOBJECT` | 0x012D | 72 | 2.3.4.10 | 对象管理 | 部分实现 | 427 | `parseMETA_SELECTOBJECT_Record` | wmf.go:1206 | devs=0 writes=3 errs=0 calls=0 structs=4 | 支持/支持 | 13 |
| `META_SETTEXTALIGN` | 0x012E | 73 | 2.3.5.24 | DC 与映射 | 部分实现 | 408 | `parseMETA_SETTEXTALIGN_Record` | wmf.go:745 | devs=0 writes=3 errs=0 calls=0 structs=1 | 降级/降级 | 5 |
| `META_ARC` | 0x0817 | 74 | 2.3.3.1 | 几何 | 部分实现 | 460 | `parseMETA_ARC_Record` | records_draw.go:29 | devs=1 writes=0 errs=0 calls=0 structs=1 | 降级/支持 | 1 |
| `META_CHORD` | 0x0830 | 75 | 2.3.3.2 | 几何 | 部分实现 | 461 | `parseMETA_CHORD_Record` | records_draw.go:53 | devs=1 writes=0 errs=0 calls=0 structs=1 | 降级/支持 | 1 |
| `META_BITBLT` | 0x0922 | 76 | 2.3.1.1 | 位图/DIB | 未实现 | — | — | — | — | 不适用/不适用 | 0 |
| `META_EXTTEXTOUT` | 0x0A32 | 77 | 2.3.3.5 | 文本 | 部分实现 | 421 | `parseMETA_EXTTEXTOUT_Record` | wmf.go:975 | devs=1 writes=0 errs=0 calls=1 structs=1 | 降级/降级 | 5 |
| `META_SETDIBTODEV` | 0x0D33 | 78 | 2.3.1.4 | 位图/DIB | 未实现 | — | — | — | — | 不适用/不适用 | 0 |
| `META_DIBBITBLT` | 0x0940 | 79 | 2.3.1.2 | 位图/DIB | 部分实现 | 467 | `parseMETA_DIBBITBLT_Record` | records_draw.go:367 | devs=2 writes=0 errs=0 calls=0 structs=2 | 降级/降级 | 0 |
| `META_DIBSTRETCHBLT` | 0x0B41 | 80 | 2.3.1.3 | 位图/DIB | 部分实现 | 466 | `parseMETA_DIBSTRETCHBLT_Record` | records_draw.go:275 | devs=2 writes=0 errs=0 calls=0 structs=2 | 降级/降级 | 0 |
| `META_STRETCHDIB` | 0x0F43 | 81 | 2.3.1.6 | 位图/DIB | 部分实现 | 458 | `parseMETA_STRETCHDIB_Record` | wmf.go:2239 | devs=1 writes=0 errs=1 calls=1 structs=1 | 支持/支持 | 0 |
| `META_DELETEOBJECT` | 0x01F0 | 82 | 2.3.4.7 | 对象管理 | 部分实现 | 428 | `parseMETA_DELETEOBJECT_Record` | wmf.go:1259 | devs=0 writes=0 errs=0 calls=0 structs=1 | 支持/支持 | 7 |
| `META_CREATEPALETTE` | 0x00F7 | 83 | 2.3.4.3 | 对象管理 | 部分实现 | 455 | `parseMETA_CREATEPALETTE_Record` | wmf.go:1931 | devs=0 writes=0 errs=0 calls=1 structs=1 | 忽略/忽略 | 0 |
| `META_CREATEPATTERNBRUSH` | 0x01F9 | 84 | 2.3.4.4 | 画笔/画刷 | 未实现 | — | — | — | — | 不适用/不适用 | 0 |
| `META_CREATEPENINDIRECT` | 0x02FA | 85 | 2.3.4.5 | 画笔/画刷 | 部分实现 | 440 | `parseMETA_CREATEPENINDIRECT_Record` | wmf.go:1512 | devs=0 writes=1 errs=0 calls=1 structs=1 | 支持/支持 | 5 |
| `META_CREATEFONTINDIRECT` | 0x02FB | 86 | 2.3.4.2 | 对象管理 | 部分实现 | 426 | `parseMETA_CREATEFONTINDIRECT_Record` | wmf.go:1181 | devs=0 writes=1 errs=0 calls=1 structs=1 | 支持/支持 | 5 |
| `META_CREATEBRUSHINDIRECT` | 0x02FC | 87 | 2.3.4.1 | 画笔/画刷 | 部分实现 | 439 | `parseMETA_CREATEBRUSHINDIRECT_Record` | wmf.go:1486 | devs=0 writes=1 errs=0 calls=1 structs=1 | 支持/支持 | 3 |
| `META_CREATEREGION` | 0x06FF | 88 | 2.3.4.6 | 对象管理 | 部分实现 | 590 | `parseMETA_CREATEREGION_Record` | p4_region.go:777 | devs=0 writes=0 errs=0 calls=1 structs=1 | 支持/支持 | 0 |

## 2. 未注册 parser 的常量（13 个）

| 常量 | Section | 状态 | 状态依据 | 解析备注 | 后端(R/S) |
| --- | --- | --- | --- | --- | --- |
| `META_EOF` | 2.3.2.1 | 部分实现 | 常量已声明；parseRecords (wmf.go:2461) 以 record.RecordFunction == META_EOF 直接 break，未注册 parser；未校验 RecordSize==3 与尾随字节。 | parseRecords 内 `record.RecordFunction == META_EOF` 特判 break | 不适用/不适用 |
| `META_REALIZEPALETTE` | 2.3.5.8 | 未实现 | 常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。 | — | 不适用/不适用 |
| `META_SETPALENTRIES` | 2.3.5.19 | 未实现 | 常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。 | — | 不适用/不适用 |
| `META_SETRELABS` | 2.3.5.21 | 规范允许忽略 | 规范 2.3.5.21 META_SETRELABS Record 摘要：The META_SETRELABS Record is reserved and not supported.；源码声明常量但未注册 parser，记录流走通用跳过路径；仍需按 P1 安全边界解析并测试。 | — | 忽略/忽略 |
| `META_RESIZEPALETTE` | 2.3.5.9 | 未实现 | 常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。 | — | 不适用/不适用 |
| `META_DIBCREATEPATTERNBRUSH` | 2.3.4.8 | 未实现 | 常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。 | — | 不适用/不适用 |
| `META_SETLAYOUT` | 2.3.5.16 | 未实现 | 常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。 | — | 不适用/不适用 |
| `META_SETMAPPERFLAGS` | 2.3.5.18 | 未实现 | 常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。 | — | 不适用/不适用 |
| `META_ANIMATEPALETTE` | 2.3.5.1 | 未实现 | 常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。 | — | 不适用/不适用 |
| `META_STRETCHBLT` | 2.3.1.5 | 未实现 | 常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。 | — | 不适用/不适用 |
| `META_BITBLT` | 2.3.1.1 | 未实现 | 常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。 | — | 不适用/不适用 |
| `META_SETDIBTODEV` | 2.3.1.4 | 未实现 | 常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。 | — | 不适用/不适用 |
| `META_CREATEPATTERNBRUSH` | 2.3.4.4 | 未实现 | 常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。 | — | 不适用/不适用 |

## 3. 规范专有记录（无常量，3 个）

| 记录 | Section | 状态 | 状态依据 | 字段 | 规则 | Gaps | 页面 |
| --- | --- | --- | --- | ---: | ---: | ---: | --- |
| `META_HEADER` | 2.3.2.2 | 部分实现 | 由 parseHeader (wmf.go:548) 按位置读取，未注册到 parser 映射；缺少规范要求的部分校验（见 gaps）。 | 8 | 3 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d169108a-e3fe-436a-bb44-bea61a46ce56) |
| `META_PLACEABLE` | 2.3.2.3 | 部分实现 | 由 parseHeader (wmf.go:548) 通过 Key==0x9AC6CDD7 识别并读取，未注册到 parser 映射；未校验 Checksum 与部分字段约束（见 gaps）。 | 6 | 5 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/828e1864-7fe7-42d8-ab0a-1de161b32f27) |
| `META_ESCAPE_ENHANCED_METAFILE` | 2.3.6.25 | 未实现 | 规范 2.3.6.25 定义；源码无常量声明、无 parser；META_ESCAPE 记录仅按通用 payload 跳过，未解析 EscapeFunction 0x000F 的增强元文件数据。 | 14 | 10 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/cfc88064-d86d-4b52-9374-3ce27d456179) |

## 4. parser 源码分析（AST，57 个已注册 parser）

分析由 `coverage_test.go` 的 `TestCoverageGoAST` 用 `go/ast` 重新扫描源码并与清单比对：
`devs` 来自 `w.device.*` / `w.dev.*` 选择器，`writes` 来自 `w.dc.*` 赋值与自增，`errs` 来自 `errors.New` 字符串，`calls` 来自 `w.*` 白名单调用，`structs` 来自 `META_*_Record` 标识符。

| 记录 | parse 函数 | devs | writes | errs | calls | structs |
| --- | --- | --- | --- | --- | --- | --- |
| `META_SETBKMODE` | `parseMETA_SETBKMODE_Record` | — | `fillMode` | `invalid bk mode` | — | `META_SETBKMODE_Record` |
| `META_SETMAPMODE` | `parseMETA_SETMAPMODE_Record` | — | — | — | — | `META_SETMAPMODE_Record` |
| `META_SETROP2` | `parseMETA_SETROP2_Record` | — | — | — | — | `META_SETROP2_Record` |
| `META_SETPOLYFILLMODE` | `parseMETA_SETPOLYFILLMODE_Record` | — | `polyfillmode` | — | — | `META_SETPOLYFILLMODE_Record` |
| `META_SETSTRETCHBLTMODE` | `parseMETA_SETSTRETCHBLTMODE_Record` | — | — | — | — | `META_SETSTRETCHBLTMODE_Record` |
| `META_SETTEXTCHAREXTRA` | `parseMETA_SETTEXTCHAREXTRA_Record` | — | — | — | — | `META_SETTEXTCHAREXTRA_Record` |
| `META_RESTOREDC` | `parseMETA_RESTOREDC_Record` | — | — | — | — | `META_RESTOREDC_Record` |
| `META_SETBKCOLOR` | `parseMETA_SETBKCOLOR_Record` | — | `fillColor` | — | — | `META_SETBKCOLOR_Record` |
| `META_SETTEXTCOLOR` | `parseMETA_SETTEXTCOLOR_Record` | — | `textColor` | — | — | `META_SETTEXTCOLOR_Record` |
| `META_OFFSETVIEWPORTORG` | `parseMETA_OFFSETVIEWPORTORG_Record` | — | `vx`、`vy` | — | — | `META_OFFSETVIEWPORTORG_Record` |
| `META_LINETO` | `parseMETA_LINETO_Record` | `drawLine` | `currentX`、`currentY` | — | — | `META_LINETO_Record` |
| `META_MOVETO` | `parseMETA_MOVETO_Record` | — | `currentX`、`currentY` | — | — | `META_MOVETO_Record` |
| `META_OFFSETCLIPRGN` | `parseMETA_OFFSETCLIPRGN_Record` | — | — | — | — | `META_OFFSETCLIPRGN_Record` |
| `META_FILLREGION` | `parseMETA_FILLREGION_Record` | `fillRegion` | — | — | — | `META_FILLREGION_Record` |
| `META_SELECTPALETTE` | `parseMETA_SELECTPALETTE_Record` | — | `palette` | — | — | `META_CREATEPALETTE_Record`、`META_SELECTPALETTE_Record` |
| `META_POLYGON` | `parseMETA_POLYGON_Record` | `drawPolygon` | — | — | — | `META_POLYGON_Record` |
| `META_POLYLINE` | `parseMETA_POLYLINE_Record` | `polyline` | — | — | — | `META_POLYLINE_Record` |
| `META_SETTEXTJUSTIFICATION` | `parseMETA_SETTEXTJUSTIFICATION_Record` | — | `breakCount`、`breakExtra` | — | — | `META_SETTEXTJUSTIFICATION_Record` |
| `META_SETWINDOWORG` | `parseMETA_SETWINDOWORG_Record` | — | `wx`、`wy` | — | — | `META_SETWINDOWORG_Record` |
| `META_SETWINDOWEXT` | `parseMETA_SETWINDOWEXT_Record` | — | `wh`、`ww` | — | — | `META_SETWINDOWEXT_Record` |
| `META_SETVIEWPORTORG` | `parseMETA_SETVIEWPORTORG_Record` | — | `vx`、`vy` | — | — | `META_SETVIEWPORTORG_Record` |
| `META_SETVIEWPORTEXT` | `parseMETA_SETVIEWPORTEXT_Record` | — | `mx`、`my`、`vh`、`vw` | — | — | `META_SETVIEWPORTEXT_Record` |
| `META_OFFSETWINDOWORG` | `parseMETA_OFFSETWINDOWORG_Record` | — | `wox`、`woy` | — | — | `META_OFFSETWINDOWORG_Record` |
| `META_SCALEWINDOWEXT` | `parseMETA_SCALEWINDOWEXT_Record` | — | `wsx`、`wsy` | — | — | `META_SCALEWINDOWEXT_Record` |
| `META_SCALEVIEWPORTEXT` | `parseMETA_SCALEVIEWPORTEXT_Record` | — | `mx`、`my`、`vh`、`vw` | — | — | `META_SCALEVIEWPORTEXT_Record` |
| `META_EXCLUDECLIPRECT` | `parseMETA_EXCLUDECLIPRECT_Record` | — | — | — | — | `META_EXCLUDECLIPRECT_Record` |
| `META_INTERSECTCLIPRECT` | `parseMETA_INTERSECTCLIPRECT_Record` | — | — | — | — | `META_INTERSECTCLIPRECT_Record` |
| `META_ELLIPSE` | `parseMETA_ELLIPSE_Record` | `drawEllipse` | — | — | — | `META_ELLIPSE_Record` |
| `META_FLOODFILL` | `parseMETA_FLOODFILL_Record` | `floodFill` | — | — | — | `META_FLOODFILL_Record` |
| `META_FRAMEREGION` | `parseMETA_FRAMEREGION_Record` | `frameRegion` | — | — | — | `META_FRAMEREGION_Record` |
| `META_TEXTOUT` | `parseMETA_TEXTOUT_Record` | `drawText` | — | — | — | `META_EXTTEXTOUT_Record`、`META_TEXTOUT_Record` |
| `META_POLYPOLYGON` | `parseMETA_POLYPOLYGON_Record` | `drawPolypolygon` | — | — | — | `META_POLYPOLYGON_Record` |
| `META_EXTFLOODFILL` | `parseMETA_EXTFLOODFILL_Record` | `extFloodFill` | — | — | — | `META_EXTFLOODFILL_Record` |
| `META_RECTANGLE` | `parseMETA_RECTANGLE_Record` | `drawRectangle` | — | — | — | `META_RECTANGLE_Record` |
| `META_SETPIXEL` | `parseMETA_SETPIXEL_Record` | `drawPixel` | — | — | — | `META_SETPIXEL_Record` |
| `META_ROUNDRECT` | `parseMETA_ROUNDRECT_Record` | `drawRoundRect` | — | — | — | `META_ROUNDRECT_Record` |
| `META_PATBLT` | `parseMETA_PATBLT_Record` | `patBlt` | — | — | — | `META_PATBLT_Record` |
| `META_SAVEDC` | `parseMETA_SAVEDC_Record` | — | — | — | — | `META_SAVEDC_Record` |
| `META_PIE` | `parseMETA_PIE_Record` | `drawPie` | — | — | — | `META_PIE_Record` |
| `META_ESCAPE` | `parseMETA_ESCAPE_Record` | — | — | — | — | `META_ESCAPE_Record` |
| `META_INVERTREGION` | `parseMETA_INVERTREGION_Record` | `invertRegion` | — | — | — | `META_INVERTREGION_Record` |
| `META_PAINTREGION` | `parseMETA_PAINTREGION_Record` | `paintRegion` | — | — | — | `META_PAINTREGION_Record` |
| `META_SELECTCLIPREGION` | `parseMETA_SELECTCLIPREGION_Record` | — | `clip` | — | — | `META_SELECTCLIPREGION_Record` |
| `META_SELECTOBJECT` | `parseMETA_SELECTOBJECT_Record` | — | `brush`、`font`、`pen` | — | — | `META_CREATEBRUSHINDIRECT_Record`、`META_CREATEFONTINDIRECT_Record`、`META_CREATEPENINDIRECT_Record`、`META_SELECTOBJECT_Record` |
| `META_SETTEXTALIGN` | `parseMETA_SETTEXTALIGN_Record` | — | `textAlign`、`textAlignMode`、`verticalAlign` | — | — | `META_SETTEXTALIGN_Record` |
| `META_ARC` | `parseMETA_ARC_Record` | `drawArc` | — | — | — | `META_ARC_Record` |
| `META_CHORD` | `parseMETA_CHORD_Record` | `drawChord` | — | — | — | `META_CHORD_Record` |
| `META_EXTTEXTOUT` | `parseMETA_EXTTEXTOUT_Record` | `drawText` | — | — | `w.readByte` | `META_EXTTEXTOUT_Record` |
| `META_DIBBITBLT` | `parseMETA_DIBBITBLT_Record` | `bmpDraw`、`patBlt` | — | — | — | `META_DIBBITBLT_Record`、`META_PATBLT_Record` |
| `META_DIBSTRETCHBLT` | `parseMETA_DIBSTRETCHBLT_Record` | `bmpDraw`、`patBlt` | — | — | — | `META_DIBSTRETCHBLT_Record`、`META_PATBLT_Record` |
| `META_STRETCHDIB` | `parseMETA_STRETCHDIB_Record` | `bmpDraw` | — | `invalid STRETCHDIB size` | `w.unreadCount` | `META_STRETCHDIB_Record` |
| `META_DELETEOBJECT` | `parseMETA_DELETEOBJECT_Record` | — | — | — | — | `META_DELETEOBJECT_Record` |
| `META_CREATEPALETTE` | `parseMETA_CREATEPALETTE_Record` | — | — | — | `w.addObj` | `META_CREATEPALETTE_Record` |
| `META_CREATEPENINDIRECT` | `parseMETA_CREATEPENINDIRECT_Record` | — | `pen` | — | `w.addObj` | `META_CREATEPENINDIRECT_Record` |
| `META_CREATEFONTINDIRECT` | `parseMETA_CREATEFONTINDIRECT_Record` | — | `font` | — | `w.addObj` | `META_CREATEFONTINDIRECT_Record` |
| `META_CREATEBRUSHINDIRECT` | `parseMETA_CREATEBRUSHINDIRECT_Record` | — | `brush` | — | `w.addObj` | `META_CREATEBRUSHINDIRECT_Record` |
| `META_CREATEREGION` | `parseMETA_CREATEREGION_Record` | — | — | — | `w.addObj` | `META_CREATEREGION_Record` |

## 5. 规范目录追踪（242 节点）

目录节点类型分布：

| 类型 | 数量 |
| --- | ---: |
| `bitmap-variant` | 8 |
| `enumeration` | 32 |
| `escape-subrecord` | 42 |
| `flags` | 5 |
| `navigation` | 4 |
| `object` | 6 |
| `other` | 1 |
| `record` | 70 |
| `section` | 48 |
| `spec-only` | 3 |
| `structure` | 23 |

根页修订历史（最近 10 条）：

| 日期 | 版本 | 类别 |
| --- | --- | --- |
| 2024-04-23 | 18.0 | Major |
| 2021-06-25 | 17.0 | Major |
| 2021-04-07 | 16.0 | Major |
| 2018-09-12 | 15.0 | Major |
| 2017-12-01 | 14.0 | None |
| 2017-09-15 | 14.0 | Major |
| 2017-06-01 | 13.1 | None |
| 2016-07-14 | 13.1 | Minor |
| 2015-10-16 | 13.0 | Major |
| 2015-06-30 | 12.0 | Major |

历史版本 57 条（最早 2007-02-22，版本 0.01）。

### 5.1 导航节点（目录 index 0..3）

| index | depth | 标题 | 节点 |
| ---: | ---: | --- | --- |
| 0 | 0 | Open Specifications | `/openspecs/` |
| 1 | 1 | Protocols | `/openspecs/protocols/ms-protocolslp/9a3ae8a2-02e5-4d05-874a-b3551405d8f9` |
| 2 | 2 | Windows Protocols | `/openspecs/windows_protocols/MS-WINPROTLP/92b33e19-6fff-496b-86c3-d168206f9845` |
| 3 | 3 | Technical Documents | `/openspecs/windows_protocols/MS-WINPROTLP/e36c976a-6263-42a8-b119-7a3cc41ddd2a` |

### 5.2 非记录条目（165 条）

| index | Section | 类型 | 标题 | coveredBy | 页面 |
| ---: | --- | --- | --- | --- | --- |
| 4 | — | `other` | [MS-WMF]: Windows Metafile Format | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4813e7fd-52d0-4f42-965f-228c8b7488d2) |
| 5 | 1 | `section` | 1 Introduction | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6be1caae-0768-4814-aaa2-0e356a45eb97) |
| 6 | 1.1 | `section` | 1.1 Glossary | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/bd05c35c-3eb1-49cc-90df-651b1f73f15a) |
| 7 | 1.2 | `section` | 1.2 References | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d2c91a95-e7bf-47e4-a129-4989bcb6d378) |
| 8 | 1.2.1 | `section` | 1.2.1 Normative References | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/94fc6987-2693-47df-9f88-1676a2ab0d1d) |
| 9 | 1.2.2 | `section` | 1.2.2 Informative References | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0e51b43a-50d6-44bc-bfe0-42b2ac43ac2f) |
| 10 | 1.3 | `section` | 1.3 Overview | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/dc45c371-e1d1-4ff4-b1e6-09f31aa71b0e) |
| 11 | 1.3.1 | `section` | 1.3.1 Metafile Structure | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ba5458c6-e885-41e6-b5d7-d54ef9e1065f) |
| 12 | 1.3.2 | `section` | 1.3.2 Graphics Objects | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7397185a-8061-487c-84a6-37646cab92cc) |
| 13 | 1.3.3 | `section` | 1.3.3 Byte Ordering | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/58b8adb4-3353-4458-9fa0-d6b566c4623c) |
| 14 | 1.4 | `section` | 1.4 Relationship to Protocols and Other Structures | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/be83d961-a3ca-432e-a7f3-856b7df73a3a) |
| 15 | 1.5 | `section` | 1.5 Applicability Statement | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/978c2f40-9e94-472c-9ca1-8a6b3ad1501d) |
| 16 | 1.6 | `section` | 1.6 Versioning and Localization | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/25f25837-5a01-4a6c-900e-323a2617ef85) |
| 17 | 1.7 | `section` | 1.7 Vendor-Extensible Fields | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/1ffd1de8-a90a-4395-8c6b-6276ddaaa05b) |
| 18 | 2 | `section` | 2 Structures | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c11abf6d-680c-4d96-9aca-3c1baa430eb6) |
| 19 | 2.1 | `section` | 2.1 WMF Constants | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/da84ba3f-5836-4ff7-aa0e-30053b03fb15) |
| 20 | 2.1.1 | `enumeration` | 2.1.1 WMF Enumerations | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/52edfcfe-088c-4ee8-9573-192d739bb2cd) |
| 21 | 2.1.1.1 | `enumeration` | 2.1.1.1 RecordType Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/77db8158-96df-4656-a36c-3066de3d5f59) |
| 22 | 2.1.1.2 | `enumeration` | 2.1.1.2 BinaryRasterOperation Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/781a06bd-af9b-48b7-8e7d-d922de0f9c26) |
| 23 | 2.1.1.3 | `enumeration` | 2.1.1.3 BitCount Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/792153f4-1e99-4ec8-93cf-d171a5f33903) |
| 24 | 2.1.1.4 | `enumeration` | 2.1.1.4 BrushStyle Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/38e6de43-2cfe-428e-874e-391dbf74570c) |
| 25 | 2.1.1.5 | `enumeration` | 2.1.1.5 CharacterSet Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0d0b32ac-a836-4bd2-a112-b6000a1b4fc9) |
| 26 | 2.1.1.6 | `enumeration` | 2.1.1.6 ColorUsage Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/30403797-a408-40ca-b024-dd8a1acb39be) |
| 27 | 2.1.1.7 | `enumeration` | 2.1.1.7 Compression Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4e588f70-bd92-4a6f-b77f-35d0feaf7a57) |
| 28 | 2.1.1.8 | `enumeration` | 2.1.1.8 FamilyFont Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9a632766-1f1c-4e2b-b1a4-f5b1a45f99ad) |
| 29 | 2.1.1.9 | `enumeration` | 2.1.1.9 FloodFill Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/931f06ab-2e8a-41dd-905f-cf56db613f69) |
| 30 | 2.1.1.10 | `enumeration` | 2.1.1.10 FontQuality Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9518fece-d2f2-4799-9df6-ba3db1d73371) |
| 31 | 2.1.1.11 | `enumeration` | 2.1.1.11 GamutMappingIntent Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9fec0834-607d-427d-abd5-ab240fb0db38) |
| 32 | 2.1.1.12 | `enumeration` | 2.1.1.12 HatchStyle Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3d08f118-08e1-43f0-8d78-9005151b00fe) |
| 33 | 2.1.1.13 | `enumeration` | 2.1.1.13 Layout Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/523c8784-561f-4b25-bdb9-630e0f71be0d) |
| 34 | 2.1.1.14 | `enumeration` | 2.1.1.14 LogicalColorSpace Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/eb4bbd50-b3ce-4917-895c-be31f214797f) |
| 35 | 2.1.1.15 | `enumeration` | 2.1.1.15 LogicalColorSpaceV5 Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3c289fe1-c42e-42f6-b125-4b5fc49a2b20) |
| 36 | 2.1.1.16 | `enumeration` | 2.1.1.16 MapMode Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/97b31821-a0db-4113-a210-fffbcedcec4a) |
| 37 | 2.1.1.17 | `enumeration` | 2.1.1.17 MetafileEscapes Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/55961a7b-f6f6-4f0b-a76b-b4cf652bc86b) |
| 38 | 2.1.1.18 | `enumeration` | 2.1.1.18 MetafileType Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2d09c51e-062b-4d9b-94c4-6ffd0e12dfb6) |
| 39 | 2.1.1.19 | `enumeration` | 2.1.1.19 MetafileVersion Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a161bbdd-3ca8-477c-a916-13f3bdff881b) |
| 40 | 2.1.1.20 | `enumeration` | 2.1.1.20 MixMode Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9433d37e-aa70-4438-8f0b-47c25e8723a9) |
| 41 | 2.1.1.21 | `enumeration` | 2.1.1.21 OutPrecision Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/28ebf288-63cf-4b64-9113-410a63cf792d) |
| 42 | 2.1.1.22 | `enumeration` | 2.1.1.22 PaletteEntryFlag Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/45e5c320-55b4-4f3a-af55-40f9e0f6e3ac) |
| 43 | 2.1.1.23 | `enumeration` | 2.1.1.23 PenStyle Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2af5f7e4-9abb-4fb4-b428-d739c8b23829) |
| 44 | 2.1.1.24 | `enumeration` | 2.1.1.24 PitchFont Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/22dbe377-aec4-4669-88e6-b8fdd9351d76) |
| 45 | 2.1.1.25 | `enumeration` | 2.1.1.25 PolyFillMode Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/926ff7dc-197b-427a-8d4e-122f7e3505f1) |
| 46 | 2.1.1.26 | `enumeration` | 2.1.1.26 PostScriptCap Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7d524125-be2b-4546-adf8-f49272a5e589) |
| 47 | 2.1.1.27 | `enumeration` | 2.1.1.27 PostScriptClipping Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9024b733-d84b-49ca-8b9f-4f64476d1b7e) |
| 48 | 2.1.1.28 | `enumeration` | 2.1.1.28 PostScriptFeatureSetting Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a2f3152e-d8f6-4a8b-9443-04bca27bed1e) |
| 49 | 2.1.1.29 | `enumeration` | 2.1.1.29 PostScriptJoin Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/62b0b36d-a0c0-4cd0-bde0-69a1c8c7d8f1) |
| 50 | 2.1.1.30 | `enumeration` | 2.1.1.30 StretchMode Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b839b18a-a47c-4a44-b365-ef17d3c89e9a) |
| 51 | 2.1.1.31 | `enumeration` | 2.1.1.31 TernaryRasterOperation Enumeration | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/1605dd68-a635-4639-ab81-99ff3e3fc5a3) |
| 52 | 2.1.2 | `flags` | 2.1.2 WMF Flags | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9168b1aa-32d6-488f-b79d-5f93cabbcda9) |
| 53 | 2.1.2.1 | `flags` | 2.1.2.1 ClipPrecision Flags | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c85e4c50-f581-4d22-826c-854e7b50e75d) |
| 54 | 2.1.2.2 | `flags` | 2.1.2.2 ExtTextOutOptions Flags | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/830cec14-2f3c-46f3-8f20-82b3da370573) |
| 55 | 2.1.2.3 | `flags` | 2.1.2.3 TextAlignmentMode Flags | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2cf0d802-5db7-42f6-bb75-50ff195a6c7c) |
| 56 | 2.1.2.4 | `flags` | 2.1.2.4 VerticalTextAlignmentMode Flags | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2475d008-f5ff-4c93-b28b-3953818b8827) |
| 57 | 2.2 | `section` | 2.2 WMF Objects | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/61870a5f-b2b1-4e1a-9fa7-af9d3664604d) |
| 58 | 2.2.1 | `object` | 2.2.1 Graphics Objects | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/aafd0883-af3f-43a6-9ccd-201b725c370e) |
| 59 | 2.2.1.1 | `object` | 2.2.1.1 Brush Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/91892dd8-7d73-415a-848c-db10eccfdea4) |
| 60 | 2.2.1.2 | `object` | 2.2.1.2 Font Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/dabb1ed6-e5e8-4243-80ed-e63443e5484f) |
| 61 | 2.2.1.3 | `object` | 2.2.1.3 Palette Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3ff2d783-b934-4049-bba3-67fe157fb3d5) |
| 62 | 2.2.1.4 | `object` | 2.2.1.4 Pen Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6e43c74e-2d19-4d40-97ab-b5933caa80ca) |
| 63 | 2.2.1.5 | `object` | 2.2.1.5 Region Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/28883669-449d-4723-9376-e853cc067aed) |
| 64 | 2.2.2 | `structure` | 2.2.2 Structure Objects | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4ac77df0-9116-4b6c-9215-ded079af0fd8) |
| 65 | 2.2.2.1 | `structure` | 2.2.2.1 Bitmap16 Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/dc487315-3bb9-40c8-9f49-55ffc6152d8c) |
| 66 | 2.2.2.2 | `structure` | 2.2.2.2 BitmapCoreHeader Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d3cd31d4-b2e7-493c-afc0-f1d777baf399) |
| 67 | 2.2.2.3 | `structure` | 2.2.2.3 BitmapInfoHeader Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/567172fa-b8a2-4d79-86a2-5e21d6659ef3) |
| 68 | 2.2.2.4 | `structure` | 2.2.2.4 BitmapV4Header Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/071b0c0d-c2df-4f1c-9828-d03c26002c61) |
| 69 | 2.2.2.5 | `structure` | 2.2.2.5 BitmapV5Header Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/8a37c67b-dab0-4693-98a9-fe0499095da6) |
| 70 | 2.2.2.6 | `structure` | 2.2.2.6 CIEXYZ Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/21164882-3cb3-49d6-8133-74396704f14d) |
| 71 | 2.2.2.7 | `structure` | 2.2.2.7 CIEXYZTriple Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/07b63c50-c07b-44bc-9523-be4e90d20a8e) |
| 72 | 2.2.2.8 | `structure` | 2.2.2.8 ColorRef Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0fdf54fc-6357-4cdd-b27f-795dee14cf86) |
| 73 | 2.2.2.9 | `structure` | 2.2.2.9 DeviceIndependentBitmap Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7376542a-cce9-4625-8ead-585e9538f9f1) |
| 74 | 2.2.2.10 | `structure` | 2.2.2.10 LogBrush Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e764d08b-dd0e-4040-ba31-7a557310c0d6) |
| 75 | 2.2.2.11 | `structure` | 2.2.2.11 LogColorSpace Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0a8def2e-0d65-4174-9f67-17c8f3341514) |
| 76 | 2.2.2.12 | `structure` | 2.2.2.12 LogColorSpaceW Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/87794877-4d83-40fa-98cb-9ffa20eed863) |
| 77 | 2.2.2.13 | `structure` | 2.2.2.13 PaletteEntry Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/1813d77e-0c2b-455c-b1ae-2a234a698449) |
| 78 | 2.2.2.14 | `structure` | 2.2.2.14 PitchAndFamily Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b73da50d-697d-41bd-bc51-213fd1c68a2e) |
| 79 | 2.2.2.15 | `structure` | 2.2.2.15 PointL Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4eeaf09e-e41a-491c-93a1-7aec0afd4f96) |
| 80 | 2.2.2.16 | `structure` | 2.2.2.16 PointS Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3066aeb3-12f5-4ed9-bf25-18c73a6e7175) |
| 81 | 2.2.2.17 | `structure` | 2.2.2.17 PolyPolygon Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/cf1ac7c0-749d-4678-b32c-6f68d2a5f268) |
| 82 | 2.2.2.18 | `structure` | 2.2.2.18 Rect Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3ccb757b-5eaa-460c-9269-6b638484640f) |
| 83 | 2.2.2.19 | `structure` | 2.2.2.19 RectL Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/fe9329f4-7a87-4025-9a8a-541ee21e6530) |
| 84 | 2.2.2.20 | `structure` | 2.2.2.20 RGBQuad Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c7e787f4-aefc-4f99-8fdd-ae8ab37eae96) |
| 85 | 2.2.2.21 | `structure` | 2.2.2.21 Scan Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ae8f7607-b1dc-4d58-a958-70f517c6d152) |
| 86 | 2.2.2.22 | `structure` | 2.2.2.22 SizeL Object | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/17b541c5-f8ee-4111-b1f2-012128f35871) |
| 87 | 2.3 | `section` | 2.3 WMF Records | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/33c95db8-eff2-44d3-b2ce-23d0ebdca5c2) |
| 88 | 2.3.1 | `section` | 2.3.1 Bitmap Record Types | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/41ff061a-abdd-4db1-9b7b-417983092d32) |
| 90 | 2.3.1.1.1 | `bitmap-variant` | 2.3.1.1.1 With Bitmap | `META_BITBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0d703ede-9633-47a0-a92d-c98b2bca6a2b) |
| 91 | 2.3.1.1.2 | `bitmap-variant` | 2.3.1.1.2 Without Bitmap | `META_BITBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e6dd5312-c622-4fb9-9945-22297cee3ad4) |
| 93 | 2.3.1.2.1 | `bitmap-variant` | 2.3.1.2.1 With Bitmap | `META_DIBBITBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c3a7b991-1e6f-4321-a514-f865c6ee67c1) |
| 94 | 2.3.1.2.2 | `bitmap-variant` | 2.3.1.2.2 Without Bitmap | `META_DIBBITBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2ed4212a-8054-4414-b3f8-d37aa7ee1355) |
| 96 | 2.3.1.3.1 | `bitmap-variant` | 2.3.1.3.1 With Bitmap | `META_DIBSTRETCHBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3306ee6b-e7c1-4bef-af95-a75a040afadc) |
| 97 | 2.3.1.3.2 | `bitmap-variant` | 2.3.1.3.2 Without Bitmap | `META_DIBSTRETCHBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/f183eeb7-98d7-4948-8b62-718600d5eee6) |
| 100 | 2.3.1.5.1 | `bitmap-variant` | 2.3.1.5.1 With Bitmap | `META_STRETCHBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4839ba2c-dd96-4be1-aa3e-a313a988282b) |
| 101 | 2.3.1.5.2 | `bitmap-variant` | 2.3.1.5.2 Without Bitmap | `META_STRETCHBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/daa4f021-6859-4f33-9e09-7f9d83c3bc7f) |
| 103 | 2.3.2 | `section` | 2.3.2 Control Record Types | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9a40a350-7fe8-42be-a8fe-c2e28dac6970) |
| 107 | 2.3.3 | `section` | 2.3.3 Drawing Record Types | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/cb1d4bfe-bfeb-4348-9e51-ba7f06096808) |
| 128 | 2.3.4 | `section` | 2.3.4 Object Record Types | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/aeab62b8-03ab-48c0-8176-09c392f3c9da) |
| 140 | 2.3.5 | `section` | 2.3.5 State Record Types | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/54e4a2e0-5ca9-4c69-b6a8-dc8f938c68ae) |
| 172 | 2.3.6 | `section` | 2.3.6 Escape Record Types | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2a1786c2-dd0f-40b4-8da0-a84c0f0d18a0) |
| 174 | 2.3.6.2 | `escape-subrecord` | 2.3.6.2 ABORTDOC Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b49a160b-ae4b-49e9-944b-b11cf5d6cf20) |
| 175 | 2.3.6.3 | `escape-subrecord` | 2.3.6.3 BEGIN_PATH Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ac6c557a-db07-43e7-8054-bbcac49be22c) |
| 176 | 2.3.6.4 | `escape-subrecord` | 2.3.6.4 CHECKJPEGFORMAT Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e400a122-a1ce-4d21-a317-8562cdbebcdb) |
| 177 | 2.3.6.5 | `escape-subrecord` | 2.3.6.5 CHECKPNGFORMAT Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/81d4f468-4a8a-4565-a556-c795d2404551) |
| 178 | 2.3.6.6 | `escape-subrecord` | 2.3.6.6 CLIP_TO_PATH Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4f55db44-5e85-42d7-aa78-0529270d4631) |
| 179 | 2.3.6.7 | `escape-subrecord` | 2.3.6.7 CLOSECHANNEL Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e45db47c-d6b3-4830-a89c-40ba385dbbc7) |
| 180 | 2.3.6.8 | `escape-subrecord` | 2.3.6.8 DOWNLOADFACE Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/5c6d7a7c-51a8-4221-9491-f2e9c9303333) |
| 181 | 2.3.6.9 | `escape-subrecord` | 2.3.6.9 DOWNLOADHEADER Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b9d0b1fd-90f3-4e7a-bd33-9c2f13f76f5a) |
| 182 | 2.3.6.10 | `escape-subrecord` | 2.3.6.10 DRAWPATTERNRECT Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/f8294b86-f8f8-4d32-a1b7-8f35f4890341) |
| 183 | 2.3.6.11 | `escape-subrecord` | 2.3.6.11 ENCAPSULATED_POSTSCRIPT Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a7ee8fe3-f4c7-4a89-ba74-0d73651fa5a0) |
| 184 | 2.3.6.12 | `escape-subrecord` | 2.3.6.12 END_PATH Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/403d5b60-970d-41fc-835d-da9cbcc35ab0) |
| 185 | 2.3.6.13 | `escape-subrecord` | 2.3.6.13 ENDDOC Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2ec22537-3a15-4aa7-aa4b-39b62a12452c) |
| 186 | 2.3.6.14 | `escape-subrecord` | 2.3.6.14 EPSPRINTING Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/91e797ef-c408-4bb1-8b3f-f0ffa46c1923) |
| 187 | 2.3.6.15 | `escape-subrecord` | 2.3.6.15 EXTTEXTOUT Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3479aa6a-49ee-4f7f-883b-f9bf50affa0d) |
| 188 | 2.3.6.16 | `escape-subrecord` | 2.3.6.16 GETCOLORTABLE Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7b11d007-0c8c-4bc7-af80-721e0bb7990f) |
| 189 | 2.3.6.17 | `escape-subrecord` | 2.3.6.17 GETDEVICEUNITS Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/98a00c4b-c2d2-42b8-acb4-f72ce38b0dae) |
| 190 | 2.3.6.18 | `escape-subrecord` | 2.3.6.18 GETEXTENDEDTEXTMETRICS Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3c8fb8c3-050b-4cff-afb1-00661fd89faf) |
| 191 | 2.3.6.19 | `escape-subrecord` | 2.3.6.19 GETFACENAME Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3204f004-3743-40d3-ad33-6ee450bc4316) |
| 192 | 2.3.6.20 | `escape-subrecord` | 2.3.6.20 GETPAIRKERNTABLE Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e0cb14e3-f589-4d4d-824b-08ede3d48735) |
| 193 | 2.3.6.21 | `escape-subrecord` | 2.3.6.21 GETPHYSPAGESIZE Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/73800aba-d2e6-4b81-86aa-0a99eb020a31) |
| 194 | 2.3.6.22 | `escape-subrecord` | 2.3.6.22 GETPRINTINGOFFSET Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/dbc16e95-07a6-4a86-80e6-0f287c222d0f) |
| 195 | 2.3.6.23 | `escape-subrecord` | 2.3.6.23 GET_PS_FEATURESETTING Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/476ccc25-5209-4090-811c-2f5a0f2cc188) |
| 196 | 2.3.6.24 | `escape-subrecord` | 2.3.6.24 GETSCALINGFACTOR Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c6974c10-c442-4493-83f3-3ba9d1f42ea1) |
| 198 | 2.3.6.26 | `escape-subrecord` | 2.3.6.26 METAFILE_DRIVER Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/965669ef-e3c1-4516-951f-624ff396ecaa) |
| 199 | 2.3.6.27 | `escape-subrecord` | 2.3.6.27 NEWFRAME Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4810f00f-110d-4d9a-b811-20c65d7f8e56) |
| 200 | 2.3.6.28 | `escape-subrecord` | 2.3.6.28 NEXTBAND Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a9034be0-1c9a-4f4d-8c75-39d21bc13b2c) |
| 201 | 2.3.6.29 | `escape-subrecord` | 2.3.6.29 PASSTHROUGH Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/08743c1d-590b-468e-ae4d-7791ed174612) |
| 202 | 2.3.6.30 | `escape-subrecord` | 2.3.6.30 POSTSCRIPT_DATA Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/76ba4ab1-cdde-4ad8-86d0-90479d8688a0) |
| 203 | 2.3.6.31 | `escape-subrecord` | 2.3.6.31 POSTSCRIPT_IDENTIFY Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/722be3fe-efff-42af-8622-f5cee7b6deb0) |
| 204 | 2.3.6.32 | `escape-subrecord` | 2.3.6.32 POSTSCRIPT_IGNORE Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d9245500-1fbd-460d-92d5-ea5b06805863) |
| 205 | 2.3.6.33 | `escape-subrecord` | 2.3.6.33 POSTSCRIPT_INJECTION Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/02eac78c-7a9c-49fc-91e3-471181b0a0e6) |
| 206 | 2.3.6.34 | `escape-subrecord` | 2.3.6.34 POSTSCRIPT_PASSTHROUGH Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3b4c46f8-def6-4604-b078-9be340c29508) |
| 207 | 2.3.6.35 | `escape-subrecord` | 2.3.6.35 OPENCHANNEL Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d09608dc-b169-48c2-896a-968cdbfb8223) |
| 208 | 2.3.6.36 | `escape-subrecord` | 2.3.6.36 QUERYDIBSUPPORT Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/61e48729-e5ba-40d1-a2cc-683365016972) |
| 209 | 2.3.6.37 | `escape-subrecord` | 2.3.6.37 QUERYESCSUPPORT Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2dfcdfe7-c2c3-45e6-acf0-806cf83b78c8) |
| 210 | 2.3.6.38 | `escape-subrecord` | 2.3.6.38 SETCOLORTABLE Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7a1bd9de-3410-4b12-aa4b-7e86c3566d7a) |
| 211 | 2.3.6.39 | `escape-subrecord` | 2.3.6.39 SETCOPYCOUNT Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0f85aa75-6d0f-4fd7-b552-c823e2acbacb) |
| 212 | 2.3.6.40 | `escape-subrecord` | 2.3.6.40 SETLINECAP Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/72537436-53ba-41be-bdf8-53af06c26a4a) |
| 213 | 2.3.6.41 | `escape-subrecord` | 2.3.6.41 SETLINEJOIN Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/cdcf0632-0ed4-4783-9658-7f5bb3aea3da) |
| 214 | 2.3.6.42 | `escape-subrecord` | 2.3.6.42 SETMITERLIMIT Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d3e10163-14c6-4e7c-8315-e125450944d8) |
| 215 | 2.3.6.43 | `escape-subrecord` | 2.3.6.43 SPCLPASSTHROUGH2 Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/052e24a7-a584-447e-8413-281a15a687cc) |
| 216 | 2.3.6.44 | `escape-subrecord` | 2.3.6.44 STARTDOC Record | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/38dcdad9-30d8-4633-84f0-472903c06fa9) |
| 217 | 3 | `section` | 3 Structure Examples | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9eb547b8-e620-46e7-a627-37b1b2f6cccf) |
| 218 | 3.1 | `section` | 3.1 Metafile Design | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a0ac2cd2-3ed2-4d49-8ab2-fa83f828ecf7) |
| 219 | 3.1.1 | `section` | 3.1.1 Device Independence | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b67679cd-b777-492a-b3bd-903dde5de6fa) |
| 220 | 3.1.2 | `section` | 3.1.2 Byte Ordering Example | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/61f323fc-fe8e-4dcb-be2d-e4975c7d1fd3) |
| 221 | 3.1.3 | `section` | 3.1.3 Mapping Modes | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2678f2fe-df2e-489d-83db-713a9f6397de) |
| 222 | 3.1.4 | `section` | 3.1.4 Managing Objects | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/5ffe77a7-c215-411d-a3d9-7740b66c8a08) |
| 223 | 3.1.4.1 | `section` | 3.1.4.1 WMF Object Table | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ea7c8077-111a-451e-8b99-181705f97cf4) |
| 224 | 3.1.4.2 | `section` | 3.1.4.2 Object Scaling | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e2050bf0-9dfa-408c-ab3f-0336565ef5c9) |
| 225 | 3.1.5 | `section` | 3.1.5 Playback Device Context | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6af060b6-07dd-4b1a-ad1d-972a9ce1603b) |
| 226 | 3.1.6 | `section` | 3.1.6 Run-Length Encoding (RLE) Compression | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b05fc2f2-ad74-41f0-88ee-55ed5c36aad2) |
| 227 | 3.1.6.1 | `section` | 3.1.6.1 Bitmaps with 4 Bits per Pixel | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/73b57f24-6d78-4eeb-9c06-8f892d88f1ab) |
| 228 | 3.1.6.2 | `section` | 3.1.6.2 Bitmaps with 8 Bits per Pixel | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b64d0c0b-bb80-4b53-8382-f38f264eb685) |
| 229 | 3.2 | `section` | 3.2 WMF Metafile Example | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2a2175b7-987e-4ff1-87fd-bf0573c72035) |
| 230 | 3.2.1 | `section` | 3.2.1 META_HEADER Example | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/19df7165-dd09-4fe1-9229-d2667a4a02f4) |
| 231 | 3.2.2 | `section` | 3.2.2 META_CREATEPENINDIRECT Example | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/8fd793f6-9b1a-40f8-8c9d-e9fdb333d10d) |
| 232 | 3.2.3 | `section` | 3.2.3 META_SELECTOBJECT Example 1 | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2d4ee823-9376-477b-8f75-ddd2021e4fae) |
| 233 | 3.2.4 | `section` | 3.2.4 META_CREATEBRUSHINDIRECT Example | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d4f3f0c6-33a0-49d9-aec8-0642a21e961d) |
| 234 | 3.2.5 | `section` | 3.2.5 META_SELECTOBJECT Example 2 | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3314e5e8-65ec-4584-b3a9-53d0d98a0d56) |
| 235 | 3.2.6 | `section` | 3.2.6 META_RECTANGLE Example | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6517352a-62b0-47d5-9a2c-a918b9957dd6) |
| 236 | 3.2.7 | `section` | 3.2.7 META_TEXTOUT Example | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/483ade23-e8e2-4dc1-af0d-e4f442367cac) |
| 237 | 3.2.8 | `section` | 3.2.8 META_EOF Example | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2bc6649a-1d6f-4683-bf77-eb1cac51628c) |
| 238 | 4 | `section` | 4 Security Considerations | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/06c16a5b-b495-4e4b-9f20-339338d7dd55) |
| 239 | 5 | `section` | 5 Appendix A: Product Behavior | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6a1bdbf7-791d-4115-af9c-23a9171fbc8d) |
| 240 | 6 | `section` | 6 Change Tracking | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/629ffa0b-e985-4ff9-9fce-541c2edd029c) |
| 241 | 7 | `section` | 7 Index | — | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/49dfca64-3a5a-4ac4-9106-27c3bb7e158d) |

### 5.3 记录页节点（73 条：70 常量记录 + 3 规范专有记录）

| 目录 index | Section | 标题 | coveredBy | 页面 |
| ---: | --- | --- | --- | --- |
| 89 | 2.3.1.1 | 2.3.1.1 META_BITBLT Record | `META_BITBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/1aa8c9f6-13f7-40c0-be47-b52ab3d3a649) |
| 92 | 2.3.1.2 | 2.3.1.2 META_DIBBITBLT Record | `META_DIBBITBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/524aa748-f274-4bd3-a4c1-f280bd6cac09) |
| 95 | 2.3.1.3 | 2.3.1.3 META_DIBSTRETCHBLT Record | `META_DIBSTRETCHBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e666a66f-b29d-4adb-82da-e00eaf032ea6) |
| 98 | 2.3.1.4 | 2.3.1.4 META_SETDIBTODEV Record | `META_SETDIBTODEV` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d0e77d4d-653f-4535-a4db-1496af84acdc) |
| 99 | 2.3.1.5 | 2.3.1.5 META_STRETCHBLT Record | `META_STRETCHBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/61370adb-d37d-48c4-b5dd-7f7a64e0a9ea) |
| 102 | 2.3.1.6 | 2.3.1.6 META_STRETCHDIB Record | `META_STRETCHDIB` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7ebae08d-61ee-4d82-9aa5-9217ba2aa8c1) |
| 104 | 2.3.2.1 | 2.3.2.1 META_EOF Record | `META_EOF` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3aa35974-e899-4acc-892a-47a2300948af) |
| 105 | 2.3.2.2 | 2.3.2.2 META_HEADER Record | `META_HEADER` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d169108a-e3fe-436a-bb44-bea61a46ce56) |
| 106 | 2.3.2.3 | 2.3.2.3 META_PLACEABLE Record | `META_PLACEABLE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/828e1864-7fe7-42d8-ab0a-1de161b32f27) |
| 108 | 2.3.3.1 | 2.3.3.1 META_ARC Record | `META_ARC` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/742097b4-5879-4c36-b57e-77e7cc152253) |
| 109 | 2.3.3.2 | 2.3.3.2 META_CHORD Record | `META_CHORD` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/44aa3feb-ab01-47ca-9386-62acf7df5263) |
| 110 | 2.3.3.3 | 2.3.3.3 META_ELLIPSE Record | `META_ELLIPSE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/fefd2347-2bb3-4865-b752-c4e80b6f2711) |
| 111 | 2.3.3.4 | 2.3.3.4 META_EXTFLOODFILL Record | `META_EXTFLOODFILL` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/37ee458f-1479-479c-b508-ba873dc96aa4) |
| 112 | 2.3.3.5 | 2.3.3.5 META_EXTTEXTOUT Record | `META_EXTTEXTOUT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7d07c44a-a828-4b82-9af0-e0a81cced5a8) |
| 113 | 2.3.3.6 | 2.3.3.6 META_FILLREGION Record | `META_FILLREGION` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3a60aba5-d143-4383-8c75-7694b64f82ae) |
| 114 | 2.3.3.7 | 2.3.3.7 META_FLOODFILL Record | `META_FLOODFILL` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/79e6c985-17e2-44b5-a392-3fbbe6557674) |
| 115 | 2.3.3.8 | 2.3.3.8 META_FRAMEREGION Record | `META_FRAMEREGION` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/30d629ef-52ee-49c2-aab9-6160ee5a0745) |
| 116 | 2.3.3.9 | 2.3.3.9 META_INVERTREGION Record | `META_INVERTREGION` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7d994d5f-1f1d-4858-8e75-d81870ac30e4) |
| 117 | 2.3.3.10 | 2.3.3.10 META_LINETO Record | `META_LINETO` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/bf92fda0-2d68-4ea2-8b31-6a0a22574d7f) |
| 118 | 2.3.3.11 | 2.3.3.11 META_PAINTREGION Record | `META_PAINTREGION` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/92b05872-d1fc-408d-afba-ddfd6801e198) |
| 119 | 2.3.3.12 | 2.3.3.12 META_PATBLT Record | `META_PATBLT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/00e25092-a0d3-4b39-a0cf-ab49be6dddcd) |
| 120 | 2.3.3.13 | 2.3.3.13 META_PIE Record | `META_PIE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b3f3e55f-6f69-4678-87ea-e6feb6af6eeb) |
| 121 | 2.3.3.14 | 2.3.3.14 META_POLYLINE Record | `META_POLYLINE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ed4e99ac-1c56-42f0-ae01-e4979ceb934c) |
| 122 | 2.3.3.15 | 2.3.3.15 META_POLYGON Record | `META_POLYGON` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0982bbfc-feb7-4f06-a8fb-ad03b465ffea) |
| 123 | 2.3.3.16 | 2.3.3.16 META_POLYPOLYGON Record | `META_POLYPOLYGON` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/941630ee-85e6-4a0f-b02f-1c534b3fa9f8) |
| 124 | 2.3.3.17 | 2.3.3.17 META_RECTANGLE Record | `META_RECTANGLE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a8da53a6-f756-49f7-b835-f6d145ede760) |
| 125 | 2.3.3.18 | 2.3.3.18 META_ROUNDRECT Record | `META_ROUNDRECT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9c262e3b-e631-4343-8b90-0441872f1e9a) |
| 126 | 2.3.3.19 | 2.3.3.19 META_SETPIXEL Record | `META_SETPIXEL` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/de9a67c4-2ddb-4e5b-b5df-eca1772af366) |
| 127 | 2.3.3.20 | 2.3.3.20 META_TEXTOUT Record | `META_TEXTOUT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/96531e1a-1875-49e5-b797-b4c4c50fa789) |
| 129 | 2.3.4.1 | 2.3.4.1 META_CREATEBRUSHINDIRECT Record | `META_CREATEBRUSHINDIRECT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/8331e35d-0f97-4ec3-b3b0-cfb3281c0642) |
| 130 | 2.3.4.2 | 2.3.4.2 META_CREATEFONTINDIRECT Record | `META_CREATEFONTINDIRECT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6040492f-7b58-49bd-bfef-ef1126bdffe3) |
| 131 | 2.3.4.3 | 2.3.4.3 META_CREATEPALETTE Record | `META_CREATEPALETTE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/919f7f04-2484-45ba-bb27-5c59701cd846) |
| 132 | 2.3.4.4 | 2.3.4.4 META_CREATEPATTERNBRUSH Record | `META_CREATEPATTERNBRUSH` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6f1c6ba3-7710-42c1-b6e2-1b776c2f769b) |
| 133 | 2.3.4.5 | 2.3.4.5 META_CREATEPENINDIRECT Record | `META_CREATEPENINDIRECT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/bdb95c1f-c3e7-41cf-8b56-879c6f3441c3) |
| 134 | 2.3.4.6 | 2.3.4.6 META_CREATEREGION Record | `META_CREATEREGION` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c9f5f945-2efd-4154-a9ea-3f4dfa59b917) |
| 135 | 2.3.4.7 | 2.3.4.7 META_DELETEOBJECT Record | `META_DELETEOBJECT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2a507b8c-6cbc-449d-b95c-faa3fdb6cc15) |
| 136 | 2.3.4.8 | 2.3.4.8 META_DIBCREATEPATTERNBRUSH Record | `META_DIBCREATEPATTERNBRUSH` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/8e83b605-6a87-4fa6-a1b7-82ba7efaa59f) |
| 137 | 2.3.4.9 | 2.3.4.9 META_SELECTCLIPREGION Record | `META_SELECTCLIPREGION` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e6d85905-dc15-4d79-9788-f3e007332071) |
| 138 | 2.3.4.10 | 2.3.4.10 META_SELECTOBJECT Record | `META_SELECTOBJECT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/59b4b6f3-40db-4685-8eda-3be3e4196fb2) |
| 139 | 2.3.4.11 | 2.3.4.11 META_SELECTPALETTE Record | `META_SELECTPALETTE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4fe7a7fc-be50-4093-a74a-2c4b006006e2) |
| 141 | 2.3.5.1 | 2.3.5.1 META_ANIMATEPALETTE Record | `META_ANIMATEPALETTE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/abac3df4-c19a-4102-9344-b5bf68fcfa99) |
| 142 | 2.3.5.2 | 2.3.5.2 META_EXCLUDECLIPRECT Record | `META_EXCLUDECLIPRECT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d230f6dc-19df-4c32-aa0c-3c39763679e4) |
| 143 | 2.3.5.3 | 2.3.5.3 META_INTERSECTCLIPRECT Record | `META_INTERSECTCLIPRECT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7334bf67-dd00-4786-b43d-777a733c5adc) |
| 144 | 2.3.5.4 | 2.3.5.4 META_MOVETO Record | `META_MOVETO` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b92db99d-2adc-4823-9555-75fd0b7c26cd) |
| 145 | 2.3.5.5 | 2.3.5.5 META_OFFSETCLIPRGN Record | `META_OFFSETCLIPRGN` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/63e5f3cc-7b05-48b8-b602-fdd983eb3bd0) |
| 146 | 2.3.5.6 | 2.3.5.6 META_OFFSETVIEWPORTORG Record | `META_OFFSETVIEWPORTORG` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9d9ea10a-16ea-4967-b951-4aa4efd0354f) |
| 147 | 2.3.5.7 | 2.3.5.7 META_OFFSETWINDOWORG Record | `META_OFFSETWINDOWORG` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6a411d75-d922-4f6a-8fc2-4360766499de) |
| 148 | 2.3.5.8 | 2.3.5.8 META_REALIZEPALETTE Record | `META_REALIZEPALETTE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d110e35e-1578-46f2-a654-1528d31e9e7c) |
| 149 | 2.3.5.9 | 2.3.5.9 META_RESIZEPALETTE Record | `META_RESIZEPALETTE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/60422f8c-bc41-4f96-a328-2f4d2ddaa49e) |
| 150 | 2.3.5.10 | 2.3.5.10 META_RESTOREDC Record | `META_RESTOREDC` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0ba2dee6-e4eb-4a84-ac37-29c0ef1e2cb8) |
| 151 | 2.3.5.11 | 2.3.5.11 META_SAVEDC Record | `META_SAVEDC` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a5c76d62-817b-40ca-8661-2bc835246c8d) |
| 152 | 2.3.5.12 | 2.3.5.12 META_SCALEVIEWPORTEXT Record | `META_SCALEVIEWPORTEXT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3742ef91-28b9-4a54-97d8-35959662b8c1) |
| 153 | 2.3.5.13 | 2.3.5.13 META_SCALEWINDOWEXT Record | `META_SCALEWINDOWEXT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/8e5dfa2b-2107-4726-86c3-81ec3380016a) |
| 154 | 2.3.5.14 | 2.3.5.14 META_SETBKCOLOR Record | `META_SETBKCOLOR` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/477d3e05-36e6-4fee-a5e3-60149ee71fd5) |
| 155 | 2.3.5.15 | 2.3.5.15 META_SETBKMODE Record | `META_SETBKMODE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4703ae29-2123-4ab1-8b85-70ba241549b4) |
| 156 | 2.3.5.16 | 2.3.5.16 META_SETLAYOUT Record | `META_SETLAYOUT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ff018bbe-75db-4756-8f7b-9177e84c3b02) |
| 157 | 2.3.5.17 | 2.3.5.17 META_SETMAPMODE Record | `META_SETMAPMODE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c70612fb-5beb-4adf-b919-8f55deba943a) |
| 158 | 2.3.5.18 | 2.3.5.18 META_SETMAPPERFLAGS Record | `META_SETMAPPERFLAGS` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d8a0fd62-ac52-46ba-8e0e-ca65ea094092) |
| 159 | 2.3.5.19 | 2.3.5.19 META_SETPALENTRIES Record | `META_SETPALENTRIES` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ae4f351a-073a-4737-8741-441d2e4a5381) |
| 160 | 2.3.5.20 | 2.3.5.20 META_SETPOLYFILLMODE Record | `META_SETPOLYFILLMODE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/51c4e270-c9e4-4ed2-b538-e5df407eb477) |
| 161 | 2.3.5.21 | 2.3.5.21 META_SETRELABS Record | `META_SETRELABS` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b29768d2-17f2-4053-a3f0-2f65917f046b) |
| 162 | 2.3.5.22 | 2.3.5.22 META_SETROP2 Record | `META_SETROP2` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/8e632416-efc7-40ba-b692-5376cbcd4aad) |
| 163 | 2.3.5.23 | 2.3.5.23 META_SETSTRETCHBLTMODE Record | `META_SETSTRETCHBLTMODE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/eba242ea-bc6b-4cc0-b326-256ca8d27fde) |
| 164 | 2.3.5.24 | 2.3.5.24 META_SETTEXTALIGN Record | `META_SETTEXTALIGN` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/562b5f06-dc3e-4446-bb2f-9ada932a8f9d) |
| 165 | 2.3.5.25 | 2.3.5.25 META_SETTEXTCHAREXTRA Record | `META_SETTEXTCHAREXTRA` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e9ac157a-cb53-406d-be53-f249cd5b2dff) |
| 166 | 2.3.5.26 | 2.3.5.26 META_SETTEXTCOLOR Record | `META_SETTEXTCOLOR` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2bdfee2b-3016-4a6a-b4cd-c725ce9cb2a0) |
| 167 | 2.3.5.27 | 2.3.5.27 META_SETTEXTJUSTIFICATION Record | `META_SETTEXTJUSTIFICATION` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d215fe8f-d500-4b8c-aac5-129a7f7af88c) |
| 168 | 2.3.5.28 | 2.3.5.28 META_SETVIEWPORTEXT Record | `META_SETVIEWPORTEXT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d558b1a4-26ba-4ad6-a9c8-c3caecaf0b1a) |
| 169 | 2.3.5.29 | 2.3.5.29 META_SETVIEWPORTORG Record | `META_SETVIEWPORTORG` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a508f8e1-8c3d-499b-a800-9dc8e1199d0b) |
| 170 | 2.3.5.30 | 2.3.5.30 META_SETWINDOWEXT Record | `META_SETWINDOWEXT` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/28fbdde6-22ee-4e49-b162-abf826f5bc00) |
| 171 | 2.3.5.31 | 2.3.5.31 META_SETWINDOWORG Record | `META_SETWINDOWORG` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6e6195bf-6e89-467b-babc-2681eb290357) |
| 173 | 2.3.6.1 | 2.3.6.1 META_ESCAPE Record | `META_ESCAPE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a2f3ad96-e655-4f24-a371-d968aeb53852) |
| 197 | 2.3.6.25 | 2.3.6.25 META_ESCAPE_ENHANCED_METAFILE Record | `META_ESCAPE_ENHANCED_METAFILE` | [页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/cfc88064-d86d-4b52-9374-3ce27d456179) |

## 6. 记录 ↔ 测试证据（73 条记录页）

| 记录 | 直接标识符测试 | 样本测试 | 证据条数 |
| --- | --- | --- | ---: |
| `META_EOF` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 7 |
| `META_REALIZEPALETTE` | — | — | 0 |
| `META_SETPALENTRIES` | — | — | 0 |
| `META_SETBKMODE` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 7 |
| `META_SETMAPMODE` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf) | 2 |
| `META_SETROP2` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf) | 2 |
| `META_SETRELABS` | — | — | 0 |
| `META_SETPOLYFILLMODE` | `TestRasterPolyPolygonAlternateCancels` | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf) | 3 |
| `META_SETSTRETCHBLTMODE` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf) | 2 |
| `META_SETTEXTCHAREXTRA` | — | — | 0 |
| `META_RESTOREDC` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf) | 2 |
| `META_RESIZEPALETTE` | — | — | 0 |
| `META_DIBCREATEPATTERNBRUSH` | — | — | 0 |
| `META_SETLAYOUT` | — | — | 0 |
| `META_SETBKCOLOR` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 7 |
| `META_SETTEXTCOLOR` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 7 |
| `META_OFFSETVIEWPORTORG` | — | — | 0 |
| `META_LINETO` | — | TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf) | 2 |
| `META_MOVETO` | — | TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf) | 2 |
| `META_OFFSETCLIPRGN` | — | — | 0 |
| `META_FILLREGION` | — | — | 0 |
| `META_SETMAPPERFLAGS` | — | — | 0 |
| `META_SELECTPALETTE` | — | — | 0 |
| `META_POLYGON` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf) | 2 |
| `META_POLYLINE` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf) | 2 |
| `META_SETTEXTJUSTIFICATION` | — | — | 0 |
| `META_SETWINDOWORG` | `TestDrawingRecordsRasterPlayback`、`TestRasterConcavePolygonNotOverFilled`、`TestRasterFitsWholePicture`、`TestRasterFrameOnlyRectangleDrawsNothing`、`TestRasterNullBrushDoesNotFill`、`TestRasterPolyPolygonAlternateCancels` | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 13 |
| `META_SETWINDOWEXT` | `TestDrawingRecordsRasterPlayback`、`TestRasterConcavePolygonNotOverFilled`、`TestRasterFitsWholePicture`、`TestRasterFrameOnlyRectangleDrawsNothing`、`TestRasterNullBrushDoesNotFill`、`TestRasterPolyPolygonAlternateCancels` | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 13 |
| `META_SETVIEWPORTORG` | — | — | 0 |
| `META_SETVIEWPORTEXT` | — | — | 0 |
| `META_OFFSETWINDOWORG` | — | — | 0 |
| `META_SCALEWINDOWEXT` | — | — | 0 |
| `META_SCALEVIEWPORTEXT` | — | — | 0 |
| `META_EXCLUDECLIPRECT` | — | — | 0 |
| `META_INTERSECTCLIPRECT` | — | — | 0 |
| `META_ELLIPSE` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf) | 2 |
| `META_FLOODFILL` | — | — | 0 |
| `META_FRAMEREGION` | — | — | 0 |
| `META_ANIMATEPALETTE` | — | — | 0 |
| `META_TEXTOUT` | `TestDrawingRecordsRasterPlayback` | — | 1 |
| `META_POLYPOLYGON` | — | — | 0 |
| `META_EXTFLOODFILL` | — | — | 0 |
| `META_RECTANGLE` | `TestDrawingRecordsRasterPlayback`、`TestRasterFitsWholePicture`、`TestRasterFrameOnlyRectangleDrawsNothing`、`TestRasterNullBrushDoesNotFill` | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf) | 6 |
| `META_SETPIXEL` | `TestDrawingRecordsRasterPlayback` | — | 1 |
| `META_ROUNDRECT` | `TestDrawingRecordsRasterPlayback` | — | 1 |
| `META_PATBLT` | `TestDrawingRecordsRasterPlayback` | — | 1 |
| `META_SAVEDC` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf) | 2 |
| `META_PIE` | `TestDrawingRecordsRasterPlayback` | — | 1 |
| `META_STRETCHBLT` | — | — | 0 |
| `META_ESCAPE` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 7 |
| `META_INVERTREGION` | — | — | 0 |
| `META_PAINTREGION` | — | — | 0 |
| `META_SELECTCLIPREGION` | — | — | 0 |
| `META_SELECTOBJECT` | `TestDrawingRecordsRasterPlayback`、`TestRasterConcavePolygonNotOverFilled`、`TestRasterFitsWholePicture`、`TestRasterFrameOnlyRectangleDrawsNothing`、`TestRasterNullBrushDoesNotFill`、`TestRasterPolyPolygonAlternateCancels` | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 13 |
| `META_SETTEXTALIGN` | — | TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 5 |
| `META_ARC` | `TestDrawingRecordsRasterPlayback` | — | 1 |
| `META_CHORD` | `TestDrawingRecordsRasterPlayback` | — | 1 |
| `META_BITBLT` | — | — | 0 |
| `META_EXTTEXTOUT` | — | TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 5 |
| `META_SETDIBTODEV` | — | — | 0 |
| `META_DIBBITBLT` | — | — | 0 |
| `META_DIBSTRETCHBLT` | — | — | 0 |
| `META_STRETCHDIB` | — | — | 0 |
| `META_DELETEOBJECT` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 7 |
| `META_CREATEPALETTE` | — | — | 0 |
| `META_CREATEPATTERNBRUSH` | — | — | 0 |
| `META_CREATEPENINDIRECT` | `TestDrawingRecordsRasterPlayback` | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf) | 5 |
| `META_CREATEFONTINDIRECT` | — | TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 5 |
| `META_CREATEBRUSHINDIRECT` | `TestDrawingRecordsRasterPlayback` | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf) | 3 |
| `META_CREATEREGION` | — | — | 0 |
| `META_HEADER` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 7 |
| `META_PLACEABLE` | — | TestNewWMFTestdata(testdata/2doorvan.wmf)；TestNewWMFTestdata(testdata/image1.wmf)；TestNewWMFTestdata(testdata/image4.wmf)；TestPluginWMFSamplesRasterize(testdata/2doorvan.wmf)；TestPluginWMFSamplesRasterize(testdata/image1.wmf)；TestPluginWMFSamplesRasterize(testdata/image4.wmf)；TestRenderToSVGTestdata(testdata/image1.wmf) | 7 |
| `META_ESCAPE_ENHANCED_METAFILE` | — | — | 0 |

## 7. 离线样本与技术（3 个样本）

技术参数：`0x9AC6CDD7`；`XOR of the 10 WORDs Key..Reserved must equal Checksum; equivalently, the XOR of all 11 WORDs including Checksum is 0`；记录起始偏移 40；记录头 6 字节；WORD 2 字节。

| 文件 | 字节 | SHA-256 | 记录数 | 结束偏移 | 尾随字节 | 尺寸 | 关联测试 |
| --- | ---: | --- | ---: | ---: | ---: | --- | --- |
| `testdata/2doorvan.wmf` | 7798 | `df08c30f4123c4e27bba19fc11029ce3744859326bede0352e762b7c4b8ce0d8` | 320 | 7752 | 46 | 1905×692 | `TestNewWMFTestdata`、`TestPluginWMFSamplesRasterize` |
| `testdata/image1.wmf` | 1544 | `cd927ed80349dce4d2170a6385f68fa3a797e72386b2062f9f277b8c19b830ce` | 81 | 1544 | 0 | 12135×740 | `TestNewWMFTestdata`、`TestPluginWMFSamplesRasterize`、`TestRenderToSVGTestdata` |
| `testdata/image4.wmf` | 908 | `6c0cb9083d98fbc9f469aab48771cac8ab6edda650bff4f5b1de58dd33d60679` | 50 | 908 | 0 | 2752×1664 | `TestNewWMFTestdata`、`TestPluginWMFSamplesRasterize` |

## 8. 验证方法与测试清单

清单（[`WMF-COVERAGE.json`](./WMF-COVERAGE.json)）与上述所有数字由 [`coverage_test.go`](../coverage_test.go) 的测试校验：

| 测试 | 校验内容 |
| --- | --- |
| `TestCoverageOrderedJSON` | JSON 键顺序、零空数组/空对象/空字符串/null 路径清单 |
| `TestCoverageSummaries` | summaries 各计数字段与分布 |
| `TestCoverageRecords` | 70 条常量记录的常量、注册、parse 位置、字段/规则基本约束 |
| `TestCoverageSpecOnly` | 3 条规范专有记录页面与字段 |
| `TestCoverageVariants` | 4 个父记录的 8 个位图变体页面、字段与规则 |
| `TestCoverageRules` | 规则句、lowercaseModal、规则数分布 |
| `TestCoverageSpecAndToc` | 规范元数据、来源、242 节目录、Escape 子记录、非记录条目 |
| `TestCoverageFieldsAndGaps` | 字段/字节/可选字段统计、knownGaps 与 globalGaps |
| `TestCoverageTestRefs` | 测试证据（direct-identifier 与样本）与 manifest 测试登记 |
| `TestCoverageManifest` | testdata/manifest.json 二进制复算（大小、SHA-256、Placeable、头、EOF、尾随字节、记录分布） |
| `TestCoverageGoAST` | go/ast 重算常量位置、parser 注册、parse 函数声明、struct 集合、parser 分析与测试函数集合 |
| `TestCoverageDocsPresent` | 本文档与 WMF-COVERAGE.md 的存在性、文本格式与关键统计文本 |

复现命令：`go test ./... -count=1`（仅覆盖审计：`go test ./... -count=1 -run TestCoverage`）。

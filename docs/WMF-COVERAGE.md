# MS-WMF 18.0 覆盖矩阵

> 本文档由 [`docs/WMF-COVERAGE.json`](./WMF-COVERAGE.json) 自动生成（生成日期：2026-12-27，schemaVersion=1）；
> 请勿手工编辑。反向追踪（常量 / parser / analysis）见 [`WMF-SPEC-TRACEABILITY.md`](./WMF-SPEC-TRACEABILITY.md)，
> 推进计划见 [`WMF-COMPLETE-SUPPORT-ROADMAP.md`](./WMF-COMPLETE-SUPPORT-ROADMAP.md)，测试样本见 [`testdata/manifest.json`](../testdata/manifest.json)。
> 一致性由 `coverage_test.go` 中的 `TestCoverage*` 校验。

## 1. 基线元数据

| 项 | 值 |
| --- | --- |
| 规范 | MS-WMF: Windows Metafile Format |
| 版本 | 18.0（Major，修订日期 2024-04-23） |
| 修订记录 | [第 18.0 版修订页](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4813e7fd-52d0-4f42-965f-228c8b7488d2)（根页更新 2024-10-30） |
| 根 UUID | `4813e7fd-52d0-4f42-965f-228c8b7488d2` |
| 链接模板 | `https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/{}` |
| 目录快照节点 | 242 |
| 修订历史行数 | 58（含 57 条历史版本） |
| 清单生成日期 | 2026-12-27 |

数据来源：

| 来源键 | 说明 |
| --- | --- |
| `specToc` | MS-WMF 18.0 目录快照（242 节点） |
| `recordPages` | MS-WMF 2.3 记录页快照（129 页：73 记录/容器 + 8 位图变体 + 42 Escape 子记录 + 6 容器） |
| `rootPage` | MS-WMF 根页修订历史（58 行） |
| `constants` | wmf.go 常量与 parser 注册/函数位置 |
| `testRefs` | testrefs.json（与 go/ast 扫描一致） |
| `manifest` | testdata/manifest.json |

## 2. 术语与图例

状态（`status`，取值集合 8 个，当前使用 3 个）：

- `未审计`、`未实现`、`仅识别`、`部分实现`、`已实现待验证`、`完整支持`、`规范允许忽略`、`扩展/厂商相关`

当前状态分布：

| 状态 | 数量 |
| --- | ---: |
| 部分实现 | 60 |
| 未实现 | 12 |
| 规范允许忽略 | 1 |

后端状态（`backend.raster` / `backend.svg`，取值：`支持`、`降级`、`忽略`、`未接入`、`不适用`）：

| 后端 | 状态 | 数量 |
| --- | --- | ---: |
| raster | 支持 | 31 |
| raster | 降级 | 19 |
| raster | 忽略 | 11 |
| raster | 不适用 | 12 |
| svg | 支持 | 34 |
| svg | 降级 | 13 |
| svg | 忽略 | 11 |
| svg | 未接入 | 3 |
| svg | 不适用 | 12 |

字段/规则约定：

- `language`：简体中文
- `status`：70 个常量记录中 57 个已注册 parser、META_EOF 由 parseRecords 特判、META_HEADER/META_PLACEABLE 由 parseHeader 解析；规范专有且未声明常量的 META_ESCAPE_ENHANCED_METAFILE 标为未实现；META_SETRELABS 按规范 2.3.5.21 标为规范允许忽略；其余未注册常量记录按未实现标注；无“完整支持”条目。
- `fields`：字段名/字节数/类型/描述来自 MS-WMF 2.3 页面；字节数 int 表示固定字节，"variable" 表示可变长；optional 依据字段描述以大小写敏感前缀 `An optional ` 判定。
- `rules`：规则为页面正文中含 MUST/SHOULD/MAY 的句子（去掉 RecordFunction 生成句），变体子页规则归入父记录并以 variant 标注；lowercaseModal 为小写 must/should/may 句子。
- `testRefs`：testRefs 的 direct-identifier 来自 go/ast 扫描 *_test.go 中 Test 函数体内 META_* 标识符；sample:<file> 表示该测试的 manifest samples 与该记录在样本 recordDistribution 中同时出现（HEADER/PLACEABLE 与带 samples 的测试关联）。
- `gaps`：gaps 为当前代码与规范/路线图要求的已知差异；顶层 globalGaps 汇总跨记录问题，knownGaps 为记录级差距展开。
- `backend`：Raster/SVG 后端状态取值：支持/降级/忽略/未接入/不适用。

## 3. 汇总统计

| 指标 | 数值 |
| --- | ---: |
| 规范常量（META_*） | 70 |
| 已注册 parser 的常量 | 57 |
| 未注册 parser 的常量 | 13 |
| 规范记录页（记录/容器） | 73 |
| 其中有常量的记录页 | 70 |
| 规范专有记录页（无常量） | 3 |
| 非记录目录条目 | 165 |
| 目录总节点 | 242 |
| 字段总数（记录 + 规范专有） | 374 |
| 常量记录字段 | 346 |
| 规范专有记录字段 | 28 |
| 可选字段 | 7 |
| 规范规则句（rules） | 87 |
| 小写 must/should/may 句 | 2 |
| 位图变体（variants） | 8 |
| Escape 子记录 | 42 |
| 根页修订行 | 58 |
| 离线样本 | 3 |
| 登记测试 | 11 |
| 已知差距（knownGaps） | 149 |
| 跨记录差距（globalGaps） | 13 |

未注册 parser 的常量（13 个）：`META_EOF`、`META_REALIZEPALETTE`、`META_SETPALENTRIES`、`META_SETRELABS`、`META_RESIZEPALETTE`、`META_DIBCREATEPATTERNBRUSH`、`META_SETLAYOUT`、`META_SETMAPPERFLAGS`、`META_ANIMATEPALETTE`、`META_STRETCHBLT`、`META_BITBLT`、`META_SETDIBTODEV`、`META_CREATEPATTERNBRUSH`

类别分布：

| 类别 | 记录页数 |
| --- | ---: |
| `file-structure` 文件结构 | 3 |
| `object-management` 对象管理 | 7 |
| `dc-and-mapping` DC 与映射 | 19 |
| `dc-stack` DC 栈 | 2 |
| `geometry` 几何 | 13 |
| `region-clip` Region/Clip | 7 |
| `pen-brush` 画笔/画刷 | 4 |
| `text` 文本 | 2 |
| `palette` 调色板 | 4 |
| `bitmap-dib` 位图/DIB | 7 |
| `raster-op` 光栅运算 | 2 |
| `escape` Escape/扩展 | 2 |
| `metadata-reserved` 元数据/保留项 | 1 |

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

可选字段（7 个）：

| 记录 | 字段 |
| --- | --- |
| `META_EXTTEXTOUT` | `Rectangle` |
| `META_EXTTEXTOUT` | `Dx` |
| `META_SETBKMODE` | `Reserved` |
| `META_SETPOLYFILLMODE` | `Reserved` |
| `META_SETROP2` | `Reserved` |
| `META_SETSTRETCHBLTMODE` | `Reserved` |
| `META_SETTEXTALIGN` | `Reserved` |

## 4. 记录页覆盖矩阵（73 条：70 常量记录 + 3 规范专有记录）

| 记录 | 值 | Section | 类别 | 状态 | Parser | Raster | SVG | 测试 | 字段 | 规则 | Gaps | 规范 |
| --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- |
| `META_EOF` | 0x0000 | 2.3.2.1 | 文件结构 | 部分实现 | 特判 | 不适用 | 不适用 | 3 | 2 | 1 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3aa35974-e899-4acc-892a-47a2300948af) |
| `META_REALIZEPALETTE` | 0x0035 | 2.3.5.8 | 调色板 | 未实现 | — | 不适用 | 不适用 | 0 | 2 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d110e35e-1578-46f2-a654-1528d31e9e7c) |
| `META_SETPALENTRIES` | 0x0037 | 2.3.5.19 | 调色板 | 未实现 | — | 不适用 | 不适用 | 0 | 3 | 1 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ae4f351a-073a-4737-8741-441d2e4a5381) |
| `META_SETBKMODE` | 0x0102 | 2.3.5.15 | DC 与映射 | 部分实现 | `parseMETA_SETBKMODE_Record` | 忽略 | 忽略 | 3 | 4 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4703ae29-2123-4ab1-8b85-70ba241549b4) |
| `META_SETMAPMODE` | 0x0103 | 2.3.5.17 | DC 与映射 | 部分实现 | `parseMETA_SETMAPMODE_Record` | 忽略 | 忽略 | 2 | 3 | 1 | 1 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c70612fb-5beb-4adf-b919-8f55deba943a) |
| `META_SETROP2` | 0x0104 | 2.3.5.22 | 光栅运算 | 部分实现 | `parseMETA_SETROP2_Record` | 忽略 | 忽略 | 2 | 4 | 2 | 1 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/8e632416-efc7-40ba-b692-5376cbcd4aad) |
| `META_SETRELABS` | 0x0105 | 2.3.5.21 | 元数据/保留项 | 规范允许忽略 | 无（规范允许忽略） | 忽略 | 忽略 | 0 | 2 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b29768d2-17f2-4053-a3f0-2f65917f046b) |
| `META_SETPOLYFILLMODE` | 0x0106 | 2.3.5.20 | DC 与映射 | 部分实现 | `parseMETA_SETPOLYFILLMODE_Record` | 支持 | 支持 | 3 | 4 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/51c4e270-c9e4-4ed2-b538-e5df407eb477) |
| `META_SETSTRETCHBLTMODE` | 0x0107 | 2.3.5.23 | 光栅运算 | 部分实现 | `parseMETA_SETSTRETCHBLTMODE_Record` | 忽略 | 忽略 | 2 | 4 | 2 | 1 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/eba242ea-bc6b-4cc0-b326-256ca8d27fde) |
| `META_SETTEXTCHAREXTRA` | 0x0108 | 2.3.5.25 | DC 与映射 | 部分实现 | `parseMETA_SETTEXTCHAREXTRA_Record` | 忽略 | 忽略 | 0 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e9ac157a-cb53-406d-be53-f249cd5b2dff) |
| `META_RESTOREDC` | 0x0127 | 2.3.5.10 | DC 栈 | 部分实现 | `parseMETA_RESTOREDC_Record` | 支持 | 支持 | 2 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0ba2dee6-e4eb-4a84-ac37-29c0ef1e2cb8) |
| `META_RESIZEPALETTE` | 0x0139 | 2.3.5.9 | 调色板 | 未实现 | — | 不适用 | 不适用 | 0 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/60422f8c-bc41-4f96-a328-2f4d2ddaa49e) |
| `META_DIBCREATEPATTERNBRUSH` | 0x0142 | 2.3.4.8 | 画笔/画刷 | 未实现 | — | 不适用 | 不适用 | 0 | 5 | 7 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/8e83b605-6a87-4fa6-a1b7-82ba7efaa59f) |
| `META_SETLAYOUT` | 0x0149 | 2.3.5.16 | DC 与映射 | 未实现 | — | 不适用 | 不适用 | 0 | 4 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ff018bbe-75db-4756-8f7b-9177e84c3b02) |
| `META_SETBKCOLOR` | 0x0201 | 2.3.5.14 | DC 与映射 | 部分实现 | `parseMETA_SETBKCOLOR_Record` | 降级 | 降级 | 3 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/477d3e05-36e6-4fee-a5e3-60149ee71fd5) |
| `META_SETTEXTCOLOR` | 0x0209 | 2.3.5.26 | DC 与映射 | 部分实现 | `parseMETA_SETTEXTCOLOR_Record` | 支持 | 支持 | 3 | 3 | 0 | 1 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2bdfee2b-3016-4a6a-b4cd-c725ce9cb2a0) |
| `META_OFFSETVIEWPORTORG` | 0x0211 | 2.3.5.6 | DC 与映射 | 部分实现 | `parseMETA_OFFSETVIEWPORTORG_Record` | 支持 | 支持 | 0 | 4 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9d9ea10a-16ea-4967-b951-4aa4efd0354f) |
| `META_LINETO` | 0x0213 | 2.3.3.10 | 几何 | 部分实现 | `parseMETA_LINETO_Record` | 降级 | 降级 | 2 | 4 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/bf92fda0-2d68-4ea2-8b31-6a0a22574d7f) |
| `META_MOVETO` | 0x0214 | 2.3.5.4 | DC 与映射 | 部分实现 | `parseMETA_MOVETO_Record` | 降级 | 降级 | 2 | 4 | 0 | 1 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b92db99d-2adc-4823-9555-75fd0b7c26cd) |
| `META_OFFSETCLIPRGN` | 0x0220 | 2.3.5.5 | Region/Clip | 部分实现 | `parseMETA_OFFSETCLIPRGN_Record` | 支持 | 支持 | 0 | 4 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/63e5f3cc-7b05-48b8-b602-fdd983eb3bd0) |
| `META_FILLREGION` | 0x0228 | 2.3.3.6 | Region/Clip | 部分实现 | `parseMETA_FILLREGION_Record` | 支持 | 支持 | 0 | 4 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3a60aba5-d143-4383-8c75-7694b64f82ae) |
| `META_SETMAPPERFLAGS` | 0x0231 | 2.3.5.18 | DC 与映射 | 未实现 | — | 不适用 | 不适用 | 0 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d8a0fd62-ac52-46ba-8e0e-ca65ea094092) |
| `META_SELECTPALETTE` | 0x0234 | 2.3.4.11 | 对象管理 | 部分实现 | `parseMETA_SELECTPALETTE_Record` | 忽略 | 忽略 | 0 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4fe7a7fc-be50-4093-a74a-2c4b006006e2) |
| `META_POLYGON` | 0x0324 | 2.3.3.15 | 几何 | 部分实现 | `parseMETA_POLYGON_Record` | 降级 | 降级 | 2 | 4 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0982bbfc-feb7-4f06-a8fb-ad03b465ffea) |
| `META_POLYLINE` | 0x0325 | 2.3.3.14 | 几何 | 部分实现 | `parseMETA_POLYLINE_Record` | 降级 | 支持 | 2 | 4 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ed4e99ac-1c56-42f0-ae01-e4979ceb934c) |
| `META_SETTEXTJUSTIFICATION` | 0x020A | 2.3.5.27 | DC 与映射 | 部分实现 | `parseMETA_SETTEXTJUSTIFICATION_Record` | 忽略 | 忽略 | 0 | 4 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d215fe8f-d500-4b8c-aac5-129a7f7af88c) |
| `META_SETWINDOWORG` | 0x020B | 2.3.5.31 | DC 与映射 | 部分实现 | `parseMETA_SETWINDOWORG_Record` | 支持 | 支持 | 9 | 4 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6e6195bf-6e89-467b-babc-2681eb290357) |
| `META_SETWINDOWEXT` | 0x020C | 2.3.5.30 | DC 与映射 | 部分实现 | `parseMETA_SETWINDOWEXT_Record` | 支持 | 支持 | 9 | 4 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/28fbdde6-22ee-4e49-b162-abf826f5bc00) |
| `META_SETVIEWPORTORG` | 0x020D | 2.3.5.29 | DC 与映射 | 部分实现 | `parseMETA_SETVIEWPORTORG_Record` | 支持 | 支持 | 0 | 4 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a508f8e1-8c3d-499b-a800-9dc8e1199d0b) |
| `META_SETVIEWPORTEXT` | 0x020E | 2.3.5.28 | DC 与映射 | 部分实现 | `parseMETA_SETVIEWPORTEXT_Record` | 支持 | 支持 | 0 | 4 | 0 | 3 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d558b1a4-26ba-4ad6-a9c8-c3caecaf0b1a) |
| `META_OFFSETWINDOWORG` | 0x020F | 2.3.5.7 | DC 与映射 | 部分实现 | `parseMETA_OFFSETWINDOWORG_Record` | 支持 | 支持 | 0 | 4 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6a411d75-d922-4f6a-8fc2-4360766499de) |
| `META_SCALEWINDOWEXT` | 0x0410 | 2.3.5.13 | DC 与映射 | 部分实现 | `parseMETA_SCALEWINDOWEXT_Record` | 支持 | 支持 | 0 | 6 | 0 | 3 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/8e5dfa2b-2107-4726-86c3-81ec3380016a) |
| `META_SCALEVIEWPORTEXT` | 0x0412 | 2.3.5.12 | DC 与映射 | 部分实现 | `parseMETA_SCALEVIEWPORTEXT_Record` | 支持 | 支持 | 0 | 6 | 0 | 3 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3742ef91-28b9-4a54-97d8-35959662b8c1) |
| `META_EXCLUDECLIPRECT` | 0x0415 | 2.3.5.2 | Region/Clip | 部分实现 | `parseMETA_EXCLUDECLIPRECT_Record` | 支持 | 支持 | 0 | 6 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d230f6dc-19df-4c32-aa0c-3c39763679e4) |
| `META_INTERSECTCLIPRECT` | 0x0416 | 2.3.5.3 | Region/Clip | 部分实现 | `parseMETA_INTERSECTCLIPRECT_Record` | 支持 | 支持 | 0 | 6 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7334bf67-dd00-4786-b43d-777a733c5adc) |
| `META_ELLIPSE` | 0x0418 | 2.3.3.3 | 几何 | 部分实现 | `parseMETA_ELLIPSE_Record` | 降级 | 支持 | 2 | 6 | 0 | 1 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/fefd2347-2bb3-4865-b752-c4e80b6f2711) |
| `META_FLOODFILL` | 0x0419 | 2.3.3.7 | 几何 | 部分实现 | `parseMETA_FLOODFILL_Record` | 支持 | 未接入 | 0 | 5 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/79e6c985-17e2-44b5-a392-3fbbe6557674) |
| `META_FRAMEREGION` | 0x0429 | 2.3.3.8 | Region/Clip | 部分实现 | `parseMETA_FRAMEREGION_Record` | 支持 | 支持 | 0 | 6 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/30d629ef-52ee-49c2-aab9-6160ee5a0745) |
| `META_ANIMATEPALETTE` | 0x0436 | 2.3.5.1 | 调色板 | 未实现 | — | 不适用 | 不适用 | 0 | 3 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/abac3df4-c19a-4102-9344-b5bf68fcfa99) |
| `META_TEXTOUT` | 0x0521 | 2.3.3.20 | 文本 | 部分实现 | `parseMETA_TEXTOUT_Record` | 降级 | 降级 | 1 | 6 | 2 | 3 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/96531e1a-1875-49e5-b797-b4c4c50fa789) |
| `META_POLYPOLYGON` | 0x0538 | 2.3.3.16 | 几何 | 部分实现 | `parseMETA_POLYPOLYGON_Record` | 降级 | 降级 | 0 | 3 | 0 | 3 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/941630ee-85e6-4a0f-b02f-1c534b3fa9f8) |
| `META_EXTFLOODFILL` | 0x0548 | 2.3.3.4 | 几何 | 部分实现 | `parseMETA_EXTFLOODFILL_Record` | 支持 | 未接入 | 0 | 6 | 1 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/37ee458f-1479-479c-b508-ba873dc96aa4) |
| `META_RECTANGLE` | 0x041B | 2.3.3.17 | 几何 | 部分实现 | `parseMETA_RECTANGLE_Record` | 降级 | 降级 | 6 | 6 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a8da53a6-f756-49f7-b835-f6d145ede760) |
| `META_SETPIXEL` | 0x041F | 2.3.3.19 | 几何 | 部分实现 | `parseMETA_SETPIXEL_Record` | 降级 | 降级 | 1 | 5 | 0 | 1 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/de9a67c4-2ddb-4e5b-b5df-eca1772af366) |
| `META_ROUNDRECT` | 0x061C | 2.3.3.18 | 几何 | 部分实现 | `parseMETA_ROUNDRECT_Record` | 降级 | 支持 | 1 | 8 | 0 | 1 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/9c262e3b-e631-4343-8b90-0441872f1e9a) |
| `META_PATBLT` | 0x061D | 2.3.3.12 | 位图/DIB | 部分实现 | `parseMETA_PATBLT_Record` | 降级 | 降级 | 1 | 7 | 1 | 3 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/00e25092-a0d3-4b39-a0cf-ab49be6dddcd) |
| `META_SAVEDC` | 0x001E | 2.3.5.11 | DC 栈 | 部分实现 | `parseMETA_SAVEDC_Record` | 支持 | 支持 | 2 | 2 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a5c76d62-817b-40ca-8661-2bc835246c8d) |
| `META_PIE` | 0x081A | 2.3.3.13 | 几何 | 部分实现 | `parseMETA_PIE_Record` | 降级 | 支持 | 1 | 10 | 0 | 1 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b3f3e55f-6f69-4678-87ea-e6feb6af6eeb) |
| `META_STRETCHBLT` | 0x0B23 | 2.3.1.5 | 位图/DIB | 未实现 | — | 不适用 | 不适用 | 0 | 11 | 7 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/61370adb-d37d-48c4-b5dd-7f7a64e0a9ea) |
| `META_ESCAPE` | 0x0626 | 2.3.6.1 | Escape/扩展 | 部分实现 | `parseMETA_ESCAPE_Record` | 忽略 | 忽略 | 3 | 5 | 3 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a2f3ad96-e655-4f24-a371-d968aeb53852) |
| `META_INVERTREGION` | 0x012A | 2.3.3.9 | Region/Clip | 部分实现 | `parseMETA_INVERTREGION_Record` | 支持 | 未接入 | 0 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7d994d5f-1f1d-4858-8e75-d81870ac30e4) |
| `META_PAINTREGION` | 0x012B | 2.3.3.11 | Region/Clip | 部分实现 | `parseMETA_PAINTREGION_Record` | 支持 | 支持 | 0 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/92b05872-d1fc-408d-afba-ddfd6801e198) |
| `META_SELECTCLIPREGION` | 0x012C | 2.3.4.9 | 对象管理 | 部分实现 | `parseMETA_SELECTCLIPREGION_Record` | 支持 | 支持 | 0 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e6d85905-dc15-4d79-9788-f3e007332071) |
| `META_SELECTOBJECT` | 0x012D | 2.3.4.10 | 对象管理 | 部分实现 | `parseMETA_SELECTOBJECT_Record` | 支持 | 支持 | 9 | 3 | 1 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/59b4b6f3-40db-4685-8eda-3be3e4196fb2) |
| `META_SETTEXTALIGN` | 0x012E | 2.3.5.24 | DC 与映射 | 部分实现 | `parseMETA_SETTEXTALIGN_Record` | 降级 | 降级 | 3 | 4 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/562b5f06-dc3e-4446-bb2f-9ada932a8f9d) |
| `META_ARC` | 0x0817 | 2.3.3.1 | 几何 | 部分实现 | `parseMETA_ARC_Record` | 降级 | 支持 | 1 | 10 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/742097b4-5879-4c36-b57e-77e7cc152253) |
| `META_CHORD` | 0x0830 | 2.3.3.2 | 几何 | 部分实现 | `parseMETA_CHORD_Record` | 降级 | 支持 | 1 | 10 | 0 | 1 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/44aa3feb-ab01-47ca-9386-62acf7df5263) |
| `META_BITBLT` | 0x0922 | 2.3.1.1 | 位图/DIB | 未实现 | — | 不适用 | 不适用 | 0 | 9 | 6 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/1aa8c9f6-13f7-40c0-be47-b52ab3d3a649) |
| `META_EXTTEXTOUT` | 0x0A32 | 2.3.3.5 | 文本 | 部分实现 | `parseMETA_EXTTEXTOUT_Record` | 降级 | 降级 | 3 | 9 | 1 | 3 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7d07c44a-a828-4b82-9af0-e0a81cced5a8) |
| `META_SETDIBTODEV` | 0x0D33 | 2.3.1.4 | 位图/DIB | 未实现 | — | 不适用 | 不适用 | 0 | 12 | 1 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d0e77d4d-653f-4535-a4db-1496af84acdc) |
| `META_DIBBITBLT` | 0x0940 | 2.3.1.2 | 位图/DIB | 部分实现 | `parseMETA_DIBBITBLT_Record` | 降级 | 降级 | 0 | 9 | 6 | 3 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/524aa748-f274-4bd3-a4c1-f280bd6cac09) |
| `META_DIBSTRETCHBLT` | 0x0B41 | 2.3.1.3 | 位图/DIB | 部分实现 | `parseMETA_DIBSTRETCHBLT_Record` | 降级 | 降级 | 0 | 11 | 7 | 3 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e666a66f-b29d-4adb-82da-e00eaf032ea6) |
| `META_STRETCHDIB` | 0x0F43 | 2.3.1.6 | 位图/DIB | 部分实现 | `parseMETA_STRETCHDIB_Record` | 支持 | 支持 | 0 | 13 | 3 | 5 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7ebae08d-61ee-4d82-9aa5-9217ba2aa8c1) |
| `META_DELETEOBJECT` | 0x01F0 | 2.3.4.7 | 对象管理 | 部分实现 | `parseMETA_DELETEOBJECT_Record` | 支持 | 支持 | 3 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2a507b8c-6cbc-449d-b95c-faa3fdb6cc15) |
| `META_CREATEPALETTE` | 0x00F7 | 2.3.4.3 | 对象管理 | 部分实现 | `parseMETA_CREATEPALETTE_Record` | 忽略 | 忽略 | 0 | 3 | 1 | 3 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/919f7f04-2484-45ba-bb27-5c59701cd846) |
| `META_CREATEPATTERNBRUSH` | 0x01F9 | 2.3.4.4 | 画笔/画刷 | 未实现 | — | 不适用 | 不适用 | 0 | 6 | 3 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6f1c6ba3-7710-42c1-b6e2-1b776c2f769b) |
| `META_CREATEPENINDIRECT` | 0x02FA | 2.3.4.5 | 画笔/画刷 | 部分实现 | `parseMETA_CREATEPENINDIRECT_Record` | 支持 | 支持 | 3 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/bdb95c1f-c3e7-41cf-8b56-879c6f3441c3) |
| `META_CREATEFONTINDIRECT` | 0x02FB | 2.3.4.2 | 对象管理 | 部分实现 | `parseMETA_CREATEFONTINDIRECT_Record` | 支持 | 支持 | 3 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/6040492f-7b58-49bd-bfef-ef1126bdffe3) |
| `META_CREATEBRUSHINDIRECT` | 0x02FC | 2.3.4.1 | 画笔/画刷 | 部分实现 | `parseMETA_CREATEBRUSHINDIRECT_Record` | 支持 | 支持 | 3 | 3 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/8331e35d-0f97-4ec3-b3b0-cfb3281c0642) |
| `META_CREATEREGION` | 0x06FF | 2.3.4.6 | 对象管理 | 部分实现 | `parseMETA_CREATEREGION_Record` | 支持 | 支持 | 0 | 3 | 0 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c9f5f945-2efd-4154-a9ea-3f4dfa59b917) |
| `META_HEADER` | — | 2.3.2.2 | 文件结构 | 部分实现 | — | 支持 | 支持 | 3 | 8 | 3 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d169108a-e3fe-436a-bb44-bea61a46ce56) |
| `META_PLACEABLE` | — | 2.3.2.3 | 文件结构 | 部分实现 | — | 支持 | 支持 | 3 | 6 | 5 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/828e1864-7fe7-42d8-ab0a-1de161b32f27) |
| `META_ESCAPE_ENHANCED_METAFILE` | — | 2.3.6.25 | Escape/扩展 | 未实现 | — | 忽略 | 忽略 | 0 | 14 | 10 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/cfc88064-d86d-4b52-9374-3ce27d456179) |

说明：`测试` 列为该记录关联的不同测试函数数量（direct-identifier 或样本）；`规则` 列仅统计非变体规则（变体规则见第 5 节）。

### 4.1 规范专有记录（无常量）

| 记录 | Section | 状态 | 依据 | 后端 | 备注 |
| --- | --- | --- | --- | --- | --- |
| `META_HEADER` | 2.3.2.2 | 部分实现 | 由 parseHeader (wmf.go:548) 按位置读取，未注册到 parser 映射；缺少规范要求的部分校验（见 gaps）。 | 支持/支持 |  |
| `META_PLACEABLE` | 2.3.2.3 | 部分实现 | 由 parseHeader (wmf.go:548) 通过 Key==0x9AC6CDD7 识别并读取，未注册到 parser 映射；未校验 Checksum 与部分字段约束（见 gaps）。 | 支持/支持 |  |
| `META_ESCAPE_ENHANCED_METAFILE` | 2.3.6.25 | 未实现 | 规范 2.3.6.25 定义；源码无常量声明、无 parser；META_ESCAPE 记录仅按通用 payload 跳过，未解析 EscapeFunction 0x000F 的增强元文件数据。 | 忽略/忽略 | 作为 META_ESCAPE (0x0626) 的 EscapeFunction 0x000F 载体；源码未声明该常量与 parser。 |

### 4.2 状态依据与解析备注

- `META_EOF`（2.3.2.1）：常量已声明；parseRecords (wmf.go:2461) 以 record.RecordFunction == META_EOF 直接 break，未注册 parser；未校验 RecordSize==3 与尾随字节。；parseNote: parseRecords 内 `record.RecordFunction == META_EOF` 特判 break
- `META_REALIZEPALETTE`（2.3.5.8）：常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。
- `META_SETPALENTRIES`（2.3.5.19）：常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。
- `META_SETBKMODE`（2.3.5.15）：已注册 parser parseMETA_SETBKMODE_Record(wmf.go)（wmf.go:406），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETMAPMODE`（2.3.5.17）：已注册 parser parseMETA_SETMAPMODE_Record(wmf.go)（wmf.go:430），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETROP2`（2.3.5.22）：已注册 parser parseMETA_SETROP2_Record(wmf.go)（wmf.go:437），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETRELABS`（2.3.5.21）：规范 2.3.5.21 META_SETRELABS Record 摘要：The META_SETRELABS Record is reserved and not supported.；源码声明常量但未注册 parser，记录流走通用跳过路径；仍需按 P1 安全边界解析并测试。；ignoreBasis: MS-WMF 2.3.5.21 META_SETRELABS Record: The META_SETRELABS Record is reserved and not supported.
- `META_SETPOLYFILLMODE`（2.3.5.20）：已注册 parser parseMETA_SETPOLYFILLMODE_Record(wmf.go)（wmf.go:438），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETSTRETCHBLTMODE`（2.3.5.23）：已注册 parser parseMETA_SETSTRETCHBLTMODE_Record(wmf.go)（wmf.go:433），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETTEXTCHAREXTRA`（2.3.5.25）：已注册 parser parseMETA_SETTEXTCHAREXTRA_Record(wmf.go)（wmf.go:419），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_RESTOREDC`（2.3.5.10）：已注册 parser parseMETA_RESTOREDC_Record(wmf.go)（wmf.go:443），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_RESIZEPALETTE`（2.3.5.9）：常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。
- `META_DIBCREATEPATTERNBRUSH`（2.3.4.8）：常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。
- `META_SETLAYOUT`（2.3.5.16）：常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。
- `META_SETBKCOLOR`（2.3.5.14）：已注册 parser parseMETA_SETBKCOLOR_Record(wmf.go)（wmf.go:407），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETTEXTCOLOR`（2.3.5.26）：已注册 parser parseMETA_SETTEXTCOLOR_Record(wmf.go)（wmf.go:424），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_OFFSETVIEWPORTORG`（2.3.5.6）：已注册 parser parseMETA_OFFSETVIEWPORTORG_Record(wmf.go)（wmf.go:451），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_LINETO`（2.3.3.10）：已注册 parser parseMETA_LINETO_Record(wmf.go)（wmf.go:457），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_MOVETO`（2.3.5.4）：已注册 parser parseMETA_MOVETO_Record(wmf.go)（wmf.go:425），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_OFFSETCLIPRGN`（2.3.5.5）：已注册 parser parseMETA_OFFSETCLIPRGN_Record(p4_region.go)（wmf.go:583），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_FILLREGION`（2.3.3.6）：已注册 parser parseMETA_FILLREGION_Record(p4_region.go)（wmf.go:584），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETMAPPERFLAGS`（2.3.5.18）：常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。
- `META_SELECTPALETTE`（2.3.4.11）：已注册 parser parseMETA_SELECTPALETTE_Record(records_draw.go)（wmf.go:468），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_POLYGON`（2.3.3.15）：已注册 parser parseMETA_POLYGON_Record(wmf.go)（wmf.go:444），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_POLYLINE`（2.3.3.14）：已注册 parser parseMETA_POLYLINE_Record(wmf.go)（wmf.go:446），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETTEXTJUSTIFICATION`（2.3.5.27）：已注册 parser parseMETA_SETTEXTJUSTIFICATION_Record(records_draw.go)（wmf.go:471），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETWINDOWORG`（2.3.5.31）：已注册 parser parseMETA_SETWINDOWORG_Record(wmf.go)（wmf.go:409），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETWINDOWEXT`（2.3.5.30）：已注册 parser parseMETA_SETWINDOWEXT_Record(wmf.go)（wmf.go:410），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETVIEWPORTORG`（2.3.5.29）：已注册 parser parseMETA_SETVIEWPORTORG_Record(wmf.go)（wmf.go:448），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETVIEWPORTEXT`（2.3.5.28）：已注册 parser parseMETA_SETVIEWPORTEXT_Record(wmf.go)（wmf.go:449），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_OFFSETWINDOWORG`（2.3.5.7）：已注册 parser parseMETA_OFFSETWINDOWORG_Record(wmf.go)（wmf.go:450），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SCALEWINDOWEXT`（2.3.5.13）：已注册 parser parseMETA_SCALEWINDOWEXT_Record(wmf.go)（wmf.go:452），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SCALEVIEWPORTEXT`（2.3.5.12）：已注册 parser parseMETA_SCALEVIEWPORTEXT_Record(wmf.go)（wmf.go:453），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_EXCLUDECLIPRECT`（2.3.5.2）：已注册 parser parseMETA_EXCLUDECLIPRECT_Record(records_draw.go)（wmf.go:470），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_INTERSECTCLIPRECT`（2.3.5.3）：已注册 parser parseMETA_INTERSECTCLIPRECT_Record(records_draw.go)（wmf.go:469），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_ELLIPSE`（2.3.3.3）：已注册 parser parseMETA_ELLIPSE_Record(wmf.go)（wmf.go:445），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_FLOODFILL`（2.3.3.7）：已注册 parser parseMETA_FLOODFILL_Record(wmf.go)（wmf.go:454），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_FRAMEREGION`（2.3.3.8）：已注册 parser parseMETA_FRAMEREGION_Record(p4_region.go)（wmf.go:585），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_ANIMATEPALETTE`（2.3.5.1）：常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。
- `META_TEXTOUT`（2.3.3.20）：已注册 parser parseMETA_TEXTOUT_Record(records_draw.go)（wmf.go:422），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_POLYPOLYGON`（2.3.3.16）：已注册 parser parseMETA_POLYPOLYGON_Record(wmf.go)（wmf.go:456），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_EXTFLOODFILL`（2.3.3.4）：已注册 parser parseMETA_EXTFLOODFILL_Record(p4_region.go)（wmf.go:586），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_RECTANGLE`（2.3.3.17）：已注册 parser parseMETA_RECTANGLE_Record(wmf.go)（wmf.go:447），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETPIXEL`（2.3.3.19）：已注册 parser parseMETA_SETPIXEL_Record(records_draw.go)（wmf.go:464），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_ROUNDRECT`（2.3.3.18）：已注册 parser parseMETA_ROUNDRECT_Record(records_draw.go)（wmf.go:463），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_PATBLT`（2.3.3.12）：已注册 parser parseMETA_PATBLT_Record(records_draw.go)（wmf.go:465），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SAVEDC`（2.3.5.11）：已注册 parser parseMETA_SAVEDC_Record(wmf.go)（wmf.go:429），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_PIE`（2.3.3.13）：已注册 parser parseMETA_PIE_Record(records_draw.go)（wmf.go:462），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_STRETCHBLT`（2.3.1.5）：常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。
- `META_ESCAPE`（2.3.6.1）：已注册 parser parseMETA_ESCAPE_Record(wmf.go)（wmf.go:415），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_INVERTREGION`（2.3.3.9）：已注册 parser parseMETA_INVERTREGION_Record(p4_region.go)（wmf.go:587），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_PAINTREGION`（2.3.3.11）：已注册 parser parseMETA_PAINTREGION_Record(p4_region.go)（wmf.go:588），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SELECTCLIPREGION`（2.3.4.9）：已注册 parser parseMETA_SELECTCLIPREGION_Record(p4_region.go)（wmf.go:589），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SELECTOBJECT`（2.3.4.10）：已注册 parser parseMETA_SELECTOBJECT_Record(wmf.go)（wmf.go:427），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETTEXTALIGN`（2.3.5.24）：已注册 parser parseMETA_SETTEXTALIGN_Record(wmf.go)（wmf.go:408），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_ARC`（2.3.3.1）：已注册 parser parseMETA_ARC_Record(records_draw.go)（wmf.go:460），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_CHORD`（2.3.3.2）：已注册 parser parseMETA_CHORD_Record(records_draw.go)（wmf.go:461），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_BITBLT`（2.3.1.1）：常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。
- `META_EXTTEXTOUT`（2.3.3.5）：已注册 parser parseMETA_EXTTEXTOUT_Record(wmf.go)（wmf.go:421），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_SETDIBTODEV`（2.3.1.4）：常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。
- `META_DIBBITBLT`（2.3.1.2）：已注册 parser parseMETA_DIBBITBLT_Record(records_draw.go)（wmf.go:467），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_DIBSTRETCHBLT`（2.3.1.3）：已注册 parser parseMETA_DIBSTRETCHBLT_Record(records_draw.go)（wmf.go:466），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_STRETCHDIB`（2.3.1.6）：已注册 parser parseMETA_STRETCHDIB_Record(wmf.go)（wmf.go:458），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_DELETEOBJECT`（2.3.4.7）：已注册 parser parseMETA_DELETEOBJECT_Record(wmf.go)（wmf.go:428），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_CREATEPALETTE`（2.3.4.3）：已注册 parser parseMETA_CREATEPALETTE_Record(wmf.go)（wmf.go:455），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_CREATEPATTERNBRUSH`（2.3.4.4）：常量已声明但未注册 parser；parseRecords 走通用跳过路径（fmt.Println + readByte），记录正文未解析。
- `META_CREATEPENINDIRECT`（2.3.4.5）：已注册 parser parseMETA_CREATEPENINDIRECT_Record(wmf.go)（wmf.go:440），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_CREATEFONTINDIRECT`（2.3.4.2）：已注册 parser parseMETA_CREATEFONTINDIRECT_Record(wmf.go)（wmf.go:426），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_CREATEBRUSHINDIRECT`（2.3.4.1）：已注册 parser parseMETA_CREATEBRUSHINDIRECT_Record(wmf.go)（wmf.go:439），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_CREATEREGION`（2.3.4.6）：已注册 parser parseMETA_CREATEREGION_Record(p4_region.go)（wmf.go:590），但字段/语义与后端能力仅部分覆盖；差异见 gaps。
- `META_HEADER`（2.3.2.2）：由 parseHeader (wmf.go:548) 按位置读取，未注册到 parser 映射；缺少规范要求的部分校验（见 gaps）。
- `META_PLACEABLE`（2.3.2.3）：由 parseHeader (wmf.go:548) 通过 Key==0x9AC6CDD7 识别并读取，未注册到 parser 映射；未校验 Checksum 与部分字段约束（见 gaps）。
- `META_ESCAPE_ENHANCED_METAFILE`（2.3.6.25）：规范 2.3.6.25 定义；源码无常量声明、无 parser；META_ESCAPE 记录仅按通用 payload 跳过，未解析 EscapeFunction 0x000F 的增强元文件数据。；note: 作为 META_ESCAPE (0x0626) 的 EscapeFunction 0x000F 载体；源码未声明该常量与 parser。

## 5. 位图变体（8 个）

| 父记录 | 变体 | Section | 字段 | 规则 | 页面 |
| --- | --- | --- | ---: | ---: | --- |
| `META_STRETCHBLT` | With Bitmap | 2.3.1.5.1 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4839ba2c-dd96-4be1-aa3e-a313a988282b) |
| `META_STRETCHBLT` | Without Bitmap | 2.3.1.5.2 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/daa4f021-6859-4f33-9e09-7f9d83c3bc7f) |
| `META_BITBLT` | With Bitmap | 2.3.1.1.1 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0d703ede-9633-47a0-a92d-c98b2bca6a2b) |
| `META_BITBLT` | Without Bitmap | 2.3.1.1.2 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e6dd5312-c622-4fb9-9945-22297cee3ad4) |
| `META_DIBBITBLT` | With Bitmap | 2.3.1.2.1 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c3a7b991-1e6f-4321-a514-f865c6ee67c1) |
| `META_DIBBITBLT` | Without Bitmap | 2.3.1.2.2 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2ed4212a-8054-4414-b3f8-d37aa7ee1355) |
| `META_DIBSTRETCHBLT` | With Bitmap | 2.3.1.3.1 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3306ee6b-e7c1-4bef-af95-a75a040afadc) |
| `META_DIBSTRETCHBLT` | Without Bitmap | 2.3.1.3.2 | 2 | 2 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/f183eeb7-98d7-4948-8b62-718600d5eee6) |

## 6. Escape 子记录（42 个）

| Section | 标题 | 目录 index | 页面 |
| --- | --- | ---: | --- |
| 2.3.6.2 | 2.3.6.2 ABORTDOC Record | 174 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b49a160b-ae4b-49e9-944b-b11cf5d6cf20) |
| 2.3.6.3 | 2.3.6.3 BEGIN_PATH Record | 175 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/ac6c557a-db07-43e7-8054-bbcac49be22c) |
| 2.3.6.4 | 2.3.6.4 CHECKJPEGFORMAT Record | 176 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e400a122-a1ce-4d21-a317-8562cdbebcdb) |
| 2.3.6.5 | 2.3.6.5 CHECKPNGFORMAT Record | 177 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/81d4f468-4a8a-4565-a556-c795d2404551) |
| 2.3.6.6 | 2.3.6.6 CLIP_TO_PATH Record | 178 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4f55db44-5e85-42d7-aa78-0529270d4631) |
| 2.3.6.7 | 2.3.6.7 CLOSECHANNEL Record | 179 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e45db47c-d6b3-4830-a89c-40ba385dbbc7) |
| 2.3.6.8 | 2.3.6.8 DOWNLOADFACE Record | 180 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/5c6d7a7c-51a8-4221-9491-f2e9c9303333) |
| 2.3.6.9 | 2.3.6.9 DOWNLOADHEADER Record | 181 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/b9d0b1fd-90f3-4e7a-bd33-9c2f13f76f5a) |
| 2.3.6.10 | 2.3.6.10 DRAWPATTERNRECT Record | 182 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/f8294b86-f8f8-4d32-a1b7-8f35f4890341) |
| 2.3.6.11 | 2.3.6.11 ENCAPSULATED_POSTSCRIPT Record | 183 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a7ee8fe3-f4c7-4a89-ba74-0d73651fa5a0) |
| 2.3.6.12 | 2.3.6.12 END_PATH Record | 184 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/403d5b60-970d-41fc-835d-da9cbcc35ab0) |
| 2.3.6.13 | 2.3.6.13 ENDDOC Record | 185 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2ec22537-3a15-4aa7-aa4b-39b62a12452c) |
| 2.3.6.14 | 2.3.6.14 EPSPRINTING Record | 186 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/91e797ef-c408-4bb1-8b3f-f0ffa46c1923) |
| 2.3.6.15 | 2.3.6.15 EXTTEXTOUT Record | 187 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3479aa6a-49ee-4f7f-883b-f9bf50affa0d) |
| 2.3.6.16 | 2.3.6.16 GETCOLORTABLE Record | 188 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7b11d007-0c8c-4bc7-af80-721e0bb7990f) |
| 2.3.6.17 | 2.3.6.17 GETDEVICEUNITS Record | 189 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/98a00c4b-c2d2-42b8-acb4-f72ce38b0dae) |
| 2.3.6.18 | 2.3.6.18 GETEXTENDEDTEXTMETRICS Record | 190 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3c8fb8c3-050b-4cff-afb1-00661fd89faf) |
| 2.3.6.19 | 2.3.6.19 GETFACENAME Record | 191 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3204f004-3743-40d3-ad33-6ee450bc4316) |
| 2.3.6.20 | 2.3.6.20 GETPAIRKERNTABLE Record | 192 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/e0cb14e3-f589-4d4d-824b-08ede3d48735) |
| 2.3.6.21 | 2.3.6.21 GETPHYSPAGESIZE Record | 193 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/73800aba-d2e6-4b81-86aa-0a99eb020a31) |
| 2.3.6.22 | 2.3.6.22 GETPRINTINGOFFSET Record | 194 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/dbc16e95-07a6-4a86-80e6-0f287c222d0f) |
| 2.3.6.23 | 2.3.6.23 GET_PS_FEATURESETTING Record | 195 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/476ccc25-5209-4090-811c-2f5a0f2cc188) |
| 2.3.6.24 | 2.3.6.24 GETSCALINGFACTOR Record | 196 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/c6974c10-c442-4493-83f3-3ba9d1f42ea1) |
| 2.3.6.26 | 2.3.6.26 METAFILE_DRIVER Record | 198 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/965669ef-e3c1-4516-951f-624ff396ecaa) |
| 2.3.6.27 | 2.3.6.27 NEWFRAME Record | 199 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/4810f00f-110d-4d9a-b811-20c65d7f8e56) |
| 2.3.6.28 | 2.3.6.28 NEXTBAND Record | 200 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/a9034be0-1c9a-4f4d-8c75-39d21bc13b2c) |
| 2.3.6.29 | 2.3.6.29 PASSTHROUGH Record | 201 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/08743c1d-590b-468e-ae4d-7791ed174612) |
| 2.3.6.30 | 2.3.6.30 POSTSCRIPT_DATA Record | 202 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/76ba4ab1-cdde-4ad8-86d0-90479d8688a0) |
| 2.3.6.31 | 2.3.6.31 POSTSCRIPT_IDENTIFY Record | 203 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/722be3fe-efff-42af-8622-f5cee7b6deb0) |
| 2.3.6.32 | 2.3.6.32 POSTSCRIPT_IGNORE Record | 204 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d9245500-1fbd-460d-92d5-ea5b06805863) |
| 2.3.6.33 | 2.3.6.33 POSTSCRIPT_INJECTION Record | 205 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/02eac78c-7a9c-49fc-91e3-471181b0a0e6) |
| 2.3.6.34 | 2.3.6.34 POSTSCRIPT_PASSTHROUGH Record | 206 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/3b4c46f8-def6-4604-b078-9be340c29508) |
| 2.3.6.35 | 2.3.6.35 OPENCHANNEL Record | 207 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d09608dc-b169-48c2-896a-968cdbfb8223) |
| 2.3.6.36 | 2.3.6.36 QUERYDIBSUPPORT Record | 208 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/61e48729-e5ba-40d1-a2cc-683365016972) |
| 2.3.6.37 | 2.3.6.37 QUERYESCSUPPORT Record | 209 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/2dfcdfe7-c2c3-45e6-acf0-806cf83b78c8) |
| 2.3.6.38 | 2.3.6.38 SETCOLORTABLE Record | 210 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/7a1bd9de-3410-4b12-aa4b-7e86c3566d7a) |
| 2.3.6.39 | 2.3.6.39 SETCOPYCOUNT Record | 211 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/0f85aa75-6d0f-4fd7-b552-c823e2acbacb) |
| 2.3.6.40 | 2.3.6.40 SETLINECAP Record | 212 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/72537436-53ba-41be-bdf8-53af06c26a4a) |
| 2.3.6.41 | 2.3.6.41 SETLINEJOIN Record | 213 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/cdcf0632-0ed4-4783-9658-7f5bb3aea3da) |
| 2.3.6.42 | 2.3.6.42 SETMITERLIMIT Record | 214 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/d3e10163-14c6-4e7c-8315-e125450944d8) |
| 2.3.6.43 | 2.3.6.43 SPCLPASSTHROUGH2 Record | 215 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/052e24a7-a584-447e-8413-281a15a687cc) |
| 2.3.6.44 | 2.3.6.44 STARTDOC Record | 216 | [2.3 页面](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/38dcdad9-30d8-4633-84f0-472903c06fa9) |

## 7. 跨记录差距（globalGaps，13 条）

| ID | 阶段 | 描述 |
| --- | --- | --- |
| G1 | P1 | parseRecords 定位下一条记录时忽略 w.r.Seek 错误，且错误不含记录索引/文件偏移 |
| G2 | P1 | 未注册记录走 readByte(int((RecordSize-3)*2))，RecordSize<3 时 uint32 下溢；未知函数仅 fmt.Println 无诊断聚合 |
| G3 | P1 | 缺少输入大小/记录数/对象数/DIB 解码尺寸等资源限制；make([]byte, StringLength/ByteCount/payload) 可导致大内存或 panic |
| G4 | P1 | 无严格/兼容模式；截断、零/过小记录、尾随字节未统一校验 |
| G5 | P2 | addObj 在对象表满时 w.objects[i] 越界 panic；无槽位复用与类型约束 |
| G6 | P2 | toAbsoluteX/Y 未使用 vx/vy/vw/vh；映射模式与视口语义不完整 |
| G7 | P3 | 几何/画笔/画刷语义大量简化（Raster 椭圆/弧/圆角矩形退化、isFrameRect 特例、样式/阴影/图案不支持） |
| G8 | P4 | Region/Clip 已实现水平带区域几何与后端剪裁；仍为轴对齐区域近似，Raster 像素反转/漫水填充在 SVG 未接入，畸形 Region 头部字段校验不完整 |
| G9 | P5 | 字体度量/字符集/对齐/RTL/间距不完整 |
| G10 | P6 | 调色板未实现/未消费；DIB 位深/掩码/压缩/行对齐；ROP2/ROP3 不完整 |
| G11 | P7 | Escape 扩展机制缺失（handler 注册、未知策略、增强元文件未实现） |
| G12 | P8 | parser 直接写 DC 并调用设备接口，与 Raster/SVG 后端耦合；公开 API/错误类型/资源限制契约未稳定 |
| G13 | P9 | 缺少 Golden/差分/fuzz/跨平台测试与语料 |

## 8. 已知差距（knownGaps，149 条）

按阶段分布：

| 阶段 | 条数 |
| --- | ---: |
| P1 | 6 |
| P2 | 57 |
| P3 | 30 |
| P4 | 14 |
| P5 | 6 |
| P6 | 30 |
| P7 | 6 |

按记录汇总（同一条记录内保持 JSON 顺序）：

| 记录 | 阶段 | 类别 | 条数 |
| --- | --- | --- | ---: |
| `META_EOF` | P1 | 文件结构 | 2 |
| `META_REALIZEPALETTE` | P6 | 调色板 | 2 |
| `META_SETPALENTRIES` | P6 | 调色板 | 2 |
| `META_SETBKMODE` | P2 | DC 与映射 | 2 |
| `META_SETMAPMODE` | P2 | DC 与映射 | 1 |
| `META_SETROP2` | P6 | 光栅运算 | 1 |
| `META_SETRELABS` | P7 | 元数据/保留项 | 2 |
| `META_SETPOLYFILLMODE` | P2 | DC 与映射 | 2 |
| `META_SETSTRETCHBLTMODE` | P6 | 光栅运算 | 1 |
| `META_SETTEXTCHAREXTRA` | P2 | DC 与映射 | 2 |
| `META_RESTOREDC` | P2 | DC 栈 | 2 |
| `META_RESIZEPALETTE` | P6 | 调色板 | 2 |
| `META_DIBCREATEPATTERNBRUSH` | P3 | 画笔/画刷 | 2 |
| `META_SETLAYOUT` | P2 | DC 与映射 | 2 |
| `META_SETBKCOLOR` | P2 | DC 与映射 | 2 |
| `META_SETTEXTCOLOR` | P2 | DC 与映射 | 1 |
| `META_OFFSETVIEWPORTORG` | P2 | DC 与映射 | 2 |
| `META_LINETO` | P3 | 几何 | 2 |
| `META_MOVETO` | P2 | DC 与映射 | 1 |
| `META_OFFSETCLIPRGN` | P4 | Region/Clip | 2 |
| `META_FILLREGION` | P4 | Region/Clip | 2 |
| `META_SETMAPPERFLAGS` | P2 | DC 与映射 | 2 |
| `META_SELECTPALETTE` | P2 | 对象管理 | 2 |
| `META_POLYGON` | P3 | 几何 | 2 |
| `META_POLYLINE` | P3 | 几何 | 2 |
| `META_SETTEXTJUSTIFICATION` | P2 | DC 与映射 | 2 |
| `META_SETWINDOWORG` | P2 | DC 与映射 | 2 |
| `META_SETWINDOWEXT` | P2 | DC 与映射 | 2 |
| `META_SETVIEWPORTORG` | P2 | DC 与映射 | 2 |
| `META_SETVIEWPORTEXT` | P2 | DC 与映射 | 3 |
| `META_OFFSETWINDOWORG` | P2 | DC 与映射 | 2 |
| `META_SCALEWINDOWEXT` | P2 | DC 与映射 | 3 |
| `META_SCALEVIEWPORTEXT` | P2 | DC 与映射 | 3 |
| `META_EXCLUDECLIPRECT` | P4 | Region/Clip | 2 |
| `META_INTERSECTCLIPRECT` | P4 | Region/Clip | 2 |
| `META_ELLIPSE` | P3 | 几何 | 1 |
| `META_FLOODFILL` | P3 | 几何 | 2 |
| `META_FRAMEREGION` | P4 | Region/Clip | 2 |
| `META_ANIMATEPALETTE` | P6 | 调色板 | 2 |
| `META_TEXTOUT` | P5 | 文本 | 3 |
| `META_POLYPOLYGON` | P3 | 几何 | 3 |
| `META_EXTFLOODFILL` | P3 | 几何 | 2 |
| `META_RECTANGLE` | P3 | 几何 | 2 |
| `META_SETPIXEL` | P3 | 几何 | 1 |
| `META_ROUNDRECT` | P3 | 几何 | 1 |
| `META_PATBLT` | P6 | 位图/DIB | 3 |
| `META_SAVEDC` | P2 | DC 栈 | 2 |
| `META_PIE` | P3 | 几何 | 1 |
| `META_STRETCHBLT` | P6 | 位图/DIB | 2 |
| `META_ESCAPE` | P7 | Escape/扩展 | 2 |
| `META_INVERTREGION` | P4 | Region/Clip | 2 |
| `META_PAINTREGION` | P4 | Region/Clip | 2 |
| `META_SELECTCLIPREGION` | P2 | 对象管理 | 2 |
| `META_SELECTOBJECT` | P2 | 对象管理 | 2 |
| `META_SETTEXTALIGN` | P2 | DC 与映射 | 2 |
| `META_ARC` | P3 | 几何 | 2 |
| `META_CHORD` | P3 | 几何 | 1 |
| `META_BITBLT` | P6 | 位图/DIB | 2 |
| `META_EXTTEXTOUT` | P5 | 文本 | 3 |
| `META_SETDIBTODEV` | P6 | 位图/DIB | 2 |
| `META_DIBBITBLT` | P6 | 位图/DIB | 3 |
| `META_DIBSTRETCHBLT` | P6 | 位图/DIB | 3 |
| `META_STRETCHDIB` | P6 | 位图/DIB | 5 |
| `META_DELETEOBJECT` | P2 | 对象管理 | 2 |
| `META_CREATEPALETTE` | P2 | 对象管理 | 3 |
| `META_CREATEPATTERNBRUSH` | P3 | 画笔/画刷 | 2 |
| `META_CREATEPENINDIRECT` | P3 | 画笔/画刷 | 2 |
| `META_CREATEFONTINDIRECT` | P2 | 对象管理 | 2 |
| `META_CREATEBRUSHINDIRECT` | P3 | 画笔/画刷 | 2 |
| `META_CREATEREGION` | P2 | 对象管理 | 2 |
| `META_HEADER` | P1 | 文件结构 | 2 |
| `META_PLACEABLE` | P1 | 文件结构 | 2 |
| `META_ESCAPE_ENHANCED_METAFILE` | P7 | Escape/扩展 | 2 |

差距明细：

### `META_EOF`（2 条）

- [P1/file-structure] parseRecords 遇到 META_EOF 直接 break，未校验 RecordSize==3、RecordFunction 高位与尾随字节
- [P1/file-structure] EOF 之前记录缺失或多余时无诊断信息

### `META_REALIZEPALETTE`（2 条）

- [P6/palette] 未实现：常量已声明但未注册 parser（P6）
- [P6/palette] 无直接或样本测试证据

### `META_SETPALENTRIES`（2 条）

- [P6/palette] 未实现：常量已声明但未注册 parser（P6）
- [P6/palette] 无直接或样本测试证据

### `META_SETBKMODE`（2 条）

- [P2/dc-and-mapping] 仅校验 TRANSPARENT/OPAQUE；fillMode 写入 dc 但 Raster/SVG 后端均未消费
- [P2/dc-and-mapping] Reserved 仅在 RecordSize 富余时读取，未校验 0 值/忽略语义

### `META_SETMAPMODE`（1 条）

- [P2/dc-and-mapping] MapMode 已写入 dc.mapMode 并参与 logicalToDevice，但仅缓存、Raster/SVG 后端未按映射模式消费；未校验枚举取值

### `META_SETROP2`（1 条）

- [P6/raster-op] DrawMode 已写入 dc.rop2 但仅缓存、未参与像素合成，Reserved 未强制忽略（P6）

### `META_SETRELABS`（2 条）

- [P7/metadata-reserved] 规范允许忽略（2.3.5.21 摘要）；常量未注册 parser，跳过路径缺少安全边界解析与独立测试（P1/P7）
- [P7/metadata-reserved] 无直接或样本测试证据

### `META_SETPOLYFILLMODE`（2 条）

- [P2/dc-and-mapping] 未校验 PolyFillMode 枚举（ALTERNATE/WINDING）
- [P2/dc-and-mapping] 仅 Raster/SVG 读取 polyfillmode，其他几何填充路径未覆盖

### `META_SETSTRETCHBLTMODE`（1 条）

- [P6/raster-op] StretchMode 已写入 dc.stretchMode 但仅缓存、位图缩放未消费，Reserved 未强制忽略（P6）

### `META_SETTEXTCHAREXTRA`（2 条）

- [P2/dc-and-mapping] CharExtra 已写入 dc.charExtra 但仅缓存、文本排版未消费（P5）
- [P2/dc-and-mapping] 无直接或样本测试证据

### `META_RESTOREDC`（2 条）

- [P2/dc-stack] NSavedDC 已按绝对/相对层级规则实现，但仅有单元测试覆盖，尚无真实样本验证
- [P2/dc-stack] 空栈/越界索引已改为诊断/RecordError，但非法索引后的回退策略未细化（P2）

### `META_RESIZEPALETTE`（2 条）

- [P6/palette] 未实现：常量已声明但未注册 parser（P6）
- [P6/palette] 无直接或样本测试证据

### `META_DIBCREATEPATTERNBRUSH`（2 条）

- [P3/pen-brush] 未实现：常量已声明但未注册 parser（P3/P6）
- [P3/pen-brush] 无直接或样本测试证据

### `META_SETLAYOUT`（2 条）

- [P2/dc-and-mapping] 未实现：常量已声明但未注册 parser；Layout 状态与 RTL 未实现（P5）
- [P2/dc-and-mapping] 无直接或样本测试证据

### `META_SETBKCOLOR`（2 条）

- [P2/dc-and-mapping] fillColor 仅在 Raster brushColor 回退路径消费，SVG 未使用；未验证对背景/填充的影响
- [P2/dc-and-mapping] 记录整体 binary.Read，未校验 RecordSize 与字段长度一致性

### `META_SETTEXTCOLOR`（1 条）

- [P2/dc-and-mapping] 记录整体 binary.Read，textColor 仅写入 DC；未校验 ColorRef Reserved 字段

### `META_OFFSETVIEWPORTORG`（2 条）

- [P2/dc-and-mapping] 偏移累加到 vx/vy 并进入 logicalToDevice 输出偏移；window 原点/视口原点叠加顺序仅按简化公式
- [P2/dc-and-mapping] 无直接或样本测试证据

### `META_LINETO`（2 条）

- [P3/geometry] Raster drawLine 更新 currentX/Y，device_render drawLine 不更新（不一致）
- [P3/geometry] 未处理 PS_NULL 笔、映射模式与负坐标

### `META_MOVETO`（1 条）

- [P2/dc-and-mapping] currentX/Y 仅在 !scan 更新；Raster drawLine 更新 current 而 device_render drawLine 不更新，后端不一致（P3/P8）

### `META_OFFSETCLIPRGN`（2 条）

- [P4/region-clip] 仅平移当前剪裁区域：无剪裁时以设备画布边界为基准，偏移量按当前映射换算为设备单位，平移后越出画布的部分不截断（P4）
- [P4/region-clip] 无直接或样本测试证据

### `META_FILLREGION`（2 条）

- [P4/region-clip] Region 以水平带-区间建模，仅支持轴对齐区域；填充使用显式 Brush 对象并受当前剪裁约束；Raster 按像素中心规则填充，SVG/RenderBackend 依赖实现 ClipDevice/HatchFillDevice 的设备，缺失时显式报错（P4）
- [P4/region-clip] 无直接或样本测试证据

### `META_SETMAPPERFLAGS`（2 条）

- [P2/dc-and-mapping] 未实现：常量已声明但未注册 parser；字体映射标志未实现（P5）
- [P2/dc-and-mapping] 无直接或样本测试证据

### `META_SELECTPALETTE`（2 条）

- [P2/object-management] 已校验索引越界与 META_CREATEPALETTE 类型并记录 selectedPalette，但 palette 状态无后端消费点（P6）
- [P2/object-management] 无直接或样本测试证据

### `META_POLYGON`（2 条）

- [P3/geometry] NumberOfPoints 未校验上限；<3 时 Raster 忽略填充，device_render <2 返回
- [P3/geometry] 填充仅扫描线 ALTERNATE/WINDING，未覆盖自交/洞等全部规范规则（P3）

### `META_POLYLINE`（2 条）

- [P3/geometry] 未校验 NumberOfPoints 上限/最小值；点数<2 时直接返回
- [P3/geometry] device_render 与 Raster 对 current 点与描边语义不一致（P3）

### `META_SETTEXTJUSTIFICATION`（2 条）

- [P2/dc-and-mapping] breakExtra/breakCount 仅写入 DC，后端未消费（P5）
- [P2/dc-and-mapping] 无直接或样本测试证据

### `META_SETWINDOWORG`（2 条）

- [P2/dc-and-mapping] 已在 !scan 写入 wx/wy 并参与 logicalToDevice 原点偏移；未处理映射模式切换时的窗口原点保留规则（P2）
- [P2/dc-and-mapping] 记录整体 binary.Read，缺少截断/边界测试

### `META_SETWINDOWEXT`（2 条）

- [P2/dc-and-mapping] scan pass 仍无条件写 dc.ww/wh，仅 mx/my 刷新受 !scan 保护；两遍扫描期间状态生命周期依赖后续回放覆盖
- [P2/dc-and-mapping] 0/负范围与 ISOTROPIC/ANISOTROPIC 映射已按 p2Ratio 规则处理，但仍未支持窗口原点/范围在 MM_ISOTROPIC 下的 GDI 自动调整规则

### `META_SETVIEWPORTORG`（2 条）

- [P2/dc-and-mapping] 已在 !scan 写入 vx/vy 并作为 logicalToDevice 输出偏移（P2）；剪裁/区域坐标仍按单 Rect 处理
- [P2/dc-and-mapping] 无直接或样本测试证据

### `META_SETVIEWPORTEXT`（3 条）

- [P2/dc-and-mapping] vw/vh 仍无条件写入，mx/my 改为 !scan 时经 p2RatioX/Y 刷新（0 范围保留旧缓存）
- [P2/dc-and-mapping] 视口原点/范围已进入 logicalToDevice，但后端画布适配仍只按窗口范围 fitScaleFor(ww,wh)
- [P2/dc-and-mapping] 无直接或样本测试证据

### `META_OFFSETWINDOWORG`（2 条）

- [P2/dc-and-mapping] 记录整体 binary.Read；偏移累加到 wox/woy 并进入 logicalToDevice，但截断/边界与多映射模式组合仅有单元级验证
- [P2/dc-and-mapping] 无直接或样本测试证据

### `META_SCALEWINDOWEXT`（3 条）

- [P2/dc-and-mapping] 已改为逐字段 binary.Read 未导出字段 yDenom/yNum/xDenom/xNum，不再 panic
- [P2/dc-and-mapping] 缩放已实现（num/denom 为 0 跳过）并刷新 mx/my；但 GDI 比例上报（Escape）与扩展精度未覆盖
- [P2/dc-and-mapping] 无直接或样本测试证据

### `META_SCALEVIEWPORTEXT`（3 条）

- [P2/dc-and-mapping] 已改为逐字段读取，vw/vh 按浮点乘法后截断为 int
- [P2/dc-and-mapping] 缩放后 mx/my 经 p2RatioX/Y 重算，覆盖 ww/wh 为 0 时回退缓存
- [P2/dc-and-mapping] 无直接或样本测试证据

### `META_EXCLUDECLIPRECT`（2 条）

- [P4/region-clip] 仅读取未更新 clip（源码注释明确未建模差集）（P4）
- [P4/region-clip] 无直接或样本测试证据

### `META_INTERSECTCLIPRECT`（2 条）

- [P4/region-clip] 已实现区域交集；首次（剪裁为 nil）直接取该矩形而不与画布取交；Raster 全部绘制遵守剪裁，SVG/RenderBackend 依赖实现 ClipDevice 的设备，缺失时显式报错（P4）
- [P4/region-clip] 无直接或样本测试证据

### `META_ELLIPSE`（1 条）

- [P3/geometry] Raster 退化为 filled rect（fillWithBrush），无描边；SVG 贝塞尔近似；未校验矩形范围

### `META_FLOODFILL`（2 条）

- [P3/geometry] 仅 Raster 执行，SVG/RenderBackend 显式报错；4 邻域 DFS，seen 占 w*h 内存；BORDER 语义下任意非 ColorRef 像素均可填充；透明阴影画刷命中的像素不写入但仍继续扩散；使用 DC 当前画刷，剪裁外不可穿越（P4）
- [P3/geometry] 无直接或样本测试证据

### `META_FRAMEREGION`（2 条）

- [P4/region-clip] 内侧边框以区域减去轴向矩形结构元形态学腐蚀近似，不是任意形状的等宽内描边；Width/Height 取绝对值并按映射换算为设备尺度；使用显式 Brush，仅支持轴对齐区域（P4）
- [P4/region-clip] 无直接或样本测试证据

### `META_ANIMATEPALETTE`（2 条）

- [P6/palette] 未实现：常量已声明但未注册 parser（P6）
- [P6/palette] 无直接或样本测试证据

### `META_TEXTOUT`（3 条）

- [P5/text] StringLength 为负时 make panic；读取未检查短读/长度上限
- [P5/text] 偶数补齐字节读取、Dx/对齐/背景/字体度量不完整（P5）
- [P5/text] Raster 以实心块绘制每字符；SVG 文本依赖字体

### `META_POLYPOLYGON`（3 条）

- [P3/geometry] aPointsPerPolygon 与点总数无上限/边界校验；<3 子多边形在 Raster 被跳过
- [P3/geometry] 仅扫描线 even-odd/nonzero 实现，未覆盖全部规范细节（P3）
- [P3/geometry] 无直接或样本测试证据

### `META_EXTFLOODFILL`（2 条）

- [P3/geometry] 仅支持 Mode 0（FLOODFILLBORDER）与 1（FLOODFILLSURFACE），其他取值兼容模式记诊断不绘制、严格模式返回 *RecordError；仅 Raster 执行，SVG/RenderBackend 显式报错；4 邻域 DFS，seen 占 w*h 内存；透明阴影画刷命中的像素不写入但仍继续扩散；使用 DC 当前画刷，剪裁外不可穿越（P4）
- [P3/geometry] 无直接或样本测试证据

### `META_RECTANGLE`（2 条）

- [P3/geometry] Raster isFrameRect 对覆盖整个画布的特殊处理导致语义偏差（P3）
- [P3/geometry] 未处理 BS_NULL/画笔组合与映射模式

### `META_SETPIXEL`（1 条）

- [P3/geometry] 忽略 ROP/剪裁/映射模式（P6）；Raster 仅 1 像素 fillRect，SVG 降级

### `META_ROUNDRECT`（1 条）

- [P3/geometry] Raster 仅按矩形处理（忽略圆角）；SVG 贝塞尔近似；未校验圆角参数与范围

### `META_PATBLT`（3 条）

- [P6/bitmap-dib] 仅支持 BLACKNESS/WHITENESS 与默认 brush 颜色，未实现完整 ROP3（P6）
- [P6/bitmap-dib] SVG patBlt 未检查 BS_NULL；Raster BS_NULL 直接 return 但 ROP 可能要求绘制
- [P6/bitmap-dib] int16 坐标无溢出保护

### `META_SAVEDC`（2 条）

- [P2/dc-stack] dcStack 有 MaxDCStack 上限且超限记诊断，但限制外的深层嵌套真实样本未覆盖
- [P2/dc-stack] 快照为 wmfDc 值拷贝，已包含 P2 新增字段，但 palette 为指针，RESTOREDC 后恢复的是指针副本（P2）

### `META_PIE`（1 条）

- [P3/geometry] Raster 退化为椭圆包围矩形填充；SVG 近似；参数校验缺失

### `META_STRETCHBLT`（2 条）

- [P6/bitmap-dib] 未实现：常量已声明但未注册 parser（P6）
- [P6/bitmap-dib] 无直接或样本测试证据

### `META_ESCAPE`（2 条）

- [P7/escape] 仅读取 EscapeFunction/ByteCount 与 payload；无 handler 注册机制，ByteCount 无上限
- [P7/escape] 未知 Escape 行为未定义（P7）；EscapeData 奇数补齐处理需验证

### `META_INVERTREGION`（2 条）

- [P4/region-clip] 仅 Raster 执行（逐像素 RGB 反相并保留 Alpha，不使用画刷）；SVG/RenderBackend 显式报错（P4）
- [P4/region-clip] 无直接或样本测试证据

### `META_PAINTREGION`（2 条）

- [P4/region-clip] 使用 DC 当前画刷（BS_NULL 不绘制，默认未设画刷时不填充）；轴对齐区域与剪裁限制同 META_FILLREGION（P4）
- [P4/region-clip] 无直接或样本测试证据

### `META_SELECTCLIPREGION`（2 条）

- [P2/object-management] 槽 0 清除剪裁（selectedRegion=-1）；越界或非 Region 对象在兼容模式记诊断、严格模式返回错误且不改现有剪裁；区域以逻辑坐标存储，绘制时按当前映射转换；META_SELECTOBJECT 不接受 Region，选中剪裁区域后 META_DELETEOBJECT 拒绝删除；SVG/RenderBackend 依赖设备实现 ClipDevice，缺失时显式报错（P4）
- [P2/object-management] 无直接或样本测试证据

### `META_SELECTOBJECT`（2 条）

- [P2/object-management] ObjectIndex 越界/空槽/非法类型已改为诊断/RecordError；Palette 选择需走 META_SELECTPALETTE、SELECTOBJECT 对 palette 槽报 not selectable
- [P2/object-management] 已校验存在性与可选类型，但仍缺少对象删除后跨 DC 栈恢复的引用一致性校验

### `META_SETTEXTALIGN`（2 条）

- [P2/dc-and-mapping] 水平/垂直对齐已写入 textAlign/verticalAlign/textAlignMode，但 TA_UPDATECP 仅保存未更新当前位置，RTL 与后端消费未实现（P5）
- [P2/dc-and-mapping] 未知/非法位组合与 Reserved 仍宽容接受未校验

### `META_ARC`（2 条）

- [P3/geometry] Raster 后端退化为包围矩形 fillWithBrush（无弧/描边）；SVG 仅贝塞尔近似
- [P3/geometry] 未校验矩形/角度范围及空画笔样式

### `META_CHORD`（1 条）

- [P3/geometry] Raster 退化为椭圆包围矩形填充；SVG 近似贝塞尔路径；参数校验缺失

### `META_BITBLT`（2 条）

- [P6/bitmap-dib] 未实现：常量已声明但未注册 parser（P6）
- [P6/bitmap-dib] 无直接或样本测试证据

### `META_EXTTEXTOUT`（3 条）

- [P5/text] StringLength 负值可 panic；make 无上限
- [P5/text] fwOpts 仅处理 0x0002/0x0004 Rectangle；ETO_* 语义未消费；Dx 读取未校验剩余字节
- [P5/text] w.readByte(maxSize) 错误被忽略

### `META_SETDIBTODEV`（2 条）

- [P6/bitmap-dib] 未实现：常量已声明但未注册 parser（P6）
- [P6/bitmap-dib] 无直接或样本测试证据

### `META_DIBBITBLT`（3 条）

- [P6/bitmap-dib] 未实现 With Bitmap/Without Bitmap 判别式；payload 未减去已读字段且无 RecordSize 下界检查
- [P6/bitmap-dib] RecordSize>12 启发式决定是否按位图绘制；ROP3 仅局部实现；缺少 DIB 尺寸/位深校验（P6）
- [P6/bitmap-dib] 无直接或样本测试证据

### `META_DIBSTRETCHBLT`（3 条）

- [P6/bitmap-dib] 同 META_DIBBITBLT：判别式与 payload 计算缺失，无边界检查
- [P6/bitmap-dib] ROP/拉伸模式/裁剪/镜像不支持（P6）
- [P6/bitmap-dib] 无直接或样本测试证据

### `META_STRETCHDIB`（5 条）

- [P6/bitmap-dib] headerSize==0x0C 时直接返回不绘制；非 0x0C 时 size 无 <0 检查（可 panic）
- [P6/bitmap-dib] dibToBmp 未校验 len(dib)>=36（可 panic）
- [P6/bitmap-dib] 未校验 ROP/ColorUsage/尺寸；bmpDraw 仅支持 STRETCHDIB_Record（P6）
- [P6/bitmap-dib] errors.New("invalid STRETCHDIB size") 未带偏移/记录索引
- [P6/bitmap-dib] 无直接或样本测试证据

### `META_DELETEOBJECT`（2 条）

- [P2/object-management] 越界/空槽/当前选中对象删除已改为诊断/RecordError，但删除当前选中对象直接拒绝而非按 GDI 规则解绑
- [P2/object-management] 已实现最低空槽复用与选中引用保护，但未见真实样本覆盖槽位复用

### `META_CREATEPALETTE`（3 条）

- [P2/object-management] NumberOfEntries 已受 MaxPaletteEntries 与记录剩余长度双重限制，但未校验 Palette.Start 必须为 0x0300
- [P2/object-management] Palette 对象写入 dc.palette 但 Raster/SVG 后端均未消费（P6）
- [P2/object-management] 无直接或样本测试证据

### `META_CREATEPATTERNBRUSH`（2 条）

- [P3/pen-brush] 未实现：常量已声明但未注册 parser（P3/P6）
- [P3/pen-brush] 无直接或样本测试证据

### `META_CREATEPENINDIRECT`（2 条）

- [P3/pen-brush] Width.X 被强制 clamp 到最小 1（math.Max），改变宽度<=0 的规范语义
- [P3/pen-brush] Pen 仅基础字段，样式/端点/连接/用户样式不完整（P3）

### `META_CREATEFONTINDIRECT`（2 条）

- [P2/object-management] wmfFont 仅基础字段解码；高度/宽度/escapement/orientation/weight/charset 等度量与字体回退不完整（P5）
- [P2/object-management] 未校验字体对象参数范围与字符集枚举

### `META_CREATEBRUSHINDIRECT`（2 条）

- [P3/pen-brush] LogBrush 解码 8 字节但样式/阴影/图案/DIB 支持有限（P3）
- [P3/pen-brush] 未校验 BrushStyle 取值与默认 Brush 处理

### `META_CREATEREGION`（2 条）

- [P2/object-management] 解析 Region/Scan 对象为水平带并存入对象表；未校验 RegionSize/MaxScan/BoundingRect/NextInChain/ObjectCount，非零 ObjectType、负 ScanCount、奇数 Count、Count2 不匹配、坐标数超 MaxPoints、扫描段超 payload 时记诊断（严格模式报错）；Bottom<=Top 或 right<=left 的扫描段被忽略；仅轴对齐水平带近似（P4）
- [P2/object-management] 无直接或样本测试证据

### `META_HEADER`（2 条）

- [P1/file-structure] parseHeader 除 HeaderSize != 9 外未校验 Type/Version/SizeLow/SizeHigh/NumberOfObjects/MaxRecord 的取值与范围
- [P1/file-structure] 未校验标准 META_HEADER 与 Placeable 组合、SizeLow/SizeHigh 与实际记录流长度的一致性

### `META_PLACEABLE`（2 条）

- [P1/file-structure] parseHeader 未校验 Key 之后 10 个 WORD 的 XOR 校验和；HWmf 非 0、Inch/Reserved 约束未校验
- [P1/file-structure] Placeable 头截断时返回的错误未带偏移；BoundingBox 仅用于 Size() 计算

### `META_ESCAPE_ENHANCED_METAFILE`（2 条）

- [P7/escape] 未实现：规范 2.3.6.25 定义，源码无常量/parser，也未解析 META_ESCAPE 0x000F 的增强元文件 payload（P7）
- [P7/escape] 无直接或样本测试证据

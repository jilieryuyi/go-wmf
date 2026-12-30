# go-wmf 完整协议覆盖开发计划

> 状态：长期开发路线图，当前并非 100% 完成。  
> 规范基线：Microsoft Open Specifications — MS-WMF（Windows Metafile Format）。  
> 最终目标：标准 WMF 与 Placeable WMF 的完整解析、验证、语义执行和可验证渲染。

## 1. 目标与 100% 支持的定义

本计划中的 100% 不是“所有函数编号都有常量”，也不是“未知记录可以跳过”。每条规范记录必须逐项证明：

1. **识别**：函数编号、参数布局、记录边界识别正确。
2. **解析**：固定/可变字段、字符串、数组、DIB 和对象引用解码正确。
3. **校验**：长度、计数、索引、枚举、对齐、溢出和边界均验证。
4. **状态语义**：DC、对象表、映射、剪裁、调色板等副作用正确。
5. **执行语义**：几何、文本、位图、区域和光栅操作效果正确。
6. **后端能力**：Raster/SVG 支持、降级或错误行为明确。
7. **测试证据**：正常、边界、畸形、组合及端到端测试齐备。

统一状态：未审计、未实现、仅识别、部分实现、已实现待验证、完整支持、规范允许忽略、扩展/厂商相关。标记“规范允许忽略”必须引用规范依据，仍须安全解析记录边界并测试；不能把静默跳过标记为完整支持。

范围包括标准 WMF、Placeable WMF、MS-WMF 定义的记录/对象/DC/位图/文本/区域/调色板语义，以及可识别的 Escape 扩展策略。EMF/EMF+ 是独立格式，不纳入 WMF 记录空间。Windows GDI 可作为差分测试 oracle，但不能成为运行时依赖。

## 2. 当前代码基线（2026-12-28）

### 2.1 仓库盘点

当前 `main` 分支可见结构：

- `wmf.go`：70 个 META 常量、Header/DC/对象模型、解析流程及 36 个 `parseMETA_..._Record` 方法。
- `records_draw.go`：13 个 `parseMETA_..._Record` 方法，以及部分图形、剪裁、文本状态、DIB 记录与辅助解码。
- `device.go`、`device_empty.go`、`collect_device.go`：内部绘制设备抽象/空设备/收集设备。
- `raster_device.go`、`device_render.go`、`render_device.go`：栅格及渲染适配。
- `svg_device.go`、`device_svg.go`：SVG 后端。
- `charset.go`、`util.go`：字符集与辅助代码。
- `coverage_test.go`：P0 覆盖审计测试（`TestCoverage*`），校验清单、规范源、AST 分析与文档。
- `docs/WMF-COVERAGE.json`：机器可读覆盖清单（schemaVersion=1，生成日期 2026-12-27）。
- `docs/WMF-COVERAGE.md`、`docs/WMF-SPEC-TRACEABILITY.md`：由清单生成的覆盖矩阵与规范反向追踪。
- `testdata/manifest.json`：3 个样本的字节数、SHA-256、Placeable/Header、记录数、尾随字节与测试登记。
- `testdata/`：样本 `2doorvan.wmf`、`image1.wmf`、`image4.wmf`。
- 测试覆盖基本解析、部分绘制/填充/画布行为、无效输入以及覆盖审计。

P0 完成后的规范基线（均由 `docs/WMF-COVERAGE.json` 与 `coverage_test.go` 复核）：

- 70 个 META 常量，49 个注册 parser（wmf.go 36 + records_draw.go 13），21 个未注册（含 `META_EOF` 由 `parseRecords` 特判）。
- MS-WMF 18.0 目录 242 节点；2.3 记录页 129 页 = 73 记录/容器 + 8 位图变体 + 42 Escape 子记录 + 6 容器。
- 73 记录页 = 70 常量记录 + 3 规范专有记录（`META_HEADER`、`META_PLACEABLE`、`META_ESCAPE_ENHANCED_METAFILE`）。
- 字段 374（常量记录 346 + 规范专有 28），可选字段 7，规则句 87，位图变体 8，修订历史 58 行，离线样本 3，登记测试 11。
- 状态分布：部分实现 52、未实现 20、规范允许忽略 1；无“完整支持”条目。
- 已知差距 149 条 + 跨记录差距 13 条。

这些数字来自规范目录快照与源码扫描，不代表完整支持；P1 起按差距清单逐项实现。

### 2.2 README 已披露的限制

当前 README 已说明尚未实现的记录可能跳过或简化处理；复杂图案画刷、部分光栅操作、完整字体度量仍有限制。因此当前不能宣称完整 WMF 支持。

### 2.3 初始风险

| 风险 | 影响 | 处理方向 |
|---|---|---|
| 规范清单与 parser 注册未形成自动追踪 | 漏实现难发现 | 机器可检查的覆盖矩阵 |
| 未实现记录被跳过 | 可能丢失 DC 状态副作用 | 每条记录定义语义/忽略依据 |
| Header/记录边界验证不足 | 畸形输入、错误接受 | 统一安全 Reader 和严格校验 |
| 对象槽位生命周期 | 错误引用、对象错乱 | 类型化对象表与生命周期测试 |
| DC 保存恢复 | 状态不一致 | 完整 DC 快照 |
| 映射与坐标变换 | 图形位置/尺寸错误 | 独立变换模型 |
| Region/Clip 简化 | 复杂剪裁错误 | 完整区域几何模型 |
| ROP2/ROP3 不完整 | 位图合成错误 | 完整光栅运算模块 |
| 字符集/字体度量不足 | 文本乱码和定位偏差 | charset/font provider/metrics |
| parser 与设备耦合 | 难以复用和差分验证 | parser、playback、backend 分层 |

## 3. 规范追踪矩阵

P0 已建立：

- 机器可读清单：[`docs/WMF-COVERAGE.json`](./WMF-COVERAGE.json)（schemaVersion=1，生成日期 2026-12-27，数据来源见 `spec.sources`）。
- 覆盖矩阵：[`docs/WMF-COVERAGE.md`](./WMF-COVERAGE.md)（由清单生成，含基线元数据、术语、汇总统计、73 条记录页矩阵、8 个位图变体、42 个 Escape 子记录、13 条 globalGaps、149 条 knownGaps）。
- 规范反向追踪：[`docs/WMF-SPEC-TRACEABILITY.md`](./WMF-SPEC-TRACEABILITY.md)（常量↔parser↔注册行↔声明位置↔AST 分析↔测试↔后端；242 节目录与非记录条目）。
- 校验测试：[`coverage_test.go`](../coverage_test.go) 的 12 个 `TestCoverage*`（含 JSON 结构、summaries、records、specOnly、variants、rules、specToc、字段与差距、测试证据、manifest 复算、go/ast 重算、文档存在性）。

每个规范条目至少记录：

- MS-WMF 章节、版本/勘误、记录名和函数编号；
- 固定/可变参数、字节数、WORD 对齐和边界约束；
- 依赖对象、DC 字段及状态副作用；
- parser、validator、executor 的代码位置；
- Raster/SVG 后端状态；
- 单元、组合、Golden、fuzz 测试；
- 支持状态、已知差异和规范允许忽略的依据。

CI 检查规范清单每行必须有状态；“完整支持”必须关联测试；常量、parser 注册、执行分支和测试都要能反向映射。不得以“其他”掩盖未知记录。

当前 CI 由 `go test ./... -count=1` 执行 `coverage_test.go` 中的全部 `TestCoverage*`，覆盖清单结构、字段/规则/差距统计、样本二进制复算、go/ast 重算与文档一致性。

### 3.1 规范类别

必须按 MS-WMF 正式目录核对，至少包括：

1. 文件结构：Placeable Header、META_HEADER、META_EOF、记录大小/函数/参数边界。
2. 对象管理：画笔、画刷、字体、调色板、区域、图案画刷的创建/选择/删除。
3. DC 与映射：背景模式/颜色、映射模式、窗口/视口原点和范围、比例、布局、相对/绝对坐标。
4. DC 栈：SaveDC/RestoreDC 的嵌套、索引和状态恢复。
5. 几何：点、线、多段线、多边形、多多边形、矩形、圆角矩形、椭圆、圆弧、弦形、饼形。
6. Region/Clip：创建、选择、填充、框架、反转、绘制、相交、排除、偏移。
7. 画笔/画刷：样式、宽度、端帽、连接、用户样式、空画笔、图案/DIB 画刷、阴影。
8. 文本：TEXTOUT/EXTTEXTOUT、字符间距、对齐、更新当前位置、间隔调整、RTL、字体和字符集。
9. 调色板：创建、选择、设置条目、调整大小、动画、实现。
10. 位图/DIB：BITBLT、STRETCHBLT、DIBBITBLT、DIBSTRETCHBLT、STRETCHDIB、SETDIBTODEV、PATBLT。
11. 光栅运算：ROP2、完整 ROP3、源/目标/图案组合、镜像、剪裁和拉伸模式。
12. Escape/扩展：函数码、payload、已知扩展、未知扩展策略。
13. 元数据/保留项：规范允许忽略项、保留字段和未知函数兼容策略。

### 3.2 当前源码已声明常量清单（审计输入，不是完整规范目录）

> P0 完成后，此清单已被 §2.1 的规范基线取代；权威来源为 [`docs/WMF-COVERAGE.json`](./WMF-COVERAGE.json) 与 [`docs/WMF-SPEC-TRACEABILITY.md`](./WMF-SPEC-TRACEABILITY.md)。下表仅保留为历史审计输入。

```text
META_EOF, META_REALIZEPALETTE, META_SETPALENTRIES, META_SETBKMODE,
META_SETMAPMODE, META_SETROP2, META_SETRELABS, META_SETPOLYFILLMODE,
META_SETSTRETCHBLTMODE, META_SETTEXTCHAREXTRA, META_RESTOREDC,
META_RESIZEPALETTE, META_DIBCREATEPATTERNBRUSH, META_SETLAYOUT,
META_SETBKCOLOR, META_SETTEXTCOLOR, META_OFFSETVIEWPORTORG, META_LINETO,
META_MOVETO, META_OFFSETCLIPRGN, META_FILLREGION, META_SETMAPPERFLAGS,
META_SELECTPALETTE, META_POLYGON, META_POLYLINE, META_SETTEXTJUSTIFICATION,
META_SETWINDOWORG, META_SETWINDOWEXT, META_SETVIEWPORTORG, META_SETVIEWPORTEXT,
META_OFFSETWINDOWORG, META_SCALEWINDOWEXT, META_SCALEVIEWPORTEXT,
META_EXCLUDECLIPRECT, META_INTERSECTCLIPRECT, META_ELLIPSE, META_FLOODFILL,
META_FRAMEREGION, META_ANIMATEPALETTE, META_TEXTOUT, META_POLYPOLYGON,
META_EXTFLOODFILL, META_RECTANGLE, META_SETPIXEL, META_ROUNDRECT, META_PATBLT,
META_SAVEDC, META_PIE, META_STRETCHBLT, META_ESCAPE, META_INVERTREGION,
META_PAINTREGION, META_SELECTCLIPREGION, META_SELECTOBJECT, META_SETTEXTALIGN,
META_ARC, META_CHORD, META_BITBLT, META_EXTTEXTOUT, META_SETDIBTODEV,
META_DIBBITBLT, META_DIBSTRETCHBLT, META_STRETCHDIB, META_DELETEOBJECT,
META_CREATEPALETTE, META_CREATEPATTERNBRUSH, META_CREATEPENINDIRECT,
META_CREATEFONTINDIRECT, META_CREATEBRUSHINDIRECT, META_CREATEREGION
```

必须额外查出规范中有、源码中没有声明的记录；并逐项确认上述常量是否已注册、解析、执行和测试。

## 4. 分阶段路线图

### P0 — 规范基线与覆盖审计（已完成，2026-12-28）

- [x] 固定 MS-WMF 规范版本（18.0，修订日期 2024-04-23）、修订历史和章节索引。
- [x] 由规范目录建立完整记录、结构、对象、枚举清单（242 节点）。
- [x] 对照常量、parser map、解析函数、设备接口、执行分支和测试（go/ast 重算）。
- [x] 每条记录标注解析/校验/状态副作用/渲染/测试状态。
- [x] 为允许忽略项保存规范依据（`META_SETRELABS`，规范 2.3.5.21）。
- [x] 建立机器可读清单与 CI 覆盖检查（`coverage_test.go` 12 个 `TestCoverage*`）。

交付：`docs/WMF-COVERAGE.md`、`docs/WMF-SPEC-TRACEABILITY.md`、`docs/WMF-COVERAGE.json`、`testdata/manifest.json`、`coverage_test.go`。  
验收：规范目录无遗漏；当前代码中的每个常量/parser 均有对应条目；所有差距可追踪。  
结果：73 规范记录页（70 常量 + 3 规范专有）、49 注册 parser、149 knownGaps、13 globalGaps；`go test ./... -count=1` 通过。

### P1 — Header、记录流与安全解析

- 严格解析 Placeable Header 校验和、标准 META_HEADER、版本/尺寸/对象数/最大记录。
- 统一记录 Reader，正确处理记录大小单位、参数区间、WORD 对齐、EOF。
- 截断、零/过小记录、超大计数、整数溢出、越界切片返回带偏移和记录索引的错误。
- 定义严格/兼容模式；兼容模式也不得越界、panic 或死循环。
- 输入大小、记录数、DIB 解码尺寸设资源限制。
- 未知函数保留边界/诊断信息，按规范策略跳过或报错。

验收：Header/记录边界正反测试完整；畸形输入无 panic、越界和死循环。

### P2 — DC、对象表与核心架构

- 分离 parser、validator、playback 语义层和后端。
- 建立完整 DC：映射、窗口/视口、变换、剪裁、ROP、背景、文本、当前点、对象选择。
- 正确实现 SaveDC/RestoreDC 快照、嵌套和索引规则。
- 对象表实现句柄分配、槽位复用、删除限制、类型校验和非法引用处理。
- 统一逻辑坐标到设备坐标变换，支持所有映射模式、各向同性/各向异性和负范围。
- 解析层不直接依赖 SVG/Raster 或宿主应用。

验收：DC 状态序列、对象生命周期和坐标变换组合测试通过。

### P3 — 几何、画笔、画刷与路径（已完成，2026-12-30）

- 完整执行规范定义的几何记录。
- 正确实现 ALTERNATE/WINDING、多轮廓洞和边界规则。
- 画笔支持样式、宽度、端帽、连接、虚线、用户样式及空画笔。
- 画刷支持空心/实心/阴影/图案/DIB 图案、原点和变换。
- 统一路径模型，正确处理闭合、填充和描边。
- SVG 无法原生表达的语义采用受控栅格化或明确错误，不得静默改变结果。

交付：`p3_path.go`（几何采样、圆角矩形/椭圆/弧、虚线切分）、`p3_pen.go`（画刷分类、hatch 命中、笔宽、线型、端帽/连接、even-odd 判定）、`p3_core_test.go`（14 个 P3 子套件）；`raster_device.go`、`device_render.go`、`svg_device.go`、`render_device.go` 后端改造；`wmf.go` 保留原始画笔宽度。  
验收：凸/凹/自交/洞/重叠多边形；画笔/画刷组合；变换与状态栈测试。  
结果：P3 子树 14 个一级子套件、186 个 `--- PASS` 子测试节点全部通过（含父节点共 187 个 `--- PASS` 输出行）；`TestNewWMFTestdata` 整棵子树 368 个 `--- PASS` 节点、0 FAIL；`go test ./... -count=1` 与 `go vet ./...` 通过；覆盖矩阵仅同步 parser 行号，P3 相关记录级 `gaps`/`backend` 文案待后续同步。

### P4 — Region 与 Clip（已完成，2026-12-30）

- 实现区域对象和全部规范区域操作。
- 支持相交、排除、偏移、选择剪裁区域、填充、框架、反转和绘制。
- 从单矩形剪裁升级为复杂区域几何。
- 定义空区域、边界规则和坐标变换。
- 所有几何、文本、位图均遵守剪裁。

交付：`p4_region.go`（水平带-区间区域模型 `p4Region`/`p4Band`、并/交/差/对称差、腐蚀与框架、映射与设备换算、`CLIPREGION`/`FILLREGION`/`FRAMEREGION`/`PAINTREGION`/`INVERTREGION`/`FLOODFILL`/`EXTFLOODFILL`/`OFFSETCLIPRGN` 执行）、`ClipDevice`/`HatchFillDevice` 后端契约（`device.go`、`device_render.go`、`svg_device.go`、`raster_device.go`）、`p2_core.go` 剪裁选择状态、`wmf.go`/`records_draw.go` 注册 8 个新 parser 并重写 `INTERSECTCLIPRECT`/`EXCLUDECLIPRECT`、`p4_region_test.go`（7 个 P4 子套件）；同步覆盖矩阵、规范追踪与路线图。  
验收：Region 运算真值测试；剪裁对图形/文字/DIB 一致；SVG/Raster 差分测试。
结果：P4 子树 7 个一级子套件、132 个子测试节点全部通过（含父节点共 133 个 `--- PASS` 输出行）；`TestNewWMFTestdata` 整棵子树 500 个 `--- PASS` 节点、0 FAIL；全量 `go test ./... -count=1 -v` 共 23 个顶层测试函数、525 个 `--- PASS` 节点、0 FAIL；`go vet ./...` 通过；覆盖矩阵已同步 8 个新注册 parser（57/13）与 11 条 Region/Clip 记录，Raster 支持 31/降级 19/忽略 11/不适用 12，SVG 支持 34/降级 13/忽略 11/未接入 3/不适用 12，`knownGaps` 149 条（P4 14 条）、`globalGaps` 13 条（G8 更新），records-only 状态为部分实现 58/未实现 11/规范允许忽略 1。

### P5 — 文本、字体和字符集

- 完整解析 TEXTOUT/EXTTEXTOUT、可选矩形、字符串和 dx 数组。
- 实现水平/垂直对齐、基线、RTL、TA_UPDATECP、字符额外间距和 SetTextJustification。
- 完整解析字体对象字段、方向、字符集、质量、精度、重量和装饰属性。
- 扩充 Windows charset 映射并定义未知 charset fallback。
- 建立平台无关字体度量/字体提供器、替换规则和缓存。
- 区分字符解码与字形排版正确性。

验收：拉丁/中日韩/RTL/混合文本；对齐、间距、字体方向和当前位置测试；字体缺失行为确定。

### P6 — 调色板、DIB、位图和 ROP

- 覆盖规范中的位图记录和 DIB Header 变体。
- 支持规范要求的位深、调色板、位掩码、压缩/未压缩数据和行对齐。
- 完整实现 PATBLT、BITBLT、STRETCHBLT、DIBBITBLT、DIBSTRETCHBLT、STRETCHDIB、SETDIBTODEV。
- 正确处理源/目标矩形、剪裁、镜像、拉伸模式、背景和调色板。
- 实现 ROP2 和全部规范 ROP3 真值表，不局限于常用 SRCCOPY/PATCOPY。
- 处理 Source/Pattern/Destination 组合和异常 ROP。
- 完善调色板创建、选择、设置、动画、调整大小和实现。

验收：ROP3 自动真值表测试；DIB 各 Header/位深/调色板/压缩测试；镜像、负宽高、剪裁、缩放 Golden；恶意 DIB 安全测试。

### P7 — Escape、扩展与兼容行为

- 完整解析 META_ESCAPE 函数码、字节数和 payload。
- 建立独立可选 Escape handler 注册机制和安全边界。
- 按规范逐项支持已知子协议；厂商/打印机扩展提供插件接口。
- 未知 Escape 在严格/兼容模式下行为确定并保留诊断。
- 审核 SETMAPPERFLAGS、SETRELABS、SETLAYOUT 等状态/兼容记录。
- 每个允许忽略项注明依据、状态副作用和测试。

验收：每个已支持 Escape 有规范追踪与测试；未知 Escape 不影响后续记录。

### P8 — 后端、公开 API 与独立模块

- 稳定 renderer-neutral API、错误类型和生命周期。
- 明确 Parse/Decode、Document、Replay、RenderToImage、RenderToSVG 职责。
- SVG/Raster 共用语义执行器，不重复解释 WMF 状态。
- 对 ROP、字体、混合模式等 SVG 难以表达的内容使用受控栅格化或能力错误。
- 消除宿主内部包依赖，保持纯 Go、跨平台。
- 明确上下文取消、资源限制、并发安全契约。
- 公共 API 迁移提供兼容层，更新 README 和主项目回归。

验收：干净外部 Go module 可安装编译；不依赖宿主内部包；后端差异有自动报告。

### P9 — 全量验证与发布

- 每条规范记录均有 parser、semantic 和 backend 测试（适用时）。
- 扩充真实 WMF 语料，记录来源、许可、hash 和预期特征。
- 使用 Windows GDI/其他可信实现作可选差分 oracle。
- Golden 图像比较需记录像素指标和人工审查。
- 对 Header、记录长度、对象表、DIB、文本、Escape、状态组合做 fuzz。
- Linux/Windows/macOS 和目标 Go 架构 CI。
- 性能/内存基准及回归门禁。
- 发布前核对规范版本、矩阵、限制与 README。

最终验收：
- 规范清单覆盖率 100%，无未审计项。
- 所有必须执行的记录语义 100% 实现。
- 规范允许忽略项有依据、边界验证和测试。
- 对象/DC/几何/文本/Region/调色板/DIB/ROP/Escape 有充分测试证据。
- 单测、集成、Golden、fuzz 回归和跨平台 CI 通过。
- README 与覆盖矩阵一致，无夸大支持范围。
- 发布物附覆盖报告和已知限制。

## 5. 建议的目标代码结构

逐步演进，不要求一次性搬迁：

```text
go-wmf/
  parser/       # Header、record framing、字段解码
  model/        # Document、Record、对象、几何、DIB
  validate/     # 结构与语义校验
  playback/     # DC、对象表、映射和记录执行
  raster/       # 纯 Go 栅格后端
  svg/          # SVG 后端
  bitmap/       # DIB、调色板、ROP
  text/         # charset、font metrics、layout
  region/       # Region/Clip 运算
  escape/       # Escape 扩展注册
  testdata/     # 有许可信息的样本和 manifest
  docs/         # 覆盖矩阵、规范追踪、架构、路线图
```

每次迁移保留现有公开入口或提供兼容层，并同步回归测试。

## 6. 测试策略与 CI 门禁

测试层级：
1. 字段单测：字节序、符号、长度、对齐、可选参数。
2. 记录单测：独立解析与执行。
3. 状态单测：对象表、DC 栈、映射、剪裁、调色板。
4. 组合测试：状态变化 + 绘制 + Save/Restore。
5. Golden：真实文件输出图像与可信基线比较。
6. 差分：与 Windows GDI 或可信实现比较。
7. Fuzz：任意输入、记录边界、DIB、计数、对象和嵌套状态。
8. 跨平台：同一语料在各平台结果稳定。

每条新记录至少提供最小合法、常规合法、边界、截断/错误长度、非法索引/计数、前后状态组合测试；影响输出的记录提供端到端样本。

CI：`gofmt`（`gofmt -l .` 必须为空）、`go vet ./...`、`go test ./... -count=1`（含 `coverage_test.go` 的 `TestCoverage*` 覆盖清单检查）、fuzz corpus 回归、跨平台编译/测试。Golden 更新必须附差异说明，禁止只为通过测试而刷新基线。

## 7. 实施原则

1. 先保证 parser 边界安全，再扩充记录。
2. 优先完成 DC、对象表、映射等共同依赖。
3. 按状态记录 → 几何 → 文本/区域 → 位图/ROP → Escape 推进。
4. 每批功能同步测试和覆盖矩阵，不把测试留到最后。
5. 以可独立交付的垂直切片推进，不因 100% 目标冻结正常开发。
6. 未实现记录不得静默伪装为完整支持；兼容跳过必须留诊断。
7. 不允许空实现或只扩接口来提升表面覆盖率。
8. Windows GDI 仅作可选测试 oracle，不作运行时依赖。
9. 主项目消费者迁移必须有兼容期和回归测试。
10. 每次提交更新状态、证据、测试命令/结果和下一步。

## 8. 初始进度（2026-12-28）

| 阶段 | 状态 | 依据/说明 |
|---|---|---|
| P0 规范基线与覆盖审计 | 已完成 | `docs/WMF-COVERAGE.json` + `WMF-COVERAGE.md` + `WMF-SPEC-TRACEABILITY.md` + `testdata/manifest.json` + `coverage_test.go`（12 个 `TestCoverage*`）；70 常量 / 49 注册 parser / 73 记录页 / 242 目录节点 / 149 knownGaps / 13 globalGaps |
| P1 Header/安全解析 | 已完成 | 统一安全 Record Reader、Header/DIB/资源上限校验、严格/兼容模式与诊断；`p1_safety.go` + `p1_safety_test.go` |
| P2 DC/对象/架构 | 已完成 | DC 属性状态、映射模式坐标变换、对象表与 Save/RestoreDC 语义、边界诊断与单元测试；`p2_core.go` + `p2_core_test.go` |
| P3 几何/画笔/画刷 | 已完成 | 几何记录全部落地（椭圆/圆角矩形/弧/弦/扇形/多边形/折线/矩形/像素/PATBLT）；ALTERNATE/WINDING 扫描线填充与自交/洞/重叠子多边形；画笔宽度/发丝线/端帽/连接/虚线；实心/阴影/回退默认实心画刷与 `HatchFillDevice`；`p3_path.go` + `p3_pen.go` + `p3_core_test.go`（14 个 P3 子套件、186 个 PASS 节点） |
| P4 Region/Clip | 已完成 | 水平带-区间区域模型 `p4Region` 与并/交/差、腐蚀/框架；8 个新注册 parser（`OFFSETCLIPRGN`、`FILLREGION`、`FRAMEREGION`、`EXTFLOODFILL`、`INVERTREGION`、`PAINTREGION`、`SELECTCLIPREGION`、`CREATEREGION`）及重写的 `INTERSECTCLIPRECT`/`EXCLUDECLIPRECT`；`ClipDevice`/`HatchFillDevice` 后端契约、Raster 全绘制剪裁与漫水填充、SVG `<clipPath>`；`p4_region.go` + `p4_region_test.go`（7 个 P4 子套件、132 个 PASS 节点）；仍为轴对齐近似，INVERTREGION/FLOODFILL/EXTFLOODFILL 在 SVG/RenderBackend 显式报错 |
| P5 文本/字体 | 部分实现 | 有文本记录和字符集转换，字体度量有限 |
| P6 DIB/ROP/Palette | 部分实现 | 有 DIB 与常见位图操作，ROP/调色板待系统审计 |
| P7 Escape/扩展 | 部分实现 | 有 Escape 入口，子协议覆盖待审计 |
| P8 独立 API/后端 | 部分实现 | SVG/Raster 已存在，语义层仍需解耦 |
| P9 全量验证发布 | 待开始 | 当前样本和测试不足以证明完整支持 |

阶段状态必须随代码更新。每次更新记录 commit、测试命令和真实结果；未运行测试必须明确写“未运行”。

P0 记录：

- commit：见提交 `完成 P0 规范基线与覆盖审计`（与本文件同一提交）。
- 测试命令与结果：
  - `gofmt -l .`（LF 检出版本）：空输出。
  - `go vet ./...`：通过（exit 0）。
  - `go test ./... -count=1`：通过（`ok github.com/jilieryuyi/go-wmf`）。
  - `go test ./... -count=1 -run TestCoverage`：12 个 `TestCoverage*` 全部 PASS。
- 未运行项：fuzz 回归、跨平台 CI、Golden 图像对比尚未建立（属 P9）。

P1 记录：

- commit：见提交 `完成 P1 Header 与记录流安全解析`（与本文件同一提交）。
- 测试命令与结果：
  - `gofmt -l .`（LF 检出版本）：空输出。
  - `go vet ./...`：通过（exit 0）。
  - `go test ./... -count=1`：通过（`ok github.com/jilieryuyi/go-wmf`）。
  - `go test ./... -count=1 -run TestCoverage`：12 个 `TestCoverage*` 全部 PASS。
- 未运行项：fuzz 回归、跨平台 CI、Golden 图像对比尚未建立（属 P9）。

P2 记录：

- commit：见提交 `完成 P2 DC 对象表与核心语义层`（与本文件同一提交）。
- 测试命令与结果：
  - `gofmt -l .`（LF 检出版本）：空输出。
  - `go vet ./...`：通过（exit 0）。
  - `go test ./... -count=1`：通过（`ok github.com/jilieryuyi/go-wmf`）。
  - `go test ./... -count=1 -run TestCoverage`：12 个 `TestCoverage*` 全部 PASS。
- 未运行项：fuzz 回归、跨平台 CI、Golden 图像对比尚未建立（属 P9）。

P3 记录：

- commit：见提交 `完成 P3 几何、画笔、画刷与路径语义`（与本文件同一提交）。
- 测试命令与结果：
  - `gofmt -l .`（LF 检出版本）：空输出；CRLF 工作区仅列出 19 个既有 CRLF 跟踪文件，`p3_path.go`、`p3_pen.go`、`p3_core_test.go` 均为纯 LF 且不在列表。
  - `go vet ./...`：通过（exit 0）。
  - `go test ./... -count=1`：通过（`ok github.com/jilieryuyi/go-wmf`）。
  - `go test ./... -count=1 -run TestNewWMFTestdata/P3 -v`：186 个子测试节点 PASS（含父节点共 187 个 `--- PASS` 输出行）、0 FAIL。
  - `go test ./... -count=1 -run TestNewWMFTestdata -v`：368 个 `--- PASS` 节点、0 FAIL。
  - `go test ./... -count=1 -run TestCoverage`：12 个 `TestCoverage*` 全部 PASS。
- 未运行项：fuzz 回归、跨平台 CI、Golden 图像对比尚未建立（属 P9）。

P4 记录：

- commit：见提交 `完成 P4 Region 与 Clip 语义`（与本文件同一提交）。
- 测试命令与结果：
  - `gofmt -l p4_region.go p4_region_test.go coverage_test.go wmf.go records_draw.go raster_device.go svg_device.go p2_core.go device.go wmf_test.go`：空输出；`gofmt -l .` 仅列出 4 个既有 CRLF 跟踪文件（`device_render.go`、`raster_device_bsnull_test.go`、`raster_device_fill_test.go`、`raster_device_fit_test.go`，非本次引入），`p4_region.go`、`p4_region_test.go` 均为纯 LF 且 gofmt 干净。
  - `go vet ./...`：通过（exit 0）。
  - `go test ./... -count=1`：通过（`ok github.com/jilieryuyi/go-wmf 0.610s`）。
  - `go test ./... -count=1 -v`：23 个顶层测试函数全部 PASS，525 个 `--- PASS` 节点、0 FAIL。
  - `go test ./... -count=1 -run TestNewWMFTestdata/P4 -v`：7 个一级子套件、132 个子测试节点 PASS（含父节点共 133 个 `--- PASS` 输出行）、0 FAIL。
  - `go test ./... -count=1 -run TestNewWMFTestdata -v`：500 个 `--- PASS` 节点、0 FAIL。
  - `go test ./... -count=1 -run TestCoverage`：12 个 `TestCoverage*` 全部 PASS。
- 未运行项：fuzz 回归、跨平台 CI、Golden 图像对比尚未建立（属 P9）。

### P4 报告（2026-12-30）

- 本轮规范章节/记录：MS-WMF 18.0 2.3.3 Drawing Record Types（2.3.3.4 META_EXTFLOODFILL、2.3.3.6 META_FILLREGION、2.3.3.7 META_FLOODFILL、2.3.3.8 META_FRAMEREGION、2.3.3.9 META_INVERTREGION、2.3.3.11 META_PAINTREGION）、2.3.4 Object Record Types（2.3.4.6 META_CREATEREGION、2.3.4.9 META_SELECTCLIPREGION）、2.3.5 State Record Types（2.3.5.2 META_EXCLUDECLIPRECT、2.3.5.3 META_INTERSECTCLIPRECT、2.3.5.5 META_OFFSETCLIPRGN）、2.2 Region Object（Region Object/RegionScan/扫描段结构）及区域剪裁相关状态语义；新注册 8 个 parser（`OFFSETCLIPRGN`、`FILLREGION`、`FRAMEREGION`、`EXTFLOODFILL`、`INVERTREGION`、`PAINTREGION`、`SELECTCLIPREGION`、`CREATEREGION`），重写既有的 `INTERSECTCLIPRECT`、`EXCLUDECLIPRECT`、`FLOODFILL` 语义。
- parser/validator 变化：新增 `p4_region.go` 并注册 `p4RegisterParsers`（8 个 `parseMETA_..._Record`：`parseMETA_OFFSETCLIPRGN_Record`、`parseMETA_FILLREGION_Record`、`parseMETA_FRAMEREGION_Record`、`parseMETA_EXTFLOODFILL_Record`、`parseMETA_INVERTREGION_Record`、`parseMETA_PAINTREGION_Record`、`parseMETA_SELECTCLIPREGION_Record`、`parseMETA_CREATEREGION_Record`）；`CREATEREGION` 读取 22 字节 Region 头与逐段扫描头/payload，校验 `ObjectType==0x0006`、`ScanCount>=0`、段头与 payload 边界、`Count` 偶数、坐标数累计不超 `MaxPoints`、`Count2==Count`，畸形记录返回错误且不占用对象槽位；`INTERSECTCLIPRECT` 改走 `p4IntersectClipRect`；`EXCLUDECLIPRECT` 改走 `p4ExcludeClipRect`；`EXTFLOODFILL` 的 `XStart`/`YStart` 字段类型改为 `int16`，Mode 仅接受 0/1，其余取值兼容模式记诊断不绘制、严格模式返回 `*RecordError`；Region/Brush 无效引用在兼容模式记诊断、严格模式报错。
- playback/DC/对象语义变化：DC 剪裁从单矩形 `*Rect` 升级为设备坐标半开区间区域 `*p4Region`（`nil` 表示未设置），新增 `selectedRegion` 与对象表槽位复用；`META_SELECTOBJECT` 不接受 Region（`META_SELECTOBJECT index %d is not a selectable object`），被选中的剪裁区域拒绝 `META_DELETEOBJECT`（`META_DELETEOBJECT index %d is currently selected`），对象表满报 `object table full (%d objects)`；`SELECTCLIPREGION` 槽 0 清除剪裁，越界或非 Region 对象不改变现有剪裁；`SAVEDC`/`RESTOREDC` 共享不可变区域指针并恢复剪裁；区域以逻辑坐标存储，执行时按当前映射与画布缩放换算；`FILLREGION`/`FRAMEREGION` 使用显式 Brush，`PAINTREGION`/`FLOODFILL`/`EXTFLOODFILL` 使用 DC 当前画刷，`INVERTREGION` 只做像素反转、忽略画刷；`deviceBegin` 重置剪裁同步状态。
- Raster/SVG 后端变化：`device.go` 的 `Device` 接口新增 `fillRegion`/`frameRegion`/`invertRegion`/`paintRegion`/`floodFill`/`extFloodFill`，轻量 `emptyDevice`/`BitmapCollector` 提供空实现，SVG 包装设备委托后端；新增 `ClipDevice`（`SetClipRects([][4]float64)`、`ClearClip()`）与 `HatchFillDevice` 后端契约，渲染设备不支持时显式报错（`wmf: clip region requires a renderer implementing ClipDevice; refusing to render without clipping`、`wmf: BS_HATCHED brush requires a renderer implementing HatchFillDevice; ...`），不静默降级；Raster 以 `useClip`/`clipAllows` 按像素中心 `containsPoint(x+0.5,y+0.5)` 剪裁全部绘制入口（像素、PATBLT、几何描边/填充、文本、DIB、区域填充/框架），区域填充按像素中心半开规则 `px0=ceil(x0-0.5)`、`px1=ceil(x1-0.5)-1` 取像素；`INVERTREGION` 在 Raster 逐像素 RGB 反相并保留 Alpha；`FLOODFILL`/`EXTFLOODFILL` 仅 Raster：4 邻域 DFS，BORDER 模式填任意非 `ColorRef` 像素、SURFACE 模式仅填匹配参考色像素，透明阴影画刷命中像素不写入但仍继续扩散，剪裁外不可穿越，种子越界无操作；`FrameRgn` 内侧边框以 `difference(erode)` 形态学近似，宽高取映射后的绝对值；SVG 生成 `<clipPath id="wmfClipN" clipPathUnits="userSpaceOnUse">` 并将 `clip-path` 附加到后续 path/image/text 元素，与 `<pattern>` 共享 `<defs>`，区域 ID 按生命周期递增；`SVGDevice`/`RenderBackend` 对 `INVERTREGION`/`FLOODFILL`/`EXTFLOODFILL` 显式报错（`wmf: META_INVERTREGION requires a raster device; RenderBackend/SVG cannot invert pixels` 等），错误经 `b.Err()`/`PlayOnDevice`/`RenderToSVG` 暴露。
- 新增测试与样本：新增 `p4_region_test.go`（`runP4Suite`，7 个一级子套件：P4RegionMath 18 个子测试、P4RegionObjects 27 个、P4RegionPaint 11 个、P4RasterClip 13 个、P4FloodFill 11 个、P4SVGRegion 16 个、P4DeviceErrors 6 个，共 102 个子测试 + 30 个分组父节点 = 132 个节点），由 `wmf_test.go` 的 `TestNewWMFTestdata` 在 `runP3Suite` 之后调用；覆盖区域并/交/差/对称差真值、L 形/带洞/多带合并与归一化、腐蚀与框架、映射换算、对象表创建/畸形/槽位复用/选中删除限制/SAVEPOINT 恢复、区域填充/框架/反转/绘制、Raster 剪裁（像素、PATBLT、描边/填充、文本、DIB、空剪裁、排除/相交/偏移剪裁、清空与 RESTOREDC）、4 邻域漫水填充（白色画布、边框色阻挡、对角屏障、宽屏障、BORDER/SURFACE、当前画刷、阴影画刷、剪裁、缩放画布、非法 Mode）、SVG `<clipPath>`/`<pattern>` 共享、剪裁附加与 ID 生命周期、多矩形剪裁、空剪裁阻断、SVG 对仅 Raster 记录报错、RenderToSVG 与 SVGBackend 差异，以及 `ClipDevice`/`HatchFillDevice` 能力缺失与委托错误；未新增样本文件，继续使用 `testdata` 三份样本。
- 覆盖矩阵状态变化：`docs/WMF-COVERAGE.json`、`docs/WMF-COVERAGE.md`、`docs/WMF-SPEC-TRACEABILITY.md` 与 `coverage_test.go` 同步 P4：已注册 parser 49→57、未注册常量 21→13、`部分实现` 52→60（records-only 部分实现 58/未实现 11/规范允许忽略 1），`META_INTERSECTCLIPRECT` 的 AST `writes` 由 `clip` 变为空，`META_FLOODFILL` 的 AST `devs` 增补 `floodFill`；后端分布 `raster:支持 31/降级 19/忽略 11/不适用 12`、`svg:支持 34/降级 13/忽略 11/未接入 3/不适用 12`；8 个新记录的 analysis/backend/gaps 与 11 条 Region/Clip 记录的 gaps 文案补齐；`knownGaps` 仍为 149 条（P4 14 条）、`globalGaps` 13 条（G8 描述更新为水平带区域几何与后端剪裁现状）；同步刷新既有记录的 registerLine/parseLine/parseFile 行号与 testRefs 计数。
- 测试命令和真实结果：`gofmt -l p4_region.go p4_region_test.go coverage_test.go wmf.go records_draw.go raster_device.go svg_device.go p2_core.go device.go wmf_test.go` 空输出；`go vet ./...` 通过（exit 0）；`go test ./... -count=1` 通过（`ok github.com/jilieryuyi/go-wmf 0.610s`）；`go test ./... -count=1 -v` 23 个顶层测试函数、525 个 `--- PASS` 节点、0 FAIL；`go test ./... -count=1 -run TestNewWMFTestdata/P4 -v` 7 个一级子套件、132 个子测试节点 PASS（含父节点 133 个 `--- PASS`）；`go test ./... -count=1 -run TestNewWMFTestdata -v` 500 个 `--- PASS` 节点、0 FAIL；`go test ./... -count=1 -run TestCoverage` 12 项 PASS。
- 未解决差异：区域仅以轴对齐水平带近似，不支持倾斜/曲线边界的精确几何；`FRAMEREGION` 内侧边框以形态学腐蚀近似，不是任意形状的等宽内描边；`INVERTREGION`/`FLOODFILL`/`EXTFLOODFILL` 仅 Raster 执行，SVG/RenderBackend 显式报错未接入；Raster 漫水填充 `seen` 占用 w*h 内存，无抗锯齿；`CREATEREGION` 未校验 `RegionSize`/`MaxScan`/`BoundingRect`/`NextInChain`/`ObjectCount` 等畸形头部字段，仅校验 `ObjectType`、`ScanCount`、段边界、`Count` 偶校验、`MaxPoints` 与 `Count2`；`META_INTERSECTCLIPRECT` 首次剪裁直接取该矩形而不与画布取交，`META_EXCLUDECLIPRECT` 的 gaps 文案尚未细化差集语义；`META_SELECTOBJECT`/`META_DELETEOBJECT` 的既有 gaps 文案未专门提及 Region。
- 下一批最高优先级任务：P5 文本、字体与字符集（完整解析 TEXTOUT/EXTTEXTOUT 可选矩形/字符串/dx 数组，水平与垂直对齐、基线、RTL、TA_UPDATECP、字符额外间距与 SetTextJustification，字体对象字段与方向/字符集/质量/精度/重量/装饰，平台无关字体度量、替换规则与缓存，并让文本同样遵守区域剪裁）。

## 9. 每轮开发报告模板

- 本轮规范章节/记录：
- parser/validator 变化：
- playback/DC/对象语义变化：
- Raster/SVG 后端变化：
- 新增测试与样本：
- 覆盖矩阵状态变化：
- 测试命令和真实结果：
- 未解决差异：
- 下一批最高优先级任务：

### P0 报告（2026-12-28）

- 本轮规范章节/记录：MS-WMF 18.0 全目录（242 节点）、2.3 记录页 129 页、73 记录/容器。
- parser/validator 变化：无代码改动；go/ast 复核 70 常量、49 注册、49 个 `parseMETA_..._Record` 声明位置与 49 份 analysis。
- playback/DC/对象语义变化：无。
- Raster/SVG 后端变化：无；后端状态记入清单（Raster 支持 20/降级 19/忽略 14/不适用 20，SVG 支持 26/降级 13/忽略 14/不适用 20）。
- 新增测试与样本：`coverage_test.go`（12 个 `TestCoverage*`）、`testdata/manifest.json`（3 样本二进制复算）。
- 覆盖矩阵状态变化：新建 `docs/WMF-COVERAGE.json`、`docs/WMF-COVERAGE.md`、`docs/WMF-SPEC-TRACEABILITY.md`。
- 测试命令和真实结果：`gofmt -l .` 空、`go vet ./...` 通过、`go test ./... -count=1` 通过、`go test ./... -count=1 -run TestCoverage` 12 项 PASS。
- 未解决差异：149 knownGaps + 13 globalGaps（见覆盖矩阵）；无“完整支持”记录。
- 下一批最高优先级任务：P1 统一安全 Record Reader（记录边界、截断/零长度/溢出、偏移与记录索引错误、资源限制）。

### P1 报告（2026-12-29）

- 本轮规范章节/记录：MS-WMF 18.0 2.3.2.3 META_PLACEABLE Record（Placeable WMF Header 校验）、2.3.2.2 META_HEADER Record、2.3.2.1 META_EOF Record；2.2.2.2 BitmapCoreHeader Object、2.2.2.3 BitmapInfoHeader Object、2.2.2.9 DeviceIndependentBitmap Object；2.3.1 Bitmap Record Types（META_BITBLT、META_DIBBITBLT、META_DIBSTRETCHBLT、META_SETDIBTODEV、META_STRETCHBLT、META_STRETCHDIB）；2.3.3 Drawing Record Types（ARC、CHORD、ELLIPSE、EXTTEXTOUT、FLOODFILL、LINETO、PATBLT、PIE、POLYGON、POLYLINE、POLYPOLYGON、RECTANGLE、ROUNDRECT、SETPIXEL、TEXTOUT）；2.3.4 Object Record Types（CREATEBRUSHINDIRECT、CREATEFONTINDIRECT、CREATEPALETTE、CREATEPENINDIRECT、DELETEOBJECT、SELECTOBJECT、SELECTPALETTE 等）；2.3.5 State Record Types（DC 栈 SAVEDC/RESTOREDC、SETBKMODE/SETPOLYFILLMODE/SETROP2/SETSTRETCHBLTMODE、EXCLUDECLIPRECT/INTERSECTCLIPRECT、文本与映射相关记录）；2.3.6.1 META_ESCAPE Record。
- parser/validator 变化：新增 `p1_safety.go`（`Limits`/`DefaultLimits`/`WithLimits`、`Diagnostic`/`Diagnostics`、`RecordError`、`WithStrict`/`WithStrictMode`）；`validateHeader` 校验 placeable checksum/HWmf/BBox 宽高/Inch/Reserved 以及 Type/Version/NumberOfMembers/MaxRecord 与声明大小；`validateDIB` 校验 DIB 长度、Core/Info 头尺寸与 MaxDIBPixels；`checkDIB` 在严格模式报错、兼容模式记诊断并跳过绘制；`readFull`/`readByte`/`unreadCount` 增加越界保护；`parseRecords` 统一记录边界（RecordSize<3、payload 上限与截断、EOF 大小/位置/尾随字节、未知函数严格报错/兼容跳过并记诊断、Header.MaxRecord 超限、MaxRecords 上限、parser 读取越过记录边界与 size mismatch 检测、每条记录解析后 Seek 到声明边界）；`parseHeader` 末尾调用 `validateHeader`，`NewWMF` 校验 MaxInputBytes/MaxObjects 并在扫描与回放前复位记录状态；SETBKMODE/SETSTRETCHBLTMODE/SETROP2/SETPOLYFILLMODE 读取参数前增加短记录保护；ESCAPE 校验 ByteCount（含 WORD 对齐）是否超出 payload 及 MaxEscapeBytes；EXTTEXTOUT/TEXTOUT 校验最小 payload、矩形、字符串长度（负值/上限/payload）、Dx 数组与坐标；SELECTOBJECT/DELETEOBJECT 越界索引按模式报错或记诊断；SAVEDC 限制 MaxDCStack，RESTOREDC 空栈保护；POLYGON/POLYLINE/POLYPOLYGON 校验点数上限与 payload；CREATEPALETTE 校验条目上限与 payload；`addObj` 对象表满时记录 pendingErr；STRETCHDIB/DIBSTRETCHBLT/DIBBITBLT 校验 payload 下限/上限、截断、MaxDIBBytes 与 DIB 合法性；`Bitmap()`/`dibToBmp` 增加空/过短 DIB 防护。
- playback/DC/对象语义变化：兼容模式继续 playback 并收集 `Diagnostics()`（header 诊断 + 记录诊断），严格模式首错返回 `*RecordError`（含 Offset/Index/Function/Name/Err）；DC 栈超限不再无界增长，空栈 RESTOREDC 不 panic；越界 SelectObject/DeleteObject 与对象表满不再 panic；记录解析后统一 Seek 至声明边界。
- Raster/SVG 后端变化：无新增后端语义；三份样本在兼容模式下 `RenderToImage` 仍成功；严格模式下 `image1.wmf`/`image4.wmf` 通过，`2doorvan.wmf` 因 EOF 后 46 字节尾随数据报 `*RecordError`。
- 新增测试与样本：`p1_safety_test.go`（`runP1SafetySuite`，9 个子套件：P1Defaults、P1HeaderStrict、P1HeaderCompatible、P1RecordErrors、P1RecordValidation、P1DIBDirect、P1DIBRecords、P1Limits、P1Samples；实测 160 个 `--- PASS` 节点全部通过），由 `wmf_test.go` 的 `TestNewWMFTestdata` 调用；未新增样本文件，继续使用 `testdata` 三份样本。
- 覆盖矩阵状态变化：`docs/WMF-COVERAGE.json`、`docs/WMF-COVERAGE.md`、`docs/WMF-SPEC-TRACEABILITY.md` 与 `coverage_test.go` 同步新实现行号；70 常量 / 49 注册 parser / 73 记录 / 242 目录节点 / 149 knownGaps / 13 globalGaps 统计不变。
- 测试命令和真实结果：`gofmt -l .`（LF 检出版本）空输出；`go vet ./...` 通过（exit 0）；`go test ./... -count=1` 通过；`go test ./... -count=1 -run TestCoverage` 12 项 PASS。
- 未解决差异：固定结构记录（ARC/CHORD/PIE/ROUNDRECT/SETPIXEL/PATBLT/SELECTPALETTE/INTERSECTCLIPRECT/EXCLUDECLIPRECT/SETTEXTJUSTIFICATION/SETBKCOLOR/SETTEXTALIGN/SETTEXTCOLOR/SETTEXTCHAREXTRA/SETWINDOW*/SETVIEWPORT*/OFFSET*/SCALE*/MOVETO/LINETO/SETMAPMODE/SELECTOBJECT/DELETEOBJECT/SAVEDC/RESTOREDC/CREATEBRUSHINDIRECT 等）仍用 `binary.Read` 读取整结构体，短 payload 造成的越界由 `recordRemaining` 事后报错/诊断，后续改为边界受限 reader；其余 149 knownGaps / 13 globalGaps 仍在覆盖矩阵中跟踪。
- 下一批最高优先级任务：P2 DC、对象表与核心架构（DC 属性状态完整建模、映射模式变换、对象表与 SelectObject/Palette 语义、SaveDC/RestoreDC 的 NSavedDC 语义、边界受限 Record Reader）。

### P2 报告（2026-12-30）

- 本轮规范章节/记录：MS-WMF 18.0 2.2.4（MapMode Enumeration、BinaryRasterOperation Enumeration、StretchBltMode、文本对齐标志）、2.3.4 Object Record Types（2.3.4.1 META_CREATEBRUSHINDIRECT、2.3.4.2 META_CREATEFONTINDIRECT、2.3.4.3 META_CREATEPALETTE、2.3.4.5 META_CREATEPENINDIRECT、2.3.4.7 META_DELETEOBJECT、2.3.4.10 META_SELECTOBJECT、2.3.4.11 META_SELECTPALETTE）、2.3.5 State Record Types（2.3.5.6 META_OFFSETVIEWPORTORG、2.3.5.7 META_OFFSETWINDOWORG、2.3.5.10 META_RESTOREDC、2.3.5.11 META_SAVEDC、2.3.5.12 META_SCALEVIEWPORTEXT、2.3.5.13 META_SCALEWINDOWEXT、2.3.5.14 META_SETBKCOLOR、2.3.5.15 META_SETBKMODE、2.3.5.17 META_SETMAPMODE、2.3.5.20 META_SETPOLYFILLMODE、2.3.5.22 META_SETROP2、2.3.5.23 META_SETSTRETCHBLTMODE、2.3.5.24 META_SETTEXTALIGN、2.3.5.25 META_SETTEXTCHAREXTRA、2.3.5.26 META_SETTEXTCOLOR、2.3.5.28 META_SETVIEWPORTEXT、2.3.5.29 META_SETVIEWPORTORG、2.3.5.30 META_SETWINDOWEXT、2.3.5.31 META_SETWINDOWORG）。
- parser/validator 变化：新增 `p2_core.go`（`p2InitDC`、`p2SetMapMode`/`p2SetROP2`/`p2SetStretchMode`/`p2SetCharExtra`、`p2ValidMapMode`/`p2ValidROP2`/`p2ValidStretchMode`、`p2Finite`/`p2NonZero`/`p2Sign`、`p2RatioX`/`p2RatioY`/`p2SyncMapping`、`p2RestoreDC`、`p2MarkSelected*`/`p2NoteObjectCreated`/`p2ObjectSelected`、`p2MetricFactor`、`logicalToDevice`）；`NewWMF` 写入 P2 DC 默认值（MM_TEXT、R2_COPYPEN、COLORONCOLOR、charExtra=0、selected*= -1）；SETMAPMODE/SETROP2/SETSTRETCHBLTMODE/SETTEXTCHAREXTRA 宽容保存枚举值（`p2Valid*` 仅供后续校验）；SETTEXTALIGN 解析水平（left/center/right）与垂直（top/bottom/baseline）对齐并保留原始 `textAlignMode` 位；SETBKCOLOR/SETTEXTCOLOR/SETWINDOW*/SETVIEWPORT*/OFFSET*/SETTEXTCHAREXTRA 写入 DC；SCALEWINDOWEXT/SCALEVIEWPORTEXT 保持逐字段读取，num/denom 为 0 时跳过缩放；CREATEPENINDIRECT 将 Width.X clamp 到最小 1 并在 DC 中按 Style/EndCap/Join/Type 四段掩码重拼 `PenStyle`；SAVEDC 受 MaxDCStack 限制；RESTOREDC 按 NSavedDC 正数绝对层级 / 负数相对层级解析，0、越界、过负与空栈均产生诊断或 `*RecordError`；CREATEFONTINDIRECT/CREATEBRUSHINDIRECT/CREATEPENINDIRECT/CREATEPALETTE 经 `addObj` 记录 `p2NoteObjectCreated`；SELECTOBJECT 校验越界/空槽/不可选类型并更新 `selected*` 与 DC 当前对象；DELETEOBJECT 校验越界/空槽/当前选中对象并释放槽位；`records_draw.go` 的 SELECTPALETTE 校验越界与 `META_CREATEPALETTE_Record` 类型，成功时写 `dc.palette` 并 `p2MarkSelectedPalette`。
- playback/DC/对象语义变化：`wmfDc` 新增 `mapMode`/`rop2`/`stretchMode`/`charExtra`/`selectedBrush`/`selectedPen`/`selectedFont`/`selectedPalette`，`WMF` 新增 `p2_core` 辅助状态（无新增公开字段）；`toAbsoluteX`/`toAbsoluteY` 改由 `logicalToDevice` 计算：MM_TEXT/未知值按 `vx+(x-wx-wox)/wsx`、`vy+(y-wy-woy)/wsy`，五个固定比例公制模式按 `Header.Inch`（缺失按 96 DPI）换算且逻辑 y 向上，MM_ISOTROPIC 取两轴绝对值较小比例并保留符号，MM_ANISOTROPIC 两轴独立且负范围镜像；窗口/视口范围为 0 时回退缓存 `mx/my`，缓存不可用回退 1；输出强制有限并乘 `w.scale`；对象表满时 `addObj` 记 `pendingErr`（`object table full (N objects)`）且不覆盖已有槽与 `selected*`；删除槽位后新对象复用最低空槽；SAVEDC/RESTOREDC 以 `wmfDc` 值拷贝恢复全部 P2 字段、窗口/视口状态与选中对象，恢复第 level 层时丢弃其上快照。
- Raster/SVG 后端变化：无新增消费点（映射模式、ROP2、拉伸模式、字距与调色板仅写入 DC/对象表）；三份样本在 `RenderToImage`/SVG 既有测试与 P2 样本回归中保持通过。
- 新增测试与样本：新增 `p2_core_test.go`（`runP2CoreSuite`，7 个一级子套件：P2Defaults、P2DCRecords、P2MappingRecords、P2SaveRestoreDC、P2ObjectTable、P2LogicalToDevice、P2SamplesRegression；实测 22 个 `--- PASS` 节点），由 `wmf_test.go` 的 `TestNewWMFTestdata` 在 `runP1SafetySuite` 之后调用；`TestNewWMFTestdata` 整棵子树实测 182 个 `--- PASS`（原有 3 个样本节点 + P1 156 个 + P2 22 个），0 FAIL；未新增样本文件。
- 覆盖矩阵状态变化：`docs/WMF-COVERAGE.json`、`docs/WMF-COVERAGE.md`、`docs/WMF-SPEC-TRACEABILITY.md` 与 `coverage_test.go` 同步新实现行号（49 条 registerLine/parseLine 重算）并更新 19 条记录的 gaps 文案与 50 条 statusBasis；70 常量 / 49 注册 parser / 73 记录 / 242 目录节点 / 149 knownGaps（P2 57 条）/ 13 globalGaps 统计不变；测试清单仍为 11 个既有 Test。
- 测试命令和真实结果：`gofmt -l .`（LF 检出版本）空输出；`go vet ./...` 通过（exit 0）；`go build ./...` 通过；`go test ./... -count=1` 通过（`ok github.com/jilieryuyi/go-wmf`）；`go test ./... -count=1 -run TestCoverage` 12 项 PASS。
- 未解决差异：P2 仅将映射模式、ROP2、拉伸模式、charExtra、调色板写入 DC/对象表，Raster/SVG 尚未按映射模式/ROP2/拉伸模式/字距消费，Palette 无后端消费（P5/P6）；对象表仅识别 FONT/PEN/BRUSH/PALETTE 四类已注册对象；MM_TEXT 不再隐式取绝对值，负坐标保留符号；公制模式按 `Header.Inch` 固定比例换算，未处理 MM_ISOTROPIC 下 GDI 自动调整窗口范围的规则；CREATEPENINDIRECT 仍将 Width.X clamp 到 ≥1、PenStyle 仍只保留四段掩码位；删除当前选中对象直接拒绝而非 GDI 解绑语义；SETMAPMODE/ROP2/STRETCHBLTMODE/POLYFILLMODE 等枚举仍未做严格取值校验；记录尾部仍由 `recordRemaining` 事后检查，未改为边界受限 reader；真实样本未覆盖 RESTOREDC 与槽位复用（仅单元测试）；149 knownGaps / 13 globalGaps 仍跟踪。
- 下一批最高优先级任务：P3 几何/画笔/画刷绘制语义与后端（POLYGON/POLYLINE/POLYPOLYGON/ELLIPSE/ARC/CHORD/PIE/ROUNDRECT/RECTANGLE/LINETO/MOVETO/SETPIXEL 与画笔/画刷样式在 Raster/SVG 的统一落地）。

### P3 报告（2026-12-30）

- 本轮规范章节/记录：MS-WMF 18.0 枚举 2.1.1.2 BinaryRasterOperation、2.1.1.4 BrushStyle、2.1.1.12 HatchStyle、2.1.1.20 MixMode、2.1.1.23 PenStyle、2.1.1.25 PolyFillMode；对象/结构 2.2.1.4 Pen Object、2.2.2.8 ColorRef、2.2.2.10 LogBrush、2.2.2.16 PointS、2.2.2.18 Rect；2.3.3 Drawing Record Types（2.3.3.1 META_ARC、2.3.3.2 META_CHORD、2.3.3.3 META_ELLIPSE、2.3.3.10 META_LINETO、2.3.3.12 META_PATBLT、2.3.3.13 META_PIE、2.3.3.14 META_POLYLINE、2.3.3.15 META_POLYGON、2.3.3.16 META_POLYPOLYGON、2.3.3.17 META_RECTANGLE、2.3.3.18 META_ROUNDRECT、2.3.3.19 META_SETPIXEL）；2.3.4 Object Record Types（2.3.4.1 META_CREATEBRUSHINDIRECT、2.3.4.5 META_CREATEPENINDIRECT）；2.3.5 State Record Types（2.3.5.4 META_MOVETO、2.3.5.14 META_SETBKCOLOR、2.3.5.15 META_SETBKMODE、2.3.5.20 META_SETPOLYFILLMODE）。
- parser/validator 变化：`wmf.go` 的 `parseMETA_CREATEPENINDIRECT_Record` 去掉 `Width.X` 强制 clamp 到最小 1 的逻辑，保留规范原始值（`<=0` 由后端解释为 1 设备单位发丝线）；其余 parser/validator 未改，`META_CREATEBRUSHINDIRECT` 继续原样保存 `BrushStyle`/`BrushHatch`/`ColorRef`；未新增记录注册或枚举取值校验；因删除一行，`wmf.go` 后续解析位置行号整体 -1。
- playback/DC/对象语义变化：新增 `p3_pen.go` 作为画笔/画刷语义解析层：`p3ClassifyBrush`（BS_NULL→不绘、BS_SOLID→实心、BS_HATCHED→阴影、BS_PATTERN/BS_DIBPATTERN*/BS_INDEXED/未知→默认实心黑刷）、`p3BrushForeground`（画刷 `ColorRef` 的 RGB）、`p3BrushBackground`（`dc.fillColor`）、`p3BrushOpaque`（`dc.fillMode==OPAQUE`）、`p3HatchStyle`（大于 HS_DIAGCROSS 归一为 HS_HORIZONTAL）、`p3PenVisible`（`Style & PS_STYLE_MASK != PS_NULL`）、`p3PenWidth`（不可见为 0；`Width.X<=0` 发丝线固定 1 设备单位且不乘 `w.scale`；否则 `Width.X` 经 `w.scale` 缩放后至少 1）、`p3PenDashPattern`（`u=max(width,1)`：PS_DASH `{3u,2u}`、PS_DOT/PS_ALTERNATE `{u,2u}`、PS_DASHDOT `{3u,2u,u,2u}`、PS_DASHDOTDOT `{3u,2u,u,2u,u,2u}`，PS_SOLID/PS_USERSTYLE/PS_INSIDEFRAME 等为实线）、`p3LineCapCode`/`p3LineJoinCode`（平帽/尖角 0、圆帽/圆角 1、方帽/斜角 2，未知按圆）、`p3PolygonEvenOdd`（`dc.polyfillmode != WINDING`）、`p3Paint`/`p3RasterPaint`（非阴影恒用实心色；阴影命中处前景色、未命中处 OPAQUE 取背景色、TRANSPARENT 不绘；默认回退为不透明纯黑）。`dc.fillColor`、`dc.fillMode`、`dc.polyfillmode` 与 `dc.pen.Width.X` 首次被后端消费；`dc.currentX/Y` 由 MOVETO 写入、LINETO 读取；`RenderBackend` 新增 `err`/`Err()`/`fail()` 保留首个语义错误；`render_device.go` 新增可选接口 `HatchFillDevice { SetHatchFill(hatch uint16, fg, bg color.RGBA, opaque bool) }`，设备不支持阴影时报错而不静默降级。
- Raster/SVG 后端变化：新增 `p3_path.go` 提供统一几何模型：`p3Point`/`p3CleanPoints` 去连续重复与闭合环重复首点、`p3EnsureOrientation` 规范环方向、`p3RectRing`、`p3EllipsePoints`/`p3CirclePoints`（0 相位含四轴极值点）、`p3RoundRectPoints`（四段圆弧采样、末段跳过闭合重复点，顶点互异）、`p3ArcSpan`/`p3ArcPoints`（`delta` 归一到 `(0,2π]`，步长 `π/24`、最少 2 步）、`p3Segments`、`p3DashRuns`（闭合环先闭合成工作折线，pattern 为空或含非正项时整条为一段连续实线，否则偶数索引为实、奇数索引为空切分）、`p3SubPolylineSegment`。Raster：`fillRings`/`fillPolygons` 用扫描线（像素中心 `y+0.5`、半开区间边规则、交点按 x 排序、ALTERNATE 两两成对、WINDING 累加绕数非零）再经 `fillSpan` 逐像素查 `p3Paint.pixel` 写入；`strokePath` 经 `p3DashRuns` 得实线段，`p3StrokeRunPrimitives` 为每段生成线宽四边形、方帽延伸、圆帽圆盘、圆角圆盘、斜角三角形、尖角四边形（`p3JoinOuter`/`p3BevelJoin`/`p3MiterJoin`，尖角长度超过 `p3MiterLimit=10` 或 180° 折返时回退圆盘；圆帽/圆角/回退用 `p3CircleSteps` 正多边形），所有图元作为单个 WINDING 多边形集合一次填充，PS_NULL 或宽度非正不描边；`drawEllipse`、`drawRoundRect`、`drawChord`、`drawPie`、`drawPolygon`、`drawPolypolygon` 按 `p3PolygonEvenOdd` 填充并描边；`drawPolypolygon` 将全部有效子多边形送入同一填充路径（ALTERNATE 下重叠子多边形相消）再逐环描边；`drawArc` 仅描边；`drawRectangle` 保留 `isFrameRect` 兼容特例并以 nonzero 填充；`drawLine` 先描边再更新 `currentX/Y`，`polyline`/`polygon`/`polypolygon` 不更新当前点；`drawPixel` 以 `max(w.scale,1)` 为正方形边长 `draw.Over` 填色；`patBlt` 的 BLACKNESS/WHITENESS 忽略当前画刷，其余按当前画刷（含阴影、BS_NULL 不绘）PATCOPY。`device_render.go` 的 `RenderBackend` 统一调用 `p3_pen.go`/`p3_path.go`：`applyPen` 设置颜色、线宽、端帽、连接与虚线（`SetDash(nil,0)` 清除），`applyBrush` 对 BS_HATCHED 断言 `HatchFillDevice` 成功后 `SetHatchFill`，失败 `fail` 并返回 false；椭圆以四段三次贝塞尔（k=0.5522847498）闭合，圆角矩形以贝塞尔圆角构成闭合路径，弧/弦/扇形用 `p3ArcPoints` 折线并分别开放描边、闭合填充描边、补圆心闭合；`drawPixel` 以 `max(w.scale,1)` 为边长填充矩形；`RenderToSVG` 在 `NewWMF` 后返回 `b.Err()`，`PlayOnDevice` 返回回放后的 `b.Err()`。SVG：`SVGDevice` 实现 `HatchFillDevice`，`SetHatchFill` 以样式/前景/背景/不透明为键在 `patternIDs` 中去重并写入 `<pattern id="wmfHatchN" width="8" height="8" patternUnits="userSpaceOnUse">`（OPAQUE 先铺背景 `<rect>`，再以 `<path>` 描前景瓷砖），`hatchTilePath` 覆盖 HS_HORIZONTAL/VERTICAL/FDIAGONAL/BDIAGONAL/CROSS/DIAGCROSS，未知回退水平；`style` 输出 `fill-rule`（evenodd/nonzero）、`stroke-width`、`stroke-linecap`（butt/round/square）、`stroke-linejoin`（miter/round/bevel）与非空 `stroke-dasharray`；`Bytes("svg")` 先输出 `<defs>` 中的全部 pattern 再输出 `<g transform>` 内图元；`SetFillRGB` 清除当前 `hatchRef` 使阴影后的实心画刷恢复纯色填充；`BeginPage` 清空 pattern 缓存。
- 新增测试与样本：新增 `p3_core_test.go`（`runP3Suite`，14 个一级子套件：P3Helpers、P3BrushPenHelpers、P3PolygonFill、P3PolygonSVG、P3PenWidth、P3PenStyles、P3PenCapsJoins、P3Hatch、P3BrushDefaults、P3Geometry、P3PixelPatBlt、P3MappingState、P3DeviceErrors、P3SamplesRender；覆盖凸/凹/自交星形/洞/重叠子多边形在 ALTERNATE 与 WINDING 下的光栅结果、SVG 的 fill-rule/描边属性与子路径、虚线/端帽/连接、阴影全部样式与背景模式、默认实心画刷回退、椭圆/圆角/弧/弦/扇形、像素与 PATBLT、映射与 Save/RestoreDC 下的绘制、设备能力错误与三份样本渲染；实测 P3 子树 186 个 `--- PASS` 子测试节点（含父节点共 187 行）、0 FAIL），由 `wmf_test.go` 的 `TestNewWMFTestdata` 在 `runP2CoreSuite` 之后调用 `runP3Suite(t)`；`p2_core_test.go` 更新 `p2ObjectPenStyle` 与 `p2Sample2Doorvan` 期待为保留原始 `Width.X`；`TestNewWMFTestdata` 整棵子树实测 368 个 `--- PASS`、0 FAIL；未新增样本文件，继续使用 `testdata` 三份样本。
- 覆盖矩阵状态变化：`docs/WMF-COVERAGE.json`、`docs/WMF-COVERAGE.md`、`docs/WMF-SPEC-TRACEABILITY.md` 与 `coverage_test.go` 仅同步 parser 行号（`wmf.go` 行号整体 -1，`eofBasis` 更新为 `wmf.go:2461`）；70 常量 / 49 注册 parser / 73 记录页 / 242 目录节点 / 374 字段 / 87 规则 / 149 knownGaps（P3 30 条）/ 13 globalGaps、状态与后端分布、11 个登记测试保持不变；P3 相关记录的 `gaps` 文案与 `backend` 评级仍是旧实现描述，需在后续单独同步。
- 测试命令和真实结果：`gofmt -l p3_core_test.go p3_path.go p3_pen.go` 空输出，全部 22 个 `.go` 文件 LF 规范化后与 `gofmt` 输出一致；`gofmt -l .` 在 CRLF 工作区仅列出 19 个既有 CRLF 跟踪文件（非本次引入）；`go vet ./...` 通过（exit 0）；`go test ./... -count=1` 通过（`ok github.com/jilieryuyi/go-wmf 0.422s`）；`go test ./... -count=1 -run TestNewWMFTestdata/P3 -v` 186 个子测试节点（含父节点共 187 个 `--- PASS` 输出行）、0 FAIL；`go test ./... -count=1 -run TestNewWMFTestdata -v` 368 个 `--- PASS`、0 FAIL；`go test ./... -count=1 -run TestCoverage -v` 12 项 PASS。
- 未解决差异：PS_USERSTYLE 无用户虚线数组、PS_INSIDEFRAME 等仍按实线描边；BS_PATTERN/BS_DIBPATTERN*/BS_INDEXED/未知样式回退默认实心黑刷，`META_CREATEPATTERNBRUSH`、`META_DIBCREATEPATTERNBRUSH` 尚未注册（属 P6）；BS_HATCHED 在不支持 `HatchFillDevice` 的设备上返回显式错误而不降级；Raster 无抗锯齿，圆帽/圆角/连接回退为 4 的倍数顶点正多边形（如 r=5 为 24 边形）；SVG 以贝塞尔近似椭圆与圆角矩形，`<pattern>` 8x8 瓷砖与 Raster 8x8 像素相位对应，但矢量描边与像素覆盖存在近似差异；ROP2/ROP3、拉伸模式、调色板与字距未参与 P3 绘制（属 P6/P5），`PATBLT` 仅 BLACKNESS/WHITENESS/PATCOPY 三路，`SETPIXEL` 使用 `draw.Over` 无 ROP；Region/Clip 尚未实现，Raster/SVG 图元仍未剪裁（属 P4）；`isFrameRect` 兼容特例保留；Raster 与 `RenderBackend` 的 `drawLine` 当前点更新顺序不同，`polyline` 不更新当前点；SVG `drawRoundRect` 对退化宽高未跳过而 Raster 跳过，`SVGDevice.BeginPage` 不重置线型/变换/元素；`META_POLYGON`/`META_POLYLINE` 等解析点数上限未扩展；覆盖矩阵 P3 记录级 `gaps`/`backend` 文案待同步；149 knownGaps / 13 globalGaps 仍跟踪。
- 下一批最高优先级任务：P4 Region 与 Clip（实现 `META_CREATEREGION`、`META_SELECTCLIPREGION`、`META_INTERSECTCLIPRECT`、`META_EXCLUDECLIPRECT`、`META_OFFSETCLIPRGN`、`META_SETCLIPRGN`、`META_FILLREGION`、`META_FRAMEREGION`、`META_INVERTREGION`、`META_PAINTREGION`、`META_FLOODFILL`/`META_EXTFLOODFILL`，从单矩形剪裁升级为区域几何，并让 Raster/SVG 的几何、文本与位图一致遵守剪裁）。

## 10. 规范参考

- [MS-WMF: Windows Metafile Format](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/)
- [Microsoft Open Specifications](https://learn.microsoft.com/en-us/openspecs/)
- [Windows GDI](https://learn.microsoft.com/en-us/windows/win32/gdi/windows-gdi)

具体规范章节和记录引用必须落实到覆盖矩阵中，不能只保留总链接。

---

**最终原则：go-wmf 的 100% 支持必须由完整规范追踪、正确语义实现、跨后端验证和自动化测试共同证明。所有记录可识别只是起点，不是终点。**

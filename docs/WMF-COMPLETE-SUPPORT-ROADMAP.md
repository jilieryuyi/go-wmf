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

### P3 — 几何、画笔、画刷与路径

- 完整执行规范定义的几何记录。
- 正确实现 ALTERNATE/WINDING、多轮廓洞和边界规则。
- 画笔支持样式、宽度、端帽、连接、虚线、用户样式及空画笔。
- 画刷支持空心/实心/阴影/图案/DIB 图案、原点和变换。
- 统一路径模型，正确处理闭合、填充和描边。
- SVG 无法原生表达的语义采用受控栅格化或明确错误，不得静默改变结果。

验收：凸/凹/自交/洞/重叠多边形；画笔/画刷组合；变换与状态栈测试。

### P4 — Region 与 Clip

- 实现区域对象和全部规范区域操作。
- 支持相交、排除、偏移、选择剪裁区域、填充、框架、反转和绘制。
- 从单矩形剪裁升级为复杂区域几何。
- 定义空区域、边界规则和坐标变换。
- 所有几何、文本、位图均遵守剪裁。

验收：Region 运算真值测试；剪裁对图形/文字/DIB 一致；SVG/Raster 差分测试。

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
| P3 几何/画笔/画刷 | 部分实现 | 常见几何与部分填充已存在 |
| P4 Region/Clip | 未完成 | 区域/剪裁语义仍有简化 |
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
## 10. 规范参考

- [MS-WMF: Windows Metafile Format](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-wmf/)
- [Microsoft Open Specifications](https://learn.microsoft.com/en-us/openspecs/)
- [Windows GDI](https://learn.microsoft.com/en-us/windows/win32/gdi/windows-gdi)

具体规范章节和记录引用必须落实到覆盖矩阵中，不能只保留总链接。

---

**最终原则：go-wmf 的 100% 支持必须由完整规范追踪、正确语义实现、跨后端验证和自动化测试共同证明。所有记录可识别只是起点，不是终点。**

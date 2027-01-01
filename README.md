# Java Support Lite for Lithe

[Java Support](https://github.com/Lithe-IDEA/lithe-plugin-java) 的轻量版（插件 ID 仍是 `io.github.lithe-idea.java-navigation`，0.0.2 及以前叫 Java Navigation）。
为 [Lithe](https://github.com/1lck/Lithe-IDEA) 提供**不依赖 JDT LS 的轻量 Java 跳转**：跳转到定义、查找引用和文档结构，
能跳进 JDK、Maven 和 Gradle 依赖库。插件自带一个用 Go 写的小型语言服务器，不需要 JDK 运行时、不运行 Maven 或 Gradle，
打开项目后第一次跳转约 0.2–0.5 秒就能用，常驻内存 60–90 MiB（同一个项目 JDT LS 要 3 GB，导入要 1 分钟）。
这是一个**社区插件**，按插件契约 v0 编写。

> English: Java Support Lite, the lightweight edition of Java Support (plugin ID `io.github.lithe-idea.java-navigation`,
> named Java Navigation up to 0.0.2): lightweight Java navigation for Lithe without JDT LS — go to definition, find references and the
> document outline, into the JDK and Maven or Gradle dependency jars, served by a small Go language server that keeps
> an index of declarations only. No JDK runtime, no build import, 60–90 MiB of memory.

> **预发布**：按插件契约 v0（`schemaVersion: 0`、`pluginAPIVersion: 0`）编写，只能装进新版 Lithe 桌面端
> （`desktop-v*` 预发布），旧版 macOS Lithe 无法安装。

## 功能

| 功能 | 说明 |
| --- | --- |
| 跳转到定义 | 类型、方法、构造器、字段、枚举常量、局部变量、参数、类型参数、注解及其属性；按导入、同包、通配导入、嵌套、继承链、调用参数个数和实参类型解析，支持调用链 `a.b().c` 和 `Foo.<T>bar()` |
| 实现 / 父类双向跳转 | 接口/父类向下跳转到实现类与重写方法（`textDocument/implementation`），实现类/重写方法向上跳回接口与父类声明（`javaNavigation/superDeclarations`），并在行首绘制绿色 `I↓`/`I↑` 与蓝色 `O↓`/`O↑` 导航图标 |
| Lombok | `@Data`/`@Getter`/`@Setter` 生成的访问器跳到字段，`@Builder`、`@Slf4j`、构造器注解跳到注解本身（与 JDT LS 一致） |
| 跳进 JDK | 打开本机 JDK 源码中的类和方法，例如 `String`、`List`、`hashCode()`。JDK 8 缺少源码包时，从它的 `rt.jar` 生成只读声明，支持继续跳转 |
| 跳进依赖库 | Maven 和 Gradle 的依赖（含传递依赖）从本地仓库或缓存读取：下载过 `-sources.jar` 的打开源码，否则打开从 `.class` 生成的签名存根（类、成员类、字段、构造器、方法，参数名取自调试信息），并能在里面继续跳；`@Schema(description = ...)`、`log.info(...)`、`StrUtil.isEmpty(...)` 都能跳 |
| 老项目的 jar | 读 Eclipse `.classpath`、Ant `build.xml` 的静态类路径，以及 `lib/`、`libs/`、`WEB-INF/lib` 里的 jar |
| Eclipse 容器 | `.classpath` 里的服务器运行时容器（Tomcat、Jetty、WildFly 等）和 JUnit 容器换成本机已有的 jar，`HttpServletRequest`、`@WebServlet`、`@Test` 都能跳；没有 pom 的 `WEB-INF/web.xml` Web 项目同样补上 Servlet/JSP API |
| 生成代码 | 模块的 `target/generated-sources`（protobuf、注解处理器）和 Gradle 的 `build/generated` 也进索引，即使被 `.gitignore` 忽略 |
| 查找引用 | 只列出能跳回这个声明的出现，所以列表和在任一行上跳转的结果一致；`package`/`import` 不算引用 |
| 文档结构 | 类型、成员和嵌套类型的大纲（`textDocument/documentSymbol`） |
| 未保存的修改 | 打开的文件按编辑器里的内容索引，未保存的新方法也能从其他文件跳过去 |

## 怎么工作

- 索引只保留**声明**（类型、父类型、成员及其书写的类型、参数个数、Lombok 生成的成员），不保留语法树，也不做类型绑定。
- 第一次跳转时才建索引：在 Git 仓库里用 `git ls-files` 列出已跟踪和未跟踪的文件（跳过 `.gitignore` 忽略的），
  否则遍历目录并跳过隐藏目录与 `target`、`build`、`out`、`bin`、`node_modules`。超过 2 MiB 的文件跳过。
- 之后每次查询如果距上次扫描超过 2 秒，就按文件大小和修改时间增量重扫，其他工具改的文件也能反映出来。
- 依赖库：读工作区里的每个 `pom.xml` 和它的父 POM、导入的 BOM，再沿本地仓库（`~/.m2/settings.xml` 的
  `localRepository`，默认 `~/.m2/repository`）里的 POM 找传递依赖，规则和 Maven 一致：最近的声明优先、根模块的
  `dependencyManagement` 决定版本、`test`/`provided`/可选依赖不传递、`exclusions` 生效。不运行 Maven、不联网，
  本地仓库没有的 jar 跳过；版本是范围或引用了不认识的属性时取本地最高的版本。工作区自己的模块不当依赖。
  只预先列出每个 jar 的目录（Nacos 265 个 jar、4.4 万个类；ruoyi-vue-pro 824 个 jar、15 万个类，约 0.3 秒），
  某个类第一次被查到时才读它的源码或生成存根；跳进去时把那一个文件写成只读副本，放在 `${stateDir}/dependency-sources`，
  不写本地仓库。
- Gradle 项目从 `build.gradle`、`build.gradle.kts` 的 `dependencies` 块读取常用 Java 配置中的字面量坐标和 `libs.*` 引用。别名来自工作区根的 `gradle/libs.versions.toml`。
  在 `${GRADLE_USER_HOME:-~/.gradle}/caches/modules-2/files-2.1` 查找 JAR、源码包和传递依赖的 POM。按构建脚本分别解析，常规子目录项目会继承上层脚本的字面量 `subprojects`/`allprojects` 声明，测试编译配置在同一组内选版本。自定义项目目录映射和运行时计算的配置不解析。主编译配置优先进入工作区的共享索引，测试和运行时配置补充索引。相同类名优先使用先进入索引的版本，目前不会根据光标所在模块或源集切换类路径。普通版本请求冲突时取较高版本，再按该版本的 POM 选取传递依赖。支持版本目录中的 `strictly` 和 `require`，以及从缓存选择满足单个版本区间的最高版本。省略版本时取本地缓存的最高版本，选定版本未下载时跳过。仅有 Gradle Module Metadata、没有 POM 的依赖目前只能索引自身。
- 工作区里的 jar：先按每个 Eclipse `.classpath` 的 `lib` 条目和 `M2_REPO` 变量条目的顺序，再加上路径往上三层内
  有 `lib` 或 `libs` 目录的 jar（`WEB-INF/lib`、`lib/optional` 都算；测试资源里的 jar、`gradle-wrapper.jar`、
  `target`/`build` 里的不算）；工作区根目录和每个 `build.xml`、`.classpath`、`.project` 所在目录下的 `lib`、
  `WEB-INF/lib`、`WebContent/WEB-INF/lib`、`WebRoot/WEB-INF/lib` 等即使被 `.gitignore` 忽略也会读。源码取
  `.classpath` 的 `sourcepath`，或旁边的 `-sources.jar`、`-src.zip`；源码包不是按包名放的（比如整个源码树打的 zip）就不用，改用存根。
  这些 jar 只读，不会被修改。
- Ant 的 `<path>` 和 `<classpath>` 还可以通过 `<pathelement location="ext/x.jar"/>` 单独列出 jar，或通过
  `<fileset dir="${thirdparty.dir}" includes="**/*.jar"/>` 选择工作区内的 jar。支持 include/exclude 模式、
  项目顶层的 `<property name="…" value="…"/>` 和 `location`，以及显式加载的同目录 `build.properties` 中的简单键值对。
- Eclipse 容器（`kind="con"`）：服务器运行时容器按运行时名字判断包名（Tomcat 10+、Jetty 11+、WildFly 27+、
  GlassFish/Payara 6+、TomEE 9+ 用 `jakarta.servlet`，更早的用 `javax.servlet`），先找本机装的服务器
  （`CATALINA_HOME`/`CATALINA_BASE`、Homebrew、`/opt`、`/usr/share`、Windows 的 `Program Files`、`~/apache-tomcat-*`）
  的 `lib` 里包名对得上的 `servlet-api.jar`、`jsp-api.jar`、`el-api.jar`，没有就从本地 Maven 仓库取包名对得上的最新
  Servlet API 和 JSP API；`JUNIT_CONTAINER/3`、`/4`、`/5` 取本地仓库里对应大版本的最新 JUnit（4 加上 hamcrest-core）。
  项目自己已经带了 Servlet 或 JUnit 的 jar 时不再补。没有 `pom.xml`/Gradle 构建文件、但有 `WEB-INF/web.xml` 的
  项目按 Servlet 容器处理（web.xml 用 Jakarta EE 命名空间时取 `jakarta.servlet`）。不联网下载，本机都没有就跳过。
- 构建脚本、Gradle 版本目录、`pom.xml`、`.classpath` 或工作区内的 jar 变了、或距上次读取超过 5 分钟，下一次扫描重新读取依赖。
- JDK：启动时采用 Lithe 为当前工作区解析的 `java` 工具。Maven 根 POM 或其本地父 POM 若显式启用 fork 且指定了绝对路径的 `javac`，使用该编译器所在的 JDK。插件不运行编译器，也不从 `source`、`target`、`release` 推断安装目录。Maven profile、按模块或执行阶段切换的编译器、构建工具内部另行选择的 toolchain 不在此解析范围。
  选中的安装缺少可导航归档时，项目内导航仍然可用。宿主没有提供 Java 安装（例如没有启用定义 `java` 工具的插件），且 Maven 没有指定编译器时，按 `JAVA_HOME` → 系统默认 JDK（macOS 的 `/usr/libexec/java_home`，其他系统 `PATH` 上的 `java`）→ 常见安装目录
  （含 IntelliJ 的 `~/.jdks`、SDKMAN!）查找可用于导航的 JDK。每套 JDK 优先使用自己的 `src.zip`。
  JDK 8 缺少源码时，用同一套运行时的 `rt.jar` 按需生成类、字段和方法声明，方法体显示为 `/* compiled code */`。
  例如，`JAVA_HOME` 指向只有 `rt.jar` 的 JDK 8 时，即使 `PATH` 上还有 JDK 17，跳转也会显示 JDK 8 的声明。
  JDK 9 及以上仍需要 `src.zip`。只预先列出归档目录，某个类第一次被查到时才解析。
  跳转后的编辑器标签标明版本与来源，如 `String [JDK 1.8.0_512 - rt.jar].java`。源码或签名的只读副本放在 Lithe 为插件分配的状态目录（`${stateDir}`）里，卸载插件时一起删除；
  不写插件包或应用安装目录。

解析规则来自 [Viff](https://github.com/1lck/viff)（MIT），见 `internal/codenav/UPSTREAM.md` 和 `THIRD_PARTY_NOTICES.md`。

## 实测（Apple M4，macOS，JDK 17）

用 `cmd/nav-bench` 在 `src/main/java` 里随机取 1500 个标识符（不含关键字、字符串里的词、`package`/`import` 行），
逐个请求跳转到定义，再对其中 20 个方法调用请求查找引用。Nacos 取 3 个种子，ruoyi-vue-pro 取 2 个：

| 项目 | 能跳转的比例 | 单次 p50 / p99 | 第一次跳转（含建索引、读依赖） | 查找引用 p50 / 最慢 | 内存（物理占用 / RSS） |
| --- | --- | --- | --- | --- | --- |
| Nacos | 98.7% / 98.2% / 99.3% | 0.12–0.18 ms / 1.7–3.3 ms | 0.24–0.42 s | 61–81 ms / 0.18 s | 62–69 MiB / 91–101 MiB |
| ruoyi-vue-pro | 98.4% / 98.5% | 0.11 ms / 2.2–2.7 ms | 0.46–0.50 s | 92–94 ms / 0.22 s | 91 MiB / 106–108 MiB |

物理占用是活动监视器显示的“内存”；RSS 还包括进程已经还给系统、系统还没回收的页。只看项目本身
（`--no-dependencies`），Nacos 跑完同样的请求约 47 MiB。

### 和 JDT LS 对比

同样的 3 组 Nacos 位置，同时问 JDT LS 1.60（Homebrew，默认参数，Maven 导入完成后）和本插件，比较跳到的文件和行
（跳进 JDK 或依赖库的按类比较，因为两边的 JDK 版本和源码不一定相同）：

| | 本插件 | JDT LS |
| --- | --- | --- |
| 能跳转的比例 | 98.7% / 98.2% / 99.3% | 98.8% / 98.5% / 99.5% |
| 两边跳到同一处 | 1494 / 1494 / 1493（共 1500） | |
| 启动到可用 | 第一次跳转 0.24–0.42 s | 59–61 s（Maven 导入，本地仓库已有缓存，不含下载） |
| 跳转 p50 / p99 | 0.12–0.18 ms / 1.7–3.3 ms | 3.0–3.9 ms / 20–39 ms，最慢 1.4 s |
| 查找引用 p50 / 最慢 | 61–81 ms / 0.18 s | 128–211 ms / 4.7 s |
| 内存（物理占用 / RSS） | 62–69 MiB / 91–101 MiB | 2.96–3.0 GB / 3.1–3.3 GB |

剩下的差异：方法引用 `Timestamp::compareTo`、`Resolver::resolve` 本插件跳到方法本身，JDT LS 跳到函数式接口；
其余是 JDT LS 能跳、本插件跳不了的泛型和 lambda（`list.get(i).split(...)`、`map.get(a).get(b)`、比较器里的
`o1.getPriority()`），以及两处要按泛型实参挑选的重载（`JsonUtils.toObj(String, ...)` 和 `toObj(byte[], ...)`）。

### 小众框架和老项目

每个项目 1500 个随机位置（种子 2），源码目录按项目实际布局取。跳到的目标全部逐个核对过，都落在该名字的声明行上：

| 项目 | 类型 | 能跳转的比例 | 跳转 p50 / p99 | 第一次跳转 | 内存（物理占用） |
| --- | --- | --- | --- | --- | --- |
| [JFinal](https://github.com/jfinal/jfinal) | 国产小众 Web 框架，Maven | 96.8% | 0.13 ms / 1.5 ms | 57 ms | 21 MiB |
| [Nutz](https://github.com/nutzam/nutz) | 国产小众框架，源码直接放 `src/` | 97.8% | 0.15 ms / 1.3 ms | 55 ms | 27 MiB |
| [Solon](https://github.com/opensolon/solon) | 国产小众框架，150 个模块 | 96.5% | 0.12 ms / 2.1 ms | 0.19 s | 36 MiB |
| [Apache Ant](https://github.com/apache/ant) | 2000 年起的老项目，`src/main/org` | 99.1% | 0.19 ms / 1.3 ms | 56 ms | 29 MiB |
| [Struts 1](https://github.com/apache/struts1) | 已归档的老框架，JSF/JSP | 97.5% | 0.16 ms / 1.8 ms | 44 ms | 22 MiB |
| [JForum 2](https://github.com/rafaelsteil/jforum2) | 已归档的 Ant 项目，jar 提交在 `WEB-INF/lib`，没有 pom | 99.3%（读工作区 jar 之前 95.9%） | 0.15 ms / 1.4 ms | 37 ms | 20 MiB |
| [javaee-blog](https://github.com/Lemonreds/javaee-blog) | Eclipse 动态 Web 项目，Servlet + JSP，Tomcat 7 运行时容器，没有 pom | 100%（解析容器之前 91.7%） | 0.08 ms / 0.94 ms | 34 ms | 17 MiB |
| [OpenCms](https://github.com/alkacon/opencms-core) | 2000 年起的 JSP CMS，Gradle | 94.1% | 0.20 ms / 2.0 ms | 0.13 s | 54 MiB |

剩下没跳到的主要是：依赖没在项目里声明或本地仓库没有（JFinal 的 Servlet 依赖在 pom 里被注释掉了，Struts 的
JSF 依赖没下载过，这轮 OpenCms 基准早于 Gradle 缓存支持）、数组的 `.length`（JDT LS 也不跳）、`java.util.Date` 这种全限定名里的包名段，以及 lambda 参数。

### Spring Boot Gradle 项目（Linux x64）

取 Spring 官方 REST 示例的 `complete` 目录，仅保留 Gradle 构建与 Java 源码。Gradle 9.3.1 的 `testClasses` 已预热依赖缓存。使用 `cmd/nav-bench -seed 2` 对相同的 33 个位置交替测量三轮，每轮启动新语言服务器并使用独立状态目录。两组均未加载 JDK 源码。[示例工程固定版本](https://github.com/spring-guides/gs-rest-service/tree/e15fec6773dc1eb6028055630e3e68cbd8653240/complete)

| 依赖解析 | 命中 | 首次跳转 | 跳转 p50 | 查询结束 RSS |
| --- | --- | --- | --- | --- |
| 修复前（`4750015`） | 18/33（54.5%） | 4 ms | 0.14–0.15 ms | 8 MiB |
| 读取 Gradle 缓存 | 25/33（75.8%） | 53–56 ms | 0.18–0.21 ms | 12–13 MiB |

新增的 7 个命中全部指向依赖声明，包括 `SpringApplication.run`、`@RestController` 和 `@GetMapping`。索引载入了 65 个 JAR 的 9,458 个类，查询结束时 RSS 增加 4–5 MiB。

## 限制

- **依赖库使用静态声明和本地缓存**。Gradle 脚本计算出的坐标、自定义版本目录、bundle 和变体选择不参与解析；Ant 目标执行时
  才能得到的类路径也会跳过。只用本地仓库里已有的 jar，
  从没构建过、依赖还没下载的项目跳不进依赖库。没有 `-sources.jar` 时打开签名存根，没有方法体和注释；
  编译时没带调试信息的接口和抽象方法，参数名是 `arg0`、`arg1`。
- **没有泛型推断**：重载先按参数个数选，个数相同时按实参里写得出来的类型挑（字面量、强转、`new` 表达式、
  变量和字段声明的类型、能跟下去的调用链），都看不出时取第一个；lambda 参数的类型和泛型替换后的返回类型推不出来，
  例如 `list.get(0).getName()` 里的 `getName`、`users.stream().map(u -> u.getName())` 里的 `getName`；
  按泛型实参才能区分的重载也会取第一个。
- **`.jsp` 文件里不能跳转**：插件只处理 `.java` 文件，JSP 里的 `<% %>` 脚本、`<jsp:useBean>`、EL 表达式和标签库都不跳。
- **每个工作区使用一套 JDK**：宿主未提供 Java 安装时，插件无法区分“没有选择”和“宿主无法解析选择”，会按上面的规则查找。修改项目 JDK 或补装源码后，重新启动语言服务器以采用新配置。
- **引用不含重写和实现**：查找方法的引用不包括子类重写的方法和通过接口调用到的其他声明。
- **和 Java Support 二选一**：两个插件都为 Java 提供语言服务器，Lithe 同一时间只让一个已启用的插件服务一门语言。
  启用或安装其中一个，另一个会被自动停用，Lithe 会提示停用了哪个（需要包含
  [Lithe-core-rust#39](https://github.com/Lithe-IDEA/Lithe-core-rust/pull/39) 的桌面端；更早的预览版里两个都启用时，
  只有其中一个能用）。要补全、诊断、运行和调试，请改用 Java Support。

## 开发

需要 Go 1.27.3 和 Node.js 22（只用于打包）。

```sh
go test ./...                     # 单元测试和端到端协议测试
go test -race ./...
node scripts/package.mjs          # 一次交叉编译六个目标并打包到 dist/
go run ./cmd/nav-bench -h         # 在真实项目上测命中率、延迟和内存（见文件开头的说明）
```

`internal/deps/testdata/fixture` 里的 jar 由同目录的 `build.sh` 用 javac 编出（需要 JDK 17+），测试只读提交的 jar；
改了 `internal/deps/stub.go` 的输出时，运行 `go test ./internal/deps -run Golden -update` 更新
`testdata/stubs`，并把 `StubFormat` 加一，让旧版本解压的副本不再被复用。

`dist/` 里每个平台一个 zip（`darwin-arm64`、`darwin-x64`、`windows-x64`、`windows-arm64`、`linux-x64`、`linux-arm64`），包内只有
`plugin.json`、`bin/java-navigation`（Windows 是 `bin/java-navigation.exe`，对应平台包的 `plugin.json` 为语言服务器与 `--backend` 后端均写这个路径）、
`LICENSE`、`THIRD_PARTY_NOTICES.md` 和 `licenses/` 下的第三方许可证。

语言服务器和后端都可以单独运行调试：

```sh
go run ./cmd/java-navigation --state-dir /tmp/jn-state   # 通过 stdin/stdout 说 LSP，日志写 stderr
go run ./cmd/java-navigation --backend                   # 以 Lithe 插件后端运行（经 litheLogging 上报日志，不写 stderr）
go run ./cmd/java-navigation --version
```

双向导航后端复用随仓固定的 Go SDK（见 `sdk.lock.json`），将高频收集 `javaNavigation.collect` 设为静默成功、用户点击 `javaNavigation.invoke` 作为关键操作由 SDK 自动记 `INFO`，注册或上下文读取失败通过 `degraded` 上报受控类别（`nav.actions_registration_failed`、`nav.contexts_unavailable`），不写本地文件也不输出路径或源码。

## 发布

推送与 `plugin.json` 版本一致的 tag `v<version>`，`release.yml` 会打包并创建 GitHub Release。
`PRERELEASE_TAGS` 里列出的 tag 发布为预发布，Lithe Store 的自动追踪会跳过，需要手工提交收录。

## 许可

Apache License 2.0，见 `LICENSE`。`internal/codenav` 等来自 Viff 的代码按 MIT 许可，见 `THIRD_PARTY_NOTICES.md`。

## Linux ARM64 / x64

Linux 构建、资源归属与原生验证入口见 [Linux 构建与验证](docs/linux-packaging.md)。

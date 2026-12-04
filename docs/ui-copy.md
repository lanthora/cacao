# 前端文案规范与本次修复记录

文案集中维护在 `frontend/src/i18n/zh-CN.js` 与 `en-US.js`（263 个 key，两侧完全对齐）。
本文件记录现行约定、术语表和本次修复内容，新增页面请照此执行。

## 一、结构约定

| 位置 | 职责 |
| --- | --- |
| `i18n/zh-CN.js` / `en-US.js` | 全部界面文案，按页面/组件分组 |
| `i18n/errors.*` | 后端状态码的统一用户文案（唯一来源） |
| `i18n/status.js` | `status → errors.*` 映射；页面通过 `describeStatus(t, status)` 取文案 |
| `App.vue` 拦截器 | 只做会话级跳转（`2` → `/login`，`11` → `/`），**不弹通用 toast** |
| `utils/format.js` | `formatBytes`，统一流量单位 |

规则：**页面负责展示自己的错误**，不读取后端 `msg` 文本，避免中文界面出现英文原文和重复提示。

## 二、术语表

| 概念 | 中文 | English |
| --- | --- | --- |
| 私有网络 | 网络 | Network |
| 网段 / 地址池 | 地址范围（CIDR） | Address range (CIDR) |
| 设备的 IPv4 地址 | IP 地址 | IP address |
| 离线设备保留天数 | 保留天数 | Retention (days) |
| 网内广播转发 | 广播 | Broadcast |
| 跨网段转发 | 路由 | Route |
| 路由下一跳 | 下一跳 | Next hop |
| 路由下发顺序 | 优先级（数值越小越靠前） | Priority (lower first) |
| 地理位置数据 | 地理数据库 | Location database |
| 账号角色 | 管理员 / 普通用户 | Administrator / Standard user |

## 三、写作规则

1. **表单三件套**：`label`（必填）+ 示例 `placeholder` + 必要时 `extra` 说明。不允许只有 placeholder。
2. **按钮用动词**：新建网络、修改 IP、保存新密码、清理；危险操作按钮直接写「删除」，不用「是/否/确定」。
3. **错误三段式**：发生了什么 + 原因 + 怎么办，例如「该 IP 已被占用，请换一个地址」。
4. **删除确认四要素**：动词 + 对象名 + 后果 + 是否可恢复，例如「删除设备“host-01”？该设备将失去分配到的 IP，需要重新加入网络，且无法恢复。」
5. **标点**：完整句子以句号结尾；标签、按钮、占位符不加标点。
6. **反馈**：每个写操作都要有成功或失败提示；禁止静默回滚（设置页保存失败会恢复原值并提示）。
7. **口径**：数字带单位，时间与流量说明统计范围/时区。流量统一走 `formatBytes`。
8. **英文**：句首大写；计数列用复数（Networks / Devices）；占位符用 `e.g.`；不使用 `Are you sure delete …`。

## 四、状态码对照

| status | 常量 | i18n key | 中文 |
| --- | --- | --- | --- |
| 1 | Unexpected | errors.unexpected | 操作失败，请稍后重试。 |
| 2 | NotLoggedIn | errors.notLoggedIn | 登录状态已失效，请重新登录。 |
| 3 | InvalidRequest | errors.invalidRequest | 请求参数有误，请检查后重试。 |
| 4 | InvalidUsername | errors.invalidUsername | 用户名需为 3–32 位字母或数字。 |
| 5 | InvalidPassword | errors.invalidPassword | 密码不能为空。 |
| 6 | RegisterTooOften | errors.registerTooOften | 该 IP 注册过于频繁，请稍后再试。 |
| 7 | UsernameAlreadyTaken | errors.usernameTaken | 该用户名已被占用，请换一个。 |
| 8 | IncorrectUsernameOrPassword | errors.incorrectCredentials | 用户名或密码错误，请重新输入。 |
| 9 | NetworkAlreadyExists | errors.networkExists | 同名网络已存在，请换一个名称。 |
| 10 | NetworkNotExists | errors.networkNotExists | 网络不存在或无权访问，请刷新后重试。 |
| 11 | PermissionDenied | errors.permissionDenied | 没有权限执行该操作。 |
| 12 | RegistrationDisabled | errors.registrationDisabled | 当前未开放注册，请联系管理员。 |
| 13 | InvalidNetworkName | errors.invalidNetworkName | 网络名称需为 3–32 位字母或数字。 |
| 14 | InvalidDhcp | errors.invalidDhcp | 地址范围格式有误，请填写 IPv4 CIDR，如 192.168.202.0/24。 |
| 15 | UserNotExists | errors.userNotExists | 用户不存在，请刷新后重试。 |
| 16 | CannotDeleteAdmin | errors.cannotDeleteAdmin | 管理员账号不可删除。 |
| 17 | InvalidIPAddress | errors.invalidIp | IP 地址格式有误，请检查后重试。 |
| 18 | RouteExcludeOutOfRange | errors.routeExcludeOutOfRange | 排除的 CIDR 必须位于某个设备地址段内。 |
| 19 | RouteNotExists | errors.routeNotExists | 路由不存在，请刷新后重试。 |
| 20 | DeviceNotExists | errors.deviceNotExists | 设备不存在或无权修改，请刷新设备列表。 |
| 21 | CannotDeleteOnlineDevice | errors.cannotDeleteOnlineDevice | 设备在线，请断开连接后再删除。 |
| 22 | InvalidInactiveUserThreshold | errors.invalidThreshold | 不活跃天数阈值必须大于 0。 |
| 23 | GeoDBUpdateBusy | errors.geoDBBusy | 数据库正在更新，请稍后再试。 |
| 24 | GeoDBUpdateFailed | errors.geoDBFailed | 数据库操作失败，请稍后重试。 |
| 25 | DeviceIPConflict | errors.deviceIpConflict | 该 IP 已被同一网络中的其他设备占用（包括离线设备）。 |
| — | 未知 | errors.unknown | 操作失败，请稍后重试（错误码 {code}）。 |

例外：修改密码时后端用 `8` 表示「当前密码错误」，页面单独映射为 `user.oldPasswordWrong`；地理数据库保存参数错误时用 `geoDB.invalidConfig`。

## 五、本次修复记录

**语言层**

- `App.vue` 接入 ant-design-vue locale，跟随 vue-i18n 切换：弹窗按钮、空表格、分页、下拉空态不再出现 OK / Cancel / No data / Total N items。
- 移除拦截器里对后端英文 `msg` 的通用 toast；新增 `i18n/status.js` 统一映射，页面自行提示，登录失败不再出现「toast + 红条」重复英文。
- 登录/注册/侧边栏/修改密码等所有成功提示改为前端文案，不再显示 `success`。

**信息层**

- 网络、路由、创建用户表单补齐 label；placeholder 只放示例。
- 术语纠正：`DHCP` → 地址范围（CIDR）；`租期` → 保留天数（离线设备回收，不是 DHCP 租约）；`编辑` → 修改 IP；`接收/发送` → 累计接收/累计发送；`Net Name` → Network name。
- 补齐说明文案：网络名称/密码/地址范围/广播/保留天数、路由 5 个字段、注册间隔（按 IP、0 不限制）、允许注册影响、用户清理范围与不可恢复、数据库 256 MiB 上限与更新周期语义、统计口径、设备时间与流量口径。
- 路由「排除地址」按后端实际行为说明：它是设备地址段内**不接收该路由**的 IP 段（按设备自身虚拟 IP 匹配，见 `candy/websocket.go` 的 `routeCoversDevice`），不是目标子网过滤。
- 设置页「每小时检查」与更新周期的关系写清；数据库区域注明需保存后生效。

**行为层**

- 网络、路由删除新增确认；设备/用户删除确认带对象名与后果；确认按钮改为「删除/取消」。
- 所有增删改变更补成功/失败提示；设置页保存失败会恢复原值并提示；基础配置加载失败显示重试。
- 各列表页新增空状态与加载失败重试；设备表空值显示 `—`；LoadingView 不再无限转圈。
- 管理员账号的删除按钮禁用并说明原因，不再等后端返回英文错误。

**英文与清理**

- 修复 `device.status.online/offline` 显示 `true/false`、`Are you sure delete …` 语法、副标题小写、计数列单数、`Registration Allowed` 重复、`success` 全小写等问题。
- 删除未使用/重复的 key（`login.or`、`geoDB.help`、`geoDB.actions`、`geoDB.priority`、`device.yes/no` 等）；定位优先级不再硬编码重复一份。

## 六、验证方式

```bash
cd frontend
npm run build
npx eslint src --ext .vue,.js
npx prettier --check "src/**/*.{vue,js}"
```

浏览器冒烟测试（构建产物 + 拦截 `/api`）：登录、注册、网络、设备、路由、统计、用户管理、设置 8 个页面均正常渲染，控制台无错误；网络/路由弹窗显示「保存/取消」及全部 label 与说明。

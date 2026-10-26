# UploadAppIcon

修改自定义应用图标。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/app-groups/{{app_group_id}}/apps/{{app_id}}/icon`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_group_id
    required    string    path    应用组ID。
  --app_id
    required    string    path    应用ID。
  --data
    optional    file    formData    应用图标，png格式，限制大小8KB。
  --icon_url
    optional    string    formData    base64编码后的png格式图标。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp UploadAppIcon --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp UploadAppIcon --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "data": "path/to/file",
    "icon_url": "value"
  },
  "path": {
    "app_group_id": "value",
    "app_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp UploadAppIcon --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用ID。
  name
    string    应用名称。
  version
    string    应用版本号。
  command_param
    string    启动命令行参数。
  execute_path
    string    执行路径。
  work_path
    string    应用工作目录。
  icon_path
    string    应用图标的路径。
  icon_index
    integer    应用图标的索引。
  description
    string    应用描述。
  app_group_id
    string    应用组标识Id。
  state
    string    应用状态：
    * `NORMAL` - 正常状态。
    * `FORBIDDEN` - 禁用状态。
  tenant_id
    string    所在的租户ID。
  publish_at
    string    发布时间。
  source_type
    integer    应用类型：
    - '1':系统内置应用
    - '2':镜像应用
    - '3':自定义应用
  publisher
    string    应用发布者。
  icon_url
    string    图标url。
  publishable
    boolean    是否可发布应用：
    - true: 可发布。
    - false: 不可发布。
  sandbox_enable
    boolean    是否使用沙箱模式运行，取值为：
    - false: 表示不以沙箱模式运行。
    - true: 表示以沙箱模式运行。
  is_pre_boot
    boolean    是否开启应用预开，取值为：
    - false: 表示关闭应用预开。
    - true: 表示开启应用预开。
  pre_launch_policy
    integer    预开状态：0：非预开，1：会话预开，3：应用预开。
  app_extended_info.extended_info.{*}
    string    扩展信息的键值对映射
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_group_id": "1",
  "command_param": "",
  "description": "Google浏览器",
  "execute_path": "C:\\Program Files (x86)\\Google\\Chrome\\Application\\chrome.exe",
  "icon_index": 1,
  "icon_path": "C:\\Users\\zhangSan\\AppData\\Local\\Google\\Chrome.png",
  "icon_url": "https://workspace*****.obs.cn-north-**.myhuaweicloud.com/1.png",
  "id": "1",
  "name": "Chrome",
  "publish_at": "2022-03-07T10:40:43.858Z",
  "publishable": false,
  "publisher": "Google Chrome",
  "sandbox_enable": false,
  "source_type": 2,
  "state": "NORMAL",
  "tenant_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
  "version": "99.0.4844.51",
  "work_path": "C:\\Users\\zhangSan\\AppData\\Local\\Google\\Chrome"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

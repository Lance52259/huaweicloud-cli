# CreateAppGroup

该API用于创建应用组。
> - 应用服务器中安装了不同的应用，这些应用可以组成不同的应用组，进行集中的管理和维护，向用户(组)发布。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/app-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    应用组名称,名称需满足如下规则:
    1. 由中文，英文大小写，数字，_-组成。
    2. 长度范围1~64个字符。
  --app_server_group_id
    optional    string    body    应用服务器组ID。
  --app_type
    optional    string    body    服务器组应用类型：
    * `SESSION_DESKTOP_APP` - 会话桌面app
    * `COMMON_APP` - 普通app
  --authorization_type
    optional    string    body    授权类型，基于应用(组)授权，默认为APP_GROUP授权。
    * `APP` - 按照应用授权（***尚未支持***）。
    * `APP_GROUP` - 按照应用组授权。
  --description
    optional    string    body    应用组描述。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp CreateAppGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp CreateAppGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_server_group_id": "value",
    "app_type": "value",
    "authorization_type": "value",
    "description": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp CreateAppGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用组ID。
  name
    string    应用组名称。
  app_server_group_id
    string    应用服务器组ID。
  app_server_group_name
    string    应用服务器组名称。
  description
    string    应用组描述。
  authorization_type
    string    授权类型，基于应用(组)授权，默认为APP_GROUP授权。
    * `APP` - 按照应用授权（***尚未支持***）。
    * `APP_GROUP` - 按照应用组授权。
  tenant_id
    string    租户ID。
  app_type
    string    服务器组应用类型：
    * `SESSION_DESKTOP_APP` - 会话桌面app
    * `COMMON_APP` - 普通app
  create_at
    string    发布时间。
  app_count
    integer    应用数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_server_group_id": "",
  "authorization_type": "APP_GROUP",
  "create_at": "2023-06-06T14:13:58.671Z",
  "description": "开放性API测试。",
  "id": "575772274859184144",
  "name": "开放性API创建应用组测试",
  "tenant_id": "a4da8115c9d8464ead3a38309130523f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

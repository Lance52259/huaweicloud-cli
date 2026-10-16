# ShowMcpServer

该接口用于查询MCP服务端对接配置详情。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/wise-brain-manager/mcp-server/{{mcp_server_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --mcp_server_id
    required    string    path    MCP服务端对接配置ID。
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowMcpServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowMcpServer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "mcp_server_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio ShowMcpServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  mcp_server_id
    string    MCP服务端对接配置ID。
  name
    string    MCP服务端对接配置名称。
  mcp_server_url
    string    MCP服务端地址。
  auth_header_name
    string    鉴权头域名称。
  create_time
    string    创建时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  update_time
    string    更新时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth_header_name": "x-auth-token",
  "create_time": "2023-09-01T06:34:21Z",
  "mcp_server_id": "fd7271fe984a464eab5f3e74b8fda324",
  "mcp_server_url": "https://x.x.x.x",
  "name": "MCP服务端对接配置",
  "update_time": "2023-09-01T06:34:21Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

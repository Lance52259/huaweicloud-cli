# QueryEndpointDetail

该接口用于查询终端节点详情。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3/endpoints/{{endpoint_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --endpoint_id
    required    string    path    指定的终端节点ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS QueryEndpointDetail --cli-profile=profileName --endpoint_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoint": {
    "enabled": true,
    "id": "62ea3602f8ee42b1825956473f5295a8",
    "interface": "public",
    "links": {
      "self": "{ip}/v3/endpoints/62ea3602f8ee42b1825956473f5295a8"
    },
    "region": "region_name",
    "region_id": "region_id",
    "service_id": "5a4ed456d228428c800ed2b67b4363a7",
    "url": "https://{ip}:7443/v2/"
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": {
    "code": 401,
    "message": "token is not found or expired.",
    "title": "Unauthorized"
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_msg": "404 Route Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": {
    "code": 500,
    "message": "Internal Exception",
    "title": "Internal Server Error"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。

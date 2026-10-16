# ListApplicationEndpointAttributes

获取endpoint的属性。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/endpoints/{{endpoint_urn}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --endpoint_urn
    required    string    path    Endpoint的唯一资源标识，可通过[查询Application的Endpoint列表](smn_api_58004.xml)获取该标识。
```

## 请求示例

```bash
hcloud SMN ListApplicationEndpointAttributes --cli-profile=profileName --project_id=value --endpoint_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  attributes.enabled
    string    设备是否可用。
  attributes.token
    string    设备token。
  attributes.user_data
    string    用户数据。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attributes": {
    "enabled": "true",
    "token": "3708232124742383445",
    "user_data": "abc"
  },
  "request_id": "c90d871f77f7425cae0a8b772a563d17"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

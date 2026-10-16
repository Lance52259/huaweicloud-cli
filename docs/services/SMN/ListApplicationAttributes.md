# ListApplicationAttributes

获取应用平台属性。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/applications/{{application_urn}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_urn
    required    string    path    Application的唯一资源标识，可通过[查询Application](smn_api_57004.xml)获取该标识。
```

## 请求示例

```bash
hcloud SMN ListApplicationAttributes --cli-profile=profileName --project_id=value --application_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  application_id
    string    Application的唯一标识ID。
  attributes.enabled
    string    应用平台是否启用。
  attributes.apple_certificate_expiration_date
    string    苹果证书过期时间，APNS、APNS_SANDBOX平台特有属性 时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_id": "b1b8643dc12b4g77ad6e35a16003119b",
  "attributes": {
    "apple_certificate_expiration_date": "2018-03-09T12:21:40Z",
    "enabled": "true"
  },
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

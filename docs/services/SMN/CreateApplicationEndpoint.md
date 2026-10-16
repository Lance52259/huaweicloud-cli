# CreateApplicationEndpoint

创建应用平台的endpoint终端。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/applications/{{application_urn}}/endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_urn
    required    string    path    Application的唯一资源标识，可通过[查询Application](smn_api_57004.xml)获取该标识。
  --token
    required    string    body    移动应用设备token，最大长度512个字节。
  --user_data
    required    string    body    用户自定义数据，最大长度支持UTF-8编码后2048字节。
```

## 请求示例

```bash
hcloud SMN CreateApplicationEndpoint --cli-profile=profileName --project_id=value --application_urn=value --token=value --user_data=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求的唯一标识ID。
  endpoint_urn
    string    Endpoint的唯一资源标识。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "endpoint_urn": "urn:smn:regionId:f96188c7ccaf4ffba0c9aa149ab2bd57:endpoint-APNS-example_application_name-37a2cb947fa43a20bc66e91281194e7a",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

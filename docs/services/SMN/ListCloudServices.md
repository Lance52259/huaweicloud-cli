# ListCloudServices

查询授权服务列表

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/notifications/cloud-services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud SMN ListCloudServices --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  cloud_services.[N].name
    string    云服务名称。
  cloud_services.[N].show_name
    string    云服务显示名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_services": [
    {
      "name": "obs",
      "show_name": "OBS"
    },
    {
      "name": "vod",
      "show_name": "VOD"
    },
    {
      "name": "mts",
      "show_name": "MPC"
    },
    {
      "name": "live",
      "show_name": "LIVE"
    },
    {
      "name": "CTS",
      "show_name": "CTS"
    }
  ],
  "request_id": "c9ebc04c4a6045469515c329f4737832"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

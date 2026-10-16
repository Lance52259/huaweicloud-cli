# ShowConfig

源端Agent启动后，访问此接口获取配置信息。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/config`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud SMS ShowConfig --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  config.{*}
    string    mainRegion,obs_domain,disktype,process_and_it及以后增加的信息
  regions.[N].{*}
    string    Agent配置信息，单个region信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config": {
    "disktype": "SATA",
    "mainRegion": "region_name"
  },
  "regions": [
    {
      "project_name": "project_name",
      "region_name": "region_name"
    },
    {
      "project_name": "project_name",
      "region_name": "region_name"
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

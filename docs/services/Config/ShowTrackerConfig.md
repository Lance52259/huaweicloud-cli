# ShowTrackerConfig

查询资源记录器的详细信息

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/tracker-config`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
```

## 请求示例

```bash
hcloud Config ShowTrackerConfig --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  channel.smn.region_id
    string    SMN主题的区域id
  channel.smn.project_id
    string    创建或更新资源记录器用户的项目id
  channel.smn.topic_urn
    string    SMN主题urn
  channel.obs.bucket_name
    string    OBS桶名称
  channel.obs.bucket_prefix
    string    OBS桶前缀
  channel.obs.region_id
    string    区域id
  selector.all_supported
    boolean    是否选择所有支持的资源
  selector.resource_types.[N]
    array<string>    资源类型
  retention_period_in_days
    integer    存储历史信息的天数
  agency_name
    string    IAM委托名称
  domain_id
    string    账号ID
  frozen_status.is_frozen
    boolean    是否冻结
  frozen_status.frozen_scene.[N]
    array<string>    冻结场景
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_name": "rms_tracker_agency",
  "channel": {
    "obs": {
      "bucket_name": "rmtest",
      "region_id": "cn-north-7"
    },
    "smn": {
      "project_id": "059b5e0a2500d5552fa1c00adada8c06",
      "region_id": "cn-north-7",
      "topic_urn": "urn:smn:cn-north-7:059b5e0a2500d5552fa1c00adada8c06:agencytest"
    }
  },
  "domain_id": "string",
  "frozen_status": null,
  "selector": {
    "all_supported": true,
    "resource_types": []
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

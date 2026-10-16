# ShowTrackerConfig

查询资源记录器的详细信息

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/tracker-config`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
```

## 请求示例

```bash
hcloud Config ShowTrackerConfig --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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

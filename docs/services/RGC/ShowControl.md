# ShowControl

查询单个预置的控制策略详细信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/governance/controls/{{control_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --control_id
    required    string    path    控制策略ID。
```

## 请求示例

```bash
hcloud RGC ShowControl --cli-profile=profileName --control_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  identifier
    string    控制策略ID。
  implementation
    string    策略类别。
  guidance
    string    实施建议。
  resource.[N]
    array<string>    治理资源。
  service
    string    控制策略所属服务。
  behavior
    string    控制策略类型。包括主动性控制策略Proactive、检测性控制策略Detective、预防性控制策略Preventive。
  control_objective
    string    控制策略目标。
  framework.[N]
    array<string>    治理策略来自的框架。
  artifacts.[N].content.en
    string    英文策略内容。
  artifacts.[N].content.ch
    string    中文策略内容。
  artifacts.[N].type
    string    策略类型。
  aliases.[N]
    array<string>    控制策略别名。
  owner
    string    控制策略来源。
  severity
    string    控制策略严重性。
  version
    string    控制策略版本。
  release_date
    string    控制策略发布时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aliases": [
    "string"
  ],
  "artifacts": [
    {
      "content": {
        "ch": "string",
        "en": "string"
      },
      "type": "string"
    }
  ],
  "behavior": "string",
  "control_objective": "string",
  "framework": [
    "string"
  ],
  "guidance": "string",
  "identifier": "string",
  "implementation": "string",
  "owner": "string",
  "release_date": "2023-11-21T06:55:57.419Z",
  "resource": [
    "string"
  ],
  "service": "string",
  "severity": "string",
  "version": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

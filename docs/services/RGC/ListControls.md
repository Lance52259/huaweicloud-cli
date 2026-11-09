# ListControls

列出RGC服务里所有的预置控制策略。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/governance/controls`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    分页页面的最大值。
  --marker
    optional    string    query    页面标记。
```

## 请求示例

```bash
hcloud RGC ListControls --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  controls.[N].identifier
    string    控制策略ID。
  controls.[N].name
    string    控制策略名称。
  controls.[N].description
    string    控制策略描述。
  controls.[N].guidance
    string    控制策略必须性。
  controls.[N].resource.[N]
    array<string>    治理资源。
  controls.[N].framework.[N]
    array<string>    治理策略来自的框架。
  controls.[N].service
    string    控制策略所属服务。
  controls.[N].implementation
    string    策略类别。
  controls.[N].behavior
    string    控制策略类型。包括主动性控制策略Proactive、检测性控制策略Detective、预防性控制策略Preventive。
  controls.[N].owner
    string    控制策略来源。
  controls.[N].severity
    string    控制策略严重性。
  controls.[N].control_objective
    string    控制策略目标。
  controls.[N].version
    string    控制策略版本。
  controls.[N].release_date
    string    控制策略发布时间。
  page_info
    string    本页返回条目数量。
  page_info.next_marker
    string    在标签请求参数中使用以获取输出的下一部分。重复此操作，直到响应元素返回null。如果存在，则表示可用的输出比当前响应中包含的输出多。
  page_info.current_count
    integer    本页返回条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "controls": [
    {
      "behavior": "string",
      "control_objective": "string",
      "description": "控制策略ID。",
      "framework": [
        "string"
      ],
      "guidance": "string",
      "identifier": "string",
      "implementation": "string",
      "name": "string",
      "owner": "string",
      "release_date": "2023-11-21T06:54:43.941Z",
      "resource": [
        "string"
      ],
      "service": "string",
      "severity": "string",
      "version": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  }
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

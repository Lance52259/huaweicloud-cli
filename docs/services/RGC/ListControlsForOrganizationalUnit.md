# ListControlsForOrganizationalUnit

列出组织里某个注册OU开启的所有控制策略信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/governance/managed-organizational-units/{{managed_organizational_unit_id}}/controls`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --managed_organizational_unit_id
    required    string    path    注册OU ID。
  --limit
    optional    integer    query    分页页面的最大值。
  --marker
    optional    string    query    页面标记。
```

## 请求示例

```bash
hcloud RGC ListControlsForOrganizationalUnit --cli-profile=profileName --managed_organizational_unit_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  control_summaries.[N].manage_account_id
    string    管理员账号ID。
  control_summaries.[N].control_identifier
    string    控制策略标识。
  control_summaries.[N].state
    string    控制策略启用状态。
  control_summaries.[N].version
    string    控制策略当前版本号。
  control_summaries.[N].name
    string    控制策略名称。
  control_summaries.[N].description
    string    控制策略描述信息。
  control_summaries.[N].control_objective
    string    控制策略目标。
  control_summaries.[N].behavior
    string    控制策略类型。包括主动性控制策略Proactive、检测性控制策略Detective、预防性控制策略Preventive。
  control_summaries.[N].owner
    string    控制策略来源。
  control_summaries.[N].regional_preference
    string    区域选项，取值有两种分别是：区域的regional和全局的global。
  control_summaries.[N].guidance
    string    控制策略必须性。
  control_summaries.[N].service
    string    控制策略所属服务。
  control_summaries.[N].implementation
    string    策略类别。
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
  "control_summaries": [
    {
      "behavior": "string",
      "control_identifier": "string",
      "control_objective": "string",
      "description": "string",
      "guidance": "string",
      "implementation": "string",
      "manage_account_id": "string",
      "name": "string",
      "owner": "string",
      "regional_preference": "string",
      "service": "string",
      "state": "string",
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

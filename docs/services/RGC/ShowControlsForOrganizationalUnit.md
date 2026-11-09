# ShowControlsForOrganizationalUnit

查询组织里某个注册OU下开启的某个控制策略的详细信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/governance/managed-organizational-units/{{managed_organizational_unit_id}}/controls/{{control_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --control_id
    required    string    path    控制策略ID。
  --managed_organizational_unit_id
    required    string    path    注册OU ID。
```

## 请求示例

```bash
hcloud RGC ShowControlsForOrganizationalUnit --cli-profile=profileName --control_id=value --managed_organizational_unit_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  control.manage_account_id
    string    管理员账号ID。
  control.control_identifier
    string    控制策略标识。
  control.name
    string    控制策略名称。
  control.description
    string    控制策略描述。
  control.control_objective
    string    控制策略目标。
  control.behavior
    string    控制策略类型。包括主动性控制策略Proactive、检测性控制策略Detective、预防性控制策略Preventive。
  control.owner
    string    控制策略来源。
  control.regional_preference
    string    区域选项，取值有两种分别是：区域的regional和全局的global。
  regions.[N].region
    string    区域名字。
  regions.[N].region_configuration_status
    string    区域状态。
  state
    string    状态。
  message
    string    状态说明。
  version
    string    控制策略当前版本。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "control": {
    "behavior": "string",
    "control_identifier": "string",
    "control_objective": "string",
    "description": "string",
    "manage_account_id": "string",
    "name": "string",
    "owner": "string",
    "regional_preference": "string"
  },
  "message": "string",
  "regions": [
    {
      "region": "string",
      "region_configuration_status": "string"
    }
  ],
  "state": "string",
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

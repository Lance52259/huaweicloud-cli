# ShowComplianceStatusForOrganizationalUnit

查询组织里某个注册OU下所有纳管账号的资源合规状态。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/governance/managed-organizational-units/{{managed_organizational_unit_id}}/compliance-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --managed_organizational_unit_id
    required    string    path    注册OU ID。
  --control_id
    optional    string    query    控制策略ID。
```

## 请求示例

```bash
hcloud RGC ShowComplianceStatusForOrganizationalUnit --cli-profile=profileName --managed_organizational_unit_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compliance_status": "string"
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

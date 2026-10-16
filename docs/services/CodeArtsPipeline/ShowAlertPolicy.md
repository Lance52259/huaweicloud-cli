# ShowAlertPolicy

查询流水线告警策略详情

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v5/{{tenant_id}}/api/alert/policies/{{policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    告警策略ID
  --tenant_id
    required    string    path    租户ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowAlertPolicy --cli-profile=profileName --policy_id=value --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "createTime": 1698067319814,
  "domainId": "ce8df55870164338a72d7e828a966a2a",
  "isDefault": false,
  "name": "告警策略测试",
  "policyId": "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6",
  "rules": [
    {
      "isEnabled": true,
      "ruleType": "CONCURRENCY",
      "severity": "WARNING",
      "thresholdValue": 10
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

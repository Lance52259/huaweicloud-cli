# CreateAlertPolicy

创建流水线告警策略

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v5/{{tenant_id}}/api/alert/policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenant_id
    required    string    path    租户ID
  --createTime
    optional    integer    body    **参数解释**：
    创建时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --domainId
    optional    string    body    **参数解释**：
    租户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --isDefault
    optional    boolean    body    **参数解释**：
    是否为默认策略。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是默认策略。
    - false：不是默认策略。
    **默认取值**：
    不涉及。
  --name
    optional    string    body    **参数解释**：
    策略名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --policyId
    optional    string    body    **参数解释**：
    策略ID。
    **约束限制**：
    更新时传，新增时不传。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --projectId
    optional    string    body    **参数解释**：
    项目ID。
    **约束限制**：
    暂时不用。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --rules.[N].isEnabled
    optional    boolean    body    **参数解释**：
    是否启用。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：启用。
    - false：禁用。
    **默认取值**：
    不涉及。
  --rules.[N].ruleType
    optional    string    body    **参数解释**：
    规则类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - CONCURRENCY：并发数。
    - FAIL_COUNT：失败次数。
    - QUEUE_BACKLOG：队列积压。
    **默认取值**：
    不涉及。
  --rules.[N].severity
    optional    string    body    **参数解释**：
    严重级别。
    **约束限制**：
    不涉及。
    **取值范围**：
    - GENERAL：一般。
    - WARNING：警告。
    - MAJOR：严重。
    **默认取值**：
    不涉及。
  --rules.[N].thresholdValue
    optional    integer    body    **参数解释**：
    阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline CreateAlertPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline CreateAlertPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "createTime": 1,
    "domainId": "value",
    "isDefault": true,
    "name": "value",
    "policyId": "value",
    "projectId": "value",
    "rules": [
      {
        "isEnabled": true,
        "ruleType": "value",
        "severity": "value",
        "thresholdValue": 1
      }
    ]
  },
  "path": {
    "tenant_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline CreateAlertPolicy --cli-profile=profileName --cli-jsonInput=request.json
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

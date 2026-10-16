# ListCustomRuleConfigDetail

查询自定义规则详情

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/custom/rule/config/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --rule_id
    required    string    query    **参数解释**：
    规则ID
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-36位
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud HSS ListCustomRuleConfigDetail --cli-profile=profileName --project_id=value --rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule_id
    string    **参数解释**：
    规则ID
    **取值范围**：
    字符长度1-36位
  hash_type
    string    **参数解释**：
    hash类型
    **取值范围**：
    - SHA-256：sha256sum
    - MD5：md5sum
    - SHA-1：sha1sum
  auto_block
    integer    **参数解释**：
    是否自动阻断告警
    **取值范围**：
    - 0：不自动阻断告警
    - 1：自动阻断告警
  is_all_host
    boolean    **参数解释**:
    是否选择所有主机
    **取值范围**:
    - true：是
    - false：否
  rule_type
    string    **参数解释**：
    规则类型
    **取值范围**：
    - black_hash：黑hash
  rule_values.[N]
    array<string>    **参数解释**：
    规则集列表
    **取值范围**:
    1-1000个规则值
  agent_ids.[N]
    array<string>    agentId
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_ids": [
    "xxx"
  ],
  "auto_block": 1,
  "hash_type": "sha256sum",
  "is_all_host": true,
  "rule_id": "1f5357ae-bbc1-453f-8397-71a860f38933",
  "rule_type": "black_hash",
  "rule_values": [
    "08a7baa28dd268f8a12bc1f6fd95869321fe51144c5bf3321a6f6305edcd5245"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

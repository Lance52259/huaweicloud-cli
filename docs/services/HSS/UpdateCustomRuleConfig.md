# UpdateCustomRuleConfig

修改自定义规则

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/custom/rule/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --custom_rule_value_info.auto_block
    required    integer    body    **参数解释**：
    是否自动阻断告警
    **约束限制**：
    必填
    **取值范围**：
    - 0：不自动阻断告警
    - 1：自动阻断告警
    
    **默认取值**：
    不涉及
  --custom_rule_value_info.hash_type
    required    string    body    **参数解释**：
    hash类型
    **约束限制**：
    必填
    **取值范围**：
    - SHA-256：sha256sum
    - MD5：md5sum
    - SHA-1：sha1sum
    
    **默认取值**：
    不涉及
  --custom_rule_value_info.rule_type
    required    string    body    **参数解释**：
    规则类型
    **约束限制**：
    必填
    **取值范围**：
    - black_hash：黑hash
    
    **默认取值**：
    不涉及
  --custom_rule_value_info.rule_values.[N]
    required    array<string>    body    **参数解释**：
    规则集列表
    **约束限制**:
    必填
    **取值范围**:
    1-1000个规则值
    **默认取值**:
    不涉及
  --rule_id
    required    string    body    **参数解释**：
    规则ID
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-36位
    **默认取值**：
    不涉及
  --rule_name
    required    string    body    **参数解释**：
    规则名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64位
    **默认取值**：
    不涉及
  --agent_ids.[N]
    optional    array<string>    body    agentID
  --is_all_host
    optional    boolean    body    **参数解释**:
    是否选择所有主机
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是
    - false：否
    
    **默认取值**:
    false
```

## 请求示例

1. 执行 `hcloud HSS UpdateCustomRuleConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS UpdateCustomRuleConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent_ids": [
      {}
    ],
    "custom_rule_value_info": {
      "auto_block": 1,
      "hash_type": "value",
      "rule_type": "value",
      "rule_values": [
        {}
      ]
    },
    "is_all_host": true,
    "rule_id": "value",
    "rule_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud HSS UpdateCustomRuleConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

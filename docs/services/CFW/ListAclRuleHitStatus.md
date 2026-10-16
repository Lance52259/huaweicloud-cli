# ListAclRuleHitStatus

获取规则的命中次数和最后一次命中时间

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cfw/{{fw_instance_id}}/acl-rule/hit-info/batch-query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    path    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --rule_ids.[N]
    required    array<string>    body    **参数解释**：
    规则ID，可通过查询防护规则接口查询获得，通过返回值中的data.records.rule_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ListAclRuleHitStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListAclRuleHitStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "rule_ids": [
      {}
    ]
  },
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CFW ListAclRuleHitStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.records.[N].rule_id
    string    **参数解释**：
    规则ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].rule_hit_count
    integer    **参数解释**：
    规则命中次数
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].rule_last_hit_time
    integer    **参数解释**：
    命中时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "records": [
      {
        "rule_hit_count": 1,
        "rule_id": "93e4e0f8-45b0-42a3-a3f6-09a10943e823",
        "rule_last_hit_time": 13516541651
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

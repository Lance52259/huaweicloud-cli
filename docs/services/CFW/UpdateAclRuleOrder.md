# UpdateAclRuleOrder

ACL防护规则优先级设置

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/acl-rule/order/{{acl_rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --acl_rule_id
    required    string    path    **参数解释**：
    规则ID，可通过[查询防护规则接口](ListAclRules.xml)查询获得，通过返回值中的data.records.rule_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，配置后可根据企业项目过滤不同企业项目下的资产，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    0
  --fw_instance_id
    optional    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认
  --bottom
    optional    integer    body    **参数解释**：
    规则是否置底，用于确认规则是否置底
    **约束限制**：
    不涉及
    **取值范围**：
    0代表非置底，1代表置底
    **默认取值**：
    不涉及
  --dest_rule_id
    optional    string    body    **参数解释**：
    目标规则ID，填写后添加的新规则置位于此规则之后，非置顶时不能为空，置顶时为空，目标规则ID可以通过[查询防护规则接口](ListAclRules.xml)获得，通过返回值中的data.records.rule_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    非置顶时目标规则需要存在
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --top
    optional    integer    body    **参数解释**：
    规则是否置顶，用于确认规则是否置顶
    **约束限制**：
    不涉及
    **取值范围**：
    0代表非置顶，1代表置顶
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW UpdateAclRuleOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW UpdateAclRuleOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bottom": 1,
    "dest_rule_id": "value",
    "top": 1
  },
  "path": {
    "acl_rule_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW UpdateAclRuleOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    **参数解释**：
    移动的规则ID
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "ffe9af47-d893-483b-86e3-ee5242e8cb15"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "00200005",
  "error_msg": "操作内容不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

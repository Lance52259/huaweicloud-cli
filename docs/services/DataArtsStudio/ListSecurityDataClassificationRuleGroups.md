# ListSecurityDataClassificationRuleGroups

查询规则组列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/data-classification/rule/group`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --creator
    optional    string    query    规则组创建者
  --desc
    optional    boolean    query    是否降序
  --limit
    optional    integer    query    limit
  --name
    optional    string    query    规则组名称
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    排序字段, createdAt, createdBy, updatedAt, updatedBy, name, description
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityDataClassificationRuleGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityDataClassificationRuleGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "creator": "value",
    "desc": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityDataClassificationRuleGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule_groups.[N].uuid
    string    规则组ID
  rule_groups.[N].name
    string    规则组名称
  rule_groups.[N].rules.[N].uuid
    string    规则ID
  rule_groups.[N].rules.[N].rule_type
    string    规则类型, CUSTOM, BUILTIN
  rule_groups.[N].rules.[N].secrecy_level
    string    密级
  rule_groups.[N].rules.[N].secrecy_level_num
    integer    密级层级
  rule_groups.[N].rules.[N].name
    string    规则名称
  rule_groups.[N].rules.[N].guid
    string    guid
  rule_groups.[N].rules.[N].enable
    boolean    规则是否开启
  rule_groups.[N].rules.[N].method
    string    规则方式, REGULAR, NONE, DEFAULT, COMBINE
  rule_groups.[N].rules.[N].content_expression
    string    内容表达式
  rule_groups.[N].rules.[N].column_expression
    string    列表达式
  rule_groups.[N].rules.[N].commit_expression
    string    备注表达式
  rule_groups.[N].rules.[N].combine_expression
    string    条件表达式
  rule_groups.[N].rules.[N].project_id
    string    项目ID
  rule_groups.[N].rules.[N].description
    string    规则描述
  rule_groups.[N].rules.[N].created_by
    string    策略创建人
  rule_groups.[N].rules.[N].created_at
    integer    策略创建时间
  rule_groups.[N].rules.[N].updated_by
    string    策略更新人
  rule_groups.[N].rules.[N].updated_at
    integer    策略更新时间
  rule_groups.[N].rules.[N].builtin_rule_id
    string    内置规则ID
  rule_groups.[N].rules.[N].category_id
    string    分类ID
  rule_groups.[N].rules.[N].instance_id
    string    实例ID
  rule_groups.[N].rules.[N].match_type
    string    匹配类型
  rule_groups.[N].description
    string    规则组描述
  rule_groups.[N].created_by
    string    规则组创建人
  rule_groups.[N].created_at
    integer    规则组创建时间
  rule_groups.[N].updated_by
    string    规则组更新人
  rule_groups.[N].updated_at
    integer    规则组更新时间
  rule_groups.[N].project_id
    string    项目ID
  total
    integer    规则组总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rule_groups": [
    {
      "created_at": 1697600262611,
      "created_by": "ei_dayu_test_01",
      "description": "test",
      "name": "test_rule_group",
      "project_id": "0833a5737480d512fa51w010dc1a7b88",
      "rules": null,
      "updated_at": 1697600262611,
      "updated_by": "ei_dayu_test_01",
      "uuid": "8a125fdsesa0b421012saed35c770004"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

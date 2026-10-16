# CreateSecurityDataClassificationRuleGroup

创建规则分组接口

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/data-classification/rule/group`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --name
    required    string    body    规则名称
  --rule_ids.[N]
    required    array<string>    body    规则id
  --create_rules.[N].category_id
    optional    string    body    分类ID
  --create_rules.[N].combine_expression
    optional    string    body    条件表达式
  --create_rules.[N].description
    optional    string    body    规则描述
  --create_rules.[N].enable
    optional    boolean    body    使能状态。
  --create_rules.[N].method
    optional    string    body    规则方式, COMBINE
  --create_rules.[N].name
    optional    string    body    规则名称
  --create_rules.[N].secrecy_level_id
    optional    string    body    密级ID
  --create_rules.[N].single_expressions.[N].algorithm_type
    optional    string    body    算法类型, REGEX,REGEX_INSENSITIVE,GROOVY,LENGTH_EQ,LENGTH_GT,LENGTH_LT,BUILTIN
  --create_rules.[N].single_expressions.[N].builtin_rule_id
    optional    string    body    内置规则ID
  --create_rules.[N].single_expressions.[N].expression
    optional    string    body    expression
  --create_rules.[N].single_expressions.[N].match_type
    optional    string    body    匹配类型, CONTENT,COLUMN,COMMIT,TABLE_NAME,TABLE_COMMENT,DATABASE_NAME
  --create_rules.[N].single_expressions.[N].rule_code
    optional    string    body    规则序号,大写字母
  --description
    optional    string    body    规则组描述
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateSecurityDataClassificationRuleGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateSecurityDataClassificationRuleGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "create_rules": [
      {
        "category_id": "value",
        "combine_expression": "value",
        "description": "value",
        "enable": true,
        "method": "value",
        "name": "value",
        "secrecy_level_id": "value",
        "single_expressions": [
          {
            "algorithm_type": "value",
            "builtin_rule_id": "value",
            "expression": "value",
            "match_type": "value",
            "rule_code": "value"
          }
        ]
      }
    ],
    "description": "value",
    "name": "value",
    "rule_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateSecurityDataClassificationRuleGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  uuid
    string    规则组ID
  name
    string    规则组名称
  rules.[N].uuid
    string    规则ID
  rules.[N].rule_type
    string    规则类型, CUSTOM, BUILTIN
  rules.[N].secrecy_level
    string    密级
  rules.[N].secrecy_level_num
    integer    密级层级
  rules.[N].name
    string    规则名称
  rules.[N].guid
    string    guid
  rules.[N].enable
    boolean    规则是否开启
  rules.[N].method
    string    规则方式, REGULAR, NONE, DEFAULT, COMBINE
  rules.[N].content_expression
    string    内容表达式
  rules.[N].column_expression
    string    列表达式
  rules.[N].commit_expression
    string    备注表达式
  rules.[N].combine_expression
    string    条件表达式
  rules.[N].project_id
    string    项目ID
  rules.[N].description
    string    规则描述
  rules.[N].created_by
    string    策略创建人
  rules.[N].created_at
    integer    策略创建时间
  rules.[N].updated_by
    string    策略更新人
  rules.[N].updated_at
    integer    策略更新时间
  rules.[N].builtin_rule_id
    string    内置规则ID
  rules.[N].category_id
    string    分类ID
  rules.[N].instance_id
    string    实例ID
  rules.[N].match_type
    string    匹配类型
  description
    string    规则组描述
  created_by
    string    规则组创建人
  created_at
    integer    规则组创建时间
  updated_by
    string    规则组更新人
  updated_at
    integer    规则组更新时间
  project_id
    string    项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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

# ShowSecurityDataClassificationRule

查询特定识别规则

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/data-classification/rule/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --id
    required    string    path    需要查询的规则ID
```

## 请求示例

```bash
hcloud DataArtsStudio ShowSecurityDataClassificationRule --cli-profile=profileName --project_id=value --workspace=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  uuid
    string    规则ID
  rule_type
    string    规则类型, CUSTOM, BUILTIN
  secrecy_level
    string    密级
  secrecy_level_num
    integer    密级层级
  name
    string    规则名称
  guid
    string    guid
  enable
    boolean    规则是否开启
  method
    string    规则方式, REGULAR, NONE, DEFAULT, COMBINE
  content_expression
    string    内容表达式
  column_expression
    string    列表达式
  commit_expression
    string    备注表达式
  combine_expression
    string    条件表达式
  project_id
    string    项目ID
  description
    string    规则描述
  created_by
    string    策略创建人
  created_at
    integer    策略创建时间
  updated_by
    string    策略更新人
  updated_at
    integer    策略更新时间
  builtin_rule_id
    string    内置规则ID
  category_id
    string    分类ID
  instance_id
    string    实例ID
  match_type
    string    匹配类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "builtin_rule_id": null,
  "category_id": "0cce38e7c28547828905ae9e4f10a4bf",
  "column_expression": null,
  "commit_expression": null,
  "content_expression": ".*",
  "created_at": 1698633124002,
  "created_by": "chenxiaoyu",
  "description": "",
  "enable": true,
  "guid": null,
  "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
  "match_type": null,
  "method": "REGULAR",
  "name": "matchRules",
  "project_id": "0833a5737480d53b2f25c010dc1a7b88",
  "rule_type": "CUSTOM",
  "secrecy_level": "asd",
  "secrecy_level_num": 1,
  "updated_at": 1698633124002,
  "updated_by": "chenxiaoyu",
  "uuid": "8a94800e8b753a35018b7e6be6950023"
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

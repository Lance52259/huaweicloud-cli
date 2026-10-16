# ListSecurityDataClassificationRules

查询识别规则列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/data-classification/rule`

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
    optional    string    query    规则创建者
  --desc
    optional    boolean    query    排序规则
  --enable
    optional    boolean    query    规则是否开启
  --end_time
    optional    integer    query    结束日期
  --limit
    optional    integer    query    查询一页限制
  --name
    optional    string    query    规则名称
  --offset
    optional    integer    query    查询偏移
  --order_by
    optional    string    query    排序字段, createdAt, createdBy, updatedAt, updatedBy, name, description
  --secrecy_level
    optional    string    query    密级
  --start_time
    optional    integer    query    开始日期
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityDataClassificationRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityDataClassificationRules --skeleton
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
    "enable": true,
    "end_time": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "secrecy_level": "value",
    "start_time": 1
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityDataClassificationRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  content.[N].uuid
    string    规则ID
  content.[N].rule_type
    string    规则类型, CUSTOM, BUILTIN
  content.[N].secrecy_level
    string    密级
  content.[N].secrecy_level_num
    integer    密级层级
  content.[N].name
    string    规则名称
  content.[N].guid
    string    guid
  content.[N].enable
    boolean    规则是否开启
  content.[N].method
    string    规则方式, REGULAR, NONE, DEFAULT, COMBINE
  content.[N].content_expression
    string    内容表达式
  content.[N].column_expression
    string    列表达式
  content.[N].commit_expression
    string    备注表达式
  content.[N].combine_expression
    string    条件表达式
  content.[N].project_id
    string    项目ID
  content.[N].description
    string    规则描述
  content.[N].created_by
    string    策略创建人
  content.[N].created_at
    integer    策略创建时间
  content.[N].updated_by
    string    策略更新人
  content.[N].updated_at
    integer    策略更新时间
  content.[N].builtin_rule_id
    string    内置规则ID
  content.[N].category_id
    string    分类ID
  content.[N].instance_id
    string    实例ID
  content.[N].match_type
    string    匹配类型
  total
    integer    数据识别规则总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": [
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

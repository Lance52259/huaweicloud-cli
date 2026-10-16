# CheckSecurityDataClassificationCombineRule

组合识别规则测试

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/data-classification/rule/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --combine
    optional    boolean    body    分类ID
  --combine_input_data.column_comment
    optional    string    body    列注释模拟数据
  --combine_input_data.column_content
    optional    string    body    字段内容模拟数据
  --combine_input_data.column_name
    optional    string    body    列名模拟数据
  --combine_input_data.database_name
    optional    string    body    库名模拟数据
  --combine_input_data.table_comment
    optional    string    body    表注释模拟数据
  --combine_input_data.table_name
    optional    string    body    表名模拟数据
  --expression
    optional    string    body    条件表达式
  --single_rule_check_list.[N].algorithm_type
    optional    string    body    算法类型, REGEX,REGEX_INSENSITIVE,GROOVY,LENGTH_EQ,LENGTH_GT,LENGTH_LT,BUILTIN
  --single_rule_check_list.[N].builtin_rule_id
    optional    string    body    内置规则ID
  --single_rule_check_list.[N].expression
    optional    string    body    expression
  --single_rule_check_list.[N].match_type
    optional    string    body    匹配类型, CONTENT,COLUMN,COMMIT,TABLE_NAME,TABLE_COMMENT,DATABASE_NAME
  --single_rule_check_list.[N].rule_code
    optional    string    body    规则序号,大写字母
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CheckSecurityDataClassificationCombineRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CheckSecurityDataClassificationCombineRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "combine": true,
    "combine_input_data": {
      "column_comment": "value",
      "column_content": "value",
      "column_name": "value",
      "database_name": "value",
      "table_comment": "value",
      "table_name": "value"
    },
    "expression": "value",
    "single_rule_check_list": [
      {
        "algorithm_type": "value",
        "builtin_rule_id": "value",
        "expression": "value",
        "match_type": "value",
        "rule_code": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CheckSecurityDataClassificationCombineRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

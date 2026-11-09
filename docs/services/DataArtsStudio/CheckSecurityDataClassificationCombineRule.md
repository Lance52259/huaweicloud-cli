# CheckSecurityDataClassificationCombineRule

组合识别规则测试

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/data-classification/rule/check`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio CheckSecurityDataClassificationCombineRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CheckSecurityDataClassificationCombineRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "combine": true,
    "combine_input_data": {
      "column_comment": "string",
      "column_content": "string",
      "column_name": "string",
      "database_name": "string",
      "table_comment": "string",
      "table_name": "string"
    },
    "expression": "string",
    "single_rule_check_list": [
      {
        "algorithm_type": "REGEX",
        "builtin_rule_id": "string",
        "expression": "string",
        "match_type": "CONTENT",
        "rule_code": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio CheckSecurityDataClassificationCombineRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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

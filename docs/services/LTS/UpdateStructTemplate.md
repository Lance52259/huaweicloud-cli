# UpdateStructTemplate

该接口用于修改指定日志流下的结构化配置。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/lts/struct/template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --content
    required    string    body    示例日志
  --demo_fields.[N].type
    required    string    body    字段数据类型,例：string，long，float
  --log_group_id
    required    string    body    日志组ID
  --log_stream_id
    required    string    body    日志流ID
  --parse_type
    required    string    body    结构化方式
  --project_id
    required    string    body    项目ID
  --tag_fields.[N].fieldName
    required    string    body    字段名称
  --tag_fields.[N].type
    required    string    body    字段数据类型，例：string，long，float
  --demo_fields.[N].content
    optional    string    body    字段内容
  --demo_fields.[N].fieldName
    optional    string    body    字段名称
  --demo_fields.[N].index
    optional    integer    body    序号
  --demo_fields.[N].isAnalysis
    optional    boolean    body    结构化方式
  --demo_fields.[N].userDefinedName
    optional    string    body    自定义别名(json方式中按需添加)
  --layers
    optional    integer    body    parse_type为json类型时必填，解析层数，目前固定是3
  --log_format
    optional    string    body    parse_type为nginx类型时必填，nginx日志格式模板
  --regex_rules
    optional    string    body    parse_type为custom_regex类型时必填，regex提取规则
  --rule.param
    optional    string    body    系统iton模板名称。
  --rule.type
    optional    string    body    内置系统模板类型。
  --tag_fields.[N].content
    optional    string    body    内容
  --tag_fields.[N].isAnalysis
    optional    boolean    body    是否开启快速分析
  --tokenizer
    optional    string    body    parse_type为split类型时必填，分隔符，分词符号
```

## 请求示例

1. 执行 `hcloud LTS UpdateStructTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS UpdateStructTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "content": "value",
    "demo_fields": [
      {
        "content": "value",
        "fieldName": "value",
        "index": 1,
        "isAnalysis": true,
        "type": "value",
        "userDefinedName": "value"
      }
    ],
    "layers": 1,
    "log_format": "value",
    "log_group_id": "value",
    "log_stream_id": "value",
    "parse_type": "value",
    "project_id": "value",
    "regex_rules": "value",
    "rule": {
      "param": "value",
      "type": "value"
    },
    "tag_fields": [
      {
        "content": "value",
        "fieldName": "value",
        "isAnalysis": true,
        "type": "value"
      }
    ],
    "tokenizer": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud LTS UpdateStructTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SVCSTG.ALS.200203",
  "error_msg": "add or update exception"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "LTS.0414",
  "error_msg": "Invalid token"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "LTS.0003",
  "error_msg": "parse_token_failed"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0202",
  "error_msg": "Failed to query lts struct log"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

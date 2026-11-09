# ListLogs

该接口用于查询指定日志流下的日志内容。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/groups/{{log_group_id}}/streams/{{log_stream_id}}/content/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    path    日志组id。
  --log_stream_id
    required    string    path    日志流id。
  --end_time
    required    string    body    搜索结束时间（UTC时间，毫秒级）。
  --start_time
    required    string    body    搜索起始时间（UTC时间，毫秒级）。
  --__time__
    optional    string    body    若已开启自定义时间功能，需要使用该字段进行分页查询。
  --highlight
    optional    boolean    body    日志关键词高亮显示，默认为true（高亮显示），false为取消高亮显示。
  --is_analysis_query
    optional    boolean    body    是否为带管道符的sql分析语句。当该参数为true时，将依照body体中的query参数内容进行查询，且body体中除start_time与end_time以外的参数失效，分页、排序、查询结果条数等功能请依照sql语法规则实现。查询结果的响应体不同于未启用时的查询方式，将以默认列存的形式返回查询结果。当前仅对内测用户开放。响应示例：{"analysisLogs":[{"field1":"1","field2":"2","field3":"3"},{"field1":"1","field2":"2","field3":"3"},{"field1":"1","field2":"2","field3":"3"}]}
  --is_count
    optional    boolean    body    日志条数统计。默认为false(不统计)，true为统计日志条数。
  --is_desc
    optional    boolean    body    顺序或者倒序查询, 默认为false(顺序查询)
  --is_iterative
    optional    boolean    body    日志迭代查询，默认为false（不开启迭代），true为开启迭代。
  --keywords
    optional    string    body    支持关键词精确搜索。关键词指相邻两个分词符之间的单词,例：error
  --labels.{*}
    optional    string    body    日志过滤条件集合，不同日志来源所需字段不同。
  --limit
    optional    integer    body    表示每次查询的日志条数，不填时默认为50，建议您设置为100。
  --line_num
    optional    string    body    日志单行序列号，第一次查询时不需要此参数，后续分页查询时需要使用，可从上次查询的返回信息中获取。line_num应在start_time 和 end_time 之间。
  --query
    optional    string    body    使用带管道符的sql分析语句进行查询，需要query参数is_analysis_query为true时生效。
  --scroll_id
    optional    string    body    **参数解释：**
    分页查询时，若上次查询的返回结果中包含该字段，需要增加该字段参与分页查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --search_type
    optional    string    body    首次查询为 “init”, 分页查询时为 “forwards”或者“backwards”, 默认为首次查询“init”, 与 is_desc 参数配合进行分页查询。
  --sql_timezone
    optional    string    body    **参数解释：**
    查询时区。
    当开启管道符语句查询功能时，将会按照sql_timezone中的时区信息对时间算子进行处理。
    **约束限制：**
    不涉及。
    **取值范围：**
    标准时区值
    **默认取值：**
    UTC
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS ListLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListLogs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "__time__": "value",
    "end_time": "value",
    "highlight": true,
    "is_analysis_query": true,
    "is_count": true,
    "is_desc": true,
    "is_iterative": true,
    "keywords": "error",
    "labels": {
      "{*}": "value"
    },
    "limit": 1,
    "line_num": "value",
    "query": "value",
    "scroll_id": "value",
    "search_type": "value",
    "sql_timezone": "value",
    "start_time": "value"
  },
  "path": {
    "log_group_id": "value",
    "log_stream_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS ListLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  analysisLogs
    array    分析日志返回响应体
  count
    integer    日志条数。
  isQueryComplete
    boolean    是否查询完成。
  logs
    array    日志信息。
  logs.content
    string    日志原数据。
  logs.labels
    object    该条日志包含的 labels。
  logs.labels.{*}
    string    -
  logs.line_num
    string    日志单行序列号。
  scrollId
    string    **参数解释：**
    分页查询时，若返回结果中包含该字段，下一次请求体需要增加scroll_Id参数参与分页查询。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "analysisLogs": [
    {}
  ],
  "count": 0,
  "isQueryComplete": true,
  "logs": [
    {
      "content": "warn:2020/04/09 06:57:01 helloworld.go:108: the main process is running now.",
      "labels": {
        "{*}": "string"
      },
      "line_num": "15390682339830002"
    }
  ],
  "scrollId": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.0009",
  "error_msg": "Failed to validate the request body"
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
  "error_code": "LTS.0001",
  "error_msg": "Invalid projectId"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0202",
  "error_msg": "Failed to query lts log"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

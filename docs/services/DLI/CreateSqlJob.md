# CreateSqlJob

该API用于通过执行SQL语句的方式向队列提交作业。

作业包含以下类型：DDL、DCL、IMPORT、QUERY和INSERT。其中，IMPORT与导入数据的功能一致，区别仅在于实现方式不同。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/jobs/submit-job`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sql
    required    string    body    参数解释: 待执行的SQL语句 示例: desc table1
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --conf.[N]
    optional    array<string>    body    参数解释: 用户以“key/value”的形式设置用于此作业的配置参数 示例: spark.sql.files.maxRecordsPerFile = 0, spark.sql.shuffle.partitions = 200
    约束限制:  元素满足key=value格式的字符串数组
    取值范围: 无
    默认取值: dli.sql.sqlasync.enabled = true
  --current_catalog
    optional    string    body    参数解释: 待提交作业的表默认catalog 示例: dli
    约束限制:  匹配正则表达式'^(?!_)(?![0-9]+$)[A-Za-z0-9_]*$'且长度在[0,128]范围内的字符串
    取值范围: 无
    默认取值: 无
  --currentdb
    optional    string    body    参数解释: SQL语句执行所在的数据库。当创建新数据库时，不需要提供此参数 示例: db1
    约束限制:  匹配正则表达式'^(?!_)(?![0-9]+$)[A-Za-z0-9_]*$'且长度在[0,128]范围内的字符串
    取值范围: 无
    默认取值: 无
  --engine_type
    optional    string    body    参数解释: 待提交作业的队列引擎名称，名称只能包含英文字母 示例: hetuEngine
    约束限制:  无
    取值范围: hetuEngine,spark
    默认取值: 无
  --queue_name
    optional    string    body    参数解释: 待提交作业的队列名称，名称只能包含数字、英文字母和下划线，但不能是纯数字，且不能以下划线开头 示例: q1
    约束限制:  匹配正则表达式'^(?!_)(?![0-9]+$)[A-Za-z0-9_]*$'且长度在[1,128]范围内的字符串
    取值范围: 无
    默认取值: 无
  --tags.[N].key
    optional    string    body    参数解释:  键 示例: key
    约束限制:  长度大于等于1且小于等于128
    取值范围: 无
    默认取值: 无
  --tags.[N].value
    optional    string    body    参数解释:  值 示例: value
    约束限制:  长度大于等于1且小于等于255
    取值范围: 无
    默认取值: 无
```

## 请求示例

1. 执行 `hcloud DLI CreateSqlJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateSqlJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "conf": [
      {}
    ],
    "current_catalog": "value",
    "currentdb": "value",
    "engine_type": "value",
    "queue_name": "value",
    "sql": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateSqlJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    参数解释: 当“job_type”为“DCL”时，为请求执行是否成功。“true”表示请求执行成功 示例: true
    约束限制:  无
    取值范围: true,false
    默认取值: 无
  job_id
    string    参数解释: 此SQL语句将生成并提交一个新作业，返回此作业的ID，可用于获取作业状态和作业结果 示例: 8ecb0777-9c70-4529-9935-29ea0946039c
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_mode
    string    参数解释:  表示作业执行方式，是同步还是异步的 示例: async
    约束限制:  无
    取值范围: async（异步） sync（同步）
    默认取值: 无
  job_type
    string    参数解释:  指定查询的作业类型，包含DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE，若要查询所有类型的作业，则传入ALL。 示例: QUERY
    约束限制:  无
    取值范围: DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE、ALL
    默认取值: 无
  message
    string    参数解释: 系统提示信息，执行成功时，信息可能为空 示例: success
    约束限制:  无
    取值范围: 无
    默认取值: 无
  rows
    array    参数解释:  当语句类型为DDL时，直接返回其执行结果 示例: [["c1","int",null],["c2","string",null]]
    约束限制:  无
    取值范围: 无
    默认取值: 无
  schema
    array    参数解释:  当语句类型为DDL时，返回其结果的列名称及类型 示例: [{"col_name": "string"},{"data_type": "string"},{"comment": "string"}]
    约束限制:  无
    取值范围: 无
    默认取值: 无
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "job_id": "8ecb0777-9c70-4529-9935-29ea0946039c",
  "job_mode": "async",
  "job_type": "DCL",
  "message": "success",
  "rows": [
    [
      {}
    ]
  ],
  "schema": "[{\"col_name\": \"string\"},{\"data_type\": \"string\"},{\"comment\": \"string\"}]"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

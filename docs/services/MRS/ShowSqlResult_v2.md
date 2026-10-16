# ShowSqlResult

在MRS集群中查询一条SQL的执行结果。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/sql-execution/{{sql_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
  --sql_id
    required    string    path    SQL的执行ID，即提交SQL语句返回结果中的sql_id。
```

## 请求示例

```bash
hcloud MRS ShowSqlResult/v2 --cli-profile=profileName --project_id=value --cluster_id=value --sql_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    SQL的执行id。执行select、show和desc语句时才会生成id，其他操作id为空
  message
    string    错误信息。
  statement
    string    执行的SQL语句。
  status
    string    SQL的执行状态。
    - QUEUED
    - WAITING_FOR_RESOURCES
    - PLANNING
    - STARTING
    - RUNNING
    - FINISHING
    - FINISHED
    - FAILED
  result_location
    string    SQL查询语句的最终结果归档路径。
    说明：
    只有select的语句才会在将SQL的执行结果转储到result_location中。
  content.[N].[N]
    array<string>    SQL的执行结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": [
    [
      "t1",
      null
    ],
    [
      null,
      "t2"
    ],
    [
      null,
      "t3"
    ]
  ],
  "id": "20190909_011820_00151_xxxxx",
  "result_location": "obs://my_bucket/uuid_date/xxxx.csv",
  "statement": "show tables",
  "status": "FINISHED"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MRS.0011",
  "message": "提交SQL到Executor上失败，集群ID为xxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

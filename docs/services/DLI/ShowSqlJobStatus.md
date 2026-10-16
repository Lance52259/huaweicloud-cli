# ShowSqlJobStatus

该API用于在作业提交后查询作业状态。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/jobs/{{job_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    参数解释:  作业ID 示例: 6d2146a0-c2d5-41bd-8ca0-ca9694ada992
    约束限制:  无
    取值范围: 无
    默认取值: 无
```

## 请求示例

```bash
hcloud DLI ShowSqlJobStatus --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bad_row_count
    integer    参数解释:  Insert作业执行过程中扫描到的错误记录数 示例: 666
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  database_name
    string    参数解释:  记录其操作的表所在的数据库名称。类型为Import和Export作业才有“database_name”属性 示例: db2
    约束限制:  无
    取值范围: 无
    默认取值: 无
  detail
    string    参数解释:  SQL查询的相关列信息的Json字符串 示例: {\"type\":\"struct\",\"fields\":[{\"name\":\"name\",\"type\":\"string\",\"nullable\":true,\"metadata\":{}},{\"name\":\"age\",\"type\":\"integer\",\"nullable\":true,\"metadata\":{}}]}
    约束限制:  符合JSON格式
    取值范围: 无
    默认取值: 无
  duration
    integer    参数解释:  作业运行时长，单位毫秒 示例: 1000
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  execution_details_path
    string    参数解释:  查询作业执行计划OBS路径 示例: obs://bucketName/jobs/execution_details/011c99a26ae84a1bb963a75e7637d3fd/2023/11/10/229b23ad-5033-40ed-ad70-fda900f2f04e
    约束限制:  符合OBS路径格式，obs://*
    取值范围: 无
    默认取值: 无
  input_row_count
    integer    参数解释:  Insert作业执行过程中扫描的记录条数 示例: 66
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  input_size
    integer    参数解释:  作业执行过程中扫描文件的大小 示例: 5
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  is_success
    boolean    参数解释:  执行请求是否成功。true表示请求执行成功 示例: true
    约束限制:  无
    取值范围: true、false
    默认取值: 无
  job_id
    string    参数解释:  作业ID 示例: 6d2146a0-c2d5-41bd-8ca0-ca9694ada992
    约束限制:  无
    取值范围: 任意字符串
    默认取值: 无
  job_mode
    string    参数解释:  作业执行方式 示例: async
    约束限制:  无
    取值范围: async（同步） sync（异步）
    默认取值: 无
  job_type
    string    参数解释:  作业类型 示例: 指定查询的作业类型，包含DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE，若要查询所有类型的作业，则传入ALL。
    约束限制:  无
    取值范围: DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE、ALL
    默认取值: 无
  message
    string    参数解释:  系统提示信息，执行成功时，信息可能为空 示例: success
    约束限制:  无
    取值范围: 无
    默认取值: 无
  owner
    string    参数解释:  提交作业的用户 示例: ei_dlics_d00352431
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queue_name
    string    参数解释:  作业提交的队列 示例: dli_sql
    约束限制:  无
    取值范围: 无
    默认取值: 无
  result_count
    integer    参数解释:  当前作业返回的结果总条数或insert作业插入的总条数 示例: 55
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  result_format
    string    参数解释:  查询结果格式 示例: csv
    约束限制:  无
    取值范围: csv
    默认取值: 无
  result_path
    string    参数解释:  查询结果OBS路径 示例: obs://bucketName/jobs/result/011c99a26ae84a1bb963a75e7637d3fd/2023/11/10/229b23ad-5033-40ed-ad70-fda900f2f04e
    约束限制:  符合OBS路径格式，obs://*
    取值范围: 无
    默认取值: 无
  start_time
    integer    参数解释:  作业开始的时间。是单位为“毫秒”的时间戳 示例: 1502349803729
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  statement
    string    参数解释:  作业执行的SQL语句 示例: select * from t_json_002
    约束限制:  符合SQL格式
    取值范围: 无
    默认取值: 无
  status
    string    参数解释:  此作业的当前状态 示例: CANCELLED
    约束限制:  无
    取值范围: LAUNCHING（提交） RUNNING（运行中） FINISH（完成） FAILED（失败） CANCELLED（取消）
    默认取值: 无
  table_name
    string    参数解释:  记录其操作的表名称。类型为Import和Export作业才有“table_name”属性 示例: t2
    约束限制:  无
    取值范围: 无
    默认取值: 无
  tags
    array    作业标签
  tags.key
    string    参数解释:  键 示例: key
    约束限制:  长度大于等于1且小于等于128
    取值范围: 无
    默认取值: 无
  tags.value
    string    参数解释:  值 示例: value
    约束限制:  长度大于等于1且小于等于255
    取值范围: 无
    默认取值: 无
  user_conf
    string    参数解释:  SQL配置参数信息Json字符串 示例: {\"type\":\"struct\",\"fields\":[{\"name\":\"name\",\"type\":\"string\",\"nullable\":true,\"metadata\":{}},{\"name\":\"age\",\"type\":\"integer\",\"nullable\":true,\"metadata\":{}}]}
    约束限制:  符合JSON格式
    取值范围: 无
    默认取值: 无
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bad_row_count": 666,
  "database_name": "db2",
  "detail": "{\\\"type\\\":\\\"struct\\\",\\\"fields\\\":[{\\\"name\\\":\\\"name\\\",\\\"type\\\":\\\"string\\\",\\\"nullable\\\":true,\\\"metadata\\\":{}},{\\\"name\\\":\\\"age\\\",\\\"type\\\":\\\"integer\\\",\\\"nullable\\\":true,\\\"metadata\\\":{}}]}",
  "duration": 1000,
  "execution_details_path": "obs://bucketName/jobs/execution_details/011c99a26ae84a1bb963a75e7637d3fd/2023/11/10/229b23ad-5033-40ed-ad70-fda900f2f04e",
  "input_row_count": 66,
  "input_size": 5,
  "is_success": true,
  "job_id": "6d2146a0-c2d5-41bd-8ca0-ca9694ada992",
  "job_mode": "async",
  "job_type": "QUERY",
  "message": "success",
  "owner": "ei_dlics_d00352431",
  "queue_name": "ci",
  "result_count": 55,
  "result_format": "csv",
  "result_path": "obs://bucketName/jobs/result/011c99a26ae84a1bb963a75e7637d3fd/2023/11/10/229b23ad-5033-40ed-ad70-fda900f2f04e",
  "start_time": 1502349803729,
  "statement": "select * from t_json_002",
  "status": "CANCELLED",
  "table_name": "t2",
  "tags": [
    {
      "key": "key",
      "value": "value"
    }
  ],
  "user_conf": "{\\\"dli.jobs.sql.result.path\\\":\\\"luxorfs://computeEngine/scheme/dli_2/authority/dli-ce-062b849f9480d2601f6ec004f9a984fe/computeEngine/a2133736-e304-4b45-a910-8b5811119cdf\\\"}"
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

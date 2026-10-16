# ShowJobExeListNew

在MRS指定集群中查询作业列表信息。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/job-executions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
  --job_id
    optional    string    query    作业ID，只能由字母、数字、中划线(-)组成，并且长度为1~64字符。
  --job_name
    optional    string    query    作业名称，只能由字母、数字、中划线和下划线组成，并且长度为1～128个字符。
  --job_result
    optional    string    query    作业运行结果。
    - FAILED：执行失败的作业。
    - KILLED：执行中被手动终止的作业。
    - UNDEFINED：正在执行的作业。
    - SUCCEEDED：执行成功的作业。
  --job_state
    optional    string    query    作业运行状态。
    - FAILED：失败
    - KILLED：已终止
    - NEW：已创建
    - NEW_SAVING：已创建保存中
    - SUBMITTED：已提交
    - ACCEPTED：已接受
    - RUNNING：运行中
    - FINISHED：已完成
  --job_type
    optional    string    query    作业类型。
    - MapReduce
    - SparkPython
    - SparkSubmit：SparkPython类型的作业在查询时作业类型请选择SparkSubmit。
    - HiveScript
    - HiveSql
    - DistCp，导入、导出数据。
    - SparkScript
    - SparkSql
    - Flink
  --limit
    optional    string    query    返回结果中每页显示条数。缺省值：10
  --offset
    optional    string    query    表示作业列表从该偏移量开始查询。缺省值：1
  --queue
    optional    string    query    作业的资源对列类型名称，作业的资源对列类型名称，只能由数字、字母和特殊字符(-_)组成, 并且长度为1～64字符。
  --sort_by
    optional    string    query    返回结果的排序方式，默认值为desc。
    - asc：按升序排列
    - desc：按降序排列
  --submitted_time_begin
    optional    integer    query    查询该时间之后提交的作业，UTC的毫秒时间戳。例如：1562032041362。
  --submitted_time_end
    optional    integer    query    查询该时间之前提交的作业UTC的毫秒时间戳。例如：1562032041362。
  --user
    optional    string    query    用户名称、只能由字母、数字、特殊字符(-_.)组成，且不能以数字开头，并且长度为1～32字符。
```

## 请求示例

1. 执行 `hcloud MRS ShowJobExeListNew/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS ShowJobExeListNew/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "job_id": "value",
    "job_name": "value",
    "job_result": "value",
    "job_state": "value",
    "job_type": "value",
    "limit": "value",
    "offset": "value",
    "queue": "value",
    "sort_by": "value",
    "submitted_time_begin": 1,
    "submitted_time_end": 1,
    "user": "value"
  }
}
```

```bash
hcloud MRS ShowJobExeListNew/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  total_record
    integer    总记录数
  job_list.[N].job_id
    string    作业ID。
  job_list.[N].user
    string    提交作业的用户名称。
  job_list.[N].job_name
    string    作业名称。
  job_list.[N].job_result
    string    作业最终结果。
    - FAILED：执行失败的作业
    - KILLED：执行中被手动终止的作业。
    - UNDEFINED：正在执行的作业。
    - SUCCEEDED：执行成功的作业。
  job_list.[N].job_state
    string    作业执行状态。
    
    - FAILED：失败
    - KILLED：已终止
    - NEW：已创建
    - NEW_SAVING：已创建保存中
    - SUBMITTED：已提交
    - ACCEPTED：已接受
    - RUNNING：运行中
    - FINISHED：已完成
  job_list.[N].job_progress
    number    作业执行进度。
  job_list.[N].job_type
    string    作业类型。
    - MapReduce
    - SparkSubmit：SparkPython类型的作业在查询时作业类型请选择SparkSubmit。
    - HiveScript
    - HiveSql
    - DistCp，导入、导出数据。
    - SparkScript
    - SparkSql
    - Flink
  job_list.[N].started_time
    integer    作业开始执行时间。单位：毫秒。
  job_list.[N].submitted_time
    integer    作业提交时间。单位：毫秒。
  job_list.[N].finished_time
    integer    作业完成时间。单位：毫秒。
  job_list.[N].elapsed_time
    integer    作业执行时长。单位：毫秒。
  job_list.[N].arguments
    string    运行参数。
  job_list.[N].launcher_id
    string    实际作业编号。
  job_list.[N].properties
    string    配置参数，用于传-d参数。最多为2048字符，不能包含><|'`&!\特殊字符，可为空。
  job_list.[N].app_id
    string    实际作业编号。
  job_list.[N].tracking_url
    string    日志链接地址。当前仅SparkSubmit作业支持该参数。 该参数基于集群的EIP访问集群中的YARN WebUI页面，用户如果在VPC界面解绑EIP，MRS服务侧数据会因为未更新导致该参数引用旧EIP导致访问失败，可通过对集群重新进行EIP的绑定来修复该问题。
  job_list.[N].queue
    string    作业的资源对列类型。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_list": [
    {
      "arguments": "[--class, --driver-memory, --executor-cores, --master, yarn-cluster, s3a://obs-test/hadoop-mapreduce-examples-3.1.1.jar, dddd]",
      "elapsed_time": 0,
      "finished_time": 0,
      "job_id": "981374c1-85da-44ee-be32-edfb4fba776c",
      "job_name": "SparkSubmitTset",
      "job_progress": 0,
      "job_result": "UNDEFINED",
      "job_state": "ACCEPTED",
      "job_type": "SparkSubmit",
      "launcher_id": "application_1564622673393_0613",
      "properties": {},
      "queue": "default",
      "started_time": 0,
      "submitted_time": 1564714763119,
      "user": "xxxx"
    },
    {
      "arguments": "[--conf, yujjsjhe, --driver-memory, yueujdjjd, --master,\nyarn-cluster,\ns3a://obs-test/hadoop-mapreduce-examples-3.1.1.jar]",
      "elapsed_time": 0,
      "finished_time": 0,
      "job_id": "c54c8aa0-c277-4f83-8acc-521d85cfa32b",
      "job_name": "SparkSubmitTset2",
      "job_progress": 0,
      "job_result": "UNDEFINED",
      "job_state": "ACCEPTED",
      "job_type": "SparkSubmit",
      "launcher_id": "application_1564622673393_0611",
      "properties": {},
      "queue": "default",
      "started_time": 0,
      "submitted_time": 1564714020099,
      "user": "xxxx"
    }
  ],
  "total_record": 2
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "0166",
  "error_msg": "查询作业列表失败"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowSingleJobExe

在MRS集群中查询指定作业的详细信息。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/job-executions/{{job_execution_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
  --job_execution_id
    required    string    path    作业ID。获取方法，请参见[获取作业ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
```

## 请求示例

```bash
hcloud MRS ShowSingleJobExe/v2 --cli-profile=profileName --project_id=value --cluster_id=value --job_execution_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_detail.job_id
    string    作业ID。
  job_detail.user
    string    提交作业的用户名称。
  job_detail.job_name
    string    作业名称。
  job_detail.job_result
    string    作业最终结果。
    - FAILED：执行失败的作业
    - KILLED：执行中被手动终止的作业。
    - UNDEFINED：正在执行的作业。
    - SUCCEEDED：执行成功的作业。
  job_detail.job_state
    string    作业执行状态。
    
    - FAILED：失败
    - KILLED：已终止
    - NEW：已创建
    - NEW_SAVING：已创建保存中
    - SUBMITTED：已提交
    - ACCEPTED：已接受
    - RUNNING：运行中
    - FINISHED：已完成
  job_detail.job_progress
    number    作业执行进度。
  job_detail.job_type
    string    作业类型。
    - MapReduce
    - SparkSubmit：SparkPython类型的作业在查询时作业类型请选择SparkSubmit。
    - HiveScript
    - HiveSql
    - DistCp，导入、导出数据。
    - SparkScript
    - SparkSql
    - Flink
  job_detail.started_time
    integer    作业开始执行时间。单位：毫秒。
  job_detail.submitted_time
    integer    作业提交时间。单位：毫秒。
  job_detail.finished_time
    integer    作业完成时间。单位：毫秒。
  job_detail.elapsed_time
    integer    作业执行时长。单位：毫秒。
  job_detail.arguments
    string    运行参数。
  job_detail.launcher_id
    string    实际作业编号。
  job_detail.properties
    string    配置参数，用于传-d参数。最多为2048字符，不能包含><|'`&!\特殊字符，可为空。
  job_detail.app_id
    string    实际作业编号。
  job_detail.tracking_url
    string    日志链接地址。当前仅SparkSubmit作业支持该参数。 该参数基于集群的EIP访问集群中的YARN WebUI页面，用户如果在VPC界面解绑EIP，MRS服务侧数据会因为未更新导致该参数引用旧EIP导致访问失败，可通过对集群重新进行EIP的绑定来修复该问题。
  job_detail.queue
    string    作业的资源对列类型。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_detail": {
    "app_id": "application_1564622673393_0007",
    "arguments": "[--class, org.apache.spark.examples.SparkPi, --driver-memory, 512MB, --num-executors, 1, --executor-cores, 1, --master, yarn-cluster, s3a://obs-test/jobs/spark/spark-examples_2.11-2.1.0.jar, 10000]",
    "elapsed_time": 86113,
    "finished_time": 1564626664930,
    "job_id": "431b135e-c090-489f-b1db-0abe3822b855",
    "job_name": "pyspark1",
    "job_progress": 100,
    "job_result": "SUCCEEDED",
    "job_state": "FINISHED",
    "job_type": "SparkSubmit",
    "launcher_id": "application_1564622673393_0006",
    "properties": "{}",
    "queue": "default",
    "started_time": 1564626578817,
    "submitted_time": 1564626561541,
    "user": "xxxx"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "0162",
  "error_msg": "查询作业失败"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

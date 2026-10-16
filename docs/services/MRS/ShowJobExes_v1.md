# ShowJobExes

如需使用作业管理接口请参考apiv2接口使用，本接口后续不再进行维护。
查询指定作业的exe对象详细信息。该接口不兼容Sahara。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/job-exes/{{job_exe_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_exe_id
    required    string    path    作业ID。
```

## 请求示例

```bash
hcloud MRS ShowJobExes/v1 --cli-profile=profileName --project_id=value --job_exe_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_execution.id
    string    作业ID。
  job_execution.create_at
    integer    作业创建时间，十三位时间戳。
  job_execution.update_at
    integer    作业更新时间，十三位时间戳。
  job_execution.tenant_id
    string    项目编号。获取方法，请参见[获取项目ID](https://support.huaweicloud.com/api-mrs/mrs_02_0011.html)。
  job_execution.job_id
    string    作业ID。
  job_execution.job_name
    string    作业名称。
  job_execution.start_time
    integer    作业执行开始时间，十三位时间戳。
  job_execution.end_time
    integer    作业执行结束时间，十三位时间戳。
  job_execution.cluster_id
    string    作业所属集群ID。
  job_execution.group_id
    string    作业执行组ID
  job_execution.jar_path
    string    执行程序jar包或sql文件地址。
  job_execution.input
    string    数据输入地址。
  job_execution.output
    string    数据输出地址。
  job_execution.job_log
    string    作业日志存储地址
  job_execution.job_type
    integer    作业类型码。
    
    - 1：MapReduce
    - 2：Spark
    - 3：Hive Script
    - 4：HiveSQL（当前不支持）
    - 5：DistCp
    - 6：Spark Script
    - 7：Spark SQL（该接口当前不支持）
  job_execution.file_action
    string    导入导出数据。
  job_execution.arguments
    string    程序执行的关键参数，该参数由用户程序内的函数指定，MRS只负责参数的传入。该参数可为空。
  job_execution.hql
    string    HQL脚本语句。
  job_execution.job_state
    integer    作业状态编码：
    
    - 1：Terminated表示已终止的作业状态
    - 2：Running表示运行中的作业状态
    - 3：Completed表示已完成的作业状态
    - 4：Abnormal表示异常的作业状态
  job_execution.job_final_status
    integer    作业最终状态码。
    
    - 0：未完成
    - 1：执行错误，终止执行
    - 2：执行完成并且成功
    - 3：已取消
  job_execution.hive_script_path
    string    Hive脚本地址。
  job_execution.create_by
    string    创建作业的用户ID。
  job_execution.finished_step
    integer    当前已完成的步骤数。
  job_execution.job_main_id
    string    作业主ID。
  job_execution.job_step_id
    string    作业步骤ID。
  job_execution.postpone_at
    integer    延迟时间，十三位时间戳。
  job_execution.step_name
    string    作业步骤名。
  job_execution.step_num
    integer    步骤数量。
  job_execution.task_num
    integer    任务数量。
  job_execution.update_by
    string    更新作业的用户ID。
  job_execution.spend_time
    number    作业执行持续时间，单位：秒。
  job_execution.step_seq
    integer    步骤序列号。
  job_execution.progress
    string    作业执行进度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_execution": {
    "arguments": "wordcount",
    "cluster_id": "8b1d55f6-150e-45e2-8347-b2ca608d366b",
    "create_at": "1484240559176",
    "create_by": "3f99e3319a8943ceb15c584f3325d064",
    "end_time": null,
    "file_action": "",
    "finished_step": "0",
    "group_id": "632863d5-15d4-4691-9dc1-1a72340cb097",
    "hive_script_path": "s3a://jp-test1/program/Hivescript.sql",
    "hql": null,
    "id": "632863d5-15d4-4691-9dc1-1a72340cb097",
    "input": "s3a://jp-test1/input/",
    "jar_path": "s3a://jp-test1/program/Hivescript.sql",
    "job_final_status": "1",
    "job_id": "632863d5-15d4-4691-9dc1-1a72340cb097",
    "job_log": "s3a://jp-test1/joblogs/",
    "job_main_id": "",
    "job_name": "hive_script",
    "job_state": "3",
    "job_step_id": "",
    "job_type": "3",
    "output": "s3a://jp-test1/output/",
    "postpone_at": "1484240558705",
    "progress": "first progress",
    "spend_time": null,
    "start_time": "1484240559176",
    "step_name": "",
    "step_num": "0",
    "step_seq": "222",
    "task_num": "0",
    "tenant_id": "3f99e3319a8943ceb15c584f3325d064",
    "update_at": "1484240559176",
    "update_by": "3f99e3319a8943ceb15c584f3325d064"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

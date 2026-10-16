# ListExecuteJob

如需使用作业管理接口请参考apiv2接口使用，本接口后续不再进行维护。
查询所有作业的exe对象列表。该接口不兼容Sahara。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/job-exes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    query    集群编号。
  --current_page
    optional    string    query    当前查询页码。
  --id
    optional    string    query    作业执行对象的编号。
  --job_name
    optional    string    query    作业名称。
  --page_size
    optional    string    query    分页查询每页返回的最大作业数量。
    
    取值范围：[1～100]
  --state
    optional    string    query    作业状态编码：
    
    - 1：Terminated表示已终止的作业状态
    - 2：Running表示运行中的作业状态
    - 3：Completed表示已完成的作业状态
    - 4：Abnormal表示异常的作业状态
```

## 请求示例

1. 执行 `hcloud MRS ListExecuteJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS ListExecuteJob/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "current_page": "value",
    "id": "value",
    "job_name": "value",
    "page_size": "value",
    "state": "value"
  }
}
```

```bash
hcloud MRS ListExecuteJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  totalRecord
    integer    作业列表总数。
  job_executions.[N].id
    string    作业ID。
  job_executions.[N].create_at
    integer    作业创建时间，十三位时间戳。
  job_executions.[N].update_at
    integer    作业更新时间，十三位时间戳。
  job_executions.[N].tenant_id
    string    项目编号。获取方法，请参见[获取项目ID](https://support.huaweicloud.com/api-mrs/mrs_02_0011.html)。
  job_executions.[N].job_id
    string    作业ID。
  job_executions.[N].job_name
    string    作业名称。
  job_executions.[N].start_time
    integer    作业执行开始时间，十三位时间戳。
  job_executions.[N].end_time
    integer    作业执行结束时间，十三位时间戳。
  job_executions.[N].cluster_id
    string    作业所属集群ID。
  job_executions.[N].group_id
    string    作业执行组ID
  job_executions.[N].jar_path
    string    执行程序jar包或sql文件地址。
  job_executions.[N].input
    string    数据输入地址。
  job_executions.[N].output
    string    数据输出地址。
  job_executions.[N].job_log
    string    作业日志存储地址
  job_executions.[N].job_type
    integer    作业类型码。
    
    - 1：MapReduce
    - 2：Spark
    - 3：Hive Script
    - 4：HiveSQL（当前不支持）
    - 5：DistCp
    - 6：Spark Script
    - 7：Spark SQL（该接口当前不支持）
  job_executions.[N].file_action
    string    导入导出数据。
  job_executions.[N].arguments
    string    程序执行的关键参数，该参数由用户程序内的函数指定，MRS只负责参数的传入。该参数可为空。
  job_executions.[N].hql
    string    HQL脚本语句。
  job_executions.[N].job_state
    integer    作业状态编码：
    
    - 1：Terminated表示已终止的作业状态
    - 2：Running表示运行中的作业状态
    - 3：Completed表示已完成的作业状态
    - 4：Abnormal表示异常的作业状态
  job_executions.[N].job_final_status
    integer    作业最终状态码。
    
    - 0：未完成
    - 1：执行错误，终止执行
    - 2：执行完成并且成功
    - 3：已取消
  job_executions.[N].hive_script_path
    string    Hive脚本地址。
  job_executions.[N].create_by
    string    创建作业的用户ID。
  job_executions.[N].finished_step
    integer    当前已完成的步骤数。
  job_executions.[N].job_main_id
    string    作业主ID。
  job_executions.[N].job_step_id
    string    作业步骤ID。
  job_executions.[N].postpone_at
    integer    延迟时间，十三位时间戳。
  job_executions.[N].step_name
    string    作业步骤名。
  job_executions.[N].step_num
    integer    步骤数量。
  job_executions.[N].task_num
    integer    任务数量。
  job_executions.[N].update_by
    string    更新作业的用户ID。
  job_executions.[N].spend_time
    number    作业执行持续时间，单位：秒。
  job_executions.[N].step_seq
    integer    步骤序列号。
  job_executions.[N].progress
    string    作业执行进度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_executions": [
    {
      "arguments": "wordcount",
      "cluster_id": "2b460e01-3351-4170-b0a7-57b9dd5ffef3",
      "create_at": "1484641003707",
      "create_by": "3f99e3319a8943ceb15c584f3325d064",
      "end_time": null,
      "file_action": "",
      "finished_step": "0",
      "group_id": "669476bd-89d2-45aa-8f1a-872d16de377e",
      "hive_script_path": null,
      "hql": "",
      "id": "669476bd-89d2-45aa-8f1a-872d16de377e",
      "input": "s3a://jp-test1/input/",
      "jar_path": "s3a://jp-test1/program/hadoop-mapreduce-examples-2.4.1.jar",
      "job_final_status": "1",
      "job_id": "",
      "job_log": "s3a://jp-test1/joblogs/",
      "job_main_id": "",
      "job_name": "myfirstjob",
      "job_state": "2",
      "job_step_id": "",
      "job_type": "1",
      "output": "s3a://jp-test1/output/",
      "postpone_at": "1484641003174",
      "progress": "first progress",
      "spend_time": null,
      "start_time": "1484641003707",
      "step_name": "",
      "step_num": "0",
      "step_seq": "222",
      "task_num": "0",
      "tenant_id": "3f99e3319a8943ceb15c584f3325d064",
      "update_at": "1484641003707",
      "update_by": "3f99e3319a8943ceb15c584f3325d064"
    }
  ],
  "totalRecord": "14"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

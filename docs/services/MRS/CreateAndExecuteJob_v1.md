# CreateAndExecuteJob

如需使用作业管理接口请参考apiv2接口使用，本接口后续不再进行维护。
在MRS集群中新增一个作业，并执行作业。该接口不兼容Sahara。
集群ID可参考[查询集群列表](https://support.huaweicloud.com/api-mrs/ListClusters.html)接口获取。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/jobs/submit-job`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    body    集群ID。
  --job_name
    required    string    body    作业名称，只能由字母、数字、中划线和下划线组成，并且长度为1～64个字符。
    
    说明：
    不同作业的名称允许相同，但不建议设置相同。
  --job_type
    required    integer    body    作业类型码。
    
    - 1：MapReduce
    - 2：Spark
    - 3：Hive Script
    - 4：HiveSQL（当前不支持）
    - 5：DistCp，导入、导出数据。
    - 6：Spark Script
    - 7：Spark SQL，提交SQL语句（该接口当前不支持）
  --arguments
    optional    string    body    程序执行的关键参数，该参数由用户程序内的函数指定，MRS只负责参数的传入。
    最多为150000字符，不能包含;|&>'<$!\"\特殊字符，可为空。
    说明：
    用户输入带有敏感信息（如登录密码）的参数时，可通过在参数名前添加“@”的方式，为该参数值加密，以防止敏感信息被明文形式持久化。在查看作业信息时，敏感信息显示为“*”。
    例如：username=admin @password=admin_123
  --file_action
    optional    string    body    文件操作类型，包括：
    - export：从HDFS导出数据至OBS
    - import：从OBS导入数据至HDFS
  --hive_script_path
    optional    string    body    sql程序路径，仅Spark Script和Hive Script作业需要使用此参数。需要满足如下要求：
    
    - 最多为1023字符，不能包含;|&><'$特殊字符，且不可为空或全空格。
    - 需要以“/”或“s3a://”开头，OBS路径不支持KMS加密的文件或程序。
    - 需要以“.sql”结尾，sql不区分大小写。
  --hql
    optional    string    body    Spark SQL语句，该语句需要进行Base64编码和解码，“ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/”为标准的编码表，MRS使用“ABCDEFGHILKJMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/”进行Base64编码。在编码后所得字符串首位任意加上一个字母，即得到Hql参数的值。后台自动进行解码得到Spark SQL语句。
    使用样例：
    1) 在Web界面输入Spark SQL语句“show tables;”。
    2) 使用“ABCDEFGHILKJMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/”编码后得到字符串“c2hvdyB0YWLsZXM7”。
    3) 在“c2hvdyB0YWLsZXM7”首位任意加上一字母，例如“gc2hvdyB0YWLsZXM7”，即Hql参数的值。
    4) 后台自动进行解码得到Spark SQL语句“show tables;”。
  --input
    optional    string    body    数据输入地址，必须以“/”或“s3a://”开头。请配置为正确的OBS路径，OBS路径不支持KMS加密的文件或程序。
    
    最多为1023字符，不能包含;|&>'<$特殊字符，可为空。
  --jar_path
    optional    string    body    执行程序Jar包或sql文件地址，需要满足如下要求：
    - 最多为1023字符，不能包含;|&><'$特殊字符，且不可为空或全空格。
    - 需要以“/”或“s3a://”开头。OBS路径不支持KMS加密的文件或程序。
    - Spark Script需要以“.sql”结尾，MapReduce和Spark Jar需要以“.jar”结尾，sql和jar不区分大小写。
    说明：
    作业类型为MapReduce或Spark时，jar_path参数为必选。
  --job_log
    optional    string    body    作业日志存储地址，该日志信息记录作业运行状态。必须以“/”或“s3a://”开头，请配置为正确的OBS路径。
    
    最多为1023字符，不能包含;|&>'<$特殊字符，可为空。
  --output
    optional    string    body    数据输出地址，必须以“/”或“s3a://”开头。请配置为正确的OBS路径，如果该路径不存在，系统会自动创建。
    
    最多为1023字符，不能包含;|&>'<$特殊字符，可为空。
```

## 请求示例

1. 执行 `hcloud MRS CreateAndExecuteJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS CreateAndExecuteJob/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "arguments": "value",
    "cluster_id": "value",
    "file_action": "value",
    "hive_script_path": "value",
    "hql": "value",
    "input": "value",
    "jar_path": "value",
    "job_log": "value",
    "job_name": "value",
    "job_type": 1,
    "output": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MRS CreateAndExecuteJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  templated
    boolean    作业执行对象是否由作业模板生成。
  created_at
    integer    作业创建时间，十位时间戳。
  updated_at
    integer    作业更新时间，十位时间戳。
  id
    string    作业ID。
  tenant_id
    string    项目编号。获取方法，请参见[获取项目ID](https://support.huaweicloud.com/api-mrs/mrs_02_0011.html)。
  job_id
    string    作业应用ID。
  job_name
    string    作业名称，只能由字母、数字、中划线和下划线组成，并且长度为1～64个字符。
    
    说明：
    不同作业的名称允许相同，但不建议设置相同。
  input_id
    string    数据输入ID。
  output_id
    string    数据输出ID。
  start_time
    integer    作业执行开始时间，十位时间戳。
  end_time
    integer    作业执行结束时间，十位时间戳。
  cluster_id
    string    集群ID。
  engine_job_id
    string    Oozie工作流ID。
  return_code
    string    运行结果返回码。
  is_public
    boolean    是否公开。
    当前版本不支持该功能。
  is_protected
    boolean    是否受保护。
    当前版本不支持该功能。
  group_id
    string    作业执行组ID。
  jar_path
    string    执行程序Jar包或sql文件地址，需要满足如下要求：
    
    - 最多为1023字符，不能包含;|&><'$特殊字符，且不可为空或全空格。
    
    - 需要以“/”或“s3a://”开头。OBS路径不支持KMS加密的文件或程序。
    
    - Spark Script需要以“.sql”结尾，MapReduce和Spark Jar需要以“.jar”结尾，sql和jar不区分大小写。
  input
    string    数据输入地址，必须以“/”或“s3a://”开头。请配置为正确的OBS路径，OBS路径不支持KMS加密的文件或程序。
    
    最多为1023字符，不能包含;|&>'<$特殊字符，可为空。
  output
    string    数据输出地址，必须以“/”或“s3a://”开头。请配置为正确的OBS路径，如果该路径不存在，系统会自动创建。
    
    最多为1023字符，不能包含;|&>'<$特殊字符，可为空。
  job_log
    string    作业日志存储地址，该日志信息记录作业运行状态。必须以“/”或“s3a://”开头，请配置为正确的OBS路径。
    
    最多为1023字符，不能包含;|&>'<$特殊字符，可为空。
  job_type
    integer    作业类型码。
    - 1：MapReduce
    - 2：Spark
    - 3：Hive Script
    - 4：HiveSQL（当前不支持）
    - 5：DistCp，导入、导出数据。
    - 6：Spark Script
    - 7：Spark SQL，提交SQL语句，（该接口当前不支持）
    
    说明：
    只有包含Spark和Hive组件的集群才能新增Spark和Hive类型的作业。
  file_action
    string    文件操作类型，包括： 
    - export：从HDFS导出数据至OBS 
    - import：从OBS导入数据至HDFS
  arguments
    string    程序执行的关键参数，该参数由用户程序内的函数指定，MRS只负责参数的传入。
    最多为150000字符，不能包含;|&>'<$!\"\特殊字符，可为空。
    说明：
    用户输入带有敏感信息（如登录密码）的参数时，可通过在参数名前添加“@”的方式，为该参数值加密，以防止敏感信息被明文形式持久化。在查看作业信息时，敏感信息显示为“*”。
    例如：username=admin @password=admin_123
  hql
    string    Hive&Spark Sql语句
  job_state
    integer    作业状态码。
    
    - 1：Terminated
    - 2：Starting
    - 3：Running
    - 4：Completed
    - 5：Abnormal
    - 6：Error
  job_final_status
    integer    作业最终状态码。
    
    - 0：未完成
    - 1：执行错误，终止执行
    - 2：执行完成并且成功
    - 3：已取消
  hive_script_path
    string    sql程序路径，仅Spark Script和Hive Script作业需要使用此参数。需要满足如下要求：
    
    - 最多为1023字符，不能包含;|&><'$特殊字符，且不可为空或全空格。
    - 需要以“/”或“s3a://”开头，OBS路径不支持KMS加密的文件或程序。
    - 需要以“.sql”结尾，sql不区分大小写。
  create_by
    string    创建作业的用户ID。
    
    为兼容历史版本，保留此参数。
  finished_step
    integer    当前已完成的步骤数。
    
    为兼容历史版本，保留此参数。
  job_main_id
    string    作业主ID。
    
    为兼容历史版本，保留此参数。
  job_step_id
    string    作业步骤ID。
    
    为兼容历史版本，保留此参数。
  postpone_at
    integer    延迟时间，十位时间戳。
    
    为兼容历史版本，保留此参数。
  step_name
    string    作业步骤名。
    
    为兼容历史版本，保留此参数。
  step_num
    integer    步骤数量
    
    为兼容历史版本，保留此参数。
  task_num
    integer    任务数量。为兼容历史版本，保留此参数。
  update_by
    string    更新作业的用户ID。
  credentials
    string    令牌，当前版本不支持。
  user_id
    string    创建作业的用户ID。
    
    历史版本兼容，不再使用。
  job_configs.{*}
    object    键值对集合，用于保存作业运行配置。
  extra.{*}
    object    认证信息，当前版本不支持。
  data_source_urls.{*}
    object    数据源URL。
  info.{*}
    object    键值对集合，包含oozie返回的作业运行信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_execution": {
    "arguments": "wordcount",
    "cluster_id": "e955a7a3-d334-4943-a39a-994976900d56",
    "create_by": "b67132be2f054a45b247365647e05af0",
    "created_at": "1496387588",
    "credentials": "",
    "data_source_urls": null,
    "end_time": null,
    "engine_job_id": null,
    "extra": null,
    "file_action": "",
    "finished_step": "0",
    "group_id": "12ee9ae4-6ee1-48c6-bb84-fb0b4f76cf03",
    "hive_script_path": "",
    "hql": "",
    "id": "12ee9ae4-6ee1-48c6-bb84-fb0b4f76cf03",
    "info": null,
    "input": "s3a://mrs-opsadm/input/",
    "input_id": null,
    "is_protected": null,
    "is_public": null,
    "jar_path": "s3a://mrs-opsadm/jarpath/hadoop-mapreduce-examples-2.7.2.jar",
    "job_configs": null,
    "job_final_status": "0",
    "job_id": "",
    "job_log": "s3a://mrs-opsadm/log/",
    "job_main_id": "",
    "job_name": "mrs_test_jobone_20170602_141106",
    "job_state": "2",
    "job_step_id": "",
    "job_type": "1",
    "output": "s3a://mrs-opsadm/output/",
    "output_id": null,
    "postpone_at": "1496387588",
    "return_code": null,
    "start_time": "1496387588",
    "step_name": "",
    "step_num": "0",
    "task_num": "0",
    "templated": false,
    "tenant_id": "c71ad83a66c5470496c2ed6e982621cc",
    "update_by": "b67132be2f054a45b247365647e05af0",
    "updated_at": "1496387588",
    "user_id": "b67132be2f054a45b247365647e05af0"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

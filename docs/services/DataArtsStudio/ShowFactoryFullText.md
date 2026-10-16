# ShowFactoryFullText

全局搜索

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --search_text
    required    string    query    全局搜索关键字，输入至少两位字符。
  --begin_time
    optional    integer    query    开始时间，配合结束时间参数使用，默认没有时间范围。样例: begin_time=1746633600000
  --doc_types
    optional    string    query    搜索范围: （多选）样例: doc_types=script
    默认为全部。
    - node: 开发作业
    - script: 脚本
  --end_time
    optional    integer    query    结束时间，配合开始时间参数使用，默认没有时间范围。样例: endTime=1746806399999
  --exact_field
    optional    string    query    精确查询的字段, 开启精确搜索时生效:
    - jobName: 作业名
    - scriptName: 脚本名
    - jobId: 作业ID
    - scriptId: 脚本ID
  --if_query_parameters
    optional    string    query    是否搜索配置参数部分的内容: 样例: if_query_parameters=false
    默认为false: 不搜索配置参数部分的内容
    - true: 是
    - false: 否
  --is_exact
    optional    string    query    是否精确搜索: 开启后配合exact_field参数使用。
    默认为false: 非精确搜索
    - true: 精确搜索
    - false: 非精确搜索
  --job_type
    optional    string    query    作业类型: （多选）样例: job_type=BATCH
    默认为全部。
    - BATCH: 批作业
    - REAL_TIME: 流作业
  --limit
    optional    integer    query    分页返回结果，指定每页最大记录数，范围[1,100]。样例: limit=10
    默认值: 10。
  --match_type
    optional    integer    query    匹配方式: 样例: match_type=0
    默认为0: 通用。
    - 0: 通用
    - 1: 模糊
  --new_save_or_commit
    optional    string    query    最新修改: 样例: new_save_or_commit=save
    默认为save: 最新保存
    - save: 最新保存
    - commit: 最新提交
  --node_type
    optional    string    query    节点类型: （多选）节点类型列表。样例: node_type=com.cloud.datacraft.processactivity.ExecuteHiveJob
    默认为全部。
    - com.cloud.datacraft.processactivity.ExecuteHiveJob: MRS Hive SQL
    - com.cloud.datacraft.activity.ExecuteSparkSQL: MRS Spark SQL
    - com.cloud.datacraft.activity.MRSSparkPython: MRS Spark Python
    - com.cloud.datacraft.processactivity.ExecuteImpalaJob: MRS Impala SQL
    - com.cloud.datacraft.activity.DLISQL: DLI SQL
    - com.cloud.datacraft.activity.DliFlinkJob: DLI Flink Job
    - com.cloud.datacraft.processactivity.ExecuteDWSJob: DWS SQL
    - com.cloud.datacraft.activity.ExecuteQuery: RDS SQL
    - com.cloud.datacraft.activity.MRSPrestoSQL: MRS Presto SQL
    - com.cloud.datacraft.processactivity.ExecuteScript: Shell
    - com.cloud.datacraft.processactivity.ExecutePythonScript: Python
    - com.cloud.datacraft.processactivity.ExecuteClickHouseJob: ClickHouse
    - com.cloud.datacraft.processactivity.ExecuteHetuEngineJob: HetuEngine
    - com.cloud.datacraft.activity.DataMigration: DataMigration
  --offset
    optional    integer    query    分页的起始页，取值范围大于等于0。样例: offset=0
    默认值: 0。
  --owners
    optional    string    query    责任人名称: （多选）人员列表或我的节点。样例: owners=dayu_wm
    默认不过滤责任人。
  --schedule_state
    optional    string    query    调度状态: 仅支持作业查找场景，需配置new_save_or_commit参数为commit
    默认为全部。
    - running: 已调度
    - stop: 未调度
  --script_type
    optional    string    query    脚本类型: （多选）样例: script_type=HIVE,DLI。
    默认为全部，不过滤任何类型脚本。
    - HIVE: Hive SQL
    - DLI: DLI SQL
    - DWS: DWS SQL
    - SparkSQL: Spark SQL
    - SparkPython: Spark Python
    - FlinkSQL: Flink SQL
    - RDS: RDS SQL
    - PRESTO: Presto SQL
    - HETUENGINE: HeruEngine
    - ClickHouse: ClickHouse
    - IMPALA: Impala SQL
    - SHELL: Shell
    - PYTHON: Python
  --workspace_id
    optional    string    query    搜索空间范围:
    默认不传参，在全部空间内搜索。
    - 当前工作空间ID: 当前工作空间的ID
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowFactoryFullText --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowFactoryFullText --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": 1,
    "doc_types": "value",
    "end_time": 1,
    "exact_field": "value",
    "if_query_parameters": "value",
    "is_exact": "value",
    "job_type": "value",
    "limit": 1,
    "match_type": 1,
    "new_save_or_commit": "value",
    "node_type": "value",
    "offset": 1,
    "owners": "value",
    "schedule_state": "value",
    "script_type": "value",
    "search_text": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowFactoryFullText --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit
    integer    分页大小限制。
    取值范围[1,100]。
  offset
    integer    当前所在分页。
  search_details.[N].id
    string    唯一标识符
  search_details.[N].tenant_id
    string    租户ID
  search_details.[N].project_id
    string    项目ID
  search_details.[N].dgc_instance_id
    string    DGC实例ID
  search_details.[N].workspace
    string    工作空间ID
  search_details.[N].doc_type
    string    搜索范围: （多选）
    默认为全部。
    - node: 开发作业
    - script: 脚本
  search_details.[N].owner
    string    负责人
  search_details.[N].new_save_or_commit
    string    最新修改: 
    默认为save: 最新保存
    - save: 最新保存
    - commit: 最新提交
  search_details.[N].version
    integer    数字版本号或草稿标识
  search_details.[N].last_modified_time
    integer    最后修改时间
  search_details.[N].job_name
    string    作业名称
  search_details.[N].job_type
    string    作业类型: （多选）样例: job_type=BATCH
    默认为全部。
    - BATCH: 批作业
    - REAL_TIME: 流作业
  search_details.[N].job_params
    string    作业参数
  search_details.[N].node_name
    string    节点名称
  search_details.[N].node_type
    string    节点类型: （多选）节点类型列表。
    默认为全部。
      - com.cloud.datacraft.processactivity.ExecuteHiveJob: MRS Hive SQL
      - com.cloud.datacraft.activity.ExecuteSparkSQL: MRS Spark SQL
      - com.cloud.datacraft.activity.MRSSparkPython: MRS Spark Python
      - com.cloud.datacraft.processactivity.ExecuteImpalaJob: MRS Impala SQL
      - com.cloud.datacraft.activity.DLISQL: DLI SQL
      - com.cloud.datacraft.activity.DliFlinkJob: DLI Flink Job
      - com.cloud.datacraft.processactivity.ExecuteDWSJob: DWS SQL
      - com.cloud.datacraft.activity.ExecuteQuery: RDS SQL
      - com.cloud.datacraft.activity.MRSPrestoSQL: MRS Presto SQL
      - com.cloud.datacraft.processactivity.ExecuteScript: Shell
      - com.cloud.datacraft.processactivity.ExecutePythonScript: Python
      - com.cloud.datacraft.processactivity.ExecuteClickHouseJob: ClickHouse
      - com.cloud.datacraft.processactivity.ExecuteHetuEngineJob: HetuEngine
      - com.cloud.datacraft.activity.DataMigration: DataMigration
  search_details.[N].script_name
    string    脚本名称
  search_details.[N].script_type
    string    脚本类型: （多选）样例: script_type=HIVE,DLI。
    默认为全部，不过滤任何类型脚本。
    - HIVE: Hive SQL
    - DLI: DLI SQL
    - DWS: DWS SQL
    - SparkSQL: Spark SQL
    - Spark Python: Spark Python
    - FlinkSQL: Flink SQL
    - RDS: RDS SQL
    - PRESTO: Presto SQL
    - HETUENGINE: HeruEngine
    - ClickHouse: ClickHouse
    - IMPALA: Impala SQL
    - SHELL: Shell
    - PYTHON: Python
  search_details.[N].script_params
    string    脚本参数
  search_details.[N].cdm_cluster_name
    string    CDM集群名称
  search_details.[N].cdm_job_name
    string    CDM作业名称
  search_details.[N].cdm_params
    string    CDM参数
  search_details.[N].workspace_name
    string    工作空间名称
  search_details.[N].job_id
    string    作业ID
  search_details.[N].script_id
    string    脚本ID
  search_details.[N].single_node_job_type
    string    单节点作业类型
  search_details.[N].schedule_state
    string    调度状态: 
    默认为全部。
    - running: 已调度
    - stop: 未调度
  total_hits
    integer    成功命中数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 10,
  "offset": 0,
  "search_details": [
    {
      "dgc_instance_id": "9e763f354c6e46e1a87e2f63fc471d85",
      "doc_type": "node",
      "id": "ClvD7ZQBjnPSvBMriixA",
      "job_id": "549",
      "job_name": "job_9944",
      "job_type": "BATCH",
      "last_modified_time": 1739155370115,
      "new_save_or_commit": "save",
      "node_name": "DLI_SQL_4403",
      "node_type": "com.cloud.datacraft.activity.DLISQL",
      "owner": "admin",
      "project_id": "62099355b894428e8916573ae635f1f9",
      "tenant_id": "61c2cde19d9c47cfb2123d4c8ec0d1e8",
      "version": 0,
      "workspace": "1390a9d8c7154126ad662be0f2ebe2e0",
      "workspace_name": "testRDS"
    }
  ],
  "total_hits": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.3051",
  "error_msg": "The request parameter is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

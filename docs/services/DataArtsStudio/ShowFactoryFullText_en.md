# ShowFactoryFullText

This API is used to perform a global search.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --search_text
    required    string    query    Full text search keyword, at least 2 digits.
  --begin_time
    optional    integer    query    The date last change begins at, which should be set with end_time. Default: No date set. Example: begin_time=1746633600000
  --doc_types
    optional    string    query    Search Scope: (multiple choice) example: doc_types=script
    Default: node,script
    - node: Development jobs
    - script: Scripts
  --end_time
    optional    integer    query    The data last change ends at, which should be set with begin_time. Default: No date set. Example: endTime=1746806399999
  --exact_field
    optional    string    query    Exact field, only works while is_exact=true:
    - job_name: Job name
    - script_name: Script name
    - job_id: Job ID
    - script_id: Script ID
  --if_query_parameters
    optional    string    query    If search configuration parameters; example: if_query_parameters=false
    Default: false, do not search configuration parameters
    - true: Yes
    - false: No
  --is_exact
    optional    string    query    Is exact Search: Set with exact_field.
    Default: false: Not exact Search
    - true: Exact search
    - false: Not exact search
  --job_type
    optional    string    query    Job type:(multiple choice) example: job_type=BATCH
    default: BATCH,REAL_TIME
    - BATCH: Batch job
    - REAL_TIME: Stream job
  --limit
    optional    integer    query    Limit, ranging from 1 to 100. Example: limit=10
    Default: 10.
  --match_type
    optional    integer    query    Matching Mode: example: match_type=0
    Default: 0: Common.
    - 0: Common
    - 1: Fuzzy
  --new_save_or_commit
    optional    string    query    Last change: 
    example: new_save_or_commit=save
    Default: save
    - save: Last save
    - commit: Last submission
  --node_type
    optional    string    query    Node type: (multiple choice) node type list, example: node_type=com.cloud.datacraft.processactivity.ExecuteHiveJob
    Default: Select all.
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
    optional    integer    query    Offset, the value range is greater than or equal to 0. Example: offset=0
    Default: 0.
  --owners
    optional    string    query    Owner Name: (multiple choice)) owner list or my node, example: owners=dayu_wm
    Default: No owner filtered.
  --schedule_state
    optional    string    query    Scheduling Status: Only support for searching jobs, set with new_save_or_commit=commit
    Default: Select all.
    - running: Scheduled
    - stop: Unscheduled
  --script_type
    optional    string    query    Script type: (multiple choice) example:script_type=HIVE,DLI。
    Default: Select all.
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
  --workspace_id
    optional    string    query    Workspace Scope:
    Default: Search within all workspaces
    - Current workspace ID: Current workspace ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowFactoryFullText --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowFactoryFullText --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowFactoryFullText --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  limit
    integer    limit.
    Ranging from 1 to 100.
  offset
    integer    offset.
    Default: 0.
  search_details.[N].id
    string    UUID
  search_details.[N].tenant_id
    string    Tenant ID
  search_details.[N].project_id
    string    Project ID
  search_details.[N].dgc_instance_id
    string    DGC instance ID
  search_details.[N].workspace
    string    Workspace ID
  search_details.[N].doc_type
    string    Search Scope (multiple choice)
    Default: node,script
    - node: Development jobs	
    - script: Script
  search_details.[N].owner
    string    Owner
  search_details.[N].new_save_or_commit
    string    Last Change: save or submission: 
    Default: save
    - save: Save
    - commit: Submission
  search_details.[N].version
    integer    Version
  search_details.[N].last_modified_time
    integer    Last modified time
  search_details.[N].job_name
    string    Job name
  search_details.[N].job_type
    string    Job type: (multiple choice) Example: job_type=BATCH
    Default: BATCH,REAL_TIME
    - BATCH: Batch job
    - REAL_TIME: Stream job
  search_details.[N].job_params
    string    Job parameter
  search_details.[N].node_name
    string    Node name
  search_details.[N].node_type
    string    Node Type: (multiple choice) Node type list.
    Default: Select all.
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
    string    Script name
  search_details.[N].script_type
    string    Script type: (multiple choice) Example: script_type=HIVE,DLI.
    Default: Select all.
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
    string    Script parameter
  search_details.[N].cdm_cluster_name
    string    CDM cluster name
  search_details.[N].cdm_job_name
    string    CDM job name
  search_details.[N].cdm_params
    string    CDM parameter
  search_details.[N].workspace_name
    string    Workspace Name
  search_details.[N].job_id
    string    Job ID
  search_details.[N].script_id
    string    Script ID
  search_details.[N].single_node_job_type
    string    single node job type
  search_details.[N].schedule_state
    string    Schedule state:
    Default: running,stop.
    - running: Scheduled
    - stop: Unscheduled
  total_hits
    integer    Total hits.
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.3051",
  "error_msg": "The request parameter is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListTaskTableReferenceDetail

Query the details of which jobs reference a table by table name, supporting filtering by input/output type, workspace, etc.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/task-table-references`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --db_type
    required    string    query    Database type, only supports DLI, HIVE, SPARK.
  --table_name
    required    string    query    Table name.
  --cluster_name
    optional    string    query    Cluster name.
  --data_base_name
    optional    string    query    Database name.
  --execute_user
    optional    string    query    Job execution user.
  --io_type
    optional    integer    query    Input/output type:
    - 0: Input
    - 1: Output
  --limit
    optional    integer    query    Pagination parameter, specifies the maximum number of records per page. Default value: 20.
  --offset
    optional    integer    query    The starting page for pagination, with a value greater than or equal to 0. Default value: 0.
  --owner
    optional    string    query    Job owner.
  --workspace_name
    optional    string    query    Workspace name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListTaskTableReferenceDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListTaskTableReferenceDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "data_base_name": "value",
    "db_type": "value",
    "execute_user": "value",
    "io_type": 1,
    "limit": 1,
    "offset": 1,
    "owner": "value",
    "table_name": "value",
    "workspace_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListTaskTableReferenceDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of referencing jobs.
  task_table_detail_list.[N].job_id
    integer    Job ID.
  task_table_detail_list.[N].job_name
    string    Job name.
  task_table_detail_list.[N].db_type
    string    Database type.
  task_table_detail_list.[N].data_base
    string    Database name.
  task_table_detail_list.[N].table_name
    string    Table name.
  task_table_detail_list.[N].cluster_name
    string    Cluster name.
  task_table_detail_list.[N].workspace_name
    string    Job workspace name.
  task_table_detail_list.[N].workspace_id
    string    Job workspace ID.
  task_table_detail_list.[N].owner
    string    Job owner.
  task_table_detail_list.[N].last_submit_time
    integer    Job last submission time.
  task_table_detail_list.[N].io_type
    integer    Relationship between job and table, 0 means the job reads the table, 1 means the job writes to the table.
  task_table_detail_list.[N].is_dynamic
    boolean    Whether it is a dynamic table.
  task_table_detail_list.[N].execute_user
    string    Job execution user.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_table_detail_list": [
    {
      "cluster_name": "cluster_test",
      "data_base": "default",
      "db_type": "HIVE",
      "execute_user": "ei_dlf_l00341563",
      "io_type": 0,
      "is_dynamic": false,
      "job_id": 935353,
      "job_name": "job_test",
      "last_submit_time": 1714054860000,
      "owner": "ei_dlf_l00341563",
      "table_name": "test_table",
      "workspace_id": "0833a5737480d53b2f25c010dc1a7b88",
      "workspace_name": "workspace_test"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

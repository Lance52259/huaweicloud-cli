# ListTopTableVolumes

This API is used to query the top 20 tables by storage usage in an instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/instances/{{instance_id}}/top-table-volume`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn 
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --job_id
    optional    string    query    **Definition**:
    Job ID, which is obtained by calling this API for the first time without passing any task parameter.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --node_id
    optional    string    query    **Definition**:
    ID of the node that executes the job, which is obtained by calling this API for the first time without passing any task parameter.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListTopTableVolumes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListTopTableVolumes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "job_id": "value",
    "node_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListTopTableVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  table_volumes.[N].table_size
    string    **Definition**:
    Table size.
    **Range**:
    N/A
  table_volumes.[N].id
    string    **Definition**:
    Table ID.
    **Range**:
    N/A
  table_volumes.[N].table_name
    string    **Definition**:
    Table name.
    **Range**:
    N/A
  table_volumes.[N].table_owner
    string    **Definition**:
    Username of a table.
    **Range**:
    N/A
  table_volumes.[N].schema_name
    string    **Definition**:
    Schema name.
    **Range**:
    N/A
  table_volumes.[N].database_name
    string    **Definition**:
    Database name.
    **Range**:
    N/A
  table_volumes.[N].is_part_type
    boolean    **Definition**:
    Whether the table or index has the property of a partitioned table.
    **Range**:
    - true: The table or index has the property of a partitioned table.
    - false: The table or index does not have the property of a partitioned table.
  table_volumes.[N].is_hash_cluster_key
    boolean    **Definition**:
    Whether the table contains a hash-partitioned column.
    **Range**:
    - true: The table contains a hash-partitioned column.
    - false: The table does not contain a hash-partitioned column.
  table_volumes.[N].tuples
    string    **Definition**:
    Number of rows in the table.
    **Range**:
    N/A
  table_volumes.[N].create_time
    string    **Definition**:
    Creation time.
    **Range**:
    N/A
  table_volumes.[N].update_time
    string    **Definition**:
    Update time.
    **Range**:
    N/A
  table_volumes.[N].average_size
    string    **Definition**:
    Average table size (total table size divided by the number of DNs), which is the ideal size of tables distributed on each DN.
    **Range**:
    N/A
  table_volumes.[N].max_ratio
    string    **Definition**:
    Ratio of the maximum table size on a single DN to the total table size.
    **Range**:
    N/A
  table_volumes.[N].min_ratio
    string    **Definition**:
    Ratio of the minimum table size on a single DN to the total table size.
    **Range**:
    N/A
  table_volumes.[N].skew_size
    string    **Definition**:
    Table skew (the maximum table size on a single DN minus the minimum table size on a single DN).
    **Range**:
    N/A
  table_volumes.[N].skew_ratio
    string    **Definition**:
    Table skew ratio (skew size divided by total table size).
    **Range**:
    N/A
  table_volumes.[N].skew_stddev
    string    **Definition**:
    Standard deviation of table distribution. (For two tables of the same size, a larger deviation indicates a more severe skew.)
    **Range**:
    N/A
  total_count
    integer    **Definition**:
    Total number of tables, which is returned when job_id in the request is not empty.
    **Range**:
    N/A
  state
    string    **Definition**:
    Job status, which is returned when job_id in the request is not empty.
    **Range**:
    - RUNNING: The job is running.
    - ERROR: The job failed.
    - FINISHED: The job is complete.
  job_id
    string    **Definition**:
    Job ID, which is returned when no request parameter is provided.
    **Range**:
    N/A
  node_id
    string    **Definition**:
    ID of the node that executes the job, which is returned when no request parameter is provided.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

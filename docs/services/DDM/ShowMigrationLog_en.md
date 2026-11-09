# ShowMigrationLog

Query the log of shard changes

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instance/{{instance_id}}/task/{{task_id}}/run-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Parameter Explanation**：
    
    Instance ID, this parameter serves as the unique identifier for the instance.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    It can only consist of English letters and numbers, with the suffix "in09" and a total length of 36 characters.
    
    **Default Value**：
    
    Not applicable.
  --task_id
    required    string    path    **Parameter Explanation**：
    
    Change the task ID in segments.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Can only consist of English letters and numbers.
    
    **Default Value**：
    
    Not applicable.
  --limit
    optional    integer    query    **Parameter Explanation**：
    
    Pagination parameters: Number of records per page.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Greater than 0 and less than or equal to 128.
    
    **Default Value**：
    
    The default value is 10.
  --offset
    optional    integer    query    **Parameter Explanation**：
    
    Page parameter: Starting value.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Greater than or equal to 0.
    
    **Default Value**：
    
    The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ShowMigrationLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ShowMigrationLog --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM ShowMigrationLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cur_page
    integer    **Parameter Explanation**：
    
    Current page.
    
    **Parameter Range**：
    
    Not applicable.
  per_page
    integer    **Parameter Explanation**：
    
    Number of items per page.
    
    **Parameter Range**：
    
    Not applicable.
  task_logs.[N].created_time
    number    create at
  task_logs.[N].ddm_instance_id
    string    DDMinstance id
  task_logs.[N].level
    string    level
  task_logs.[N].message
    string    message
  task_logs.[N].task_id
    string    task id
  total
    integer    **Parameter Explanation**：
    
    Total quantity.
    
    **Parameter Range**：
    
    Not applicable.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cur_page": 0,
  "per_page": 128,
  "task_logs": [
    {
      "created_time": 1768717460655,
      "ddm_instance_id": "da1cdf532xxxxxxxxxx9730401dabe25in09",
      "level": "Info",
      "message": "Route switched.",
      "task_id": "829ed007-xxxx-xxxx-xxxx-a72df8951994"
    },
    {
      "created_time": 1768717460570,
      "ddm_instance_id": "da1cdf532xxxxxxxxxx9730401dabe25in09",
      "level": "Info",
      "message": "Physical table information modified.",
      "task_id": "829ed007-xxxx-xxxx-xxxx-a72df8951994"
    }
  ],
  "total": 12
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

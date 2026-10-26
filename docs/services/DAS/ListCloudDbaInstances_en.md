# ListCloudDbaInstances

View the instance list on the Intelligent O&M page.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --datastore_type
    required    string    query    Database type
  --limit
    optional    integer    query    Number of records displayed on each page. The default value is **20** and the maximum value is **200**.
  --offset
    optional    integer    query    Offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListCloudDbaInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListCloudDbaInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListCloudDbaInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_list.[N].instance_id
    string    Instance ID
  instance_list.[N].instance_name
    string    Instance name
  instance_list.[N].instance_status
    string    Instance status
  instance_list.[N].version
    string    Instance version
  instance_list.[N].engine_type
    string    Engine type
  instance_list.[N].ip
    string    Database ip
  instance_list.[N].port
    integer    Database port number
  instance_list.[N].cpu
    integer    Number of CPU cores of an instance.
  instance_list.[N].mem
    integer    Instance memory size
  instance_list.[N].login_flag
    boolean    Whether instance login is enabled
  instance_list.[N].slow_sql_flag
    boolean    Whether Collect Slow Query Logs is enabled
  instance_list.[N].deadlock_flag
    boolean    Whether deadlock analysis is enabled
  instance_list.[N].lock_blocking_flag
    boolean    Whether the blocking mode is enabled
  instance_list.[N].charge_flag
    boolean    Whether the current instance is billed
  instance_list.[N].full_sql_flag
    boolean    Whether Collect All SQL Statements is enabled
  total_count
    integer    Total number of records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_list": [
    {
      "charge_flag": true,
      "cpu": 2,
      "deadlock_flag": false,
      "full_sql_flag": true,
      "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
      "instance_name": "rds-sql",
      "instance_status": "ACTIVE",
      "ip": "192.168.0.84",
      "lock_blocking_flag": false,
      "login_flag": true,
      "mem": 8,
      "port": 3306,
      "slow_sql_flag": true,
      "version": 5.7
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

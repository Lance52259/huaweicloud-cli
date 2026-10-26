# ShowInstanceConfigurationModifyHistory

This API is used to view change history of parameters of an instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/configuration-histories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    实例ID。
  --entity_id
    required    string    query    Instance ID, group ID, or node ID. To obtain the value, call the API for Querying Instances and Details. If you do not have an instance, call the API described in Creating a DB Instance to create one. Constraints
    - If the DB instance type is cluster and the shard or config parameter template is obtained, the value is the group ID. If the parameter template of the mongos node is obtained, the value is the node ID.
    - If the DB instance type is replica set or single node, the value is the instance ID.
    - If the DB instance type is read replica, the value is the node ID.
  --limit
    optional    integer    query    Maximum records to be queried. If this parameter is not transferred, the first 100 records are queried by default.
    - Range: 1~100
    - Default Value: 100
  --offset
    optional    integer    query    Index offset. If offset is set to N, the query starts from the N+1 piece of data. The value cannot be a negative number.
    The default value is 0, which indicates that the query starts from the first piece of data.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ShowInstanceConfigurationModifyHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ShowInstanceConfigurationModifyHistory --skeleton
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
    "entity_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS ShowInstanceConfigurationModifyHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  histories.[N].parameter_name
    string    The parameter name.
  histories.[N].old_value
    string    Value before modification.
  histories.[N].new_value
    string    New value.
  histories.[N].update_result
    string    Update result.
  histories.[N].applied
    boolean    Whether the new value has been applied to the instance.
    - true: indicates that the new value has been applied.
    - false: indicates that the new value has not been applied.
  histories.[N].updated_at
    string    Modification time. The format is "yyyy-MM-ddTHH:mm:ssZ". T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
  histories.[N].applied_at
    string    Application time. The format is "yyyy-MM-ddTHH:mm:ssZ". T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
  total_count
    integer    The total number of queried records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": [
    {
      "applied": true,
      "applied_at": "2022-06-07T09:25:45+0000",
      "new_value": "350",
      "old_value": "500",
      "parameter_name": "rateLimit.mbps",
      "update_result": "SUCCESS",
      "updated_at": "2022-06-07T09:25:45+0000"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

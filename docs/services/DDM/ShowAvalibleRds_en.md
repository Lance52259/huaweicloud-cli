# ShowAvalibleRds

Query the list of data nodes available for point-in-time recovery

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups/restorable-data-node`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --restore_time
    required    string    query    Restore Time
  --source_dn_instance_id
    required    string    query    Source DNInstance ID
  --target_instance_id
    required    string    query    Target Instance ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ShowAvalibleRds --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ShowAvalibleRds --skeleton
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
    "restore_time": "value",
    "source_dn_instance_id": "value",
    "target_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM ShowAvalibleRds --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  limit
    integer    **Parameter Explanation**：
    
    Pagination parameter: number of records per page.
    
    **Parameter Range**：
    
    Greater than 0 and less than or equal to 128.
  offset
    integer    **Parameter Explanation**：
    
    Pagination parameter: start value.
    
    **Parameter Range**：
    
     Greater than or equal to 0.
  target_data_nodes
    array    target data nodes
  target_data_nodes.available
    boolean    available
  target_data_nodes.engine_name
    string    engine name。
  target_data_nodes.instance_id
    string    instance id
  target_data_nodes.instance_name
    string    instance name。
  target_data_nodes.private_ip
    string    private ip。
  target_data_nodes.status
    string    status
  target_data_nodes.unavailable_reason
    string    unavailable reason
  target_data_nodes.vpc_name
    string    vpc ame
  total
    integer    **Parameter Explanation**：
    
    Total number of records.
    
    **Parameter Range**：
    
    Not applicable.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 10,
  "offset": 1,
  "target_data_nodes": [
    {
      "available": true,
      "engine_name": "string",
      "instance_id": "string",
      "instance_name": "string",
      "private_ip": "string",
      "status": "string",
      "unavailable_reason": "string",
      "vpc_name": "string"
    }
  ],
  "total": 11
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

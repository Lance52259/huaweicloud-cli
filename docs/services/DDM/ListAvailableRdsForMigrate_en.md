# ListAvailableRdsForMigrate

Query the list of data node instances available for shard changes

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/databases/{{db_name}}/migration/available-data-nodes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --db_name
    required    string    path    Db Name
  --instance_id
    required    string    path    Instance ID
  --limit
    optional    integer    query    Pagination parameters, number of items per page
  --offset
    optional    integer    query    index position, offset
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ListAvailableRdsForMigrate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ListAvailableRdsForMigrate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "db_name": "value",
    "instance_id": "value",
    "project_id": "value"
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
hcloud DDM ListAvailableRdsForMigrate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_nodes
    array    Available backend DN information
  data_nodes.engine_name
    string    engine name
  data_nodes.engine_version
    string    engine version
  data_nodes.id
    string    instance id
  data_nodes.name
    string    instance name
  data_nodes.port
    integer    port
  data_nodes.private_ip
    string    private ip
  data_nodes.status
    string    instance status
  data_nodes.time_zone
    string    tiem zone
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
  "data_nodes": [
    {
      "engine_name": "string",
      "engine_version": "string",
      "id": "string",
      "name": "string",
      "port": 0,
      "private_ip": "string",
      "status": "string",
      "time_zone": "string"
    }
  ],
  "limit": 10,
  "offset": 1,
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

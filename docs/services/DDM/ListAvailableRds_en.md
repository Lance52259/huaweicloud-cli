# ListAvailableRds

Query the list of data node instances that can be selected when creating a logic library

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/available-data-nodes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --limit
    optional    integer    query    Pagination parameters, number of items per page
  --offset
    optional    integer    query    index position, offset
```

## Examples

```bash
hcloud DDM ListAvailableRds --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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

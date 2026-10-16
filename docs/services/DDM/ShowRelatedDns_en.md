# ShowRelatedDns

Query the data nodes associated with a point-in-time restoration

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups/related-dn`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --restore_time
    required    string    query    Restore Time
```

## Examples

```bash
hcloud DDM ShowRelatedDns --cli-profile=profileName --project_id=value --instance_id=value --restore_time=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  latest_restorable_time
    string    latest restorable time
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
  related_data_nodes
    array    related data nodes
  related_data_nodes.data_volume_size
    number    data volume size
  related_data_nodes.engine_name
    string    engine name。
  related_data_nodes.instance_id
    string    DN instance id
  related_data_nodes.instance_name
    string    DN instance name。
  related_data_nodes.instance_status
    string    DN instance status。
  related_data_nodes.version
    string    version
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
  "latest_restorable_time": "string",
  "limit": 10,
  "offset": 1,
  "related_data_nodes": [
    {
      "data_volume_size": 0,
      "engine_name": "string",
      "instance_id": "string",
      "instance_name": "string",
      "instance_status": "string",
      "version": "string"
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

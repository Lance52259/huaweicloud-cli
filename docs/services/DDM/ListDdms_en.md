# ListDdms

Query instance list

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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

```bash
hcloud DDM ListDdms --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "access_ip": "172.16.244.143",
      "access_port": "5066",
      "available_zone": "cn-southwest-244d",
      "core_count": 4,
      "created": "2026-01-15T03:19:38+0000",
      "enable_ssl": false,
      "engine_version": "3.1.3.0",
      "enterprise_project_id": 0,
      "flavor_ref": "ddm.c6.xlarge.2",
      "id": "c4bb9a03f1xxxxxxxxxx690ff3d07cb9in09",
      "name": "ddm-c3kuorong",
      "node_count": 2,
      "node_status": "RUNNING,RUNNING",
      "project_id": "a8e2a5e2a6xxxxxxxxxx5af5b9ddabe5",
      "ram_capacity": 8,
      "security_group_id": "7932c40f-1xxxxxxxxxx104-383e38b9cd49",
      "status": "RUNNING",
      "subnet_id": "064ffac9-5xxxxxxxxxx22f-35d4d7ec695d",
      "tags": [],
      "updated": "2026-01-17T13:21:54+0000",
      "vpc_id": "50dd8a41-6xxxxxxxxxx596-2fce22655cb0"
    },
    {
      "access_ip": "172.16.243.90",
      "access_port": "5066",
      "available_zone": "cn-southwest-244d",
      "core_count": 16,
      "created": "2026-01-14T06:19:45+0000",
      "enable_ssl": false,
      "engine_version": "3.1.8.1",
      "enterprise_project_id": 0,
      "flavor_ref": "ddm.c6.4xlarge.2",
      "id": "992bbb96eaxxxxxxxxxx9681401cadedin09",
      "name": "ddm-ac8test",
      "node_count": 1,
      "node_status": "RUNNING",
      "project_id": "a8e2a5e2a6xxxxxxxxxx5af5b9ddabe5",
      "ram_capacity": 32,
      "security_group_id": "7932c40f-1xxxxxxxxxx104-383e38b9cd49",
      "status": "RUNNING",
      "subnet_id": "064ffac9-5xxxxxxxxxx22f-35d4d7ec695d",
      "tags": [],
      "updated": "2026-01-17T13:21:54+0000",
      "vpc_id": "0dd8a41-6exxxxxxxxxx96-2fce22655cb0"
    }
  ],
  "total": 2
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

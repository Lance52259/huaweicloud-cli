# ShowInstance

This API is used to query details of a DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v1/{{project_id}}/instances/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
```

## Examples

```bash
hcloud DDM ShowInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_ip": "192.168.0.160",
  "access_port": "5066",
  "admin_user_name": "root",
  "available_zone": "az1xahz",
  "core_count": "2",
  "created": "2021-11-09T03:30:01+0000",
  "enable_ssl": false,
  "engine_version": "3.0.6",
  "enterprise_project_id": "0",
  "flavor_ref": "dm.c6.large.x",
  "id": "1f5c9fd6cd984056ba89c8c87cc03278in09",
  "name": "BUG-ddm2-test",
  "node_count": 1,
  "node_status": "RUNNING",
  "nodes": [
    {
      "ip": "192.168.0.160",
      "port": 5066,
      "status": "RUNNING"
    }
  ],
  "project_id": "070c071d8e80d58c2f42c0121b10cf9f",
  "ram_capacity": "8",
  "security_group_id": "bc28ef93-0083-4652-bce6-381e14284db6",
  "status": "RUNNING",
  "subnet_id": "48f270ef-af70-4ad9-bb1c-c28dd5b37f93",
  "updated": "2021-12-15T09:12:58+0000",
  "vpc_id": "cfaa4024-0603-4aba-81d4-2203b4ad26fb"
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
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

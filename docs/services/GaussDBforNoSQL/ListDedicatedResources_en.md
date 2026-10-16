# ListDedicatedResources

This API is used to query dedicated resources created by a user.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dedicated-resources`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The upper limit of the number of dedicated resources.
      - Range: 1 to 100. If this parameter is not transferred, the first 100 instances are queried by default.
  --offset
    optional    integer    query    Index offset
      - Index position.The query starts from the next dedicated resource creation time indexed by this parameter under a specified project. If offset is set to N, the resource query starts from the N+1 piece of data.
      - The value must be greater than or equal to 0.
      - If this parameter is not transferred, offset is set to 0 by default, indicating that the query starts from the latest created dedicated resource.
```

## Examples

```bash
hcloud GaussDBforNoSQL ListDedicatedResources --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "architecture": "X86",
      "availability_zone": "az1,az2,az3",
      "capacity": {
        "ram": 1536,
        "vcpus": 192,
        "volume": 300000
      },
      "engine_name": "cassandra",
      "id": "300acc71-eca9-4c6b-9a4e-0d25e20fe54c",
      "resource_name": "nosql-dedicated-resource-1",
      "status": "NORMAL"
    },
    {
      "architecture": "X86",
      "availability_zone": "az1,az2,az3",
      "capacity": {
        "ram": 1536,
        "vcpus": 192,
        "volume": 300000
      },
      "engine_name": "cassandra",
      "id": "4c423cd8-551f-4b74-934f-8534e4a9bf2b",
      "resource_name": "nosql-dedicated-resource-2",
      "status": "BUILDING"
    }
  ],
  "total_count": 2
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

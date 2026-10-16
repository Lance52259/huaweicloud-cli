# ShowAssociatedResources

Querying Associated Resources

- Service: EPS (EPS)
- API Version: v1
- Request: `GET /v1.0/associated-resources/{{resource_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    path    Resource ID
  --project_id
    required    string    query    Project ID
  --region_id
    required    string    query    Region ID
  --resource_type
    required    string    query    Resource Type
```

## Examples

```bash
hcloud EPS ShowAssociatedResources --cli-profile=profileName --resource_id=value --project_id=value --region_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Resource ID.
  name
    string    Resource name.
  type
    string    Associated resource type.
  associated_resources.[N].id
    string    Resource ID.
  associated_resources.[N].name
    string    Resource name.
  associated_resources.[N].eip
    string    EIP information
  associated_resources.[N].resource_type
    string    Resource Type
  errors.[N].project_id
    string    Project ID.
  errors.[N].resource_type
    string    Resource Type.
  errors.[N].resource_id
    string    Resource ID.
  errors.[N].error_code
    string    Error Code.
  errors.[N].error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "associated_resources": [
    {
      "eip": "xxx",
      "id": "1f2d6f80-29e4-4cca-bed4-571932f00e31",
      "name": "disk-test",
      "resource_type": "disk"
    }
  ],
  "errors": [
    {
      "error_code": "",
      "error_msg": "",
      "project_id": "",
      "resource_id": "",
      "resource_type": ""
    }
  ],
  "id": "8787d3e2-338d-4cb3-b683-fcadfd368d2d",
  "name": "test",
  "type": "ecs"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

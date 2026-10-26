# UpdateTenantAccessInfo

The tenant enables the media transcoding service.


- Service: MPC (MPC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/tenant/access`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agreement_version
    optional    integer    body    Service Agreement Version
  --is_open
    optional    boolean    body    Whether the service has been enabled
    - false: not enabled
    - true: enabled
```

## Examples

```bash
hcloud MPC UpdateTenantAccessInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

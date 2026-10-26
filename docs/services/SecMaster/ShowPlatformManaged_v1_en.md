# ShowPlatformManaged

This API is used to obtain the industry monitoring information.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/siem/cloud-logs/managers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud SecMaster ShowPlatformManaged/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    integer    Creation time.
  dw_region
    string    Region.
  platform_managed_domain_id
    string    Platform tenant ID.
  publish_status
    string    Release status.
  tenant_managed_domain_id
    string    Service tenant ID.
  update_time
    integer    Update time.
  whitelist
    boolean    Whether it is in the whitelist.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1767006589268,
  "dw_region": "test_region",
  "publish_status": "PROD",
  "tenant_managed_domain_id": "0000000000000000000000000000",
  "update_time": 1767013804231,
  "whitelist": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

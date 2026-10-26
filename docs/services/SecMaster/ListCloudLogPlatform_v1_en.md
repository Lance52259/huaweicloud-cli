# ListCloudLogPlatform

List Cloud Log Resources

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/cloud-logs/platform`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ListCloudLogPlatform/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].tenant_managed_domain_id
    string    ID of the tenant industry monitoring account
  result.[N].platform_managed_domain_id
    string    ID of the platform industry monitoring account
  result.[N].dw_region
    string    regionId
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "dw_region": "cn1",
      "tenant_managed_domain_id": "0996e744f600f3180f34c014f001b7c0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

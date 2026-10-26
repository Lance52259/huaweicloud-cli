# CloseDomainNew

Deleting domain controller configurations. Currently, AD domain controller configurations cannot be deleted.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `DELETE /v3/{{project_id}}/domains`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --auth_type
    required    string    body    Domain type.
    **KERBEROS**: interconnection with AD
    **OPEN_API**: interconnection with the UOS domain controller in OPEN_API mode
  --domain_id
    required    string    body    Domain ID.
```

## Examples

```bash
hcloud Workspace CloseDomainNew --cli-profile=profileName --project_id=value --auth_type=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# DownloadSpMetadata

Downloads SAML 2.0 SP metadata.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/auth-config/saml2/sp/metadata`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_server_address
    required    string    query    Access server address.
  --identity_provider
    required    string    query    Identity provider name.
```

## Examples

```bash
hcloud Workspace DownloadSpMetadata --cli-profile=profileName --project_id=value --access_server_address=value --identity_provider=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

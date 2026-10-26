# DeleteVaultTag

Deleting a Tag from an Associated Resource.

- Service: CBR (CBR)
- API Version: v1
- Request: `DELETE /v3/{{project_id}}/vault/{{vault_id}}/tags/{{key}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key
    required    string    path    The key cannot be left blank or be an empty string. The key length and character set are not checked. Keys are checked and used after the spaces before and after them are deleted.
    
     Even invalid tags existing at the bottom layer can be deleted.
  --vault_id
    required    string    path    Resource ID
```

## Examples

```bash
hcloud CBR DeleteVaultTag --cli-profile=profileName --project_id=value --key=value --vault_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

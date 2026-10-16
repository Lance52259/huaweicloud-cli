# DeleteVaultTag

Deleting a Tag from an Associated Resource.

- Service: CBR (CBR)
- API Version: v1
- Request: `DELETE /v3/{{project_id}}/vault/{{vault_id}}/tags/{{key}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

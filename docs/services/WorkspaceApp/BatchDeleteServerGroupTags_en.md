# BatchDeleteServerGroupTags

The API is idempotent.
You can delete tags from a maximum of 100 server groups at a time, and a maximum of 20 tags from a server group.
During tag deletion, if some tags to delete do not exist, the deletion is considered successful by default. The character set of the tags will not be checked.
The tag structure cannot be missing, and the key cannot be left blank or an empty string.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/server-group/tags/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --items.[N].server_group_id
    optional    string    body    Unique ID of a server group.
  --items.[N].tags.[N].key
    optional    string    body    Key. The value can contain a maximum of 128 Unicode characters.
    1. It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : = + - @
    2. The value cannot start or end with a space.
  --items.[N].tags.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters.
    The value can contain UTF-8 letters, digits, spaces, or the following special characters: _ . : = + - @
```

## Examples

```bash
hcloud WorkspaceApp BatchDeleteServerGroupTags --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

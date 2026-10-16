# ShowServerGroupTag

Queries the tag information about a specified server group.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/server-group/{{server_group_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_group_id
    required    string    path    Unique ID of a server group.
```

## Examples

```bash
hcloud WorkspaceApp ShowServerGroupTag --cli-profile=profileName --project_id=value --server_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Key. The value can contain a maximum of 128 Unicode characters.
    1. It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : = + - @
    2. The value cannot start or end with a space.
  tags.[N].value
    string    Value. Each value can contain a maximum of 255 Unicode characters.
    The value can contain UTF-8 letters, digits, spaces, or the following special characters: _ . : = + - @
  sys_tags.[N].key
    string    Key. The value can contain a maximum of 128 Unicode characters.
    1. It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : = + - @
    2. The value cannot start or end with a space.
  sys_tags.[N].value
    string    Value. Each value can contain a maximum of 255 Unicode characters.
    The value can contain UTF-8 letters, digits, spaces, or the following special characters: _ . : = + - @
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sys_tags": [
    {
      "key": "demo01",
      "value": "01"
    }
  ],
  "tags": [
    {
      "key": "demo01",
      "value": "01"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

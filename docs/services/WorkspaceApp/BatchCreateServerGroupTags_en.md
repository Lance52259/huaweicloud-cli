# BatchCreateServerGroupTags

The API is idempotent.
You can add tags to a maximum of 100 server groups at a time, and a maximum of 20 tags to a server group.
If the request body contains duplicate keys, an error is reported.
During tag creation, duplicate keys are not allowed. If a key already exists in the database, its value will be overwritten by the new duplicate key.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/server-group/tags/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
hcloud WorkspaceApp BatchCreateServerGroupTags --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

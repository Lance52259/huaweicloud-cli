# ListSfs3Storage

Queries SFS 3.0 storage.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/persistent-storages/actions/list-sfs-storages`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Size of a single query. The value ranges from 1 to 100.
  --name
    optional    string    query    Queries the name (fuzzy match).
  --offset
    optional    integer    query    Query offset.
```

## Examples

```bash
hcloud WorkspaceApp ListSfs3Storage --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].name
    string    File system name.
  items.[N].location
    string    Mount point.
  items.[N].usage
    string    Storage usage, in bytes.
  items.[N].create_time
    string    Creation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "create_time": "2024-12-25T12:19:03.229Z",
      "location": "https://sfs-tmp.****.huawei.com:/sfs-tmp",
      "name": "user-file-persistent",
      "usage": 1024
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

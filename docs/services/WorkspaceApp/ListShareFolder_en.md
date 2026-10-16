# ListShareFolder

Queries shared storage directories.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/persistent-storages/actions/list-share-folders`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --storage_id
    required    string    query    WKS storage ID.
  --limit
    optional    integer    query    Size of a single query. The value ranges from 1 to 100.
  --offset
    optional    integer    query    Query offset.
  --path
    optional    string    query    The query name must meet the following requirements:
    1. The value contains visible characters and spaces.
    2. The value contains 0 to 128 characters.
  --storage_claim_id
    optional    string    query    WKS storage directory declaration ID.
```

## Examples

1. Run `hcloud WorkspaceApp ListShareFolder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListShareFolder --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "path": "value",
    "storage_claim_id": "value",
    "storage_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListShareFolder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N]
    array<string>    Folder storage declaration created based on WKS storage.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "items": [
    {
      "claim_mode": "SHARE",
      "count": {
        "USER": 0,
        "USER_GROUP": 1
      },
      "delimiter": "/",
      "folder_path": "shares/video/",
      "storage_claim_id": "a0890780-7ef2-4aaf-b56d-b25fb53b717e"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

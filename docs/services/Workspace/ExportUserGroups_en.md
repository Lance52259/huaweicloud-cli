# ExportUserGroups

Exports a user group in an Excel file.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/groups/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keyword
    optional    string    query    Search keyword of a user group. Fuzzy query by group name is supported.
  --language
    optional    string    query    Language.
    - **zh_CN**: Chinese
    - **en_US**: English
  --limit
    optional    integer    query    Specifies the number of records displayed on each page. The value ranges from 0 to 50.
  --offset
    optional    integer    query    Start position of pagination query. The value starts from 0. This parameter must be used together with **limit**.
```

## Examples

1. Run `hcloud Workspace ExportUserGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportUserGroups --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "keyword": "value",
    "language": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Workspace ExportUserGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

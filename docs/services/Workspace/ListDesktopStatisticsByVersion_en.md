# ListDesktopStatisticsByVersion

Queries the number of desktops in each desktop version. The desktops can be filtered by version number.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/statistics/by-version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --versions
    optional    array<string>    query    Desktop version number list, which is used to filter desktop statistics of the specified versions.
```

## Examples

1. Run `hcloud Workspace ListDesktopStatisticsByVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopStatisticsByVersion --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "versions": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListDesktopStatisticsByVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version_statistics.[N].version
    string    Desktop version.
  version_statistics.[N].os_type
    string    OS.
  version_statistics.[N].desktop_count
    integer    Number of desktops in this version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version_statistics": [
    {
      "desktop_count": 100,
      "version": "1.0.0"
    },
    {
      "desktop_count": 200,
      "version": "2.0.0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

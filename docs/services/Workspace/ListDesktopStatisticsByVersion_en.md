# ListDesktopStatisticsByVersion

Queries the number of desktops in each desktop version. The desktops can be filtered by version number.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/statistics/by-version`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --versions
    optional    array<string>    query    Desktop version number list, which is used to filter desktop statistics of the specified versions.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktopStatisticsByVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopStatisticsByVersion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktopStatisticsByVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

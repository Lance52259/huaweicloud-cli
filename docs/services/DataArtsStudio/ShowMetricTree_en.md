# ShowMetricTree

This API is used to query the metric asset directory tree.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v3/{{project_id}}/asset/metric-tree`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
```

## Examples

```bash
hcloud DataArtsStudio ShowMetricTree --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  architecture.[N].count
    integer    Number of submetrics
  architecture.[N].guid
    string    guid
  architecture.[N].name
    string    Name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "architecture": [
    {
      "children": [
        {
          "children": null,
          "count": 1,
          "guid": "f31ad3b7-5c54-45e3-8afe-369c43d45438",
          "name": "process_name_second"
        }
      ],
      "count": 0,
      "guid": "64db45a2-38d1-453d-bb13-404dde03fedc",
      "name": "process_name_first"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

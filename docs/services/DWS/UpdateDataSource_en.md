# UpdateDataSource

This API is used to update a data source.

- Service: DWS (DWS)
- API Version: v2
- Request: `PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/ext-data-sources/{{ext_data_source_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --ext_data_source_id
    required    string    path    Data source ID
  --reconfigure.agency
    optional    string    body    Agency name.
  --reconfigure.reboot
    optional    boolean    body    Whether to reboot.
```

## Examples

1. Run `hcloud DWS UpdateDataSource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS UpdateDataSource --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "reconfigure": {
      "agency": "value",
      "reboot": true
    }
  },
  "path": {
    "cluster_id": "value",
    "ext_data_source_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS UpdateDataSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID for updating the data source.
  data_source_id
    string    Data source ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_source_id": "d303f19c-fbd1-4716-ae04-07d1ff358f22",
  "job_id": "2c9081c88418ed420184197c8bc80001"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

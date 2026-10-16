# UpdateCloseKibana

This API is used to disable public network access to Kibana.Yearly/Monthly clusters cannot disable public access using APIs.

- Service: CSS (CSS)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/publickibana/close`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose Kibana public access you want to disable.
  --eip_size
    optional    integer    body    Bandwidth. Unit: Mbit/s
  --elb_white_list.enable_white_list
    optional    boolean    body    Whether to enable the whitelist function.
    - **true**: The whitelist is enabled.
    - **false**: The whitelist is disabled.
  --elb_white_list.white_list
    optional    string    body    Whitelist.
```

## Examples

1. Run `hcloud CSS UpdateCloseKibana/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateCloseKibana/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "eip_size": 1,
    "elb_white_list": {
      "enable_white_list": true,
      "white_list": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateCloseKibana/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

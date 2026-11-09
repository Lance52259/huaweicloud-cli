# UpdatePublicBandWidth

This API is used to modify the public network access bandwidth.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/public/bandwidth`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose public network access bandwidth you want to modify.
  --band_width.size
    required    integer    body    Bandwidth range. Unit: Mbit/s
  --is_auto_pay
    optional    integer    body    -
```

## Examples

```bash
hcloud CSS UpdatePublicBandWidth/v1 --cli-profile=profileName --project_id=value --cluster_id=value --band_width.size=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# CreateSubnetBandwidthChangeOrder

Places an order on changing the bandwidth of yearly/monthly Workspace.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/bandwidths/{{bandwidth_id}}/periodic/change/order`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_id
    required    string    path    Workspace bandwidth ID.
  --bandwidth_size
    required    string    body    Workspace bandwidth to be changed.
  --bandwidth_name
    optional    string    body    Workspace bandwidth name.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --extend_param.is_auto_pay
    optional    string    body    Whether to automatically pay. **true**: yes; **false** (default value): no
```

## Examples

1. Run `hcloud Workspace CreateSubnetBandwidthChangeOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateSubnetBandwidthChangeOrder --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bandwidth_name": "value",
    "bandwidth_size": "value",
    "enterprise_project_id": "value",
    "extend_param": {
      "is_auto_pay": "value"
    }
  },
  "path": {
    "bandwidth_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateSubnetBandwidthChangeOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID, which is returned when an order is successfully placed.
  job_id
    string    Job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

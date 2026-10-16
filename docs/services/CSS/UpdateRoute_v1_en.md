# UpdateRoute

This interface is used to update cluster routing.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/route`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the cluster ID to be operated on.
  --configkey
    required    string    body    Routing IP address, the server IP where the public source data is located. It cannot start with 0.
  --configtype
    required    string    body    Operation type. add_ip is for adding cluster routes, and del_ip is for deleting cluster routes.
  --configvalue
    required    string    body    Routing subnet mask. If the IP address above is 16 bits, the subnet mask can be filled in as 255.255.0.0; if it is 24 bits, the subnet mask should be filled in as 255.255.255.0.
```

## Examples

1. Run `hcloud CSS UpdateRoute/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateRoute/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "configkey": "value",
    "configtype": "value",
    "configvalue": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateRoute/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

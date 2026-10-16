# EnableOrDisableElb

This interface enables or disables the load balancer for the cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/loadbalancers/es-switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the cluster ID to be modified.
  --enable
    required    boolean    body    Turn on or off the ES load balancer.
    - true：Turn on.
    - false：Turn off.
  --agency
    optional    string    body    Name of the entrusted entity.
  --elb_id
    optional    string    body    Load balancer ID.
  --type
    optional    string    body    Load balancer type. When used in an observable cluster: this parameter does not need to be configured.
```

## Examples

1. Run `hcloud CSS EnableOrDisableElb/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS EnableOrDisableElb/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency": "value",
    "elb_id": "value",
    "enable": true,
    "type": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS EnableOrDisableElb/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  elb_id
    string    Load balancer ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

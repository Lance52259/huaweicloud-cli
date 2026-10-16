# QueryVmNoVncInfo

Logging in to an ECS in noVNC Mode.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/novnc-access-info`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --server_id
    required    string    path    Indicates the ECS ID.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --cluster_id
    optional    string    query    Indicates the cluster ID.
```

## Examples

1. Run `hcloud ManageOneSCHCS QueryVmNoVncInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS QueryVmNoVncInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "server_id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "cluster_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS QueryVmNoVncInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vnc_acess_info_resp": {
    "url": "https://192.168.123.123:123/vnc_auto.html?token=123-123-123-8431-123\u0026type=fusioncompute"
  }
}
```

## Common Error Codes

No built-in error code data for this service.

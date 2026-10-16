# UpdateInstanceIpRule

Updating Instance Ip Transfer Rule

- Service: AAD (AAD)
- API Version: v1
- Request: `PUT /v1/aad/instances/{{instance_id}}/{{ip}}/rules/{{rule_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --instance_id
    required    string    path    instance id
  --ip
    required    string    path    ip
  --rule_id
    required    string    path    rule id
  --forward_port
    optional    integer    body    forwarding port
  --forward_protocol
    optional    string    body    forwarding protocol
  --source_ip
    optional    string    body    real server ip
  --source_port
    optional    integer    body    real server port
```

## Examples

1. Run `hcloud AAD UpdateInstanceIpRule/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD UpdateInstanceIpRule/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "forward_port": 1,
    "forward_protocol": "value",
    "source_ip": "value",
    "source_port": 1
  },
  "path": {
    "instance_id": "value",
    "ip": "value",
    "rule_id": "value"
  }
}
```

```bash
hcloud AAD UpdateInstanceIpRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

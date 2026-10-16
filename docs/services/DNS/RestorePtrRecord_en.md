# RestorePtrRecord

This API is used to restore the PTR record of an EIP to the default value.

- Service: DNS (DNS)
- API Version: v2
- Request: `PATCH 03 /v2/reverse/floatingips/{{region}}:{{floatingip_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --floatingip_id
    required    string    path    EIP ID.
  --region
    required    string    path    Region of the zone.
  --ptrdname
    required    object    body    The zone of the PTR record. Set it to **null**.
```

## Examples

1. Run `hcloud DNS RestorePtrRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS RestorePtrRecord --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ptrdname": "value"
  },
  "path": {
    "floatingip_id": "value",
    "region": "value"
  }
}
```

```bash
hcloud DNS RestorePtrRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

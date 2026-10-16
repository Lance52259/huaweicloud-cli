# ListSaleCycles

This API is used to query available sales cycles.

- Service: CloudPond (CloudPond)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/sale-cycles`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --zone_code
    optional    string    query    Area code
```

## Examples

```bash
hcloud CloudPond ListSaleCycles/v2 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sale_cycles
    array    -
  sale_cycles.pay_mode
    string    -
  sale_cycles.period_num
    array    Sales cycle information.
  sale_cycles.period_type
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sale_cycles": [
    {
      "pay_mode": "FULL",
      "period_num": [
        0
      ],
      "period_type": "year"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

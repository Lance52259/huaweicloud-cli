# ShowMeterUnit

Query metering unit information.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/metering-unit`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Language information.
  --domain_id
    required    string    query    Tenant ID.
  --unit_name
    optional    string    query    Name of a metering unit.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowMeterUnit --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "meter_units": [
    {
      "condition": null,
      "domain_id": "eed1a6f5659e488cabc3af267667cb3a",
      "id": "d1a60eef-a35d-4967-a5da-1a29d9b8c014",
      "sort_no": 3,
      "unit_name": "test",
      "upper_id": "b51be9c8-1f84-4e9f-957a-3224db58ebfe"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.

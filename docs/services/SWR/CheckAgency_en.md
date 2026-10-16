# CheckAgency

Check if you have authorized SWR to invoke CCE and CCI through the trigger function. This API is called by the console, and you do not need to call it.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/agency`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud SWR CheckAgency --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain_id
    string    Domain ID
  is_agency
    boolean    Whether the agency has been created
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_id": "test",
  "is_agency": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

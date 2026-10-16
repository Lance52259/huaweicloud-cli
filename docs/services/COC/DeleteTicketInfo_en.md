# DeleteTicketInfo

delete change ticket

- Service: COC (COC)
- API Version: v1
- Request: `DELETE /v1/{{ticket_type}}/tickets/{{ticket_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ticket_id
    required    string    path    ticket id
  --ticket_type
    required    string    path    ticket type
```

## Examples

```bash
hcloud COC DeleteTicketInfo --cli-profile=profileName --ticket_id=value --ticket_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "GOM.00000000",
  "error_msg": null,
  "provider_code": 49
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "COC.00067003",
  "error_msg": "Ticket does not exist.",
  "provider_code": 49
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

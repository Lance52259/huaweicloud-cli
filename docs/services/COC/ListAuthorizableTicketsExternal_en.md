# ListAuthorizableTicketsExternal

Querying the List of COCs That Can Be Authorized（Change Request No, Event No, War Room, and Alarm）

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/external/list/authorizable-tickets`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --request_params.[N].scope_id
    optional    string    body    Specifies the scope ID, which is generally the region ID.
  --request_params.[N].target_id
    optional    string    body    target ID, which is generally an application ID.
  --request_params.[N].type
    optional    string    body    type of the authorization order.
```

## Examples

```bash
hcloud COC ListAuthorizableTicketsExternal --cli-profile=profileName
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
  data.[N]
    array<object>    Entitlement Order Information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "begin_time": "string",
      "end_time": "string",
      "level": "string",
      "owner": [
        "user123"
      ],
      "scope_id": "string",
      "status": "open",
      "target_id": "string",
      "ticket_id": "string",
      "ticket_type": "CHANGE",
      "title": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

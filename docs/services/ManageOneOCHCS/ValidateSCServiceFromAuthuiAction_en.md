# ValidateSCServiceFromAuthuiAction

Verify Ticket.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://{endpoint}/authui/serviceValidate.action?service=XXX&ticket=XXX"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /authui/serviceValidate.action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --service
    required    string    query    Service URL for Document Access.
  --ticket
    required    string    query    Ticket.
```

## Examples

```bash
hcloud ManageOneOCHCS ValidateSCServiceFromAuthuiAction --cli-profile=profileName --service=value --ticket=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.

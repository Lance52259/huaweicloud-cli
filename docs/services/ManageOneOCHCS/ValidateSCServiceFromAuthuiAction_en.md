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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.

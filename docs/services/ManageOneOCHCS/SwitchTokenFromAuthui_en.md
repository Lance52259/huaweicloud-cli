# SwitchTokenFromAuthui

Switch Token.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/authui/token"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /authui/token`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ticket
    required    string    query    Ticket.
  --xrole
    required    string    query    User id.
  --projectName
    optional    string    query    Project name.
```

## Examples

```bash
hcloud ManageOneOCHCS SwitchTokenFromAuthui --cli-profile=profileName --ticket=value --xrole=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.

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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.

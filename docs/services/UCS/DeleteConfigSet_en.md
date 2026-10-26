# DeleteConfigSet

This API is used to delete a configuration set, not the repository source.

- Service: UCS (UCS)
- API Version: v1
- Request: `DELETE /v1/configsets/{{configsetid}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --configsetid
    required    string    path    Configuration set ID
```

## Examples

```bash
hcloud UCS DeleteConfigSet --cli-profile=profileName --configsetid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

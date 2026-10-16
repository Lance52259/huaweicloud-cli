# ShowApiVersion

query specified API version information

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /das/{{version}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --version
    required    string    path    API version
```

## Examples

```bash
hcloud DAS ShowApiVersion --cli-profile=profileName --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version.id
    string    API version, for example, **v3**
  version.status
    string    Version status. **CURRENT**: indicates a widely used version. **SUPPORTED**: indicates an old version that is still supported.
     **DEPRECATED**: indicates a deprecated version which may be deleted later.
  version.updated
    string    Version release time. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the Coordinated Universal Time (UTC).
  version.version
    string    API microversion. If the APIs do not support microversions, the value is left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

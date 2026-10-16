# CreateSecret

Generate a temporary login command using the value of **X-Swr-Dockerlogin** in the response header and the value of **host** in the response body.

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/manage/utils/secret`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --projectname
    optional    string    query    Project name. The default value is the region name, for example, **cn-north-1**.
```

## Examples

```bash
hcloud SWR CreateSecret --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  auths.{*}.auth
    string    Base64-encoded authentication information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auths": {
    "swr.xxx": {
      "auth": "Y24tbm9ydGg******hhMTgzMGVmN2RhZjJm"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

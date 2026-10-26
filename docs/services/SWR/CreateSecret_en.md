# CreateSecret

Generate a temporary login command using the value of **X-Swr-Dockerlogin** in the response header and the value of **host** in the response body.

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/manage/utils/secret`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --projectname
    optional    string    query    Project name. The default value is the region name, for example, **cn-north-1**.
```

## Examples

```bash
hcloud SWR CreateSecret --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

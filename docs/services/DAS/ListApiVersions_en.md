# ListApiVersions

This API is used to query API versions.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /das`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud DAS ListApiVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    API version, for example, **v3**
  versions.[N].status
    string    Version status. **CURRENT**: indicates a widely used version. **SUPPORTED**: indicates an old version that is still supported.
     **DEPRECATED**: indicates a deprecated version which may be deleted later.
  versions.[N].updated
    string    Version release time. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the Coordinated Universal Time (UTC).
  versions.[N].version
    string    API microversion. If the APIs do not support microversions, the value is left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v3",
      "status": "CURRENT",
      "updated": "2021-01-15T12:00:00Z",
      "version": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

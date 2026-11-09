# ListApiVersion

This API is used to query API versions.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud DDM ListApiVersion --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    API version, for example, v1 or v3.
  versions.[N].links.[N].href
    string    URL of the API.
  versions.[N].links.[N].rel
    string    Its value is "self", indicating that **href** is a local link.
  versions.[N].status
    string    Version status
    **CURRENT**: indicates that the version is recommended.
    **SUPPORTED**，indicates an old version that is still supported.
    **DEPRECATED**: indicates a deprecated version which may be deleted later.
  versions.[N].updated
    string    Version update time.
    The format is "yyyy-mm-dd Thh:mm:ssZ".
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the Coordinated Universal Time (UTC).
  versions.[N].version
    string    If the API version supports microversions, set this parameter to the latest microversion. If the API version does not support microversions, leave this parameter blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v3",
      "links": [],
      "status": "CURRENT",
      "updated": "2019-01-15T12:00:00Z"
    },
    {
      "id": "v1",
      "links": [],
      "status": "DEPRECATED",
      "updated": "2017-02-07T17:34:02Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

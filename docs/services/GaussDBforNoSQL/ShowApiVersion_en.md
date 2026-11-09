# ShowApiVersion

This API is used to query the specified API version.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /{{version}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --version
    required    string    path    API version
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowApiVersion --cli-profile=profileName --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  version.id
    string    Indicates the API version.
  version.links.[N].href
    string    Indicates the API URL and the value is "".
  version.links.[N].rel
    string    Its value is self, indicating that URL is a local link.
  version.min_version
    string    Indicates the minimum API version.
  version.status
    string    Indicates the version status.
    CURRENT indicates that the version has been released.
  version.updated
    string    Indicates the version update time.
    The format is yyyy-mm-ddThh:mm:ssZ.T is the separator between the calendar and the hourly notation of time. Z indicates the UTC.
  version.version
    string    Indicates the subversion of the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version": {
    "id": "v3",
    "links": [],
    "min_version": "",
    "status": "CURRENT",
    "updated": "2017-02-07T17:34:02Z",
    "version": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

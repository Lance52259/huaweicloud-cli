# CheckVersion

This API is used to obtain the API version of a given version ID.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /{{version}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --version
    required    string    path    Version.
```

## Examples

```bash
hcloud ROMA CheckVersion --cli-profile=profileName --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  version.id
    string    API version ID, for example, v1.
  version.links.[N].href
    string    URL for this usage.
  version.links.[N].rel
    string    Usage.
  version.min_version
    string    Minimum microversion of the API. This parameter is left blank if the microversion is not supported.
  version.status
    string    API version status.
     - The options are as follows:
     - **CURRENT**: recommended version.
     - **SUPPORTED**: an old version that is still supported.
     - **DEPRECATED**: deprecated version, which may be deleted later.
  version.updated
    number    UTC time when the API version was released.
  version.version
    string    Maximum microversion of the API. This parameter is left blank if the microversion is not supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version": {
    "id": "v2",
    "links": [
      {
        "href": "https://roma.example.com/v2",
        "rel": "self"
      }
    ],
    "min_version": "",
    "status": "CURRENT",
    "updated": "2020-06-28T12:20:21Z",
    "version": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

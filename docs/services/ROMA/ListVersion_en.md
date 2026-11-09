# ListVersion

This API is used to obtain service API versions. No authentication is required.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud ROMA ListVersion --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    API version ID, for example, v1.
  versions.[N].links.[N].href
    string    URL for this usage.
  versions.[N].links.[N].rel
    string    Usage.
  versions.[N].min_version
    string    Minimum microversion of the API. This parameter is left blank if the microversion is not supported.
  versions.[N].status
    string    API version status.
     - The options are as follows:
     - **CURRENT**: recommended version.
     - **SUPPORTED**: an old version that is still supported.
     - **DEPRECATED**: deprecated version, which may be deleted later.
  versions.[N].updated
    number    UTC time when the API version was released.
  versions.[N].version
    string    Maximum microversion of the API. This parameter is left blank if the microversion is not supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "links": null,
      "min_version": ""
    },
    {
      "href": "https://roma.example.com/v1",
      "id": "v1",
      "links": [
        {
          "href": "https://roma.example.com/v2",
          "id": "v2",
          "rel": "self",
          "status": "CURRENT",
          "updated": "2020-06-28T12:20:21Z",
          "version": ""
        }
      ],
      "min_version": "",
      "rel": "self",
      "status": "SUPPORTED",
      "updated": "2018-06-28T12:20:21Z",
      "version": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListApiVersions

This API is used to query all API versions of OMS.

- Service: OMS (OMS)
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
hcloud OMS ListApiVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    The API version, for example, **v1**.
  versions.[N].links.[N].href
    string    The link address.
  versions.[N].links.[N].rel
    string    Its value is **self**, indicating that **href** is a local link.
  versions.[N].status
    string    The version status.
    **CURRENT**: indicates a widely used version.
    **SUPPORTED**: indicates an earlier version which is still supported.
    **DEPRECATED**: indicates a deprecated version which may be deleted later.
  versions.[N].updated
    string    The time when the version is updated. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time.
    **Z** indicates the Coordinated Universal Time (UTC).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v1",
      "links": [
        {
          "href": "https://oms.cn-north-1.myhuaweicloud.com/v1/",
          "rel": "self"
        }
      ],
      "status": "SUPPORTED",
      "updated": "2020-01-01T12:00:00Z"
    },
    {
      "id": "v1",
      "links": [
        {
          "href": "https://oms.cn-north-1.myhuaweicloud.com/v2/",
          "rel": "self"
        }
      ],
      "status": "SUPPORTED",
      "updated": "2020-01-01T12:00:00Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

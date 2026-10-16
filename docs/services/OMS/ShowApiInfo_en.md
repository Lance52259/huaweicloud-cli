# ShowApiInfo

This API is used to query a specified API version of OMS.

- Service: OMS (OMS)
- API Version: v2
- Request: `GET /{{version}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --version
    required    string    path    The version information.
```

## Examples

```bash
hcloud OMS ShowApiInfo --cli-profile=profileName --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    The API version, for example, **v1**.
  links.[N].href
    string    The link address.
  links.[N].rel
    string    Its value is **self**, indicating that **href** is a local link.
  status
    string    The version status.
    **CURRENT**: indicates a widely used version.
    **SUPPORTED**: indicates an earlier version which is still supported.
    **DEPRECATED**: indicates a deprecated version which may be deleted later.
  updated
    string    The time when the version is updated. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time.
    **Z** indicates the Coordinated Universal Time (UTC).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "v2",
  "links": [
    {
      "href": "https://oms.cn-north-1.myhuaweicloud.com/v1/",
      "rel": "self"
    }
  ],
  "status": "SUPPORTED",
  "updated": "2020-04-01T12:00:00Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

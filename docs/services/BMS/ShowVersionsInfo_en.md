# ShowVersionsInfo

This API is used to query all available API versions of the BMS service.

- Service: BMS (BMS)
- API Version: v1
- Request: `GET /`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud BMS ShowVersionsInfo --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    Specifies the API version ID.
  versions.[N].links.[N].href
    string    Specifies the API URL.
  versions.[N].links.[N].rel
    string    Specifies the API URL dependency.
  versions.[N].min_version
    string    Specifies the earliest micro API version that is supported.
  versions.[N].status
    string    Specifies the API version status. CURRENT: indicates a primary version. SUPPORTED: indicates an earlier version which is still supported. DEPRECATED: indicates a deprecated version which may be deleted later.
  versions.[N].version
    string    Specifies the latest micro API version that is supported.
  versions.[N].updated
    string    Specifies the release date of an API version.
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
          "href": "http://bms.cn-north-1.myhuaweicloud.com/v1/",
          "rel": "self"
        }
      ],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2018-09-30T00:00:00Z",
      "version": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

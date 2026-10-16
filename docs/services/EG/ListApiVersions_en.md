# ListApiVersions

This API is used to obtain the list of API versions supported by the service.

- Service: EG (EG)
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
hcloud EG ListApiVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    Version number, for example, v1
  versions.[N].links.[N].href
    string    href property.
  versions.[N].links.[N].rel
    string    rel property.
  versions.[N].version
    string    If the APIs of the given version support micro-versions, set this parameter to the supported maximum micro-version. If not, leave this parameter blank.
  versions.[N].min_version
    string    If the APIs of the given version support micro-versions, set this parameter to the supported minimum micro-version. If not, leave this parameter blank.
  versions.[N].status
    string    Version status, which can be CURRENT (recommended), SUPPORTED (earlier version that is still supported), or DEPRECATED (deprecated version, which may be deleted later).
  versions.[N].updated
    string    UTC time when the version is released.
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
          "href": "https://eg.cn-north-4.myhuaweicloud.com/v1",
          "rel": "self"
        }
      ],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2022-04-19T12:20:10Z",
      "version": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

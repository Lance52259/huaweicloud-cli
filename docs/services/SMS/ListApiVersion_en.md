# ListApiVersion

This API is used to list SMS API versions.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud SMS ListApiVersion --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    The API version.
  versions.[N].links.[N].href
    string    The API URL.
  versions.[N].links.[N].rel
    string    Its value is **self**, indicating that **href** is a local link.
  versions.[N].status
    string    The version status. **SUPPORTED** indicates that the version is supported.
  versions.[N].updated
    string    The time when the version was updated. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the Coordinated Universal Time (UTC). For example, 2018-09-30T00:00:00Z
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v3",
      "links": [
        {
          "href": "https://{endpoint}/",
          "rel": "self"
        }
      ],
      "status": "SUPPORTED",
      "updated": "2020-09-02T17:50:00Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

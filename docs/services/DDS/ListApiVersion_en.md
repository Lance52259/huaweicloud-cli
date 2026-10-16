# ListApiVersion

This API is used to query the currently supported API version list.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud DDS ListApiVersion --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    Indicates the API version.
  versions.[N].links.[N].href
    string    Indicates the API URL and the value is "".
  versions.[N].links.[N].rel
    string    Its value is self, indicating that URL is a local link.
  versions.[N].status
    string    Indicates the version status.
    The value CURRENT indicates that the version has been released.
  versions.[N].version
    string    Indicates the subversion of the API version.
  versions.[N].min_version
    string    Indicates the minimum API version.
  versions.[N].updated
    string    Indicates the version update time.
    The format is yyyy-mm-ddThh:mm:ssZ.
    T is the separator between the calendar and the hourly notation of time. Z indicates the UTC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v3",
      "links": [],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2017-02-07T17:34:02Z",
      "version": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

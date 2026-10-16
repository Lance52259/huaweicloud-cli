# ListVersions

This API is used to list all SMN API versions.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud SMN ListVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    Specifies the version ID, for example, v2.
  versions.[N].min_version
    string    Specifies the microversion. If the API supports microversions, the system returns the supported minimum microversion. If no, the system returns an empty value.
  versions.[N].status
    string    Specifies the version status.
    
    CURRENT: The version is the primary version.
    
    SUPPORTED: The version is an earlier version, but it is still supported.
    
    DEPRECATED: The version is a deprecated version, which may be deleted later.
  versions.[N].updated
    string    Specifies the version release time, which must be a UTC time. For example, the release time of v2 is 2014-06-28T12:20:21Z.
  versions.[N].version
    string    Specifies the microversion. If the API supports microversions, the system returns the supported minimum microversion. If no, the system returns an empty value.
  versions.[N].links.[N].href
    string    Specifies the corresponding shortcut link.
  versions.[N].links.[N].rel
    string    Specifies the shortcut link marker name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v2",
      "links": [
        {
          "href": "https://127.0.0.1/v2/",
          "rel": "self"
        }
      ],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2018-09-19T00:00:00Z",
      "version": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

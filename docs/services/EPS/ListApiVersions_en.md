# ListApiVersions

This API is used to query the versions of EPS APIs.

- Service: EPS (EPS)
- API Version: v1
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
hcloud EPS ListApiVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    Version ID, for example, v1.0.
  versions.[N].links.[N].href
    string    API URL.
  versions.[N].links.[N].rel
    string    self.
  versions.[N].version
    string    If the APIs of this version support microversions, the supported maximum microversion is returned. If microversions are not supported, no information is returned.
  versions.[N].status
    string    Version status. The options are as follows:
    CURRENT: indicates a primary version.
    SUPPORTED: indicates an old version that is still supported.
    DEPRECATED: indicates a deprecated version that may be deleted later.
  versions.[N].updated
    string    Version release time, which is a UTC time. For example, the release time of v1.0 is 2016-12-09T00:00:00Z.
  versions.[N].min_version
    string    If the APIs of this version support microversions, the supported minimum microversion is returned. If microversions are not supported, no information is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v1.0",
      "links": [
        {
          "href": "https://API URL/v1.0",
          "rel": "self"
        }
      ],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2016-12-09T00:00:00Z",
      "version": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowApiVersion

This API is used to query details about a specified TMS API version. 

- Service: TMS (TMS)
- API Version: v1
- Request: `GET /{{api_version}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --api_version
    required    string    path    Specifies the API version.
```

## Examples

```bash
hcloud TMS ShowApiVersion --cli-profile=profileName --api_version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version.id
    string    Specifies the version ID, for example, v1.0.
  version.links.[N].href
    string    Specifies the API URL.
  version.links.[N].rel
    string    self
  version.version
    string    If the APIs of this version support microversions, the supported latest microversion is returned. If microversions are not supported, no information is returned.
  version.status
    string    Specifies the version status. The options are as follows:
    CURRENT: widely used version
    SUPPORTED: earlier version which is still supported
    DEPRECATED: deprecated version which may be deleted later
  version.updated
    string    Specifies the version release time, which is a UTC time. For example, the release time of v1.0 is 2016-12-09T00:00:00Z.
  version.min_version
    string    If the APIs of this version support microversions, the supported earliest microversion is returned. If microversions are not supported, no information is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version": {
    "id": "v1.0",
    "links": [
      {
        "href": "https://{Endpoint}/v1.0",
        "rel": "self"
      }
    ],
    "min_version": "",
    "status": "CURRENT",
    "updated": "2016-12-09T00:00:00Z",
    "version": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

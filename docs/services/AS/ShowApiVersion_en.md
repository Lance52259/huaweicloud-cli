# ShowApiVersion

This interface is used to query a specified API version of the AS service.

- Service: AS (AS)
- API Version: v1
- Request: `GET /{{api_version}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --api_version
    required    string    path    Specifies the ID of the AS API version.
```

## Examples

```bash
hcloud AS ShowApiVersion --cli-profile=profileName --api_version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version.id
    string    Specifies the API version ID.
  version.links.[N].href
    string    Specifies the API Uniform Resource Locator (URL).
  version.links.[N].rel
    string    Specifies the API URL dependency.
  version.min_version
    string    Specifies the earliest supported API version number.
  version.status
    string    Specifies the API version status.
    
    CURRENT: indicates a primary version.
    SUPPORTED: indicates an earlier version which is still supported.
    DEPRECATED: indicates a deprecated version which may be deleted later.
  version.update
    string    Specifies the release date of an API version.
  version.version
    string    Specifies the latest supported API version number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version": {
    "id": "v1",
    "links": [
      {
        "href": "https://as.XXX.mycloud.com/autoscaling-api/v1/",
        "rel": "self"
      }
    ],
    "min_version": "",
    "status": "CURRENT",
    "updated": "2016-06-30T00:00:00Z",
    "version": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

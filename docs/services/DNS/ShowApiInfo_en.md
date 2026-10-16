# ShowApiInfo

This API is used to query a specific DNS API version.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /{{version}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --version
    required    string    path    **Definition**
    Version to be queried
    **Constraints**
    N/A
    **Range**
    **v2**
    **Default Value**
    N/A
```

## Examples

```bash
hcloud DNS ShowApiInfo --cli-profile=profileName --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version.id
    string    **Definition**
    Version
    **Range**
    **v2**
  version.status
    string    **Definition**
    Version status
    **Range**
    - **CURRENT**: This version is a primary version.
    - **SUPPORTED**: This version is an earlier version that is still supported.
    - **DEPRECATED**: The version is a deprecated version, which may be deleted later.
  version.links.[N].href
    string    **Definition**
    Shortcut link
    **Range**
    N/A
  version.links.[N].rel
    string    **Definition**
    Shortcut link marker name
    **Range**
    N/A
  version.updated
    string    **Definition**
    Version release time
    **Range**
    N/A
  version.version
    string    **Definition**
    Maximum micro-version number
    **Range**
    If the APIs do not support micro-versions, you need to leave the parameter blank.
  version.min_version
    string    **Definition**
    Minimum micro-version number
    **Range**
    If the APIs do not support micro-versions, you need to leave the parameter blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version": {
    "id": "v2",
    "links": [
      {
        "href": "https://Endpoint/v2/",
        "rel": "self"
      }
    ],
    "min_version": "",
    "status": "CURRENT",
    "updated": "2018-09-18T00:00:00Z",
    "version": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

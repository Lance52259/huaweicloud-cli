# ListApiVersions

This API is used to query all API versions supported by the DNS service.

- Service: DNS (DNS)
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
hcloud DNS ListApiVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.values.[N].status
    string    **Definition**
    Version status
    **Range**
    - **CURRENT**: This version is a primary version.
    - **SUPPORTED**: This version is an earlier version that is still supported.
    - **DEPRECATED**: The version is a deprecated version, which may be deleted later.
  versions.values.[N].id
    string    **Definition**
    Version
    **Range**
    **v2**
  versions.values.[N].links.[N].href
    string    **Definition**
    Shortcut link
    **Range**
    N/A
  versions.values.[N].links.[N].rel
    string    **Definition**
    Shortcut link marker name
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": {
    "values": [
      {
        "id": "v2",
        "links": [
          {
            "href": "https://Endpoint/v2",
            "rel": "self"
          }
        ],
        "status": "CURRENT"
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

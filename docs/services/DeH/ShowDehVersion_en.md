# ShowDehVersion

This API is used to query a specified API version.

- Service: DeH (DeH)
- API Version: v1
- Request: `GET /{{api_version}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --api_version
    required    string    path    -
```

## Examples

```bash
hcloud DeH ShowDehVersion --cli-profile=profileName --api_version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version.id
    string    -
  version.links.[N].href
    string    -
  version.links.[N].rel
    string    -
  version.min_version
    string    -
  version.status
    string    -
  version.updated
    string    -
  version.version
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version": {
    "id": "v1.0",
    "links": [
      {
        "href": "https//deh.dc1.domainname.com/v1.0/",
        "rel": "self"
      }
    ],
    "min_version": "",
    "status": "SUPPORTED",
    "updated": "2016-12-01T11:33:21Z",
    "version": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

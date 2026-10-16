# ListVersion

This API is used to obtain the details of the versions.

- Service: DSS (DSS)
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
hcloud DSS ListVersion --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    The version ID.
  versions.[N].links.rel
    string    The link description.
  versions.[N].links.href
    string    The version query link.
  versions.[N].status
    string    The version status.
  versions.[N].updated
    string    The version release time.
  versions.[N].version
    string    The maximum microversion. If there is no microversion, this parameter is left blank.
  versions.[N].min_version
    string    The minimum microversion. If there is no microversion, this parameter is left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v1",
      "links": {
        "href": "https://dss.br-iaas-odin1.huaweicloud.com/v1",
        "rel": "self"
      },
      "min_version": "",
      "status": "CURRENT",
      "updated": "2017-11-30T00:00:00Z",
      "version": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListDehVersions

This API is used to query all API versions available to the DeH service.

- Service: DeH (DeH)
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
hcloud DeH ListDehVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    -
  versions.[N].links.[N].href
    string    -
  versions.[N].links.[N].rel
    string    -
  versions.[N].min_version
    string    -
  versions.[N].status
    string    -
  versions.[N].updated
    string    -
  versions.[N].version
    string    -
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
          "href": "https://deh.dc1.domainname.com/v1.0/",
          "rel": "self"
        }
      ],
      "min_version": "",
      "status": "SUPPORTED",
      "updated": "2016-12-01T11:33:21Z",
      "version": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

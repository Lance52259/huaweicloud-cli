# ShowVersion

This API is used to query information of an API version.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /{{version}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --version
    required    string    path    API version to be queried
                The value can be **v1**, **v2**, or **v3**.
```

## Examples

```bash
hcloud EVS ShowVersion --cli-profile=profileName --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    The API version ID.
  versions.[N].links.[N].href
    string    Corresponding shortcut link.
  versions.[N].links.[N].rel
    string    Shortcut link marker name.
  versions.[N].media-types.[N].base
    string    The text type.
  versions.[N].media-types.[N].type
    string    The return type.
  versions.[N].min_version
    string    The minimum API version.
  versions.[N].status
    string    The API version status.
  versions.[N].updated
    string    The last time when the API version was updated.
  versions.[N].version
    string    The API version number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v2.0",
      "links": [
        {
          "href": "http://docs.openstack.org/",
          "rel": "describedby",
          "type": "text/html"
        },
        {
          "href": "https://evs.localdomain.com/v2",
          "rel": "self"
        }
      ],
      "media-types": [
        {
          "base": "application/json",
          "type": "application/vnd.openstack.volume+json;version=1"
        },
        {
          "base": "application/xml",
          "type": "application/vnd.openstack.volume+xml;version=1"
        }
      ],
      "min_version": "",
      "status": "SUPPORTED",
      "updated": "2014-06-28T12:20:21Z",
      "version": ""
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "string",
    "message": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListVersions

This API is used to query API versions, such as version compatibility and domain name information of APIs.

- Service: IMS (IMS)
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
hcloud IMS ListVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].status
    string    Specifies the API status.
  versions.[N].id
    string    Specifies the API ID.
  versions.[N].links.[N].href
    string    Specifies the domain name.
  versions.[N].links.[N].rel
    string    Specifies the domain name description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v2.2",
      "links": [
        {
          "href": "https://image.az1.dc1.domainname.com/v2/",
          "rel": "self"
        }
      ],
      "status": "CURRENT"
    },
    {
      "id": "v2.1",
      "links": [
        {
          "href": "https://image.az1.dc1.domainname.com/v2/",
          "rel": "self"
        }
      ],
      "status": "SUPPORTED"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

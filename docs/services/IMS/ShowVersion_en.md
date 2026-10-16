# ShowVersion

This API is used to query a specified API version, such as version compatibility and domain name information of an API.

- Service: IMS (IMS)
- API Version: v2
- Request: `GET /{{api_version}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --api_version
    required    string    path    Specifies the API version, for example v2.0.
```

## Examples

```bash
hcloud IMS ShowVersion --cli-profile=profileName --api_version=value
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
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

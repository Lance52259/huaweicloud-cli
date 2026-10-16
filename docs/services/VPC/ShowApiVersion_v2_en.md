# ShowApiVersion

This API is used to query the version of a specified API. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /{{api_version}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --api_version
    required    string    path    Version, for example, v2.0
```

## Examples

```bash
hcloud VPC ShowApiVersion/v2 --cli-profile=profileName --api_version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].name
    string    Resource name.
  resources.[N].collection
    string    Names of resources.
  resources.[N].links.[N].href
    string    API link
  resources.[N].links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "collection": "subnets",
      "links": [
        {
          "href": "https://vpc.systems.com/v2.0/subnets",
          "rel": "self"
        }
      ],
      "name": "subnet"
    },
    {
      "collection": "networks",
      "links": [
        {
          "href": "https://vpc.systems.com/v2.0/networks",
          "rel": "self"
        }
      ],
      "name": "network"
    },
    {
      "collection": "ports",
      "links": [
        {
          "href": "https://vpc.systems.com/v2.0/ports",
          "rel": "self"
        }
      ],
      "name": "port"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

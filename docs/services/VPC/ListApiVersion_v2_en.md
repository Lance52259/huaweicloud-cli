# ListApiVersion

This API is used to query all available versions of a native OpenStack API. 

- Service: VPC (VPC)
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
hcloud VPC ListApiVersion/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].status
    string    API version status. Possible values are as follows:
     - CURRENT
     - STABLE
     - DEPRECATED
  versions.[N].id
    string    API version
  versions.[N].links.[N].href
    string    API link
  versions.[N].links.[N].rel
    string    Relationship between the API link and the API version.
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
          "href": "https://vpc.cn-north-1.myhuaweicloud.com/v2.0",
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

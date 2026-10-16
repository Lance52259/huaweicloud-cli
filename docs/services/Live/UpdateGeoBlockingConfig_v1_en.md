# UpdateGeoBlockingConfig

Modifies supported areas of a streaming domain name to allow access from the selected areas.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/domain/geo-blocking`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory for AK/SK authentication.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --play_domain
    required    string    query    Streaming domain name.
  --app
    required    string    body    Application name.
  --area_whitelist.[N]
    optional    array<string>    body    List of supported areas. An empty list indicates no restriction.
    The values of all region codes, except that of China, contain two uppercase letters. For the code format, see ISO 3166-1alpha-2
    (https://www.iso.org/obp/ui/#search/code/).
    
    Some options are as follows:
    - **CN-IN**: Chinese mainland
    - **CN-HK**: Hong Kong (China)
    - **CN-MO**: Macao (China)
    - **CN-TW**: Taiwan (China)
    - **BR**: Brazil
```

## Examples

1. Run `hcloud Live UpdateGeoBlockingConfig/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live UpdateGeoBlockingConfig/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app": "value",
    "area_whitelist": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "play_domain": "value"
  }
}
```

```bash
hcloud Live UpdateGeoBlockingConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

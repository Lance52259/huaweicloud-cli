# ModifyEndpointRegion

Modify the association between regions and endpoints.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"address": "127.0.0.1","port": 9595}" -X PUT "https://{endpoint}/silvan/rest/v1.0/endpoints/ecs/regions/cn-global-1"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /silvan/rest/v1.0/endpoints/{{endpoint_id}}/regions/{{region_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --endpoint_id
    required    string    path    Indicates the ID defined by a service, for example, nova or cinder, consisting of upper and lowercase English characters, numbers, and "-", with a length ranging from 1 to 255.
  --region_id
    required    string    path    Indicates the region ID, for example, cn-west-xian, consisting of upper and lowercase English characters, numbers, and "-", with a length ranging from 0 to 50.
  --address
    required    string    body    Endpoint Address, consisting of uppercase and lowercase English characters, numbers, "-", ".", the length range is 1~255
  --port
    required    integer    body    The port of endpoint address
  --authConfig
    optional    string    body    Supported token types: PKIToken: International PKIToken, STSTokenSign: STSToken, PKITokenSMS: national secret PKIToken, PKITokenSMSCompatible: national secret/international PKIToken
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyEndpointRegion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyEndpointRegion --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "address": "value",
    "authConfig": "value",
    "port": 1
  },
  "path": {
    "endpoint_id": "value",
    "region_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyEndpointRegion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate": "success"
}
```

## Common Error Codes

No built-in error code data for this service.

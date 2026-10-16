# ListRegionByEndpoint

Query the associations between regions and endpoints in batches.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/endpoints/{{endpoint_id}}/regions`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --endpoint_id
    required    string    path    Endpoint Id, consisting of upper and lowercase English characters, numbers, and "-", with a length ranging from 1 to 255
  --auth_mode
    optional    boolean    query    Specifies whether to return the authConfig field. authConfig is returned if auth_mode is true, but not otherwise
```

## Examples

```bash
hcloud ManageOneSCHCS ListRegionByEndpoint --cli-profile=profileName --endpoint_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "regionEndpoints": [
    {
      "address": "xx.xx.xx.xx",
      "authConfig": "PKIToken",
      "endpointId": "nova",
      "port": 8443,
      "regionId": "cn-east-sd",
      "seqId": 1
    },
    {
      "address": "xx.xx.xx.xx",
      "authConfig": "PKITokenSMSCompatible",
      "endpointId": "cinder",
      "port": 7665,
      "regionId": "cn-west-hn",
      "seqId": 2
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.

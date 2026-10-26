# ShowEndpointRegion

Query the association between regions and endpoints.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/endpoints/ecs/regions/cn-global-1"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/endpoints/{{endpoint_id}}/regions/{{region_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --endpoint_id
    required    string    path    Indicates the ID defined by a service, for example, nova or cinder.
  --region_id
    required    string    path    Region Id
```

## Examples

```bash
hcloud ManageOneSCHCS ShowEndpointRegion --cli-profile=profileName --endpoint_id=value --region_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "address": "xx.xx.xx.xx",
  "authConfig": "PKIToken",
  "endpointId": "ecs",
  "port": 9595,
  "regionId": "cn-global",
  "seqId": 47515627856124
}
```

## Common Error Codes

No built-in error code data for this service.

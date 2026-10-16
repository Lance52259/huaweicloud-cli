# ShowSilvanEndpointDetail

Query endpoint details based on endpoint seq_id.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/endpoints/{seq_id}"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/endpoints/{{seq_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --seq_id
    required    integer    path    The seq_id of the endpoint to be queried
```

## Examples

```bash
hcloud ManageOneSCHCS ShowSilvanEndpointDetail --cli-profile=profileName --seq_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active": true,
  "catalog": "Compute",
  "catalogId": 1,
  "catalogOrder": 1,
  "created": "2016-05-31 16:01:11",
  "defaultOpen": false,
  "description": "Elastic Cloud Server",
  "domainType": "BR",
  "endpoint": "https://{endpoint}/ecm/#/ecs/manager/vmList",
  "id": "ecm",
  "lastModified": "2016-05-31 16:01:11",
  "links": [
    {
      "domainType": "BR",
      "href": "https://{endpoint}/ecm/#/ecs/createVm",
      "key": "ecm",
      "seqId": 71,
      "text": "buy",
      "type": "endpoint"
    },
    {
      "domainType": "BR",
      "href": "https://{endpoint}/ecm/#/ecs/manager/vmList",
      "key": "ecm",
      "seqId": 74,
      "text": "detail",
      "type": "endpoint"
    }
  ],
  "locale": "en-us",
  "name": "Elastic Cloud Server",
  "regionId": "ap-sg",
  "seq_id": 244,
  "serviceCss": "ecm",
  "serviceOrder": 1,
  "shortName": "ECS",
  "version": "1.0",
  "visible": true
}
```

## Common Error Codes

No built-in error code data for this service.

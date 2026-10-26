# ListEndpoint

Query all endpoints. If the region parameter is contained in the request, the endpoints in the specified region and the global endpoints (whose endpointScope is global) are returned. If the region parameter is not contained in the request, all endpoints are returned.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/endpoints?region=ap-sg"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/endpoints`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English). The default value is en-us.
  --id
    optional    string    query    Indicates the endpoints in the current ID.
  --limit
    optional    integer    query    The maximum number of records that can be query at a time
  --region
    optional    string    query    Indicates the endpoints in the current region.
  --start
    optional    integer    query    The start position of a pagination query. The default value is 0
  --vdc_id
    optional    string    query    Indicates the endpoints supported by the current VDC.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListEndpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListEndpoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "region": "value",
    "start": 1,
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoints": [
    {
      "active": true,
      "catalog": "Compute",
      "catalogCss": "Computing",
      "catalogOrder": 1,
      "created": "2016-02-03 21:26:27",
      "defaultOpen": false,
      "description": "ecs description",
      "domainType": "vmall",
      "endpoint": "https://{endpoint}/ecm/#/ecs/manager/vmList",
      "endpointScope": "endpoint",
      "id": "ecs",
      "lastModified": "2016-02-03 21:26:27",
      "links": [
        {
          "href": "https://{endpoint}/ecm/#/ecs/createVm",
          "key": "ecm",
          "seqId": 450,
          "text": "buy",
          "type": "endpoint"
        }
      ],
      "name": "ecs01",
      "regionId": "ap-sg",
      "seqId": 3,
      "serviceCss": "ecm",
      "serviceOrder": 10,
      "shortName": "ecs",
      "version": "v1.0",
      "visible": true
    },
    {
      "active": true,
      "catalog": "Storage",
      "catalogCss": "Storage",
      "catalogOrder": 1,
      "created": "2016-02-03 21:26:27",
      "defaultOpen": false,
      "description": "evs description",
      "domainType": "vmall",
      "endpoint": "https://{endpoint}/ecm/#/ecs/manager/volumelist",
      "endpointScope": "endpoint",
      "id": "dbs",
      "lastModified": "2016-02-03 21:26:27",
      "links": [
        {
          "href": "https://{endpoint}/ecm/#/evs/manager/volumelist",
          "key": "dbs",
          "seqId": 450,
          "text": "dashboard",
          "type": "endpoint"
        }
      ],
      "name": "evs01",
      "regionId": "ap-sg",
      "seqId": 3,
      "serviceCss": "dbs",
      "serviceOrder": 10,
      "shortName": "dbs",
      "version": "v1.0",
      "visible": true
    }
  ],
  "total": 8
}
```

## Common Error Codes

No built-in error code data for this service.

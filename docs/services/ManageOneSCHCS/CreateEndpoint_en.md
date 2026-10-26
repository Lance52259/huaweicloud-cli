# CreateEndpoint

Register a new endpoint.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx"
-d "{'active':true,'catalogId':0,'defaultOpen':false,'domainType':'vmall',
'endpoint':'https://127.0.0.1:31943/motenantconsolehomewebsite/#/home','endpointScope':'region','id':'home',
'locale':'zh-cn','name':'home','serviceOrder':0,'shortName':'home','version':'v1.0',"visible": true}"
-X POST "https://{endpoint}/silvan/rest/v1.0/endpoints"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /silvan/rest/v1.0/endpoints`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --catalogId
    required    integer    body    The id of the catalog to which a service belongs
  --endpoint
    required    string    body    The address for accessing a service. After you click the service endpoint, you will be redirected to this address, needs to be a valid URL, and the length ranges from 0 to 1024
  --id
    required    string    body    endpoint id, The value is a string of 1 to 255 characters without < or >
  --locale
    required    string    body    The language of the service. The value can be zh-cn (Chinese) or en-us (English).
  --name
    required    string    body    The endpoint name, The value is a string of 1 to 100 characters without < or >
  --shortName
    required    string    body    The short name of a service, The value is a string of 1 to 100 characters without < or >
  --version
    required    string    body    The API version, which is typically 1.0. Currently, this parameter is not used, The value is a string of 1 to 10 characters without < or >
  --visible
    required    boolean    body    The visible corresponding to an endpoint
  --customCatalogId
    optional    string    body    Indicates the ID where the endpoint belongs, The value is a string of 0 to 36 characters without < or >
  --defaultOpen
    optional    boolean    body    Whether the service is open to tenants by default
  --deployMode
    optional    string    body    Deploy mode, The default is empty, the global endpoint is "global".
  --description
    optional    string    body    the service description, which consists of characters that do not contain "<" and ">", with a length ranging from 0 to 1024
  --domainType
    optional    string    body    The distributor type, The value is a string of 0 to 100 characters without < or >
  --endpointScope
    optional    string    body    The default value is region. The value is global for global-level services.
  --nonsupportRegions
    optional    string    body    The region where services are not brought online, The value is a string of 0 to 255 characters without < or >
  --regionId
    optional    string    body    Indicates the region where the current endpoint resides, The value is a string of 0 to 50 characters without < or >
  --serviceCss
    optional    string    body    The endpoint's service CSS displayed on the page, The value is a string of 0 to 100 characters without < or >
  --serviceOrder
    optional    integer    body    The order of a service in its service catalog
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateEndpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateEndpoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "catalogId": 1,
    "customCatalogId": "value",
    "defaultOpen": true,
    "deployMode": "value",
    "description": "value",
    "domainType": "value",
    "endpoint": "value",
    "endpointScope": "value",
    "id": "value",
    "locale": "value",
    "name": "value",
    "nonsupportRegions": "value",
    "regionId": "value",
    "serviceCss": "value",
    "serviceOrder": 1,
    "shortName": "value",
    "version": "value",
    "visible": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate": "success",
  "seqId": 1
}
```

## Common Error Codes

No built-in error code data for this service.

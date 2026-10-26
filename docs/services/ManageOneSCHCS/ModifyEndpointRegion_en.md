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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ModifyEndpointRegion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyEndpointRegion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ModifyEndpointRegion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate": "success"
}
```

## Common Error Codes

No built-in error code data for this service.

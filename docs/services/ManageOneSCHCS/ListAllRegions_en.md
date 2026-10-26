# ListAllRegions

Query all regions.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/regions"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/regions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --Frame-Domain-Type
    optional    string    header    The start position of a pagination query. The default value is 0.
  --X-Language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English). The default value is en-us.
  --regionType
    optional    string    query    Querying the Access Region Type
  --version
    optional    string    query    Current Request Version Information
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListAllRegions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAllRegions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "regionType": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListAllRegions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "regions": [
    {
      "active": true,
      "created": "2016-02-03 21:26:27",
      "deployType": "master",
      "domainType": "MX",
      "id": "cn-suzhou-1",
      "lastModified": "2016-02-03 21:26:27",
      "locale": "en-us",
      "name": "CN Suzhou 1",
      "seqId": 3,
      "type": "public"
    },
    {
      "active": true,
      "created": "2016-03-01 14:40:13",
      "deployType": "slave",
      "domainType": "CL",
      "id": "cn-shenzhen-1",
      "lastModified": "2016-03-01 14:40:13",
      "locale": "en-us",
      "name": "CN Shenzhen 1",
      "seqId": 9,
      "type": "public"
    }
  ],
  "total": 8
}
```

## Common Error Codes

No built-in error code data for this service.

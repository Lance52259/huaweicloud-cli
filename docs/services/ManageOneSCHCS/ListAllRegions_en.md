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

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ManageOneSCHCS ListAllRegions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAllRegions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "regionType": "value",
    "version": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListAllRegions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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

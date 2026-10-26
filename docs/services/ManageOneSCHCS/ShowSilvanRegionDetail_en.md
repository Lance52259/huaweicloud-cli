# ShowSilvanRegionDetail

Query region details based on region seq_id.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/regions/{seq_id}"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/regions/{{seq_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --seq_id
    required    integer    path    seq_id of region
```

## Examples

```bash
hcloud ManageOneSCHCS ShowSilvanRegionDetail --cli-profile=profileName --seq_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active": true,
  "created": "2016-02-03 21:26:27",
  "domainType": "MX",
  "id": "cn-suzhou-1",
  "lastModified": "2016-02-03 21:26:27",
  "locale": "en-us",
  "name": "CN Suzhou 1",
  "seqId": 10,
  "type": "public"
}
```

## Common Error Codes

No built-in error code data for this service.

# ListPapServices

Query services.

call the sample for curl:
```
curl -i -k -H 'Accept:application/json' -H 'Content-Type:application/json;charset=utf8' -H "x-auth-token:$token" -X GET https:/ip:port/rest/vdc/v3.0/PAP/services
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/PAP/services`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    optional    string    query    Domain ID that contains 1 to 36 characters.
  --status
    optional    string    query    status
```

## Examples

```bash
hcloud ManageOneSCHCS ListPapServices --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "services": [
    {
      "displayName": {
        "en-us": "Distributed Cache Service",
        "zh-cn": "Distributed Cache Service"
      },
      "id": "a70b466ed08642bda0eaf0a797ba32a5",
      "link": {
        "en-us": "https://xxx.example.com",
        "zh-cn": "https://xxx.example.com"
      },
      "name": "VPC25719",
      "scope": "AA",
      "status": "Enabled",
      "version": "1.0"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.

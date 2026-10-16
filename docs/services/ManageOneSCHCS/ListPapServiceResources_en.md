# ListPapServiceResources

Query cloud service resources.

call the sample for curl:
```
curl -i -k -H 'Accept:application/json' -H 'Content-Type:application/json;charset=utf8' -H "x-auth-token:$token" -X get https:/ip:port/rest/vdc/v3.0/PAP/services/{service_id}/resources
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
- Request: `GET /rest/vdc/v3.0/PAP/services/{{service_id}}/resources`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --service_id
    required    string    path    service id
  --status
    optional    string    query    status
```

## Examples

```bash
hcloud ManageOneSCHCS ListPapServiceResources --cli-profile=profileName --service_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "id": "fffba6d527b64f2cb001375d54062308",
      "resourceInfo": {
        "description": {
          "en-us": "English Description",
          "zh-cn": "xxx"
        },
        "link": {
          "en-us": "http://xxx",
          "zh-cn": "http://yyy"
        },
        "name": "VPC01078_res01SqZZpGuX",
        "resource_path": {
          "link_en-us": "http://xxx",
          "link_zh-cn": "http://xxx",
          "name_en-us": "OBS Bucket Path",
          "name_zh-cn": "OBS Bucket Path"
        },
        "status": "Enabled",
        "version": "1.0"
      },
      "serviceId": "4c232b325ea64e869c89a0de184b19b9"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.

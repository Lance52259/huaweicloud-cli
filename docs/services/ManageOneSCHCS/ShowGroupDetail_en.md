# ShowGroupDetail

Query group details.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/rest/vdc/v3.2/groups/2ab7110a69b24b91861264b62ab36e23"
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|600 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.2/groups/{{group_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    User group ID.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowGroupDetail --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group": {
    "create_at": "xxx",
    "description": "xxx",
    "display_name": "xxx",
    "domain_id": "xxx",
    "domain_name": "xxx",
    "id": "xxx",
    "is_inherited": false,
    "name": "xxx",
    "tag": "all",
    "type": "custom",
    "vdc_id": "xxx",
    "vdc_level": 1,
    "vdc_name": "xxx"
  }
}
```

## Common Error Codes

No built-in error code data for this service.

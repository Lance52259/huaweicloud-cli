# ListPreTags

Querying Predefined Tags (Old).
```
curl -i -k -H "Content-Type: application/json" -H "Accept:application/json"  -H "x-auth-token:" -X GET "https://{endpoint}/v1.0/tags?tag_types=predefine"

```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|120 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v1.0/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --projects
    optional    string    query    Project IDs
  --resource_types
    optional    string    query    Resource tag
  --tag_types
    optional    string    query    Tag type
```

## Examples

```bash
hcloud ManageOneSCHCS ListPreTags --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "ENV1",
      "value": "DEV1,DEV2,DEV3"
    },
    {
      "key": "ENV2",
      "value": "DEV2"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.

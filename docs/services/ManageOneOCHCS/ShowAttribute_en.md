# ShowAttribute

Querying an Attribute in a Specified Resource Type

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|10 TPS|
|TP50 request latency|1000 ms|
|TP99.9 request latency|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdb/v1/classes/{{className}}/attrs/{{attrName}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --attrName
    required    string    path    Resource attribute name.
  --className
    required    string    path    Resource type identifier.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowAttribute --cli-profile=profileName --attrName=value --className=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "analysisType": null,
  "defaultValue": null,
  "displayName": {
    "en_US": "xxx",
    "zh_CN": "xxx"
  },
  "enumInfo": null,
  "length": 128,
  "mandatory": true,
  "name": "name",
  "type": "string",
  "unique": false,
  "unit": null,
  "writeable": true
}
```

## Common Error Codes

No built-in error code data for this service.

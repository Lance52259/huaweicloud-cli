# ShowCIRelation

Querying a Relationship Type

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
- Request: `GET /rest/cmdb/v1/relations/{{relationName}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --relationName
    required    string    path    Relationship type identifier.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowCIRelation --cli-profile=profileName --relationName=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cardinality": 2,
  "name": "testName",
  "preset": false,
  "sourceClassName": "SYS_Rack",
  "sourceRemark": {
    "en_US": "Contains",
    "zh_CN": ""
  },
  "targetClassName": "SYS_Switch",
  "targetRemark": {
    "en_US": "Is contained in",
    "zh_CN": ""
  }
}
```

## Common Error Codes

No built-in error code data for this service.

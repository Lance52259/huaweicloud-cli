# BatchCreateCIRelationInstance

Create resource relationship instances in batches. A maximum of 20 CI instances can be created at a time.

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
- Request: `POST /rest/cmdb/v1/instances/relations/{{relationName}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --relationName
    required    string    path    Indicates the resource relationship name
```

## Examples

```bash
hcloud ManageOneOCHCS BatchCreateCIRelationInstance --cli-profile=profileName --relationName=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "id": 1
  }
]
```

## Common Error Codes

No built-in error code data for this service.

# UpdateCIInstanceTableAttrs

Change the table attribute values of a resource instance in batches. A maximum of 20 CI instances can be modified at a time.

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
- Request: `PUT /rest/cmdb/v1/instances/{{className}}/{{instanceId}}/{{tableAttrName}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --className
    required    string    path    Indicates the CI type name.
  --instanceId
    required    string    path    Indicates the CI instance ID.
  --tableAttrName
    required    string    path    Indicates the table attribute name.
```

## Examples

```bash
hcloud ManageOneOCHCS UpdateCIInstanceTableAttrs --cli-profile=profileName --className=value --instanceId=value --tableAttrName=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.

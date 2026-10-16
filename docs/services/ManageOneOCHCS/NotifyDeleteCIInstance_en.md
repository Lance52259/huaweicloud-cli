# NotifyDeleteCIInstance

Asynchronously Deleting Resource Instances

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
- Request: `DELETE /rest/cmdb/v1/instances/async/{{className}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --className
    required    string    path    Resource type identifier.
  --nativeIds
    required    string    query    Resource ID. A maximum of 100 resource IDs can be specified at a time.
  --timeStamp
    required    integer    query    Timestamp when a resource is reported. This parameter is mandatory when the resource reporting interface is invoked.
```

## Examples

```bash
hcloud ManageOneOCHCS NotifyDeleteCIInstance --cli-profile=profileName --className=value --nativeIds=value --timeStamp=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.

# CreateJob

This interface is used to perform operations on specific alarms based on the data sent by a invoker caller.

|SLA Item|Description |
|-----|-----|
|Request success rate|≥99%|
|Availability|Tier1|
|Data consistency|Eventually consistent, inconsistent duration < 1 minute|
|Throughput(tiny2)|5 tps|
|Throughput(small)|5 tps|
|Throughput(medium)|5 tps|
|Throughput(large)|5 tps|
|TP50 request delay|300 ms|
|TP99.9 request delay|3000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/fault/v1/operation-jobs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --[N].params.{*}
    required    string    body    Indicates the mapping between operation type and parameter.
```

## Examples

```bash
hcloud ManageOneOCHCS CreateJob --cli-profile=profileName --[N].params.{*}=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "resultCode": "4bd431c6-3bee-403f-9d5b-424fe6895a99"
}
```

## Common Error Codes

No built-in error code data for this service.

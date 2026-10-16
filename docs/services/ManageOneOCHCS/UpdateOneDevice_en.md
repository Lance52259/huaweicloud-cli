# UpdateOneDevice

Updating Physical Devices.

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|10 TPS|
|TP50 request latency|1000 ms|
|TP99.9 request latency|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/cmdb/v1/devices/{{className}}/{{instanceId}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --className
    required    string    path    Name of a resource type.
  --instanceId
    required    string    path    Resource instance ID.
  --auxProtocol.protocol.{*}
    optional    object    body    Protocol information
  --auxProtocol.protocolType
    optional    string    body    Protocol type
  --instance.{*}
    optional    object    body    Device information. Server,Server Chassis,Router,Firewall,Switch and Load Balancer supported by the interface.Obtain the resource attribute lists supported by the system by referring to Resource Northbound Model. The key of Map is the resource attribute name, and the value of Map is the resource attribute value. For details, see the sample request.
  --mainProtocol.protocol.{*}
    optional    object    body    Protocol information
  --mainProtocol.protocolType
    optional    string    body    Protocol type
```

## Examples

1. Run `hcloud ManageOneOCHCS UpdateOneDevice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS UpdateOneDevice --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auxProtocol": {
      "protocol": {
        "{*}": "value"
      },
      "protocolType": "value"
    },
    "instance": {
      "{*}": "value"
    },
    "mainProtocol": {
      "protocol": {
        "{*}": "value"
      },
      "protocolType": "value"
    }
  },
  "path": {
    "className": "value",
    "instanceId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS UpdateOneDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.

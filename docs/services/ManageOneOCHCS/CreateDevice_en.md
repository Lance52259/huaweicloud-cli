# CreateDevice

This API is used to add physical devices. A maximum of 10 device instances can be added at a time.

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
- Request: `POST /rest/cmdb/v1/devices/{{className}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --className
    required    string    path    Name of a resource type.
  --[N].auxProtocol.protocol.{*}
    optional    object    body    Protocol information
  --[N].auxProtocol.protocolType
    optional    string    body    Protocol type
  --[N].instance.{*}
    optional    object    body    Device information. Server,Server Chassis,Router,Firewall,Switch and Load Balancer supported by the interface.Obtain the resource attribute lists supported by the system by referring to Resource Northbound Model. The key of Map is the resource attribute name, and the value of Map is the resource attribute value. For details, see the sample request.
  --[N].mainProtocol.protocol.{*}
    optional    object    body    Protocol information
  --[N].mainProtocol.protocolType
    optional    string    body    Protocol type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS CreateDevice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS CreateDevice --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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
    "className": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS CreateDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "idList": [
    {
      "id": "97D998D842423F68B83C7B86FD667B91",
      "resId": "97D998D842423F68B83C7B86FD667B91"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.

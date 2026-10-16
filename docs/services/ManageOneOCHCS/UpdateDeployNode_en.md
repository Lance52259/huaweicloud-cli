# UpdateDeployNode

This API is used to update node information in batches.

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
- Request: `PUT /rest/cmdb/v2/deploy-nodes`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --[N].id
    required    string    body    Indicates the node ID.
  --[N].bmcIp
    optional    string    body    BMC IP of the Deploy Node which has type of server
  --[N].floatIpAddresses.[N].cloudServiceIndex
    optional    string    body    Indicates the cloud service index.
  --[N].floatIpAddresses.[N].fixedIp
    optional    string    body    Indicates the fixed IP address.
  --[N].floatIpAddresses.[N].floatIp
    optional    string    body    Indicates the floating IP address.
  --[N].fullUpdateFloatIps
    optional    boolean    body    Indicates whether full updates the floating IP address list.
  --[N].fullUpdateIps
    optional    boolean    body    Indicates whether full updates the IP address list.
  --[N].ipAddresses.[N].gateway
    optional    string    body    Indicates the gateway.
  --[N].ipAddresses.[N].ip
    optional    string    body    Indicates the IP address.
  --[N].ipAddresses.[N].netMask
    optional    string    body    Indicates the mask.
  --[N].ipAddresses.[N].netPlane
    optional    string    body    Indicates the network plane.
  --[N].isLocal
    optional    boolean    body    Whether is Local
  --[N].mgmtIp
    optional    string    body    Management IP of the deploy node
  --[N].name
    optional    string    body    Indicates the node name.
  --[N].serverSn
    optional    string    body    Indicates the deployment node serverSn.
  --[N].vmId
    optional    string    body    Indicates the node vmId.
  --[N].vmNativeId
    optional    string    body    Indicates the deployment node vmNativeId.
```

## Examples

1. Run `hcloud ManageOneOCHCS UpdateDeployNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS UpdateDeployNode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bmcIp": "value",
    "floatIpAddresses": [
      {
        "cloudServiceIndex": "value",
        "fixedIp": "value",
        "floatIp": "value"
      }
    ],
    "fullUpdateFloatIps": true,
    "fullUpdateIps": true,
    "id": "value",
    "ipAddresses": [
      {
        "gateway": "value",
        "ip": "value",
        "netMask": "value",
        "netPlane": "value"
      }
    ],
    "isLocal": true,
    "mgmtIp": "value",
    "name": "value",
    "serverSn": "value",
    "vmId": "value",
    "vmNativeId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS UpdateDeployNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.

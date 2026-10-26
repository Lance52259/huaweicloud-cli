# AcceptDsmOperateLog

This API can be used only during interconnection with the DSM system.
|SLA Item|Definition|
|-----|-----|
|Request success rate| ≥ 99%|
|Availability|Tier 2|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|TP50 request latency|200 ms|
|TP99.9 request latency|500 ms|

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/logaccessservice/v1/action/dsmoperatelog`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --DsmId
    required    string    body    Indicates the DSM ID used only during interconnection with the DSM system. The DMS ID is returned when the indicator subscription interface in China Mobile NFV Distributed Block Storage Management Interface Specifications is called.
  --FileUri
    required    string    body    Indicates the URI of a tar.gz compressed file storing log data of the storage cluster.
  --MsgType
    required    string    body    The value of this parameter is dsmPmLogs, indicating log data periodically reported.
  --SrcType
    required    string    body    The value of this parameter is dsm.
  --Version
    required    string    body    Indicates the interface version, which is 1.0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS AcceptDsmOperateLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS AcceptDsmOperateLog --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "DsmId": "value",
    "FileUri": "value",
    "MsgType": "value",
    "SrcType": "value",
    "Version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS AcceptDsmOperateLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.

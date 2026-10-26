# DeleteCIInstanceTableAttrs

Delete the table attribute values of resource instances in batches. A maximum of 20 CI instances can be deleted at a time.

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
- Request: `DELETE /rest/cmdb/v1/instances/{{className}}/{{instanceId}}/{{tableAttrName}}/{{pathId}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --className
    required    string    path    Indicates the CI type name.
  --instanceId
    required    string    path    Indicates the CI instance ID.
  --pathId.[N]
    required    array<string>    path    Indicates the table attribute resource ID of a resource instance
  --tableAttrName
    required    string    path    Indicates the table attribute name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS DeleteCIInstanceTableAttrs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS DeleteCIInstanceTableAttrs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "className": "value",
    "instanceId": "value",
    "pathId.[N]": [
      "value1"
    ],
    "tableAttrName": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS DeleteCIInstanceTableAttrs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.

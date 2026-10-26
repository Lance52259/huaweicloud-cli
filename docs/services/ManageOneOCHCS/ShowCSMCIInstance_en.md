# ShowCSMCIInstance

Query a CI instance.

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|10 TPS|
|TP50 request latency|500 ms|
|TP99.9 request latency|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdb/v1/instances/{{className}}/{{instanceId}}`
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
  --contentSelector
    optional    string    query    Indicates the to-be-returned field. By default, all fields are returned in the ["attr1","attr2"] format.
  --groupName
    optional    string    query    Indicates the name of the attribute group to which the to-be-returned attrubite belongs. By default, the attribute of an attribute group is not returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowCSMCIInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowCSMCIInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "className": "value",
    "instanceId": "value"
  },
  "query": {
    "contentSelector": "value",
    "groupName": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowCSMCIInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "class_Id": 1194,
  "class_Name": "SYS_DataCenter",
  "id": "C726DF8E2E8446FDA17D6D3B7C495DFF",
  "last_Modified": 1496731510502,
  "name": "shanghai",
  "remark": ""
}
```

## Common Error Codes

No built-in error code data for this service.

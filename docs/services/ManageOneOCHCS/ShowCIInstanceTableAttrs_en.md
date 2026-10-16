# ShowCIInstanceTableAttrs

Query a specified table attribute value list of a resource instance.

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
- Request: `GET /rest/cmdb/v1/instances/{{className}}/{{instanceId}}/{{tableAttrName}}`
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
    required    string    path    Indicates the table attribute name,name of the attribute whose type is table.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowCIInstanceTableAttrs --cli-profile=profileName --className=value --instanceId=value --tableAttrName=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "objList": [
    {
      "class_Id": 1058,
      "class_Name": "SYS_Disk",
      "confirmStatus": "unconfirmed",
      "id": "0A8615587A8137CAA9CB3464445CCE07",
      "last_Modified": 1539244978927,
      "name": "disk-3",
      "physicalType": "unknown",
      "resId": "0A8615587A8137CAA9CB3464445CCE07",
      "serverId": "40E2B2A5708A3F078D55EF405483DC58",
      "status": "unknown"
    },
    {
      "class_Id": 1058,
      "class_Name": "SYS_Disk",
      "confirmStatus": "unconfirmed",
      "id": "79C00C6C58E432029320A628B7317872",
      "last_Modified": 1539244978927,
      "name": "disk-1",
      "physicalType": "unknown",
      "resId": "79C00C6C58E432029320A628B7317872",
      "serverId": "40E2B2A5708A3F078D55EF405483DC58",
      "status": "unknown"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.

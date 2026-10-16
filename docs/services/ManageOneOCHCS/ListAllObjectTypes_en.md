# ListAllObjectTypes

Obtain all monitored object types.

  |SLA Item|Definition|
  |-----|-----|
  |Request Success Rate|≥99.9%|
  |Availability|Tier 1|
  |Data Consistency|Eventually consistent, inconsistent duration <1 min|
  |Throughput|80 times/minute|
  |TP50 Request Delay|500 ms|
  |TP99.9 Request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/performance/v1/mgr-svc/obj-types`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --type
    optional    string    query    This field has been discarded and is not recommended. To use it, confirm with Huawei engineers.
```

## Examples

```bash
hcloud ManageOneOCHCS ListAllObjectTypes --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "en_us": "Network Device",
      "group_en_us": "Network Resource",
      "group_zh_cn": "Network resource",
      "obj_type_id": 281479271677952,
      "parent_obj_type_id": 0,
      "resource_category": "SYS_NetworkDevice",
      "resource_provider": "ict-resource",
      "zh_cn": "Network device"
    },
    {
      "en_us": "Slot",
      "group_en_us": "Network resource",
      "group_zh_cn": "Network resource",
      "obj_type_id": 281492156579840,
      "parent_obj_type_id": 281479271677952,
      "resource_category": "SYS_NetworkDeviceBoard",
      "resource_provider": "ict-resource",
      "zh_cn": "Devide board"
    },
    {
      "en_us": "Interface",
      "group_en_us": "Network Resource",
      "group_zh_cn": "Network resource",
      "obj_type_id": 281483566645248,
      "parent_obj_type_id": 281479271677952,
      "resource_category": "SYS_NetworkDevicePort",
      "resource_provider": "ict-resource",
      "zh_cn": "Interface"
    }
  ],
  "error_code": 0,
  "error_msg": "Successful.",
  "status_code": 200
}
```

## Common Error Codes

No built-in error code data for this service.

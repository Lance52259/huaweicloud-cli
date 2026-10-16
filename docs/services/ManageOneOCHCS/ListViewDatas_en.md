# ListViewDatas

Query the data of a specified view.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/tenant-resource/v1/instances/views/{{view-name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --view-name
    required    string    path    Indicates the view name. The value is selected from view types provided in  *Resources* *Northbound* *Model*.
```

## Examples

```bash
hcloud ManageOneOCHCS ListViewDatas --cli-profile=profileName --view-name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currentPage": 1,
  "objList": [
    {
      "cloud_vm_azoneId": 7497535235268295,
      "cloud_vm_bizRegionId": "rg001",
      "cloud_vm_bizRegionName": "rgn001",
      "cloud_vm_class_Name": "CLOUD_VM",
      "cloud_vm_floatingIp": "@127.0.0.1@",
      "cloud_vm_id": 473338841789182600,
      "cloud_vm_ironicFlag": "1",
      "cloud_vm_name": "allinonefm1",
      "cloud_vm_nativeId": "197f1cba-6c81-432e-88f5-0e44677fd5a3",
      "cloud_vm_physicalHostId": 1,
      "cloud_vm_privateIps": "@127.0.0.1@127.0.0.1@127.0.0.1@",
      "cloud_vm_projectId": "175c64763ae046dbb966f0993cf464a3",
      "cloud_vm_regionId": 1,
      "cloud_vm_regionName": "Global",
      "cloud_vm_resId": 6780848593168683000,
      "cloud_vm_status": "ACTIVE",
      "cloud_vm_tenantId": "1",
      "cloud_vm_tenantName": "ren",
      "id": 473338841789182600
    },
    {
      "cloud_vm_azoneId": 74975352352682940,
      "cloud_vm_bizRegionId": "rg001",
      "cloud_vm_bizRegionName": "rgn001",
      "cloud_vm_class_Name": "CLOUD_VM",
      "cloud_vm_floatingIp": "",
      "cloud_vm_id": 687871777642367900,
      "cloud_vm_name": "test",
      "cloud_vm_nativeId": "9b477304-05d6-401c-a8a6-c29652de58f5",
      "cloud_vm_privateIps": "@127.0.0.1@",
      "cloud_vm_projectId": "e3ba6fa6393e42d6afb45ff16fe90793",
      "cloud_vm_regionId": 1,
      "cloud_vm_regionName": "Global",
      "cloud_vm_resId": 274755011182970750,
      "cloud_vm_status": "ACTIVE",
      "cloud_vm_tenantId": "1",
      "id": 687871777642367900
    }
  ],
  "pageSize": 20,
  "totalNum": 21,
  "totalPageNo": 2
}
```

## Common Error Codes

No built-in error code data for this service.

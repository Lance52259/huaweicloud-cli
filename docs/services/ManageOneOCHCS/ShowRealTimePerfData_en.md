# ShowRealTimePerfData

The interface has been deprecated and is not recommended for use. Query the performance data in real time and return the performance data generated at the latest three time points. You can query the performance data reported at a specific time point, but the data generated at a time point may not cover all performance data you want to query.

  |SLA Item|Definition|
  |-----|-----|
  |Request Success Rate|≥99.9%|
  |Availability|Tier 1|
  |Data Consistency|Eventually consistent, inconsistent duration <1 min|
  |Throughput|900 times/minute|
  |TP50 Request Delay|500 ms|
  |TP99.9 Request Delay|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/performance/v1/data-svc/realtime-data/action/query`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --indicator_ids.[N]
    required    array<integer>    body    Indicates the ID list of the monitoring indicators. You can obtain the monitoring indicators ID list from the indicator_ids field in the response of the 8.13 Obtaining Monitoring Indicators Supported by a Monitored Object Type interface under the "Performance Monitoring" section. The API URL is /rest/performance/v1/mgr-svc/obj-types/{obj-type-id}/indicators.
  --obj_ids.[N]
    required    array<string>    body    Indicates identifiers of monitored objects. These identifiers correspond to resource management instance IDs.  You can obtain resource management instance IDs from resId in objList of the response example in the Querying All Instances of a Specified CI Type interface whose URL is /rest/cmdb/v1/instances/{className} in "Resource Management" or the Querying Tenant Resource interface whose URL is /rest/tenant-resource/v1/tenant/resources/{class-name} in "Tenant Assurance." Before querying the resource management instance IDs, you need to call the interface for obtaining all monitored object types in the "Performance Monitoring" section to query the mapping between obj_type_id and resource_category. If the value of resource_category corresponding to obj_type_id is CLOUD_BANDWIDTHS, CLOUD_BMS, CLOUD_DCS, CLOUD_ELB, CLOUD_FLOATING_IPS, CLOUD_HOST_NIC, CLOUD_LISTENER, CLOUD_NODE, CLOUD_OBS, CLOUD_ODS_CDB, CLOUD_ODS_PDB, CLOUD_RDS, CLOUD_SFS_SHARE, CLOUD_TASK, CLOUD_VM, CLOUD_VM_NIC, CLOUD_VOLUME, or CLOUD_VSM, query the /rest/tenant-resource/v1/tenant/resources/{class-name} interface. When calling the interface, set class-name to the value of resource_category. If the value of resource_category corresponding to obj_type_id is SYS_BigDataCluster, SYS_BigDataHost, SYS_CHSM, SYS_Cluster, SYS_Controller, SYS_FCSwitch, SYS_FCSwitchPort, SYS_Lun, SYS_NPU, SYS_NetworkDevice, SYS_NetworkDeviceBoard, SYS_NetworkDevicePort, SYS_OpticalTerminationPoint, SYS_PhysicalHost, SYS_PhysicalServer, SYS_Psu, SYS_StorDevice, SYS_StorageDisk, SYS_StoragePool, SYS_StoragePort, SYS_VM, SYS_VM_NIC, or SYS_X86Server, query the /rest/cmdb/v1/instances/{className} interface. When calling the interface, set className to the value of resource_category.
  --obj_type_id
    required    integer    body    Indicates the ID of the monitored object type. You can obtain the monitored object type ID from the obj_type_id field in the response example of the 8.12 Obtaining All Monitored Object Types interface under the "Performance Monitoring" section. The API URL is /rest/performance/v1/mgr-svc/obj-types.
  --ext_dimensions.[N].field
    optional    string    body    Indicates the name of a performance indicator dimension.
  --ext_dimensions.[N].value
    optional    string    body    Indicates the value of a performance indicator dimension.
  --indicators.[N]
    optional    array<string>    body    Indicates the monitoring indicator list.
  --obj_type
    optional    string    body    Indicates the monitored object type.
  --projectIds.[N]
    optional    array<string>    body    Tenant project IDs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowRealTimePerfData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowRealTimePerfData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ext_dimensions": [
      {
        "field": "value",
        "value": "value"
      }
    ],
    "indicator_ids": [
      {}
    ],
    "indicators": [
      {}
    ],
    "obj_ids": [
      {}
    ],
    "obj_type": "value",
    "obj_type_id": 1,
    "projectIds": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowRealTimePerfData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "47FEBD5002AB344D90EC6CFCD6127BA3": [
      {
        "1407379178586113": "49",
        "1407379178651656": "80",
        "ts": "1552480680000"
      },
      {
        "1407379178586113": "49",
        "1407379178651656": "80",
        "ts": "1552480650000"
      },
      {
        "1407379178586113": "49",
        "1407379178651656": "80",
        "ts": "1552480620000"
      }
    ]
  },
  "error_code": 0,
  "error_msg": "Successful",
  "status_code": 200
}
```

## Common Error Codes

No built-in error code data for this service.

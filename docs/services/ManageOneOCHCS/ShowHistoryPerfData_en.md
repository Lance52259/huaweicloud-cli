# ShowHistoryPerfData

Query the historical performance data based on the enumerated value of the range field or the time segment from the start time to end time. If aggregated data is involved, the average value sequence is returned, including the maximum value, minimum value, and the corresponding timestamp.

  |SLA Item|Definition|
  |-----|-----|
  |Request Success Rate|≥99.9%|
  |Availability|Tier1|
  |Data Consistency|Eventually consistent, inconsistent duration <1 min|
  |Throughput|700 times/minute|
  |TP50 Request Delay|500 ms|
  |TP99.9 Request Delay|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/performance/v1/data-svc/history-data/action/query`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --HistoryPerfDataRequest
    required    object    body    -
  --indicator_ids.[N]
    required    array<integer>    body    Indicates the ID list of the monitoring indicators. You can obtain the monitoring indicators ID list from the indicator_ids field in the response of the 8.13 Obtaining Monitoring Indicators Supported by a Monitored Object Type interface under the "Performance Monitoring" section. The API URL is /rest/performance/v1/mgr-svc/obj-types/{obj-type-id}/indicators.
  --obj_ids.[N]
    required    array<string>    body    Indicates identifiers of monitored objects. These identifiers correspond to resource management instance IDs.  You can obtain resource management instance IDs from resId in objList of the response example in the Querying All Instances of a Specified CI Type interface whose URL is /rest/cmdb/v1/instances/{className} in "Resource Management" or the Querying Tenant Resource interface whose URL is /rest/tenant-resource/v1/tenant/resources/{class-name} in "Tenant Assurance." Before querying the resource management instance IDs, you need to call the interface for obtaining all monitored object types in the "Performance Monitoring" section to query the mapping between obj_type_id and resource_category. If the value of resource_category corresponding to obj_type_id is CLOUD_BANDWIDTHS, CLOUD_BMS, CLOUD_DCS, CLOUD_ELB, CLOUD_FLOATING_IPS, CLOUD_HOST_NIC, CLOUD_LISTENER, CLOUD_NODE, CLOUD_OBS, CLOUD_ODS_CDB, CLOUD_ODS_PDB, CLOUD_RDS, CLOUD_SFS_SHARE, CLOUD_TASK, CLOUD_VM, CLOUD_VM_NIC, CLOUD_VOLUME, or CLOUD_VSM, query the /rest/tenant-resource/v1/tenant/resources/{class-name} interface. When calling the interface, set class-name to the value of resource_category. If the value of resource_category corresponding to obj_type_id is SYS_BigDataCluster, SYS_BigDataHost, SYS_CHSM, SYS_Cluster, SYS_Controller, SYS_FCSwitch, SYS_FCSwitchPort, SYS_Lun, SYS_NPU, SYS_NetworkDevice, SYS_NetworkDeviceBoard, SYS_NetworkDevicePort, SYS_OpticalTerminationPoint, SYS_PhysicalHost, SYS_PhysicalServer, SYS_Psu, SYS_StorDevice, SYS_StorageDisk, SYS_StoragePool, SYS_StoragePort, SYS_VM, SYS_VM_NIC, or SYS_X86Server, query the /rest/cmdb/v1/instances/{className} interface. When calling the interface, set className to the value of resource_category.
  --obj_type_id
    required    integer    body    Indicates the ID of the monitored object type. You can obtain the monitored object type ID from the obj_type_id field in the response example of the 8.12 Obtaining All Monitored Object Types interface under the "Performance Monitoring" section. The API URL is /rest/performance/v1/mgr-svc/obj-types.
  --begin_time
    optional    integer    body    Indicates the time when the query starts, which must be smaller than the value of the end_time parameter. This parameter is valid only when the value of the range parameter is BEGIN_END_TIME.
  --end_time
    optional    integer    body    Indicates the time when the query ends, which must be larger than the value of the begin_time parameter. This parameter is valid only when the value of the range parameter is BEGIN_END_TIME.
  --ext_dimensions.[N].field
    optional    string    body    Indicates the name of a performance indicator dimension.
  --ext_dimensions.[N].value
    optional    string    body    Indicates the value of a performance indicator dimension.
  --indicators.[N]
    optional    array<string>    body    Indicates the monitoring indicator list.
  --interval
    optional    string    body    Interval granularity enumerated strings, requiring uppercase.
  --obj_type
    optional    string    body    Indicates the monitored object type.
  --projectIds.[N]
    optional    array<string>    body    Tenant project IDs.
  --range
    optional    string    body    Indicates enumerated character strings in uppercase of the time range.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowHistoryPerfData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowHistoryPerfData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "HistoryPerfDataRequest": "value",
    "begin_time": 1,
    "end_time": 1,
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
    "interval": "value",
    "obj_ids": [
      {}
    ],
    "obj_type": "value",
    "obj_type_id": 1,
    "projectIds": [
      {}
    ],
    "range": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowHistoryPerfData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "47FEBD5002AB344D90EC6CFCD6127BA3": {
      "1407379178586113": {
        "avg": {
          "1552480943834": "48.55555555555556"
        },
        "max": {
          "1552480740000": "49.0"
        },
        "min": {
          "1552480890000": "48.0"
        },
        "series": [
          {
            "1552480500000": "49.0"
          },
          {
            "1552480800000": "48.42857142857143"
          }
        ]
      },
      "1407379178651656": {
        "avg": {
          "1552480943834": "80.0"
        },
        "max": {
          "1552480740000": "80.0"
        },
        "min": {
          "1552480740000": "80.0"
        },
        "series": [
          {
            "1552480500000": "80.0"
          },
          {
            "1552480800000": "80.0"
          }
        ]
      }
    }
  },
  "error_code": 0,
  "error_msg": "Successful",
  "status_code": 200
}
```

## Common Error Codes

No built-in error code data for this service.

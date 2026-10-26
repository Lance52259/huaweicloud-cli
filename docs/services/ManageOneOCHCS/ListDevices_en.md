# ListDevices

Querying resource devices.
|SLA Item|Definition|
|-----|-----|
|Request Success Rate| ≥99.9%|
|Availability|Tier 1|
|Data Consistency|Whether data is consistent (the inconsistency duration is shorter than 1 minute).|
|Throughput|60 times/minute|
|TP50 request delay|500 ms|
|TP99.9 request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/moautoops/v1/resource-types/{{resourceType}}/devices`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resourceType
    required    string    path    Specifies the resource type. The value can be:
    * cloud_vm  (ECS)
    * cloud_bms  (BMS)
    * SYS_X86Server  (Servers)
    * sys_vm (Management VMs)
    * all (All Resource Devices)
  --DeviceListRequest
    required    object    body    -
  --agentId
    optional    string    body    Indicates the Agent ID,The maximum length is 128 characters.
  --agentStatus
    optional    string    body    Indicates the Agent status.The value can be:
    * install  (Installed)
    * uninstall (Uninstalled)
    * installing  (Installing)
    * install_fail (Installation failed)
    * uninstalling (Uninstalling)
    * all  (All installation statuses)
  --azoneName
    optional    string    body    Indicates the AZ name,The maximum length is 256 characters.
  --bizRegionId
    optional    string    body    Indicates the region ID,The maximum length is 64 characters.
  --bizRegionName
    optional    string    body    Indicates the region name,The maximum length is 64 characters.
  --clusterName
    optional    string    body    Indicates the cluster name,The maximum length is 64 characters.
  --createTime
    optional    integer    body    Indicates the creation time stamp.
  --deployable
    optional    boolean    body    Indicates whether to support uninstall and deploy.
  --deviceIds.[N]
    optional    array<string>    body    Indicates the device ID list.The maximum length is 5000 characters.
  --deviceType
    optional    string    body    Specifies the device type.The value can be:
    * cloud_vm  (ECS)
    * cloud_bms  (BMS)
    * SYS_UNITY_HOST  (Server)
    * sys_vm (Management VMs)
    * all (All Resource Devices)
  --eip
    optional    string    body    Indicates the elastic IP address of the device,The maximum length is 128 characters.
  --id
    optional    string    body    Indicates the device ID,The maximum length is 128 characters.
  --ip
    optional    string    body    Indicates the IP address,The maximum length is 128 characters.
  --limit
    optional    integer    body    Indicates the quantity.The maximum value is 1000.
  --mgmtIp
    optional    string    body    Indicates the internal floating IP address,The maximum length is 128 characters.
  --name
    optional    string    body    Indicates the resource device name,The maximum length is 64 characters.
  --offset
    optional    integer    body    Indicates the offset.
  --osType
    optional    string    body    Indicates the OS type of the device,The maximum length is 64 characters.
  --osVersion
    optional    string    body    Indicates the OS version of the device,The maximum length is 64 characters.
  --regionIds.[N]
    optional    array<string>    body    Region ID set. Set this parameter to the resId parameter values of regions in the CMDB. The value contains a maximum of 5000 characters.
  --resourcePoolName
    optional    string    body    Indicates the resource pool name,The maximum length is 64 characters.
  --runningStatus
    optional    string    body    Indicates the running status.The value can be:
    * online  (Online)
    * offline (Offline)
    * all  (All running statuses)
  --sort
    optional    string    body    Indicates the field for sorting.The value can be:
    * name
    * ip
    * eip
    * createTime
  --updateTime
    optional    integer    body    Indicates the update time stamp.
  --vdcName
    optional    string    body    Indicates the VDC name,The maximum length is 64 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListDevices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListDevices --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "DeviceListRequest": "value",
    "agentId": "value",
    "agentStatus": "value",
    "azoneName": "value",
    "bizRegionId": "value",
    "bizRegionName": "value",
    "clusterName": "value",
    "createTime": 1,
    "deployable": true,
    "deviceIds": [
      {}
    ],
    "deviceType": "value",
    "eip": "value",
    "id": "value",
    "ip": "value",
    "limit": 1,
    "mgmtIp": "value",
    "name": "value",
    "offset": 1,
    "osType": "value",
    "osVersion": "value",
    "regionIds": [
      {}
    ],
    "resourcePoolName": "value",
    "runningStatus": "value",
    "sort": "value",
    "updateTime": 1,
    "vdcName": "value"
  },
  "path": {
    "resourceType": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListDevices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "devices": [
    {
      "agentStatus": "install",
      "azoneName": "az1",
      "bizRegionName": "huadong",
      "clusterName": "cescloud",
      "deviceType": "cloud_vm",
      "id": "ecs9",
      "ip": "192.168.0.1",
      "name": "ecs9",
      "osType": "linux",
      "resourcePoolName": "pool1",
      "runningStatus": "online",
      "updateTime": 0,
      "vdcName": "vdc1"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.

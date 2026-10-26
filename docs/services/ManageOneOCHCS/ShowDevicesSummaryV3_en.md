# ShowDevicesSummaryV3

Querying the list of resource devices V3.
|SLA Item|Definition|
|-----|-----|
|Request Success Rate| ≥99.9%|
|Availability|Tier 1|
|Data Consistency|Finally consistent (inconsistency duration is shorter than 1 minute)|
|Throughput|60times/minute|
|TP50 request delay|500 ms|
|TP99.9 request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/moautoops/v3/devices/summary`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    single page data volume, the max value is 1000, the default value is 10.
  --offset
    optional    integer    query    pagination index.
  --sortBy
    optional    string    query    sort param,The value can be:
    * name 
    * ip
    * eip
    * createTime
  --sortOrder
    optional    string    query    Indicates the sort order. The value can be:
    * desc  (descending)
    * asc (ascending)
  --agentId
    optional    string    body    Indicates the Agent ID of the device,The maximum length is 128 characters. Can't exist with agentIds, nativeId, nativeIds, sn, sns.
  --agentIds.[N]
    optional    array<string>    body    Indicates the device agent ID list.The maximum length is 1000. Can't exist with agentId, nativeId, nativeIds, sn, sns.
  --azoneName
    optional    string    body    Indicates the AZ name,The maximum length is 512 characters.
  --belongTo
    optional    string    body    device belongs to management side or tenant side.The value can be:
    * management  (belong to management)
    * tenant  (belong to tenant)
    * all(all)
  --clusterName
    optional    string    body    Indicates the cluster name,The maximum length is 64 characters.
  --deployable
    optional    boolean    body    Indicates whether the device supports deploying agent.
  --deviceType
    optional    string    body    Specifies the resource type V3.The value can be:
    * vm  (ECS, Virtual Machine)
    * bms  (BMS, Bare Metal Server)
    * host  (host, including management nodes, network nodes, computing nodes, etc)
    * all (All Resource Devices, default value)
  --eip
    optional    string    body    Indicates the elastic IP address of the device,The maximum length is 128 characters.
  --installationStatus
    optional    string    body    Indicates the Agent status.The value can be:
    * installed  (Installed)
    * notInstalled (not Installed)
    * installing  (Installing)
    * installFailed (Installation failed)
    * uninstalling (Uninstalling)
    * all  (All installation status)
  --ip
    optional    string    body    Indicates the IP address,The maximum length is 128 characters.
  --ips.[N]
    optional    array<string>    body    Indicates the node IP address of the device, The maximum num is 100, split IP address by ','.
  --mgmtIp
    optional    string    body    Indicates the internal floating IP address,The maximum length is 128 characters.
  --name
    optional    string    body    Indicates the resource device name,The maximum length is 64 characters.
  --nativeId
    optional    string    body    Indicates the native ID of the device,The maximum length is 128 characters. Can't exist with agentId, agentIds, nativeIds, sn, sns.
  --nativeIds.[N]
    optional    array<string>    body    Indicates the device native ID list.The maximum length is 1000. Can't exist with agentId, agentIds, nativeId, sn, sns.
  --osType
    optional    string    body    Indicates the OS type of the device,The maximum length is 64 characters.
  --osVersion
    optional    string    body    Indicates the OS version of the device,The maximum length is 64 characters.
  --regionId
    optional    string    body    Indicates the region ID,The maximum length is 64 characters.
  --regionIds.[N]
    optional    array<string>    body    Indicates the device region ID list.The maximum length is 20 .
  --regionName
    optional    string    body    Indicates the region name,The maximum length is 64 characters.
  --resourcePoolName
    optional    string    body    Indicates the resource pool name,The maximum length is 64 characters.
  --runningStatus
    optional    string    body    Indicates the running status.The value can be:
    * online  (Online)
    * offline (Offline)
    * all  (All running statuses)
  --sn
    optional    string    body    Indicates the serial number of the device,The maximum length is 128 characters. Can't exist with agentId, agentIds, nativeId, nativeIds, sns.
  --sns.[N]
    optional    array<string>    body    Indicates the device serial number list.The maximum length is 1000. Can't exist with agentId, agentIds, nativeId, nativeIds, sn.
  --vdcName
    optional    string    body    Indicates the VDC name,The maximum length is 64 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowDevicesSummaryV3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowDevicesSummaryV3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agentId": "value",
    "agentIds": [
      {}
    ],
    "azoneName": "value",
    "belongTo": "value",
    "clusterName": "value",
    "deployable": true,
    "deviceType": "value",
    "eip": "value",
    "installationStatus": "value",
    "ip": "value",
    "ips": [
      {}
    ],
    "mgmtIp": "value",
    "name": "value",
    "nativeId": "value",
    "nativeIds": [
      {}
    ],
    "osType": "value",
    "osVersion": "value",
    "regionId": "value",
    "regionIds": [
      {}
    ],
    "regionName": "value",
    "resourcePoolName": "value",
    "runningStatus": "value",
    "sn": "value",
    "sns": [
      {}
    ],
    "vdcName": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sortBy": "value",
    "sortOrder": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowDevicesSummaryV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "devices": [
    {
      "agentId": "c8b07c71-0b9c-320a-9a2e-8d56631a17b6",
      "agentInstallationStatus": "installed",
      "agentRunningStatus": "online",
      "azoneName": "az108.dc1.bms1",
      "clusterName": "cescloud",
      "createTime": 1704197643000,
      "deployable": true,
      "deviceType": "msvm",
      "eip": "192.168.101.121",
      "id": "1F661798DB8934DD98EFBDBD63000B27",
      "ip": "192.168.101.121;192.168.8.94",
      "mgmtIp": "192.168.101.121",
      "name": "APIGWZK-01",
      "nativeId": "c8b07c71-0b9c-320a-9a2e-8d56631a17b6",
      "osType": "EulerOS",
      "osVersion": "2.0SP11",
      "regionId": "cn-vt-1",
      "regionName": "beijing",
      "resourcePoolName": "OpenStack_cn-region-8",
      "sn": "HVCBB22C13804373",
      "vdcName": "vdc1"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.

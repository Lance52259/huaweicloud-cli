# ListDevices

This API is used by an application to query the device list on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/devices`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --app_id
    optional    string    query    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can specify this parameter to query devices in the specified resource space. If this parameter is not carried, devices in all resource spaces are queried.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --device_name
    optional    string    query    **Parameter description**: device name.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --end_time
    optional    string    query    **Parameter description**: Records of devices registered before the value of this parameter are queried. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  --gateway_id
    optional    string    query    **Parameter description**: gateway ID, which is the device ID of the parent device. If this parameter is carried, child devices under the parent device are queried. By default, the child devices at the nearest lower level are queried. To query all levels of child devices, set **is_cascade_query** to **true**. If this parameter is not carried, all your devices are queried.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --is_cascade_query
    optional    boolean    query    **Parameter description**: whether cascading query is performed. This parameter is valid only when **gateway_id** is carried. The default value is **false**.
    **Options**:
    - **true**: All child devices under the device whose ID is the value of **gateway_id** are queried.
    - **false**: The child devices at the nearest lower level under the device whose ID is the value of **gateway_id** are queried.
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page.
    **Value**: The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
    **Value**: The value is a string of 24 hexadecimal characters. The default value is **ffffffffffffffffffffffff**.
  --node_id
    optional    string    query    **Parameter description**: device identifier. This parameter is set to the IMEI, MAC address, or serial number.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
    **Value**: The value is an integer ranging from 0 to 500. The default value is **0**.
  --product_id
    optional    string    query    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --start_time
    optional    string    query    **Parameter description**: Records of devices registered after the value of this parameter are queried. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListDevices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListDevices --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "device_name": "value",
    "end_time": "value",
    "gateway_id": "value",
    "is_cascade_query": true,
    "limit": 1,
    "marker": "value",
    "node_id": "value",
    "offset": 1,
    "product_id": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListDevices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  devices.[N].app_id
    string    Resource space ID.
  devices.[N].app_name
    string    Resource space name.
  devices.[N].device_id
    string    Device ID, used to uniquely identify a device. The value of this parameter is specified during device registration or allocated by the platform. If the value is allocated by the platform, the value is in the format of *[product_id]*_*[node_id]*.
  devices.[N].node_id
    string    Device identifier. This parameter is set to the IMEI, MAC address, or serial number.
  devices.[N].gateway_id
    string    Gateway ID, which is the device ID of the parent device. The gateway ID is the same as the device ID if the device is a directly connected device. If the device is an indirectly connected device, the gateway ID is the device ID of the directly connected device with which it associates.
  devices.[N].device_name
    string    Device name.
  devices.[N].node_type
    string    Device node type.
    - **ENDPOINT**: an indirectly connected device.
    - **GATEWAY**: a directly connected device or gateway.
    - **UNKNOWN**: The device node type is unknown.
  devices.[N].description
    string    Device description.
  devices.[N].fw_version
    string    Firmware version of the device.
  devices.[N].sw_version
    string    Software version of the device.
  devices.[N].device_sdk_version
    string    Device SDK information.
  devices.[N].product_id
    string    Unique ID of the product associated with the device.
  devices.[N].product_name
    string    Name of the product associated with the device.
  devices.[N].status
    string    Device status.
    - **ONLINE**: The device is online.
    - **OFFLINE**: The device is offline.
    - **ABNORMAL**: The device is abnormal.
    - **INACTIVE**: The device is not activated.
    - **FROZEN**: The device is frozen.
  devices.[N].tags.[N].tag_key
    string    **Parameter description**: tag key, which is unique for a resource. If the specified key already exists, the value of the existing tag is overwritten. If the specified key does not exist, a new tag is added.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed.
  devices.[N].tags.[N].tag_value
    string    **Parameter description**: tag value.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed.
  page.count
    integer    Total number of records that meet the query conditions.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "devices": [
    {
      "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
      "app_name": "testAPP01",
      "description": "watermeter device",
      "device_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
      "device_name": "dianadevice",
      "fw_version": "1.1.0",
      "gateway_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
      "node_id": "ABC123456789",
      "node_type": "ENDPOINT",
      "product_id": "b640f4c203b7910fc3cbd446ed437cbd",
      "product_name": "Thermometer",
      "status": "INACTIVE",
      "sw_version": "1.1.0",
      "tags": [
        {
          "tag_key": "testTagName",
          "tag_value": "testTagValue"
        }
      ]
    }
  ],
  "page": {
    "count": 100,
    "marker": "5c8f3d2d3df1f10d803adbda"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

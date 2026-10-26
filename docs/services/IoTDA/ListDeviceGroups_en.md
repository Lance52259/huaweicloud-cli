# ListDeviceGroups

This API is used by an application to query the device group list on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/device-group`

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
    optional    string    query    **Parameter description**: resource space ID. This parameter is optional. It is used by users who have multiple resource spaces to query the product list of a specified resource space. If this parameter is not carried, the list of all products of the user will be returned.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --group_type
    optional    string    query    **Parameter description**: device group type. A static device group is used by default. When a dynamic device group is used, enter the dynamic device group rule.
  --last_modified_time
    optional    string    query    **Parameter description**: Modification records of a device group after the time specified by **last_modified_time** are queried.
    **Value**: The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page.
    **Value**: The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
    **Value**: The value is a string of 24 hexadecimal characters. The default value is **ffffffffffffffffffffffff**.
  --name
    optional    string    query    **Parameter description**: device group name, which must be unique in a single resource space.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), and question marks (?) are allowed. '#().,& %@!-.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
    **Value**: The value is an integer ranging from 0 to 500. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListDeviceGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListDeviceGroups --skeleton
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
    "group_type": "value",
    "last_modified_time": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListDeviceGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  device_groups.[N].group_id
    string    Device group ID. The ID is unique and is allocated by the platform during device group creation.
  device_groups.[N].name
    string    Device group name, which must be unique in a single resource space.
  device_groups.[N].description
    string    Device group description.
  device_groups.[N].super_group_id
    string    ID of the parent device group.
  device_groups.[N].group_type
    string    **Parameter description**: device group type. A static device group is used by default. When a dynamic device group is used, enter the dynamic device group rule.
  page.count
    integer    Total number of records that meet the query conditions.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "device_groups": [
    {
      "description": "GroupA",
      "group_id": "04ed32dc1b0025b52fe3c01a27c2babc",
      "group_type": "STATIC",
      "name": "GroupA",
      "super_group_id": "04ed32dc1b0025b52fe3c01a27c2b0a8"
    }
  ],
  "page": {
    "count": 10,
    "marker": "5c90fa7d3c4e4405e8525079"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

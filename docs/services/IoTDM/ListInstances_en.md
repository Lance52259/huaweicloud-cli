# ListInstances

This API is used to query the list of IoTDA instances.

- Service: IoTDM (IoTDM)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/iotda-instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_type
    optional    string    query    **Parameter description**: instance type.
    **Options**:
    - **standard**
    - **enterprise**
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page.
    **Value**: an integer ranging from 1 to 500. The default value is **500**.
  --marker
    optional    string    query    ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
  --name
    optional    string    query    **Parameter description**: IoTDA instance name. The fuzzy match is used.
    **Value**: Enter 1 to 64 characters, including letters, digits, underscores (_), and hyphens (-).
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query.  - To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query. Value: an integer ranging from 0 to 500. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDM ListInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDM ListInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_type": "value",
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
hcloud IoTDM ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Parameter description**: total number of device access instances.
  marker
    string    **Parameter description**: ID of the last record in this query, which can be used in the next query.
  instances.[N].instance_type
    string    **Parameter description**: instance type.
    **Options**:
    - **standard**
    - **enterprise**
  instances.[N].instance_id
    string    **Parameter description**: instance ID.
    **Value**: Enter up to 36 characters, including lowercase letters (a-f), digits, and hyphens (-).
  instances.[N].name
    string    **Parameter description**: instance name.
    **Value**: Enter 1 to 64 characters, including letters, digits, underscores (_), and hyphens (-).
  instances.[N].charge_mode
    string    **Parameter description**: payment mode of the instance.
    **Options**:
    - **prePaid**: yearly/monthly
    - **postPaid**: pay-per-use
  instances.[N].flavor.type
    string    **Parameter description**: specification name of the IoTDA instance to create. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk).
  instances.[N].flavor.size
    integer    **Parameter description**: unit number of the standard IoTDA instances to create. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk). This parameter is mandatory when **instance_type** is set to **standard**.
  instances.[N].status
    string    **Parameter description**: instance status.
    **Options**:
    - **CREATING**: The instance is being created.
    - **ACTIVE**: The instance is normal.
    - **FROZEN**: The instance is frozen.
    - **TRADING**: The instance is in a transaction.
    - **MODIFYING**: The instance class is being changed.
    - **MODIFY_FAILED**: The instance modification failed.
    - **FAILED**: The instance fails to be created.
  instances.[N].create_time
    string    **Parameter description**: time when the instance is created. Example: 2023-01-28T06:57:52Z.
  instances.[N].update_time
    string    **Parameter description**: last update time of the instance. Example: 2023-01-28T06:57:52Z.
  instances.[N].enterprise_project_id
    string    **Parameter description**: enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "instances": [
    {
      "charge_mode": "prePaid",
      "create_time": "2023-01-28T06:57:52Z",
      "enterprise_project_id": "d22e47e9-cfad-4254-8a29-d2a56a07681d",
      "flavor": {
        "size": 1,
        "type": "iotda.standard.s1"
      },
      "instance_id": "8561675c-d8a3-4956-9884-9cf9cbdd3134",
      "instance_type": "standard",
      "name": "iotda_instance",
      "status": "ACTIVE",
      "update_time": "2023-01-28T06:57:52Z"
    }
  ],
  "marker": 1805431584415871305
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

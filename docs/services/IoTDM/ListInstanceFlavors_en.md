# ListInstanceFlavors

This API is used to query the instance specifications supported by IoTDA. For details about the supported instance specifications, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk).

- Service: IoTDM (IoTDM)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/iotda-instances/flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_type
    optional    string    query    **Parameter description**: instance type.
    **Range**:
    - **standard**
    - **enterprise**
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page.
    **Value**: an integer ranging from 1 to 500. The default value is **500**.
  --marker
    optional    string    query    ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query.  - To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query. **Value**: an integer ranging from 0 to 500. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDM ListInstanceFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDM ListInstanceFlavors --skeleton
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
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDM ListInstanceFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page.count
    integer    Total number of records that meet the filter criteria.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
  flavors.[N].instance_type
    string    **Parameter description**: type of the instance to be created. For details about instance types, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk).
    **Range**:
    - **standard**
    - **enterprise**
  flavors.[N].type
    string    **Parameter description**: name of the IoTDA instance specifications. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk).
  flavors.[N].status
    string    **Parameter description**: on-sale status of the instance specifications.
    **Range**:
    - **normal**: on sale.
    - **sellout**: sold out.
  flavors.[N].charge_modes.[N]
    array<string>    **Parameter description**: payment modes supported by the instance specifications.
    **Range**:
    - **prePaid**: yearly/monthly
    - **postPaid**: pay-per-use
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "instance_type": "standard"
    },
    {
      "type": "iotda.standard.s2"
    },
    {
      "status": "normal"
    },
    {
      "charge_modes": [
        "prePaid",
        "postPaid"
      ]
    }
  ],
  "page": {
    "count": 1,
    "marker": 1805431584415871305
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

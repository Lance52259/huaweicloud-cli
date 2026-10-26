# ListRoutingRules

This API is used by an application to query the rule triggering condition list on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/routing-rule/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --active
    optional    boolean    query    **Parameter description**: whether the rule triggering condition is activated.
  --app_id
    optional    string    query    **Parameter description**: resource space ID. This parameter is optional. If **app_id** is specified, the rule actions in the specified resource space are queried. If **app_id** is not specified, the rule actions in the [default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0) are queried.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --app_type
    optional    string    query    **Parameter description**: application scope of the tenant rule.
    **Options**:
    - **GLOBAL**: The rule takes effect for all resources under the tenant.
    - **APP**: The rule takes effect for resources in a resource space. If **app_id** is specified, rule actions in the specified resource space are queried. If **app_id** is not specified, rule actions in the [default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0) are queried.
  --event
    optional    string    query    **Parameter description**: subscribed event.
    **Value**: The value range varies by resource type. **event** must be associated with **resource**. The mapping between **event** and **resource** is as follows:
    - **device** maps to **create** (device addition).
    - **device** maps to **delete** (device deletion).
    - **device** maps to **update** (device data change).
    - **device.status** maps to **update** (device status change).
    - **device.property** maps to **report** (device property reporting).
    - **device.message** maps to **report** (device message reporting).
    - **device.message.status** maps to **update** (device message status change).
    - **batchtask** maps to **update** (batch task status change).
    - **product** maps to **create** (product addition).
    - **product** maps to **delete** (product deletion).
    - **product** maps to **update** (product update).
    - **device.command.status** maps to **update** (update of the device asynchronous command status).
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page. By default, 10 records are displayed on each page. A maximum of 50 records can be displayed on each page.
    **Value**: The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
    **Value**: The value is a string of 24 hexadecimal characters. The default value is **ffffffffffffffffffffffff**.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. - To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
    **Value**: The value is an integer ranging from 0 to 500. The default value is **0**.
  --resource
    optional    string    query    **Parameter description**: subscribed resource name.
    **Options**:
    - **device**: device.
    - **device.property**: device property.
    - **device.message**: device message.
    - **device.message.status**: device message status.
    - **device.status**: device status.
    - **batchtask**: batch task.
    - **product**: product.
    - **device.command.status**: asynchronous command status of the device.
  --rule_name
    optional    string    query    **Parameter description**: custom rule name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListRoutingRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListRoutingRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "active": true,
    "app_id": "value",
    "app_type": "value",
    "event": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "resource": "value",
    "rule_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListRoutingRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rules.[N].rule_id
    string    Unique ID of a rule triggering condition. The value is allocated by the platform during rule triggering condition creation.
  rules.[N].rule_name
    string    Custom rule name.
  rules.[N].description
    string    Custom rule description.
  rules.[N].subject.resource
    string    **Parameter description**: resource name.
    **Options**:
    - **device**: device.
    - **device.property**: device property.
    - **device.message**: device message.
    - **device.message.status**: device message status.
    - **device.status**: device status.
    - **batchtask**: batch task.
    - **product**: product.
    - **device.command.status**: asynchronous command status of the device.
  rules.[N].subject.event
    string    **Parameter description**: resource event.
    **Value**: The value range varies by resource type. **event** must be associated with **resource**. The mapping between **event** and **resource** is as follows:
    - **device** maps to **create** (device addition).
    - **device** maps to **delete** (device deletion).
    - **device** maps to **update** (device data change).
    - **device.status** maps to **update** (device status change).
    - **device.property** maps to **report** (device property reporting).
    - **device.message** maps to **report** (device message reporting).
    - **device.message.status** maps to **update** (device message status change).
    - **batchtask** maps to **update** (batch task status change).
    - **product** maps to **create** (product addition).
    - **product** maps to **delete** (product deletion).
    - **product** maps to **update** (product update).
    - **device.command.status** maps to **update** (update of the device asynchronous command status).
  rules.[N].app_type
    string    Application scope of the tenant rule. Options:
    - **GLOBAL**: The rule takes effect for all resources under the tenant.
    - **APP**: The rule takes effect for resources in a resource space.
  rules.[N].app_id
    string    Resource space ID.
  rules.[N].select
    string    Custom SQL **select** statement. The value can contain up to 2500 characters. This parameter is used only by users of the Standard and Enterprise editions.
  rules.[N].where
    string    Custom SQL **where** statement. The value can contain up to 2500 characters. This parameter is used only by users of the Standard and Enterprise editions.
  rules.[N].active
    boolean    Whether the rule triggering condition is activated.
  count
    integer    Total number of records that meet the query conditions.
  marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "marker": "5c90fa7d3c4e4405e8525079",
  "rules": [
    {
      "active": true,
      "app_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce0",
      "app_type": "GLOBAL",
      "description": "description",
      "rule_id": "5bcaddda-75bf-4623-8c8d-26175c41fcca",
      "rule_name": "rulename",
      "select": "*",
      "subject": {
        "event": "create",
        "resource": "device"
      },
      "where": "product_id='d89c-44dd-8265-b1653d951ce0'"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

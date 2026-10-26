# ListInstanceTasks

This API is used to query the task list of an IoTDA instance.
Constraint: Only instance tasks within 180 days can be queried. The maximum number of instance tasks is 20.

- Service: IoTDM (IoTDM)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/iotda-instances/{{instance_id}}/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Parameter description**: instance ID.
    **Value**: Enter up to 36 characters, including lowercase letters (a-f), digits, and hyphens (-).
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

Run `hcloud IoTDM ListInstanceTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDM ListInstanceTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDM ListInstanceTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page.count
    integer    Total number of records that meet the filter criteria.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
  tasks.[N].task_id
    string    **Parameter description**: instance task ID.
    **Value**: Enter up to 64 characters, including lowercase letters (a to f), digits, and hyphens (-).
  tasks.[N].type
    string    **Parameter description**: instance task type.
    **Range**:
    - **CREATE**: instance creation task
    - **MODIFY**: task for changing instance specifications
    - **DELETE**: instance deletion task
    - **FREEZE**: instance freezing task
    - **UNFREEZE**: instance unfreezing task
    - **UPDATE_ACCESS_CONFIG**: task for modifying instance access information
    - **UPDATE_ALLOW_LISTS**: task for modifying the instance access whitelist
    - **OPEN_SNAT**: task for enabling SNAT configuration of an instance
  tasks.[N].status
    string    **Parameter description**: task status.
    **Range**:
    - **PENDING**: The task is waiting to be executed.
    - **RUNNING**: The task is being executed.
    - **SUCCESS**: The task is executed successfully.
    - **FAILED**: The task fails to be executed.
  tasks.[N].status_detail
    string    **Parameter description**: task status description.
  tasks.[N].create_time
    string    **Parameter description**: time when the instance task is created. Format: yyyy-MM-dd'T'HH:mm:ss.SSS'Z'
  tasks.[N].start_time
    string    **Parameter description**: time when the instance task starts. Format: yyyy-MM-dd'T'HH:mm:ss.SSS'Z'
  tasks.[N].end_time
    string    **Parameter description**: time when the instance task ends. Format: yyyy-MM-dd'T'HH:mm:ss.SSS'Z'
  tasks.[N].target_config.flavor.type
    string    **Parameter description**: specification name of the IoTDA instance to create. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk).
  tasks.[N].target_config.flavor.size
    integer    **Parameter description**: unit number of the standard IoTDA instances to create. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk). This parameter is mandatory when **instance_type** is set to **standard**.
  tasks.[N].target_config.charge_mode
    string    **Parameter description**: payment mode of the instance.
    **Range**:
    - **prePaid**: yearly/monthly
    - **postPaid**: pay-per-use
  tasks.[N].operate_window.start_time
    string    **Parameter description**: start time of the change time window. The value is UTC time in HH:mm format.
  tasks.[N].operate_window.end_time
    string    **Parameter description**: end time of the change time window. The value is UTC time in HH:mm format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page": {
    "count": 1,
    "marker": 1805431584415871305
  },
  "tasks": [
    {
      "create_time": "2020-08-19T01:52:49.493Z",
      "end_time": "2020-08-19T01:52:49.492Z",
      "operate_window": null,
      "start_time": "2020-08-19T01:52:49.492Z",
      "status": "SUCCESS",
      "target_config": null,
      "task_id": "075f413d-a3bb-4243-974d-8eb9221c2df8",
      "type": "CREATE"
    },
    {
      "create_time": "2021-08-19T01:52:49.493Z",
      "end_time": "2021-08-19T01:52:49.492Z",
      "operate_window": {
        "end_time": "22:00",
        "start_time": "18:00"
      },
      "start_time": "2021-08-19T01:52:49.492Z",
      "status": "PENDING",
      "target_config": {
        "flavor": {
          "size": 2,
          "type": "iotda.standard.s2"
        }
      },
      "task_id": "075f413d-a3bb-4243-974d-8eb9221c1234",
      "type": "MODIFY"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

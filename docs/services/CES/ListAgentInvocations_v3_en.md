# ListAgentInvocations

This API is used to querying the Agent maintenance tasks.

- Service: CES (CES)
- API Version: v3
- Request: `GET /v3/{{project_id}}/agent-invocations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    optional    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can only contain letters, digits, and hyphens (-).
    **Default Value**
    N/A
  --instance_type
    optional    string    query    **Definition**
    Server type. Only ECSs and BMSs are supported.
    **Constraints**
    N/A
    **Range**
    - **ECS**
    - **BMS**
    **Default Value**
    N/A
  --invocation_id
    optional    string    query    **Definition**
    Task ID.
    **Constraints**
    N/A
    **Range**
    The value must start with a letter or digit and can be followed by letters, digits, underscores (_), or hyphens (-). It must contain at least one character.
    **Default Value**
    N/A
  --invocation_target
    optional    string    query    **Definition**
    Task object. **telescope** is supported.
    **Constraints**
    N/A
    **Range**
    - **telescope**: server monitoring plug-in
    **Default Value**
    **telescope**
  --invocation_type
    optional    string    query    **Definition**
    Task type. The options are **INSTALL**, **UPDATE**, **ROLLBACK**, **RETRY**, **SET_REMOTE_INSTALLER**, and **REMOTE_INSTALL**.
    **Constraints**
    N/A
    **Range**
    - **INSTALL**
    - **UPDATE**
    - **ROLLBACK**
    - **RETRY**
    - **SET_REMOTE_INSTALLER**: setting the remote installation host
    - **REMOTE_INSTALL**: remote installation
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    [1,100]
    **Default Value**
    100
  --offset
    optional    integer    query    **Definition**
    Pagination offset.
    **Constraints**
    N/A
    **Range**
    [0,9999999999999]
    **Default Value**
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListAgentInvocations/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListAgentInvocations/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_id": "value",
    "instance_type": "value",
    "invocation_id": "value",
    "invocation_target": "value",
    "invocation_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListAgentInvocations/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  invocations.[N].invocation_id
    string    **Definition**
    Task ID.
    **Range**
    The value must start with a letter or digit and can only contain letters, digits, underscores (_), and hyphens (-). It must contain at least one character.
  invocations.[N].instance_id
    string    **Definition**
    Server ID.
    **Range**
    The value allows 1 to 64 characters and can only contain letters, digits, and hyphens (-).
  invocations.[N].instance_name
    string    **Definition**
    Server name.
    **Range**
    1 to 128 characters
  invocations.[N].instance_type
    string    **Definition**
    Server type. Only ECSs and BMSs are supported.
    **Range**
    - **ECS**
    - **BMS**
  invocations.[N].intranet_ips.[N]
    array<string>    **Definition**
    Private IP address list.
  invocations.[N].elastic_ips.[N]
    array<string>    **Definition**
    EIP list.
  invocations.[N].invocation_type
    string    **Definition**
    Task type.
    **Range**
    - **INSTALL**: installation.
    - **UPDATE**: upgrade.
    - **ROLLBACK**: rollback.
    - **RETRY**: retry.
    - **SET_REMOTE_INSTALLER**: setting the remote installation host.
    - **REMOTE_INSTALL**: remote installation.
  invocations.[N].invocation_status
    string    **Definition**
    Task status.
    **Range**
    - **PENDING**: pending execution
    - **RUNNING**: running
    - **TIMEOUT**: timeout
    - **FAILED**: failed
    - **SUCCEEDED**: succeeded
    - **CANCELED**: canceled
    - **ROLLBACKED**: rolled back
  invocations.[N].invocation_target
    string    **Definition**
    Task object. **telescope** is supported.
    **Range**
    - **telescope**: server monitoring plug-in
  invocations.[N].create_time
    integer    **Definition**
    Time when the task was created.
    **Range**
    [1111111111111,9999999999999]
  invocations.[N].update_time
    integer    **Definition**
    Time when the task was updated.
    **Range**
    [1111111111111,9999999999999]
  invocations.[N].current_version
    string    **Definition**
    Current version.
    **Range**
    [1, 64]
  invocations.[N].target_version
    string    **Definition**
    Target version.
    **Range**
    [1, 64]
  invocations.[N].result_msg
    string    **Definition**
    Task execution results.
    **Range**
    1 to 5,000 characters
  count
    integer    **Definition**
    Total number of tasks in the task list.
    **Range**
    [0,9999999999999]
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "invocations": [
    {
      "create_time": 1678070008306,
      "current_version": "2.5.1",
      "elastic_ips": [
        "1.xx.xx.1"
      ],
      "instance_id": "instancexxx001",
      "instance_name": "xxxx",
      "instance_type": "ECS",
      "intranet_ips": [
        "10.xxx.xx.1"
      ],
      "invocation_id": "invocationxxx001",
      "invocation_status": "RUNNING",
      "invocation_target": "telescope",
      "invocation_type": "INSTALL",
      "result_msg": "xxx",
      "target_version": "2.6.1",
      "update_time": 1678070008306
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "taskmgr.0005",
  "error_msg": "Some content in message body is not correct."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "taskmgr.0003",
  "error_msg": "Authentication fails or the authentication information is not provided"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "taskmgr.0007",
  "error_msg": "The authentication information is incorrect or the service invoker does not have sufficient rights."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "taskmgr.0001",
  "error_msg": "Internal service error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
